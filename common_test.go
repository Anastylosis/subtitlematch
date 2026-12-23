package subtitlematch

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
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
	for _, stem := range []string{"01", "2023-05-23 14-30-00", "01.en"} {
		if tokens, _ := Keys(SceneRef{Stem: stem}); len(tokens) != 1 {
			t.Errorf("%q: %v", stem, tokens)
		}
	}
	if a, b := Tokens("01.en"), Tokens("01"); !slices.Equal(a, b) {
		t.Errorf("%v, %v", a, b)
	}
}
