package subtitlematch

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

// commonLibrary is large enough to count words in: "quiet harbor" is everywhere,
// "velvet compass" is not.
func commonLibrary() []SceneRef {
	var out []SceneRef
	for i := range 600 {
		title := fmt.Sprintf("Quiet Harbor zq%cx%c", 'a'+i%26, 'a'+i/26)
		out = append(out, scene(fmt.Sprint("c", i), title, "", mins(200, i)))
	}
	return append(out,
		scene("common", "Quiet Harbor Lantern", "", mins(20, 0)),
		scene("rare", "Velvet Compass Lantern", "", mins(30, 0)))
}

func TestMatch_CommonWords(t *testing.T) {
	lib := commonLibrary()
	match := func(stem string, m int, opts IndexOptions) Match {
		return NewIndex(lib, opts).Match(Subtitle{Stem: stem, Runtime: mins(m-1, 55)}, MatchOptions{})
	}
	m := match("Quiet Harbor", 20, IndexOptions{})
	if m.Verdict != Likely || m.Best().Scene.ID != "common" || !m.Best().Has(ReasonCommonWords) {
		t.Errorf("common words: %s %v", m.Verdict, m.Best())
	}
	m = match("Velvet Compass", 30, IndexOptions{})
	if m.Verdict != Confirmed || m.Best().Scene.ID != "rare" {
		t.Errorf("rare words: %s %v", m.Verdict, m.Best())
	}
	if m = match("Quiet Harbor", 20, IndexOptions{Selected: true}); m.Verdict != Confirmed {
		t.Errorf("selected scenes: %s %v, want their words not counted", m.Verdict, m.Best())
	}
}

func TestMatch_CodeOnlyInTheSubtitle(t *testing.T) {
	lib := []SceneRef{scene("1", "Velvet Compass", "", mins(20, 0))}
	runVerdictCases(t, []verdictCase{
		{"other words too", lib, Subtitle{Stem: "QZX-114 Velvet Orchard Compass", Runtime: mins(19, 55)}, []Verdict{Likely}, "1"},
		{"same title", lib, Subtitle{Stem: "QZX-114 Velvet Compass", Runtime: mins(19, 55)}, []Verdict{Confirmed, Likely}, "1"},
	})
}

func TestMatch_DatedCode(t *testing.T) {
	lib := []SceneRef{scene("1", "010123-001", "", mins(60, 0)), scene("2", "010123_001", "", mins(60, 0)), scene("3", "010223-001", "", mins(60, 0))}
	runVerdictCases(t, []verdictCase{
		{"same code", lib, Subtitle{Stem: "Studio 010123-001 HD", Runtime: mins(59, 50)}, []Verdict{Confirmed}, "1"},
		{"missing video", lib[2:], Subtitle{Stem: "Studio 010123-001 HD", Runtime: mins(59, 50)}, notActedOn, ""},
	})
}

// A performer called Sun Shine must not take "sunshine" out of other titles, and
// one called Molly must still count when a subtitle names her.
func TestIndex_NamesAndWords(t *testing.T) {
	lib := []SceneRef{
		{ID: "1", Stem: "a", Title: "Sunshine Diaries", Performers: []string{"Quinn Marsh"}, Duration: mins(20, 0)},
		{ID: "2", Stem: "b", Title: "Sunshine Harbor", Performers: []string{"Hana Example"}, Duration: mins(40, 0)},
		{ID: "2b", Stem: "b2", Title: "Sunshine Boats", Studio: "Paper Boat", Duration: mins(45, 0)},
		{ID: "3", Stem: "c", Title: "Paper Garden", Performers: []string{"Sun Shine"}, Duration: mins(60, 0)},
		{ID: "4", Stem: "d", Title: "Copper River", Performers: []string{"Molly"}, Duration: mins(80, 0)},
		{ID: "4b", Stem: "e", Title: "Velvet Night", Performers: []string{"Molly"}, Duration: mins(85, 0)},
		{ID: "4c", Stem: "f", Title: "Amber Day", Performers: []string{"Molly"}, Duration: mins(90, 0)},
	}
	ix := NewIndex(lib, IndexOptions{Vocab: NewVocab([]string{"Quinn Marsh", "Sun Shine", "Molly"})})
	content, creator := ix.split(tokensOf("Sunshine Diaries"))
	if !content["sunshine"] || len(creator) != 0 {
		t.Errorf("sunshine: content %v, creator %v", content, creator)
	}
	m := ix.Match(Subtitle{Stem: "Molly - Copper River", Runtime: mins(79, 55)}, MatchOptions{})
	if m.Verdict != Confirmed || !m.Best().Has(ReasonCreator) {
		t.Errorf("Molly: %s %v", m.Verdict, m.Best())
	}

	// Two scenes where the word is a word: it proves nobody any more.
	lib = append(lib, scene("5", "Molly Sails", "", mins(100, 0)), scene("6", "Good Golly Molly", "", mins(110, 0)))
	m = NewIndex(lib, IndexOptions{}).Match(Subtitle{Stem: "Molly - Copper River", Runtime: mins(79, 55)}, MatchOptions{})
	if m.Best().Scene.ID != "4" || m.Best().Has(ReasonCreator) {
		t.Errorf("ordinary molly: %v", m.Best())
	}
}

func TestMatch_VideoLength(t *testing.T) {
	ix := NewIndex([]SceneRef{scene("1", "Velvet Compass Lantern", "", mins(20, 0))}, IndexOptions{})
	for _, tc := range []struct {
		sub  Subtitle
		want Verdict
	}{
		{Subtitle{VideoLength: mins(20, 3)}, Confirmed},
		{Subtitle{VideoLength: mins(19, 15)}, Likely},
		{Subtitle{VideoLength: mins(20, 45)}, Likely},
		{Subtitle{VideoLength: mins(14, 0)}, Ambiguous},
		{Subtitle{Runtime: mins(14, 0)}, Likely}, // a transcript may stop early
		{Subtitle{Runtime: mins(14, 0), VideoLength: mins(20, 0)}, Confirmed},
	} {
		tc.sub.Stem = "Velvet Compass Lantern (1)"
		if m := ix.Match(tc.sub, MatchOptions{}); m.Verdict != tc.want {
			t.Errorf("%+v: %s, want %s (%v)", tc.sub, m.Verdict, tc.want, m.Best().Explain())
		}
	}
}

func TestReasons(t *testing.T) {
	c := Candidate{}
	c.because(ReasonCode, "code QZX-1")
	c.because(ReasonRuntime, "runtime +5s")
	if !c.Has(ReasonDate, ReasonCode) || c.Has(ReasonDate) || c.Has() {
		t.Error("Has")
	}
	if got := c.Explain(); !slices.Equal(got, []string{"code QZX-1", "runtime +5s"}) || c.Reasons[0].String() != got[0] {
		t.Errorf("Explain = %q", got)
	}
}

func TestReadErrorsAreNotAnswers(t *testing.T) {
	gone := errors.New("gone")
	if _, err := Runtime(iotest.ErrReader(gone)); !errors.Is(err, gone) {
		t.Errorf("Runtime: %v", err)
	}
	if _, _, err := DetectLanguage(iotest.ErrReader(gone)); !errors.Is(err, gone) {
		t.Errorf("DetectLanguage: %v", err)
	}
	if _, _, err := DetectLanguage(strings.NewReader("")); !errors.Is(err, ErrUnknownLanguage) {
		t.Errorf("empty text: %v", err)
	}
}

// The subtitle's own video may be another one that is missing here.
func TestMatch_ExtraWord(t *testing.T) {
	vocab := NewVocab([]string{"Quinn Marsh", "Riverstone"})
	for _, tc := range []struct {
		sub, scene string
		want       Verdict
	}{
		{"Tai-Chi", "Tai", Likely},
		{"Quiet Harbor Lantern Reunion", "Quiet Harbor Lantern", Likely},
		{"Quiet Harbor Lantern full video", "Quiet Harbor Lantern", Confirmed},
		{"riverstone - Quiet Harbor Lantern", "Quiet Harbor Lantern", Confirmed},
		{"Quiet Harbor Lantern", "Quinn Marsh - Quiet Harbor Lantern Reunion", Confirmed},
	} {
		ix := NewIndex([]SceneRef{{ID: "1", Stem: tc.scene, Performers: []string{"Quinn Marsh"}, Duration: mins(20, 5)}}, IndexOptions{Vocab: vocab})
		m := ix.Match(Subtitle{Stem: tc.sub, Runtime: mins(20, 0)}, MatchOptions{})
		if m.Verdict != tc.want {
			t.Errorf("%q against %q: %s %v, want %s", tc.sub, tc.scene, m.Verdict, m.Best().Explain(), tc.want)
		}
	}
}

func TestMatch_OnlyTheDateDiffers(t *testing.T) {
	ix := NewIndex([]SceneRef{{ID: "1", Stem: "Riverstone_2023_06_11", Duration: mins(20, 5)}}, IndexOptions{})
	m := ix.Match(Subtitle{Stem: "Riverstone_2023_05_23", Runtime: mins(20, 0)}, MatchOptions{})
	if m.Verdict == Confirmed || m.Verdict == Likely {
		t.Errorf("%s %v", m.Verdict, m.Best().Explain())
	}
}

func TestMatch_PartIsNoEpisode(t *testing.T) {
	ix := NewIndex([]SceneRef{{ID: "1", Stem: "Harbor.Garden.S01E03.1080p.WEB.h264-GRP", Duration: mins(22, 32)}}, IndexOptions{})
	for stem, want := range map[string]Verdict{"Harbor Garden Part 3": Likely, "Harbor Garden - 03": Confirmed, "Harbor Garden Episode 3": Confirmed} {
		m := ix.Match(Subtitle{Stem: stem, Runtime: mins(22, 27)}, MatchOptions{})
		if m.Verdict != want {
			t.Errorf("%q: %s %v, want %s", stem, m.Verdict, m.Best().Explain(), want)
		}
	}
}

// Whatever Match finds, a search by Keys has to find first.
func TestKeys(t *testing.T) {
	scene := SceneRef{Stem: "QZX-123 Quiet Harbor", Title: "Paper Boats", Studio: "Riverstone 12", Performers: []string{"Quinn Marsh"}}
	tokens, codes := Keys(scene)
	if want := []string{"boat", "harbor", "marsh", "paper", "quiet", "quinn", "qzx", "riverstone"}; !slices.Equal(tokens, want) {
		t.Errorf("tokens %v, want %v", tokens, want)
	}
	if !slices.Equal(codes, []string{"QZX-123"}) {
		t.Errorf("codes %v", codes)
	}
	if tokens, _ := Keys(SceneRef{Stem: "01", Title: "Harbor", Studio: "21"}); !slices.Equal(tokens, []string{"01", "harbor"}) {
		t.Errorf("%v", tokens)
	}
	for _, stem := range []string{"01", "2023-05-23 14-30-00", "01.en"} {
		if tokens, _ := Keys(SceneRef{Stem: stem}); len(tokens) != 1 {
			t.Errorf("%q: %v", stem, tokens)
		}
	}
	if a, b := Tokens("01.en"), Tokens("01"); !slices.Equal(a, b) {
		t.Errorf("%v, %v", a, b)
	}
}

// Names that agree in every word, but not in what is no word.
func TestMatch_NumbersThatTell(t *testing.T) {
	for _, pair := range [][2]string{
		{"DSC_0012", "DSC_0034"},
		{"VID_20230523_143000", "VID_20230524_101010"},
		{"Summer Festival 2019", "Summer Festival 2020"},
		{"Weekly Meeting #1024", "Weekly Meeting #1025"},
		{"Morning Yoga Flow 20230523", "Morning Yoga Flow 20230611"},
		{"Morning Yoga Flow 23.05.2023", "Morning Yoga Flow 11.06.2023"},
		{"Screen Recording 2023-05-23 at 14.30.00", "Screen Recording 2023-05-23 at 16.45.10"},
		{"Quiet Harbor Lights (2 of 3)", "Quiet Harbor Lights (3 of 3)"},
		{"Quiet Harbor Lights Side A", "Quiet Harbor Lights Side B"},
		{"Quiet Harbor Lights v2", "Quiet Harbor Lights v3"},
		{"QZX-123-B", "QZX-123-A"},
		{"QZX-123 B", "QZX-123 A"},
		{"Quiet Harbor Lights", "Quiet Harbor Nights"},
		{"Daily Report Morning 2023-05-23", "Daily Report Evening 2023-05-23"},
		{"Daily Standup 2023-05-23", "Daily Standup 2023-05-24"},
		{"Daily Standup 2023-05-23", "Daily Standup 2023-05-25"},
		{"Meeting 20230523", "Meeting 20230524"},
		{"Daily Standup 23.05.2023", "Daily Standup 24.05.2023"},
		{"Quiet Harbor Lights take2", "Quiet Harbor Lights take1"},
		{"Quiet Harbor Lights lesson2", "Quiet Harbor Lights lesson3"},
		{"Quiet Harbor Lecture12", "Quiet Harbor Lecture13"},
		{"Quiet Harbor Lights session12", "Quiet Harbor Lights session13"},
		{"Quiet Harbor Lights cam2", "Quiet Harbor Lights cam3"},
		{"Quiet Harbor Lights lesson2", "Quiet Harbor Lights lesson 3"},
		{"Quiet Harbor Lights lesson 2", "Quiet Harbor Lights lesson3"},
		{"Quiet Harbor 100k Subscribers", "Quiet Harbor 200k Subscribers"},
		{"Quiet Harbor Lights 1 of 3", "Quiet Harbor Lights 3"},
		{"Quiet Harbor (2019)", "Quiet Harbor 2"},
		{"Quiet Harbor Lights [Bloopers]", "Quiet Harbor Lights"},
		{"Quiet Harbor Lights [Evening Edition]", "Quiet Harbor Lights"},
		{"The Final Quiet Harbor", "The Quiet Harbor"},
		{"Quiet Harbor Lights b2b", "Quiet Harbor Lights"},
		{"Greek Wedding Quiet Harbor", "Wedding Quiet Harbor"},
		{"French Quiet Harbor Lights", "Quiet Harbor Lights"},
		{"Quiet Harbor Lights Brazil", "Quiet Harbor Lights"},
		{"Quiet Harbor Lights Large", "Quiet Harbor Lights"},
		{"Quiet Harbor Lights Sample", "Quiet Harbor Lights"},
	} {
		ix := NewIndex([]SceneRef{{ID: "1", Stem: pair[1], Duration: mins(31, 5)}}, IndexOptions{})
		if m := ix.Match(Subtitle{Stem: pair[0], Runtime: mins(31, 0)}, MatchOptions{}); m.Verdict == Confirmed {
			t.Errorf("%q against %q: %v", pair[0], pair[1], m.Best().Explain())
		}
	}
}

// What tools and people add to a subtitle's name is no word of the title.
func TestMatch_AddedWords(t *testing.T) {
	ix := NewIndex([]SceneRef{{ID: "1", Stem: "Quiet Harbor Lights", Duration: mins(31, 5)}}, IndexOptions{})
	for _, added := range []string{" English", " (English)", " - EN", " eng sub", " [English subtitles]", ".English.SDH", " HQ", " copy", "_fixed",
		" remastered", ".mp4", " 4K 60fps", " (2019)", " 2023-05-23", " 23.05.2023",
		" - Subtitles", "_1080p_6000k", " 1080", " whisper large-v3", " Brazilian Portuguese", " Latin Spanish", " [IHbjTmhYeRt]"} {
		if m := ix.Match(Subtitle{Stem: "Quiet Harbor Lights" + added, Runtime: mins(31, 0)}, MatchOptions{}); m.Verdict != Confirmed {
			t.Errorf("%q: %s %v", added, m.Verdict, m.Best().Explain())
		}
	}
}

func TestMatch_LibraryWordCounts(t *testing.T) {
	picked := []SceneRef{{ID: "1", Stem: "Quiet Harbor Lantern Evening", Duration: mins(31, 5)}}
	sub := Subtitle{Stem: "Quiet Harbor", Runtime: mins(31, 0)}
	for want, with := range map[Verdict]map[string]int{
		Likely:    {"quiet": 900, "harbor": 800},
		Confirmed: {"quiet": 3, "harbor": 2},
	} {
		ix := NewIndex(picked, IndexOptions{Selected: true, Library: &WordCounts{Scenes: 10000, With: with}})
		if m := ix.Match(sub, MatchOptions{}); m.Verdict != want {
			t.Errorf("%v: %s %v, want %s", with, m.Verdict, m.Best().Explain(), want)
		}
	}
}

// The same video with a year, a counter or a letter written in one name only.
func TestMatch_YearOnOneSide(t *testing.T) {
	for _, pair := range [][2]string{
		{"Vitamin C", "Vitamin C (2019)"},
		{"Plan B.en", "Plan B (2021)"},
		{"Quiet Harbor Lights B", "Quiet Harbor Lights B (2019)"},
		{"Blade II (2002)", "Blade 2"},
		{"Quiet Harbor Part 2 (2019)", "Quiet Harbor 2"},
		{"Quiet Harbor Lights 2 of 3", "Quiet Harbor Lights 2"},
		{"Quiet Harbor Lights 2of3", "Quiet Harbor Lights Part 2"},
		{"[Kumo] Quiet Harbor Lights", "Quiet Harbor Lights"},
		{"Morning Yoga 23.05.2023", "Morning Yoga 2023-05-23"},
		{"Morning Yoga 20230523", "Morning Yoga 23.05.2023"},
	} {
		for _, p := range [][2]string{pair, {pair[1], pair[0]}} {
			if p[1] == "[Kumo] Quiet Harbor Lights" {
				continue
			}
			ix := NewIndex([]SceneRef{{ID: "1", Stem: p[1], Duration: mins(31, 5)}}, IndexOptions{})
			if m := ix.Match(Subtitle{Stem: p[0], Runtime: mins(31, 0)}, MatchOptions{}); m.Verdict != Confirmed {
				t.Errorf("%q against %q: %s %v", p[0], p[1], m.Verdict, m.Best().Explain())
			}
		}
	}
}

func TestMatch_NothingButANumber(t *testing.T) {
	for _, pair := range [][2]string{{"DSC_0012", "DSC_0034"}, {"clip 1234", "clip 1235"}} {
		ix := NewIndex([]SceneRef{{ID: "1", Stem: pair[1], Duration: mins(31, 5)}}, IndexOptions{})
		if m := ix.Match(Subtitle{Stem: pair[0], Runtime: mins(31, 0)}, MatchOptions{}); m.Verdict != Ambiguous {
			t.Errorf("%q against %q: %s", pair[0], pair[1], m.Verdict)
		}
	}
}

// One letter apart is a typing error, unless the library has both words.
func TestMatch_TypingErrorOrWord(t *testing.T) {
	scenes := []SceneRef{{ID: "1", Stem: "Quiet Desert Lights", Duration: mins(31, 5)}}
	sub := Subtitle{Stem: "Quiet Desart Lights", Runtime: mins(31, 0)}
	if m := NewIndex(scenes, IndexOptions{}).Match(sub, MatchOptions{}); m.Verdict != Confirmed {
		t.Errorf("%s %v", m.Verdict, m.Best().Explain())
	}
	scenes = append(scenes, SceneRef{ID: "2", Stem: "Desart Meadow", Duration: mins(9, 0)})
	if m := NewIndex(scenes, IndexOptions{}).Match(sub, MatchOptions{}); m.Verdict != Likely {
		t.Errorf("%s %v", m.Verdict, m.Best().Explain())
	}
}

func TestSubDate(t *testing.T) {
	for stem, want := range map[string]string{
		"Yoga 2023-05-23": "2023-05-23", "Yoga_20230523": "2023-05-23", "Yoga 23.05.2023": "2023-05-23",
		"Yoga 11.06.2023": "", "Yoga 120230523": "", "Yoga 14.30.00": "",
	} {
		if got := subDate(stem); got != want {
			t.Errorf("%q: %q, want %q", stem, got, want)
		}
	}
}

// In a library full of these words, only the exact name is enough. A year that one
// name lacks does not make it another.
func TestMatch_CommonWordsWithAYear(t *testing.T) {
	scenes := []SceneRef{{ID: "x", Stem: "Quiet Harbor 2019", Duration: mins(31, 5)}, {ID: "y", Stem: "Velvet Quiet Harbor Lantern", Duration: mins(47, 5)}}
	for i := range 600 {
		scenes = append(scenes, SceneRef{ID: fmt.Sprint(i), Stem: fmt.Sprintf("Quiet Harbor %s", strings.Repeat(string(rune('a'+i%26)), 4+i/26)), Duration: mins(5, 0)})
	}
	ix := NewIndex(scenes, IndexOptions{})
	for runtime, want := range map[time.Duration]Verdict{mins(31, 0): Confirmed, mins(47, 0): Likely} {
		m := ix.Match(Subtitle{Stem: "Quiet Harbor", Runtime: runtime}, MatchOptions{})
		if runtime == mins(47, 0) && m.Verdict == Confirmed || runtime == mins(31, 0) && m.Verdict != want {
			t.Errorf("%v: %s %v", runtime, m.Verdict, m.Best().Explain())
		}
	}
}

func TestWordsAndNumbers(t *testing.T) {
	for name, want := range map[string]string{
		"Quiet Harbor 1080": "quiet harbor", "Quiet Harbor 2160": "quiet harbor", "Quiet Harbor 0012": "quiet harbor 12#",
		"Side B 2019": "side b# 2019#", "Harbor v02": "harbor 2#", "Harbor 2 of 3": "harbor", "Harbor 2023-05-23 14.30": "harbor 14# 30#",
	} {
		if got := strings.Join(wordsAndNumbers(name), " "); got != want {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
}

// A caller that leaves a word out has not said that it is rare.
func TestMatch_LibraryWithoutAWord(t *testing.T) {
	scenes := []SceneRef{{ID: "x", Stem: "Quiet Harbor Lantern Evening", Duration: mins(31, 5)}}
	for i := range 600 {
		scenes = append(scenes, SceneRef{ID: fmt.Sprint(i), Stem: "Quiet Harbor " + strings.Repeat(string(rune('a'+i%26)), 4+i/26), Duration: mins(5, 0)})
	}
	ix := NewIndex(scenes, IndexOptions{Selected: true, Library: &WordCounts{Scenes: 700}})
	if m := ix.Match(Subtitle{Stem: "Quiet Harbor", Runtime: mins(31, 0)}, MatchOptions{}); m.Verdict == Confirmed {
		t.Errorf("%v", m.Best().Explain())
	}
}

func TestMatch_CommonWordsSameEveryRun(t *testing.T) {
	ix := NewIndex([]SceneRef{scene("1", "Velvet Harbor Lantern", "", mins(20, 0))},
		IndexOptions{Library: &WordCounts{Scenes: 3000, With: map[string]int{"velvet": 90, "harbor": 80, "lantern": 2500}}})
	seen := map[Verdict]int{}
	for range 200 {
		seen[ix.Match(Subtitle{Stem: "Velvet Harbor Lantern 1080p x", Runtime: mins(19, 50)}, MatchOptions{}).Verdict]++
	}
	if len(seen) != 1 {
		t.Errorf("one subtitle got %v", seen)
	}
}
