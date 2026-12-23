package subtitlematch

import (
	"fmt"
	"testing"
)

// What a creator's handle must not turn into: a word of the title.
func TestMatch_HandlesStayHandles(t *testing.T) {
	scenes := func(handle, studio string, performers ...string) []SceneRef {
		var out []SceneRef
		for i, title := range []string{"quiet.orchard.morning", "velvet.compass.night", "paper.lantern.river"} {
			out = append(out, SceneRef{ID: fmt.Sprint(i), Stem: handle + ".21.03.04." + title, Studio: studio,
				Performers: performers, Duration: mins(20+10*i, 0)})
		}
		return out
	}
	for _, tc := range []struct {
		name  string
		lib   []SceneRef
		vocab []string
		stem  string
	}{
		{"name ending in s", scenes("harborfilms", "Harbor Films"), []string{"Harbor Films"}, "harborfilms - orchard"},
		{"performer ending in s", scenes("lenabanks", "", "Lena Banks"), []string{"Lena Banks"}, "lenabanks_orchard"},
		{"alias", scenes("brookpebble", "", "River Stone"), []string{"River Stone", "Brook Pebble"}, "brookpebble_orchard"},
		{"only the studio is tagged", scenes("riverstone", "Paper Boat"), []string{"River Stone", "Paper Boat"}, "riverstone_orchard"},
	} {
		ix := NewIndex(tc.lib, IndexOptions{Vocab: NewVocab(tc.vocab)})
		m := ix.Match(Subtitle{Stem: tc.stem, Runtime: mins(19, 55)}, MatchOptions{})
		if m.Verdict == Confirmed {
			t.Errorf("%s: confirmed by %v", tc.name, m.Best().Explain())
		}
	}
}

// A creator everybody is proves nothing.
func TestMatch_CreatorOfTheWholeLibrary(t *testing.T) {
	var lib []SceneRef
	for i := range 600 {
		title := fmt.Sprintf("zq%cx%c Garden", 'a'+i%26, 'a'+i/26)
		switch i % 10 {
		case 0:
			title += " Quiet"
		case 1:
			title += " Harbor"
		}
		lib = append(lib, SceneRef{ID: fmt.Sprint(i), Stem: title, Performers: []string{"Wren Ashby"}, Duration: mins(200, i)})
	}
	lib = append(lib, SceneRef{ID: "x", Stem: "Quiet Harbor Lantern", Performers: []string{"Wren Ashby"}, Duration: mins(20, 0)})
	ix := NewIndex(lib, IndexOptions{Vocab: NewVocab([]string{"Wren Ashby"})})
	for _, stem := range []string{"Quiet Harbor", "wrenashby_Quiet Harbor"} {
		if m := ix.Match(Subtitle{Stem: stem, Runtime: mins(19, 55)}, MatchOptions{}); m.Verdict != Likely {
			t.Errorf("%s: %s %v", stem, m.Verdict, m.Best().Explain())
		}
	}
}

func TestMatch_OneNameOnce(t *testing.T) {
	lib := append(commonLibrary(), SceneRef{ID: "g", Stem: "x", Title: "Garden Walk", Performers: []string{"Summer"}, Duration: mins(20, 0)})
	m := NewIndex(lib, IndexOptions{}).Match(Subtitle{Stem: "Summer Garden Walk"}, MatchOptions{})
	if m.Verdict != Likely || m.Best().Has(ReasonCreator) {
		t.Errorf("%s %v", m.Verdict, m.Best())
	}
}

func TestMatch_TimesAreNoCodes(t *testing.T) {
	for _, tc := range [][2]string{{"Birthday 101530_01", "Trip 101530_01"}, {"Birthday 101523_01", "Trip 101523_01"}, {"REC_101523_01", "Trip 101523_01"}} {
		m := NewIndex([]SceneRef{scene("1", tc[0], "", mins(20, 0))}, IndexOptions{}).Match(Subtitle{Stem: tc[1], Runtime: mins(19, 55)}, MatchOptions{})
		if m.Verdict == Confirmed || m.Verdict == Likely {
			t.Errorf("%q as %q: %s %v", tc[1], tc[0], m.Verdict, m.Best().Explain())
		}
	}
}

func TestConflicts_VideoLength(t *testing.T) {
	claim := func(minutes int) Match {
		return Match{Subtitle: Subtitle{Stem: "Harbor", VideoLength: mins(minutes, 0)}, Verdict: Confirmed,
			Candidates: []Candidate{{Scene: SceneRef{ID: "1"}}}}
	}
	if c := Conflicts([]Match{claim(20), claim(12)}); len(c) != 1 || !c[0].Different {
		t.Errorf("%+v", c)
	}
}
