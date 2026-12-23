package subtitlematch

import (
	"strings"
	"testing"
)

func TestSwappedWord(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"quiet harbor morning", "quiet harbor evening", true},
		{"morning harbor lights", "evening harbor lights", true},
		{"quiet paper lights", "quiet harbor lights", true},
		{"quiet harbor", "quiet harbor evening", false},
		{"harbor quiet", "quiet harbor", false},
		{"quiet harbor full video", "quiet harbor uncut", false},
		{"riverstonexxx quiet harbor", "river stone quiet harbor", false},
		{"quiet harbour lights", "quiet harbor lights", false},
		{"quiet meadwo lights", "quiet meadow lights", false},
		{"夏の の海 海辺", "夏の の海 海岸", true},
		{"someoneunknown7 quiet harbor", "river stone quiet harbor", false},
		{"quiet harbor 5# boats", "quiet harbor 6# boats", true},
		{"kitchen lantern kitchen", "kitchen lantern harbor", true},
		{"harbor lantern quiet", "quiet lantern harbor", false},
		{"", "quiet harbor", false},
	} {
		if got := new(Index).swappedWord(strings.Fields(tc.a), strings.Fields(tc.b), false); got != tc.want {
			t.Errorf("swappedWord(%q, %q) = %v", tc.a, tc.b, got)
		}
		if got := new(Index).swappedWord(strings.Fields(tc.b), strings.Fields(tc.a), false); got != tc.want {
			t.Errorf("swappedWord(%q, %q) = %v", tc.b, tc.a, got)
		}
	}
}

func TestMatch_SwappedWord(t *testing.T) {
	one := func(stem string) []SceneRef { return []SceneRef{scene("1", stem, "", mins(20, 10), "River Stone")} }
	sub := func(stem string) Subtitle { return Subtitle{Stem: stem, Runtime: mins(20, 5)} }
	runVerdictCases(t, []verdictCase{
		{"last word", one("Quiet Harbor Evening"), sub("Quiet Harbor Morning"), []Verdict{Likely}, "1"},
		{"creator left out", one("River Stone - Quiet Harbor Evening"), sub("Quiet Harbor Evening"), []Verdict{Confirmed}, "1"},
		{"creator as a handle", one("River Stone - Quiet Harbor Evening"), sub("riverstonexxx Quiet Harbor Evening"), []Verdict{Confirmed}, "1"},
	})
}

// A title built on a creator's name is another title with another name in it.
func TestMatch_CreatorInTheTitle(t *testing.T) {
	library := func(title, studio, who string) []SceneRef {
		return []SceneRef{{ID: "1", Stem: "x", Title: title, Studio: studio, Performers: []string{who}, Duration: mins(20, 0)}}
	}
	sub := func(stem string) Subtitle { return Subtitle{Stem: stem, Runtime: mins(19, 55)} }
	cautious := []Verdict{Likely, Ambiguous, Unmatched}
	runVerdictCases(t, []verdictCase{
		{"performer", library("Molly's First Lesson", "", "Molly"), sub("Emma's First Lesson"), cautious, ""},
		{"long performer name", library("Stephanie's First Lesson", "", "Stephanie Example"), sub("Emma's First Lesson"), cautious, ""},
		{"studio", library("Harbor Tales: Morning", "Harbor Tales", ""), sub("Good Morning"), cautious, ""},
		{"right performer", library("Molly's First Lesson", "", "Molly"), sub("Molly's First Lesson"), []Verdict{Confirmed}, "1"},
		{"studio handle", library("River Stone - Quiet Harbor", "Paper Boat", "River Stone"), sub("paperboat_Quiet-Harbor"), []Verdict{Confirmed}, "1"},
	})
}

func TestMatch_VideoCalledLikeALanguage(t *testing.T) {
	runVerdictCases(t, []verdictCase{
		{"in a folder with a long name", []SceneRef{scene("1", "Brazil", "", mins(142, 0))},
			Subtitle{Stem: "Brazil", Runtime: mins(141, 55), Dirs: []string{"Films 1985 Collection"}}, []Verdict{Confirmed}, "1"},
	})
}

func TestMatch_NamedByItsFolder(t *testing.T) {
	film := []SceneRef{scene("1", "Quiet.Harbor.2019.1080p.WEB-DL.H264-GRP", "", mins(95, 10))}
	sub := func(stem string, m int, dirs ...string) Subtitle {
		return Subtitle{Stem: stem, Runtime: mins(m, 0), Dirs: dirs}
	}
	const dir = "Quiet.Harbor.2019.1080p.WEB-DL.H264-GRP"
	runVerdictCases(t, []verdictCase{
		{"subs folder", film, sub("English", 95, dir, "Subs"), []Verdict{Confirmed}, "1"},
		{"numbered, with a flag", film, sub("2_English.forced", 95, dir, "Subs"), []Verdict{Confirmed}, "1"},
		{"language folder", film, sub("eng", 95, dir, "Subs", "English"), []Verdict{Confirmed}, "1"},
		{"no runtime", film, sub("English", 0, dir), []Verdict{Likely}, "1"},
		{"folder that says little", film, sub("English", 95, dir, "Season 1"), notActedOn, ""},
		{"a name of its own", film, sub("Paper Boats", 95, dir), notActedOn, ""},
	})
	m := NewIndex(film, IndexOptions{}).Match(sub("English", 95, dir), MatchOptions{})
	if m.Subtitle.Stem != "English" {
		t.Errorf("the answer has stem %q, want the one given", m.Subtitle.Stem)
	}
}

func TestConflicts(t *testing.T) {
	match := func(id, stem, lang string, m int, v Verdict) Match {
		return Match{Subtitle: Subtitle{Stem: stem, Lang: lang, Runtime: mins(m, 0)}, Verdict: v,
			Candidates: []Candidate{{Scene: SceneRef{ID: id}}}}
	}
	got := Conflicts([]Match{
		match("1", "Quiet Harbor", "en", 20, Confirmed),
		match("2", "Paper Boats", "en", 20, Confirmed),
		match("1", "Quiet Harbor (1)", "en", 20, Likely),
		match("1", "Quiet Harbor", "de", 20, Confirmed),
		match("2", "Paper Boats 2", "en", 20, Likely),
		match("3", "Winter Garden", "en", 20, Confirmed),
		match("3", "Winter Garden (1)", "en", 31, Likely),
		match("4", "QZX-123", "en", 0, Confirmed),
		match("4", "QZX-124", "en", 0, Likely),
		match("5", "Silent River", "en", 20, Confirmed),
		match("5", "Silent River (1)", "en", 20, Ambiguous),
		{Verdict: Unmatched},
	})
	want := []struct {
		id        string
		different bool
	}{{"1", false}, {"2", true}, {"3", true}, {"4", true}}
	if len(got) != len(want) {
		t.Fatalf("Conflicts = %+v", got)
	}
	for i, w := range want {
		if got[i].SceneID != w.id || got[i].Different != w.different || len(got[i].Matches) != 2 {
			t.Errorf("conflict %d = %+v, want scene %s, different %v", i, got[i], w.id, w.different)
		}
	}
}
