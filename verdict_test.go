package subtitlematch

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The number of candidates asked for must not change the verdict.
func TestMatch_VerdictIgnoresMaxCandidates(t *testing.T) {
	ix := NewIndex([]SceneRef{
		scene("1", "La novia celosa", "", mins(36, 46)),
		scene("2", "La Novia Celosa", "", mins(36, 50)),
	}, testVocab())
	for n := 1; n <= 3; n++ {
		m := ix.Match(Subtitle{Stem: "La_novia_celosa_1", Runtime: mins(36, 36)}, n)
		if m.Verdict != Ambiguous {
			t.Errorf("maxCandidates=%d: verdict = %s, want AMBIGUOUS", n, m.Verdict)
		}
		if len(m.Candidates) > n {
			t.Errorf("maxCandidates=%d: got %d candidates", n, len(m.Candidates))
		}
	}
}

func TestMatch_SameAnswerEveryRun(t *testing.T) {
	noIDs := NewIndex([]SceneRef{
		scene("", "Prom Night A", "", mins(10, 0)),
		scene("", "Prom Night B", "", mins(10, 0)),
	}, nil)
	codes := NewIndex([]SceneRef{scene("1", "ABC-123 DEF-456", "", mins(10, 0))}, nil)
	for i := 0; i < 100; i++ {
		if got := noIDs.Match(Subtitle{Stem: "Prom Night"}, 5).Best().Scene.Stem; got != "Prom Night A" {
			t.Fatalf("run %d: best = %q, want the first scene in the library", i, got)
		}
		best := codes.Match(Subtitle{Stem: "ABC-123 DEF-456 x"}, 5).Best()
		if got := strings.Join(best.Reasons, "|"); !strings.HasPrefix(got, "code ABC-123|code DEF-456") {
			t.Fatalf("run %d: reasons = %q", i, got)
		}
	}
}

type verdictCase struct {
	name   string
	scenes []SceneRef
	sub    Subtitle
	want   []Verdict
	wantID string // checked when set
}

var notActedOn = []Verdict{Ambiguous, Unmatched}

func runVerdictCases(t *testing.T, cases []verdictCase) {
	t.Helper()
	for _, tc := range cases {
		m := NewIndex(tc.scenes, testVocab()).Match(tc.sub, 5)
		if !slices.Contains(tc.want, m.Verdict) {
			t.Errorf("%s: verdict = %s, want one of %v (candidates %+v)", tc.name, m.Verdict, tc.want, m.Candidates)
		}
		if tc.wantID != "" && (m.Best() == nil || m.Best().Scene.ID != tc.wantID) {
			t.Errorf("%s: best = %+v, want scene %s", tc.name, m.Best(), tc.wantID)
		}
	}
}

// "filename match" means the same name, not two names that lose their
// difference on the way.
func TestMatch_FilenameMatchIsStrict(t *testing.T) {
	one := func(stem string, m, s int) []SceneRef { return []SceneRef{scene("1", stem, "", mins(m, s))} }
	runVerdictCases(t, []verdictCase{
		{"eight-letter last word", one("Moms-Birthday", 10, 0), Subtitle{Stem: "Moms-Surprise"}, []Verdict{Likely, Ambiguous, Unmatched}, ""},
		{"eight-letter last word, other runtime", one("Moms-Birthday", 10, 0), Subtitle{Stem: "Moms-Surprise", Runtime: mins(40, 0)}, notActedOn, ""},
		{"same name, other cut", one("Quiet Harbor Lights", 33, 49), Subtitle{Stem: "Quiet Harbor Lights", Runtime: mins(10, 52)}, []Verdict{Likely}, "1"},
		{"numbered copies", []SceneRef{scene("a", "Holiday Clip (1)", "", mins(10, 0)), scene("b", "Holiday Clip (2)", "", mins(10, 0))},
			Subtitle{Stem: "Holiday Clip (2)", Runtime: mins(9, 58)}, []Verdict{Confirmed}, "b"},
		{"two files with one name", []SceneRef{scene("a", "Holiday Clip", "", mins(10, 0)), scene("b", "holiday_clip", "", mins(10, 1))},
			Subtitle{Stem: "Holiday Clip", Runtime: mins(9, 58)}, []Verdict{Ambiguous}, ""},
		{"language part", one("Quiet Harbor Lights", 10, 0), Subtitle{Stem: "Quiet Harbor Lights.en"}, []Verdict{Confirmed}, "1"},
		{"japanese", one("テスト動画", 23, 40), Subtitle{Stem: "テスト動画", Runtime: mins(23, 38)}, []Verdict{Confirmed}, "1"},
		{"cyrillic", one("Тихая гавань", 23, 40), Subtitle{Stem: "Тихая гавань"}, []Verdict{Confirmed}, "1"},
		{"digits only", one("2023-05-23 14-30-00", 23, 40), Subtitle{Stem: "2023-05-23 14-30-00"}, []Verdict{Confirmed}, "1"},
	})
}

func TestMatch_UnreadableDateFallsBackToStem(t *testing.T) {
	ix := NewIndex([]SceneRef{{ID: "1", Stem: "x", Title: "Quiet Harbor", Date: "2023-05-23"}}, nil)
	m := ix.Match(Subtitle{Stem: "2023-05-23 Quiet Harbor", Date: "23/05/2023"}, 5)
	if !hasReason(*m.Best(), "date 2023-05-23") {
		t.Errorf("reasons = %v, want the date from the stem", m.Best().Reasons)
	}
}

func TestMatch_RuntimeWindowFollowsLength(t *testing.T) {
	runVerdictCases(t, []verdictCase{
		{"25 s subtitle, 80 s clip", []SceneRef{scene("1", "Garden Party Teaser", "", mins(1, 20))},
			Subtitle{Stem: "Garden Party", Runtime: mins(0, 25)}, notActedOn, ""},
		{"subtitle outlives a short clip", []SceneRef{scene("1", "Garden Party Teaser", "", mins(0, 30))},
			Subtitle{Stem: "Garden Party", Runtime: mins(0, 45)}, notActedOn, ""},
		{"film with 90 s of credits", []SceneRef{scene("1", "Quiet Harbor Lights at Dawn", "", mins(95, 0))},
			Subtitle{Stem: "Quiet Harbor Lights", Runtime: mins(93, 30)}, []Verdict{Likely}, "1"},
	})
}

// Likely is acted on by some callers, so it needs a name or a code too.
func TestMatch_LikelyNeedsIdentification(t *testing.T) {
	runVerdictCases(t, []verdictCase{
		{"one shared word and a folder", []SceneRef{scene("1", "a", "Rainy Garden Walk With Old Friends Again", mins(5, 0), "Quinn Marsh")},
			Subtitle{Stem: "Garden", Dirs: []string{"Quinn Marsh"}}, notActedOn, ""},
	})
}

func TestMatch_SeriesNumbers(t *testing.T) {
	part1 := scene("1", "Quiet-Harbor-Part-1", "", mins(20, 5))
	part3 := scene("3", "Quiet-Harbor-Part-3", "", mins(20, 4))
	runVerdictCases(t, []verdictCase{
		{"only another part", []SceneRef{part1}, Subtitle{Stem: "Quiet Harbor Part 3", Runtime: mins(20, 1)}, notActedOn, ""},
		{"right part among others", []SceneRef{part1, part3}, Subtitle{Stem: "Quiet Harbor pt.III", Runtime: mins(20, 1)}, []Verdict{Confirmed}, "3"},
		{"other episode", []SceneRef{scene("1", "Mountain Diary Season 02 Episode 06", "", mins(42, 10))},
			Subtitle{Stem: "Mountain Diary S02E05", Runtime: mins(42, 0)}, notActedOn, ""},
		{"other trailing number", []SceneRef{scene("1", "Show_01_03", "", mins(22, 0))},
			Subtitle{Stem: "Show_01_02", Runtime: mins(21, 50)}, notActedOn, ""},
		{"other code of one studio", []SceneRef{scene("1", "ABCD-591", "", mins(120, 0))},
			Subtitle{Stem: "ABCD-590-en", Runtime: mins(119, 55)}, notActedOn, ""},
		{"download copy of a part", []SceneRef{scene("1", "Quiet-Harbor-Part-2", "", mins(20, 5))},
			Subtitle{Stem: "Quiet Harbor Part 2 (1)", Runtime: mins(20, 1)}, []Verdict{Confirmed}, "1"},
	})
}

func TestNameNumbers(t *testing.T) {
	for name, want := range map[string]numbers{
		"Quiet Harbor Part Two":            {"part": {2: true}},
		"Diary Season 02 Episode 05":       {"season": {2: true}, "episode": {5: true}, "": {5: true}},
		"Diary.S02E05.1080p":               {"season": {2: true}, "episode": {5: true}},
		"Quiet Harbor 07 [1080p]":          {"": {7: true}},
		"2023-05-23_Studio-Harbor_1080p":   {},
		"Harbor 2023_05_23":                {},
		"Harbor (transcribed on 1) (2)":    {},
		"Harbor 2024":                      {},
		"Partial Volcano Epic Discovery 1": {"": {1: true}},
	} {
		if got := nameNumbers(name); !reflect.DeepEqual(got, want) {
			t.Errorf("nameNumbers(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestMatch_FolderMustNameTheCreator(t *testing.T) {
	scenes := []SceneRef{
		{ID: "1", Stem: "a", Title: "Prom Night", Duration: mins(10, 0), Studio: "English Garden Films"},
		{ID: "2", Stem: "b", Title: "Prom Night", Duration: mins(10, 0), Studio: "Paper Boat"},
	}
	sub := func(dirs ...string) Subtitle {
		return Subtitle{Stem: "Prom Night", Runtime: mins(9, 58), Dirs: dirs}
	}
	runVerdictCases(t, []verdictCase{
		{"language folder", scenes, sub("Subs", "English"), notActedOn, ""},
		{"studio folder", scenes, sub("paper_boat", "English"), []Verdict{Confirmed}, "2"},
	})
}

// Things two different videos can share without being the same.
func TestMatch_SharedJunkIsNoEvidence(t *testing.T) {
	one := func(stem string) []SceneRef { return []SceneRef{scene("1", stem, "", mins(10, 10))} }
	sub := func(stem string) Subtitle { return Subtitle{Stem: stem, Runtime: mins(10, 5)} }
	cautious := []Verdict{Likely, Ambiguous, Unmatched}
	runVerdictCases(t, []verdictCase{
		{"one word of two", one("Moms-Birthday"), sub("Moms-Surprise"), cautious, ""},
		{"date with underscores", one("Studio_2023_06_11"), sub("Studio_2023_05_23"), cautious, ""},
		{"non-latin titles", one("[Kumo] 別の物語 - 01 [1080p]"), sub("[Kumo] 進撃の空 - 01 [1080p]"), notActedOn, ""},
		{"word and number", one("Quiet Garden Day 12"), sub("Harbor Lights Day 12"), notActedOn, ""},
		{"word and year", one("Dark Night 2019"), sub("Silent Night 2019"), cautious, ""},
		{"creator and year", one("thehousenextdoor2024 - Quiet Garden"), sub("thehousenextdoor2024 - Harbor Lights"), notActedOn, ""},
		{"release tags", one("Broken.Lantern.2019.1080p.WEB-DL.DDP5.1.H264-GRP"), sub("Quiet.Harbor.2019.1080p.WEB-DL.DDP5.1.H264-GRP"), notActedOn, ""},
		{"code across fields", []SceneRef{{ID: "1", Stem: "a1", Title: "Quiet Harbor", Studio: "21 Lanterns", Duration: mins(10, 10)}}, sub("Harbor 21 - Paper Boats"), notActedOn, ""},
		{"other code", one("QZX-591 Quiet Harbor"), sub("QZX-590 Quiet Harbor"), notActedOn, ""},
		{"two codes, one shared", one("QZX-590"), sub("QZX-590 and QZX-591 -en"), []Verdict{Confirmed, Likely}, "1"},
	})
}
