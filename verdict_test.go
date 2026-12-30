package subtitlematch

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// The number of candidates asked for must not change the verdict.
func TestMatch_VerdictIgnoresMaxCandidates(t *testing.T) {
	ix := NewIndex([]SceneRef{
		scene("1", "La novia celosa", "", mins(36, 46)),
		scene("2", "La Novia Celosa", "", mins(36, 50)),
	}, IndexOptions{Vocab: testVocab()})
	for n := 1; n <= 3; n++ {
		m := ix.Match(Subtitle{Stem: "La_novia_celosa_1", Runtime: mins(36, 36)}, MatchOptions{Candidates: n})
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
	}, IndexOptions{})
	codes := NewIndex([]SceneRef{scene("1", "ABC-123 DEF-456", "", mins(10, 0))}, IndexOptions{})
	for i := 0; i < 100; i++ {
		if got := noIDs.Match(Subtitle{Stem: "Prom Night"}, MatchOptions{}).Best().Scene.Stem; got != "Prom Night A" {
			t.Fatalf("run %d: best = %q, want the first scene in the library", i, got)
		}
		best := codes.Match(Subtitle{Stem: "ABC-123 DEF-456 x"}, MatchOptions{}).Best()
		if got := strings.Join(best.Explain(), "|"); !strings.HasPrefix(got, "code ABC-123|code DEF-456") {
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
		m := NewIndex(tc.scenes, IndexOptions{Vocab: testVocab()}).Match(tc.sub, MatchOptions{})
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
	ix := NewIndex([]SceneRef{{ID: "1", Stem: "x", Title: "Quiet Harbor", Date: "2023-05-23"}}, IndexOptions{})
	m := ix.Match(Subtitle{Stem: "2023-05-23 Quiet Harbor", Date: "23/05/2023"}, MatchOptions{})
	if !m.Best().Has(ReasonDate) {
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

// Another video of the same series is worse than no match.
func TestMatch_OtherOfASeries(t *testing.T) {
	one := func(stem string) []SceneRef { return []SceneRef{scene("1", stem, "", mins(22, 10))} }
	sub := func(stem string) Subtitle { return Subtitle{Stem: stem, Runtime: mins(22, 5)} }
	cautious := []Verdict{Likely, Ambiguous, Unmatched}
	runVerdictCases(t, []verdictCase{
		{"halves of a code", one("QZX-123B"), sub("QZX-123A"), notActedOn, ""},
		{"code with and without a letter", one("QZX-123"), sub("QZX-123C"), []Verdict{Confirmed}, "1"},
		{"halves of a padded code", one("13qzx00367hhb2"), sub("13qzx00367hhb1"), notActedOn, ""},
		{"part letters", one("Quiet Harbor Part B"), sub("Quiet Harbor Part A"), notActedOn, ""},
		{"episode alone", one("Quiet Harbor Lights E06"), sub("Quiet Harbor Lights E05"), notActedOn, ""},
		{"season x episode", one("Quiet Harbor Lights 1x06"), sub("Quiet Harbor Lights 1x05"), notActedOn, ""},
		{"roman numbers", one("Quiet Harbor III"), sub("Quiet Harbor II"), notActedOn, ""},
		{"bare number and episode", one("Mountain.Diary.S01E06.1080p.WEB.h264-GRP"), sub("Mountain Diary - 05"), notActedOn, ""},
		{"bare number, same episode", one("Mountain.Diary.S01E05.1080p.WEB.h264-GRP"), sub("Mountain Diary - 05"), []Verdict{Confirmed}, "1"},
		{"number in the middle", one("[Kumo] Quiet Harbor - 06 - Paper Boats"), sub("[Kumo] Quiet Harbor - 05 - Paper Lantern"), notActedOn, ""},
		{"number in front", one("06 - Quiet Harbor"), sub("05 - Quiet Harbor"), notActedOn, ""},
		{"sequel, only the first is there", one("Quiet Harbor"), sub("Quiet Harbor 2"), cautious, ""},
		{"number before the year", one("Quiet.Harbor.2.2017.1080p.BluRay.x264-GRP"), sub("Quiet.Harbor.3.2019.1080p.BluRay.x264-GRP"), notActedOn, ""},
		{"number before a dash", one("Quiet Harbor 2 - River Stone"), sub("Quiet Harbor 3 - River Stone"), notActedOn, ""},
		{"number before a tag", one("Quiet Harbor 2 HD"), sub("Quiet Harbor 3 HD"), notActedOn, ""},
		{"sequel before the year", one("Quiet.Harbor.2017.1080p.WEB.x264-GRP"), sub("Quiet.Harbor.2.2019.1080p.WEB.x264-GRP"), cautious, ""},
		{"number inside the title", one("Quiet Harbor 5 Paper Lantern"), sub("Quiet Harbor 6 Paper Lantern"), cautious, ""},
		{"same number before the year", one("Apollo.Harbor.13.1995.1080p.BluRay"), sub("Apollo Harbor 13"), []Verdict{Confirmed}, "1"},
		{"one episode, two spellings", one("Mountain Diary Season 02 Episode 05"), sub("Mountain.Diary.S02E05"), []Verdict{Confirmed}, "1"},
		{"its part is missing, a shorter title is there", []SceneRef{scene("1", "Garden Velvet Secret Part 1", "", mins(20, 0)), scene("2", "Garden Velvet", "", mins(22, 10))},
			sub("Garden Velvet Secret Part 3"), notActedOn, ""},
		{"its code is missing, a like title is there", []SceneRef{scene("1", "QZX-123 Quiet Harbor Lights", "", mins(20, 0)), scene("2", "Quiet Harbor Lights Again", "", mins(22, 10))},
			sub("QZX-124 Quiet Harbor Lights"), notActedOn, ""},
	})
}

func TestMatch_ShortAndSharedNames(t *testing.T) {
	one := func(stem string) []SceneRef { return []SceneRef{scene("1", stem, "", mins(22, 10))} }
	runVerdictCases(t, []verdictCase{
		{"number for a name", one("01"), Subtitle{Stem: "01"}, notActedOn, ""},
		{"number for a name, same length", one("01"), Subtitle{Stem: "01", Runtime: mins(22, 5)}, []Verdict{Likely}, "1"},
		{"one plain word", one("video"), Subtitle{Stem: "video"}, []Verdict{Likely}, "1"},
		{"one plain word, same length", one("video"), Subtitle{Stem: "video", Runtime: mins(22, 5)}, []Verdict{Confirmed}, "1"},
		{"nothing but an episode", one("Season 01 Episode 02"), Subtitle{Stem: "Season 01 Episode 02"}, []Verdict{Likely, Ambiguous}, "1"},
		{"words about the file", one("Full Video"), Subtitle{Stem: "Full Video"}, []Verdict{Likely, Ambiguous}, "1"},
		{"words about the file, same length", one("Full Video"), Subtitle{Stem: "Full Video", Runtime: mins(22, 5)}, []Verdict{Confirmed}, "1"},
		{"last word looks like a language", one("Tai"), Subtitle{Stem: "Tai-Chi"}, []Verdict{Likely, Ambiguous, Unmatched}, ""},
		{"exact name, but the title fits another of the right length",
			[]SceneRef{scene("1", "Paper Compass", "", mins(37, 33)), scene("2", "River Stone - Paper Compass", "", mins(35, 39), "River Stone")},
			Subtitle{Stem: "Paper Compass", Runtime: mins(35, 33), Dirs: []string{"River Stone"}}, notActedOn, ""},
		{"one event number, other titles", one("UFC 300 Main Card Late Fights"), Subtitle{Stem: "UFC 300 Early Prelims", Runtime: mins(22, 5)},
			[]Verdict{Likely, Ambiguous}, ""},
	})
}

func TestMatch_SubtitleEndsEarly(t *testing.T) {
	coded := []SceneRef{scene("1", "QZX-123 Quiet Harbor Lights", "", mins(30, 0))}
	named := []SceneRef{scene("1", "Quiet Harbor Lights", "", mins(30, 0))}
	runVerdictCases(t, []verdictCase{
		{"code and name", coded, Subtitle{Stem: "QZX-123 Quiet Harbor Lights (1)", Runtime: mins(21, 0)}, []Verdict{Likely}, "1"},
		{"full name", named, Subtitle{Stem: "Quiet Harbor Lights (1)", Runtime: mins(21, 0)}, []Verdict{Likely}, "1"},
		{"less than half", named, Subtitle{Stem: "Quiet Harbor Lights (1)", Runtime: mins(12, 0)}, notActedOn, ""},
		{"part of the name", named, Subtitle{Stem: "Quiet Harbor Boats", Runtime: mins(21, 0)}, notActedOn, ""},
		{"runs past the end", named, Subtitle{Stem: "Quiet Harbor Lights (1)", Runtime: mins(35, 0)}, notActedOn, ""},
	})
}

func TestMatch_CreatorNamesAreNoTitle(t *testing.T) {
	runVerdictCases(t, []verdictCase{
		{"performer in the filename", []SceneRef{scene("1", "Quinn Marsh - Taxi Garden", "", mins(27, 21), "Quinn Marsh")},
			Subtitle{Stem: "Taxi Garden full video", Runtime: mins(27, 18)}, []Verdict{Confirmed}, "1"},
		{"handle for a performer", []SceneRef{scene("1", "x", "Prom Night", mins(10, 0), "River Stone"), scene("2", "y", "Prom Night", mins(10, 0), "Quinn Marsh")},
			Subtitle{Stem: "quinnmarshxxx_Prom-Night", Runtime: mins(9, 58)}, []Verdict{Confirmed}, "2"},
		{"nothing but the name", []SceneRef{scene("1", "Quinn Marsh - Taxi Garden", "", mins(10, 0), "Quinn Marsh")},
			Subtitle{Stem: "Quinn Marsh", Runtime: mins(9, 58)}, notActedOn, ""},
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
		"Quiet Harbor III":                 {"": {3: true}},
		"Quiet Harbor 720":                 {},
		"Quiet Harbor E05":                 {"episode": {5: true}},
		"Quiet Harbor 1x05":                {"season": {1: true}, "episode": {5: true}},
		"Quiet Harbor 1920x1080":           {},
		"Quiet Harbor Part B":              {"part": {2: true}},
		"QZX-123B":                         {"code part": {2: true}},
		"13qzx00367hhb2":                   {"code part": {2: true}},
		"[Kumo] Quiet - 05 - Boats [720p]": {"": {5: true}},
		"05 - Quiet Harbor":                {"": {5: true}},
		"La Mejor Parte":                   {},
		"Quiet.Harbor.2019.EPIX.WEB":       {},
		"Quiet-Harbor---10-hwAFtAGB":       {"": {10: true}},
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

// Every pair is two videos of one length, and nothing else is there.
func neverConfirmed(t *testing.T, pairs [][2]string) {
	t.Helper()
	for _, p := range pairs {
		for _, p := range [][2]string{p, {p[1], p[0]}} {
			for _, runtime := range []time.Duration{0, mins(19, 50)} {
				ix := NewIndex([]SceneRef{scene("1", p[1], "", mins(20, 0)), scene("2", "Paper Lantern", "", mins(41, 0))}, IndexOptions{Vocab: testVocab()})
				if m := ix.Match(Subtitle{Stem: p[0], Runtime: runtime}, MatchOptions{}); m.Verdict == Confirmed {
					t.Errorf("%q confirmed for %q, runtime %v: %v", p[0], p[1], runtime, m.Best().Explain())
				}
			}
		}
	}
}

func TestMatch_NumberCharacters(t *testing.T) {
	ix := NewIndex([]SceneRef{scene("1", "Quiet Harbor Ⅱ", "", mins(20, 0)), scene("2", "Quiet Harbor Ⅲ", "", mins(20, 0))}, IndexOptions{})
	if m := ix.Match(Subtitle{Stem: "quiet_harbor_Ⅲ"}, MatchOptions{}); m.Verdict != Confirmed || m.Best().Scene.ID != "2" {
		t.Errorf("%s %+v", m.Verdict, m.Best())
	}
	for _, pair := range [][2]string{{"夏の海の思い出①", "夏の海の思い出②"}, {"Quiet Harbor ²", "Quiet Harbor ³"}} {
		ix := NewIndex([]SceneRef{scene("1", pair[1], "", mins(20, 0))}, IndexOptions{})
		if m := ix.Match(Subtitle{Stem: pair[0]}, MatchOptions{}); m.Verdict == Confirmed || m.Best().Has(ReasonFilename) {
			t.Errorf("%q for %q: %s", pair[0], pair[1], m.Verdict)
		}
	}
}

func TestMatch_NumbersInOtherWriting(t *testing.T) {
	neverConfirmed(t, [][2]string{
		{"Quiet Harbor II - River Stone", "Quiet Harbor III - River Stone"},
		{"Quiet Harbor II The Paper Boats", "Quiet Harbor III The Paper Boats"},
		{"Quiet Harbor Ⅱ", "Quiet Harbor Ⅲ"},
		{"Quiet Harbor ٢", "Quiet Harbor ٣"},
		{"Quiet Harbor २", "Quiet Harbor ३"},
		{"夏の海の思い出 ①", "夏の海の思い出 ②"},
	})
	one := func(stem string) []SceneRef { return []SceneRef{scene("1", stem, "", mins(20, 0))} }
	sub := func(stem string) Subtitle { return Subtitle{Stem: stem, Runtime: mins(19, 50)} }
	runVerdictCases(t, []verdictCase{
		{"II is 2", one("Quiet Harbor 2 - River Stone"), sub("Quiet Harbor II - River Stone"), []Verdict{Confirmed}, "1"},
		{"Ⅱ is II", one("Quiet Harbor II"), sub("Quiet Harbor Ⅱ"), []Verdict{Confirmed}, "1"},
		{"٢ is 2", one("Quiet Harbor 2"), sub("Quiet Harbor ٢"), []Verdict{Confirmed}, "1"},
	})
}

func TestMatch_LettersInTheMiddle(t *testing.T) {
	neverConfirmed(t, [][2]string{
		{"Part A - Quiet Harbor", "Part B - Quiet Harbor"},
		{"Part A Quiet Harbor", "Part B Quiet Harbor"},
		{"Side A - Quiet Harbor", "Side B - Quiet Harbor"},
	})
}

func TestMatch_NumbersStuckToAWord(t *testing.T) {
	neverConfirmed(t, [][2]string{
		{"qzxu1234 Quiet Harbor Lights", "QZXU-1235 Quiet Harbor Lights"},
		{"qzxu1234 Quiet Harbor Lights", "qzxu1235 Quiet Harbor Lights"},
		{"Quiet Harbor Lights p1", "Quiet Harbor Lights p2"},
	})
}

func TestMatch_NumbersInOtherPlaces(t *testing.T) {
	neverConfirmed(t, [][2]string{
		{"05 Quiet Harbor", "Quiet Harbor 06"},
		{"05. Quiet Harbor", "Quiet Harbor - 06"},
		{"Quiet Harbor 1", "02 Quiet Harbor"},
		{"05. Quiet Harbor", "Quiet Harbor S01E06"},
		{"05. Quiet Harbor", "Quiet Harbor Part 6"},
		{"05. Quiet Harbor", "Quiet Harbor 1x06"},
		{"Quiet Harbor Week 3 Day 2 Diary", "Quiet Harbor Week 2 Day 3 Diary"},
	})
	one := func(stem string) []SceneRef { return []SceneRef{scene("1", stem, "", mins(20, 0))} }
	sub := func(stem string) Subtitle { return Subtitle{Stem: stem, Runtime: mins(19, 50)} }
	runVerdictCases(t, []verdictCase{
		{"one number, two places", one("Quiet Harbor 5"), sub("05 Quiet Harbor"), []Verdict{Confirmed}, "1"},
		{"number and episode", one("Quiet Harbor S01E05"), sub("05. Quiet Harbor"), []Verdict{Confirmed}, "1"},
		{"a year on each side", one("Quiet Harbor 5 (2019)"), sub("05 Quiet Harbor"), []Verdict{Confirmed}, "1"},
		{"number of a code", one("QZX-123 Quiet Harbor Part 2"), sub("Quiet Harbor Part 2 QZX-123"), []Verdict{Confirmed}, "1"},
	})
}

func TestMatch_PartsOfOneCode(t *testing.T) {
	neverConfirmed(t, [][2]string{
		{"QZX-123 Scene 1 Quiet Harbor", "QZX-123 Scene 2 Quiet Harbor"},
		{"QZX-123_p1", "QZX-123_p2"},
		{"QZX-123 Part A Quiet Harbor", "QZX-123 Part B Quiet Harbor"},
	})
	runVerdictCases(t, []verdictCase{
		{"a translated title", []SceneRef{scene("1", "QZX-123 Quiet Harbor Morning", "", mins(20, 0))},
			Subtitle{Stem: "QZX-123 Quiet Harbor Evening", Runtime: mins(19, 50)}, []Verdict{Confirmed}, "1"},
	})
}

// The title fits as well as the filename does, but has no number.
func TestMatch_NumberInTheFilenameOnly(t *testing.T) {
	scenes := []SceneRef{{ID: "1", Stem: "River Stone 06 Quiet Harbor", Title: "Quiet Harbor", Duration: mins(20, 0), Performers: []string{"River Stone"}}}
	runVerdictCases(t, []verdictCase{
		{"other number", scenes, Subtitle{Stem: "River Stone 05 Quiet Harbor", Runtime: mins(19, 50)}, []Verdict{Likely, Ambiguous}, "1"},
		{"same number", scenes, Subtitle{Stem: "River Stone 06 - Quiet Harbor", Runtime: mins(19, 50)}, []Verdict{Confirmed}, "1"},
	})
}

func TestMatch_OtherEndings(t *testing.T) {
	neverConfirmed(t, [][2]string{
		{"Quiet-Harbor-With-stepAunt", "Quiet-Harbor-With-stepSons"},
		{"Quiet Harbor-QZX123HD", "Quiet Harbor-QZX124HD"},
		{"Quiet_Harbor_QZX1234C", "Quiet_Harbor_QZX1235C"},
		{"Quiet Harbor [aB3dE5gH7jK]", "Quiet Harbor [zY8xW6vU4tS]"},
		{"Quiet Harbor (2)", "Quiet Harbor (3)"},
	})
	one := func(stem string) []SceneRef { return []SceneRef{scene("1", stem, "", mins(20, 0))} }
	runVerdictCases(t, []verdictCase{
		{"an id on one side", one("Quiet-Harbor-Lights"), Subtitle{Stem: "Quiet-Harbor-Lights-hwAFtAGB (1)", Runtime: mins(19, 50)}, []Verdict{Confirmed}, "1"},
	})
}

func TestConflicts_Dates(t *testing.T) {
	for _, tc := range []struct {
		a, b Subtitle
		want bool
	}{
		{Subtitle{Stem: "Daily Standup 2023-05-23"}, Subtitle{Stem: "Daily Standup 2023-05-24 Lisbon"}, true},
		{Subtitle{Stem: "Daily Standup 2023-05-23"}, Subtitle{Stem: "Daily Standup 20230523"}, false},
		{Subtitle{Stem: "Daily Standup 2023-05-23"}, Subtitle{Stem: "Daily Standup"}, false},
		{Subtitle{Stem: "Quiet Harbor", Date: "2023-05-23"}, Subtitle{Stem: "Quiet Harbor", Date: "2023-06-23"}, true},
		{Subtitle{Stem: "Quiet Harbor", Date: "2023-05-23"}, Subtitle{Stem: "Quiet Harbor", Date: "2023-05-24"}, false},
	} {
		best := []Candidate{{Scene: SceneRef{ID: "1"}}}
		got := Conflicts([]Match{{Subtitle: tc.a, Verdict: Confirmed, Candidates: best}, {Subtitle: tc.b, Verdict: Likely, Candidates: best}})
		if len(got) != 1 || got[0].Different != tc.want {
			t.Errorf("%+v and %+v: %+v", tc.a, tc.b, got)
		}
	}
}
