package subtitlematch

import (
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
