package subtitlematch

import (
	"slices"
	"strings"
)

// fillers say something about the file, not which video it is.
var fillers = wordSet(`full video movie film clip scene official original uncut
	uncensored extended edit version sub subs subbed subtitled web`)

// swappedWord reports that one name has a word in the place where the other has
// a different one: "Quiet Harbor Morning" and "Quiet Harbor Evening". Words that
// are only added or left out are fine, and so are two spellings of one name.
func swappedWord(a, b []string) bool {
	inA, inB := listSet(a), listSet(b)
	extra := func(words []string, other map[string]bool) (word, number string) {
		for _, w := range words {
			switch {
			case other[w] || fillers[w] || isHandle(w):
			case strings.HasSuffix(w, "#"):
				number += w
			default:
				word += w
			}
		}
		return word, number
	}
	differ := func(a, b []string) bool {
		wordA, numberA := extra(a, inB)
		wordB, numberB := extra(b, inA)
		return wordA != "" && wordB != "" && !alike(wordA, wordB) ||
			numberA != "" && numberB != ""
	}
	i, j := 0, 0
	for _, pair := range align(a, b) {
		if differ(a[i:pair[0]], b[j:pair[1]]) {
			return true
		}
		i, j = pair[0]+1, pair[1]+1
	}
	return differ(a[i:], b[j:])
}

// align pairs up the longest run of words both lists have in the same order.
func align(a, b []string) (pairs [][2]int) {
	const most = 64 // no title is longer
	a, b = a[:min(len(a), most)], b[:min(len(b), most)]
	best := make([][]int, len(a)+1)
	for i := range best {
		best[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				best[i][j] = best[i+1][j+1] + 1
			} else {
				best[i][j] = max(best[i+1][j], best[i][j+1])
			}
		}
	}
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch {
		case a[i] == b[j]:
			pairs = append(pairs, [2]int{i, j})
			i, j = i+1, j+1
		case best[i+1][j] >= best[i][j+1]:
			i++
		default:
			j++
		}
	}
	return pairs
}

// alike reports two spellings of one word or name: a common start of most of the
// shorter one ("riverstonexxx", "riverstone"), or a typing error.
func alike(a, b string) bool {
	x, y := []rune(a), []rune(b)
	if len(x) > len(y) {
		x, y = y, x
	}
	same := 0
	for same < len(x) && x[same] == y[same] {
		same++
	}
	if same >= 4 && same*4 >= len(x)*3 {
		return true
	}
	// One letter wrong, missing, extra or two swapped, in a word long enough.
	if len(x) < 5 || len(y)-len(x) > 1 {
		return false
	}
	restX, restY := x[same:], y[same:]
	if len(x) < len(y) {
		return slices.Equal(restX, restY[1:])
	}
	return slices.Equal(restX[1:], restY[1:]) ||
		len(restX) > 1 && restX[0] == restY[1] && restX[1] == restY[0] && slices.Equal(restX[2:], restY[2:])
}

func listSet(words []string) map[string]bool {
	out := make(map[string]bool, len(words))
	for _, w := range words {
		out[w] = true
	}
	return out
}

// wordsAndNumbers are the words of a name in order, and its short numbers, which
// Tokens leaves out: "Quiet Harbor 5 Paper Boats" is not number 6.
func wordsAndNumbers(name string) []string {
	s := anyDateRe.ReplaceAllString(stripTail(name), " ")
	var out []string
	for _, w := range words(stripTags(cutNumbers(s))) {
		if isAllDigits(w) {
			if len(w) <= 3 && !lineCounts[w] {
				out = append(out, strings.TrimLeft(w, "0")+"#")
			}
			continue
		}
		if w = titleWord(w); w != "" {
			out = append(out, w)
		}
	}
	return out
}

// isHandle reports what only an account name looks like. An unknown one in front
// of a title takes no word's place.
func isHandle(w string) bool {
	return isASCII(w) && (len(w) >= 14 || isDigitIn(w) && !strings.HasSuffix(w, "#"))
}
