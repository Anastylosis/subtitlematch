package subtitlematch

import "testing"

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
