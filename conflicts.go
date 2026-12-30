package subtitlematch

import (
	"sort"
	"time"
)

// Conflict is a video that several subtitles of one language claim.
type Conflict struct {
	SceneID string
	Lang    string
	// Matches are positions in the slice given to Conflicts.
	Matches []int
	// Different means they cannot all be transcripts of one video: a caller
	// that keeps one of them would throw a wanted subtitle away. Their
	// numbers, codes or dates differ, or their runtimes do.
	Different bool
}

// Conflicts finds the videos that more than one Confirmed or Likely match
// claims, in the order they first appear.
func Conflicts(matches []Match) []Conflict {
	type key struct{ scene, lang string }
	groups := map[key][]int{}
	for i, m := range matches {
		if best := m.Best(); best != nil && (m.Verdict == Confirmed || m.Verdict == Likely) {
			k := key{best.Scene.ID, m.Subtitle.Lang}
			groups[k] = append(groups[k], i)
		}
	}
	var out []Conflict
	for k, at := range groups {
		if len(at) < 2 {
			continue
		}
		c := Conflict{SceneID: k.scene, Lang: k.lang, Matches: at}
		for i, x := range at {
			for _, y := range at[i+1:] {
				c.Different = c.Different || differentVideos(matches[x].Subtitle, matches[y].Subtitle)
			}
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Matches[0] < out[j].Matches[0] })
	return out
}

func differentVideos(a, b Subtitle) bool {
	m, n := nameNumbers(a.Stem), nameNumbers(b.Stem)
	if agree, conflict := m.compare(n); conflict != "" || !agree && (m.laterInSeries() || n.laterInSeries()) {
		return true
	}
	if differentCodes(findCodes(a.Stem), findCodes(b.Stem)) {
		return true
	}
	if x, y := subDate(a.Stem), subDate(b.Stem); x != "" && y != "" && x != y {
		return true
	}
	x, okX := parseDate(a.Date)
	y, okY := parseDate(b.Date)
	if okX && okY && x.Sub(y).Abs() > 2*24*time.Hour { // sites disagree by a day or two
		return true
	}
	if a.length() <= 0 || b.length() <= 0 {
		return false
	}
	longer := max(a.length(), b.length())
	return longer-min(a.length(), b.length()) > window(longer, 60*time.Second, 0.10)
}
