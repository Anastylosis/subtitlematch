package subtitlematch

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// fillers say something about the file, not which video it is.
var fillers = wordSet(`full video movie film clip scene official original uncut
	uncensored extended edit version sub subs subbed subtitled web`)

// fileWords are more of the kind that only an extra word is checked for. In the
// place of another word they may be part of a title.
var fileWords = wordSet(`subtitle subtitles caption captions srt vtt ass copy fixed
	hq lq remastered restored track auto generated whisper
	mp4 mkv avi wmv mov webm`)

// besideLanguage are words that need a language or "whisper" next to them.
var besideLanguage = wordSet("latin america brazil traditional simplified full forced cc large medium small")

// lettered are words that a letter counts, as in "Side A - Quiet Harbor".
var lettered = wordSet("part disc side group team plan version take set cam")

var (
	// "[Kumo] Quiet Harbor": a site or a release group.
	siteRe       = regexp.MustCompile(`^\s*\[[^\[\]]*\]`)
	yearNumberRe = regexp.MustCompile(`^(19|20)\d\d#$`)
	// "session12", "p1", "qzxu1234".
	stuckNumberRe = regexp.MustCompile(`^([a-z]+)(\d{1,7})$`)
)

// swappedWord reports that one name has a word in the place where the other has
// a different one: "Quiet Harbor Morning" and "Quiet Harbor Evening". Words that
// are only added or left out are fine, and so are two spellings of one name.
//
// A year clashes with another year. The other name rarely has it, so it is no
// other number where the two agree on one (sameNumber).
func (ix *Index) swappedWord(a, b []string, sameNumber bool) bool {
	extra := func(words []string, moved map[string]bool) (word, number, year string) {
		for _, w := range words {
			switch {
			case moved[w] || fillers[w] || isHandle(w):
			case sameNumber && yearNumberRe.MatchString(w):
				year += w
			case strings.HasSuffix(w, "#"):
				number += w
			default:
				word += w
			}
		}
		return word, number, year
	}
	pairs := align(a, b)
	restA, restB := map[string]bool{}, map[string]bool{}
	between(pairs, a, b, func(a, b []string) bool {
		maps.Copy(restA, listSet(a))
		maps.Copy(restB, listSet(b))
		return false
	})
	return between(pairs, a, b, func(a, b []string) bool {
		wordA, numberA, yearA := extra(a, restB)
		wordB, numberB, yearB := extra(b, restA)
		return wordA != "" && wordB != "" && !ix.sameWord(wordA, wordB) ||
			numberA != "" && numberB != "" || yearA != "" && yearB != "" || stuckNumbers(a, b)
	})
}

// stuckNumbers finds "session12" where the other name has "session13" or
// "session 13".
func stuckNumbers(a, b []string) bool {
	numbered := func(words []string) map[string]string {
		out := map[string]string{}
		for i, w := range words {
			if i+1 < len(words) && strings.HasSuffix(words[i+1], "#") && !yearNumberRe.MatchString(words[i+1]) {
				w += strings.TrimSuffix(words[i+1], "#")
			}
			if m := stuckNumberRe.FindStringSubmatch(w); m != nil && !yearNumberRe.MatchString(m[2]+"#") {
				out[m[1]] = strings.TrimLeft(m[2], "0")
			}
		}
		return out
	}
	given := numbered(a)
	for word, n := range numbered(b) {
		if other, ok := given[word]; ok && other != n {
			return true
		}
	}
	return false
}

// extraWord reports that a subtitle's name has a word the scene's lacks: its own
// video may be another one, that is missing here. The other way round is common,
// since people shorten names, and proves nothing.
func (ix *Index) extraWord(sub, scene []string, stem string, all map[string]bool) bool {
	given := listSet(scene)
	stem = cutLong(stem)
	maps.Copy(given, listSet(wordsAndNumbers(siteRe.FindString(stem))))
	if m := idBracketRe.FindStringSubmatch(stem); m != nil && innerCapitalRe.MatchString(m[1]) {
		maps.Copy(given, listSet(wordsAndNumbers(m[1])))
	}
	known := func(w string) bool {
		return given[w] || all[w] || slices.ContainsFunc(scene, func(v string) bool { return alike(w, v) })
	}
	// What describes the file stands behind the title: "French Harbor" is one.
	title := 0
	for i, w := range sub {
		if known(w) {
			title = i
		}
	}
	language := strings.Contains(strings.ToLower(stem), "whisper") || slices.ContainsFunc(sub[title:], func(w string) bool {
		return sureLangs[w] || languageNames[w] && !besideLanguage[w]
	})
	for i, w := range sub {
		aboutFile := i > title && (fileWords[w] || sureLangs[w] || languageNames[w] && !besideLanguage[w] || language && besideLanguage[w])
		if !known(w) && !aboutFile && !fillers[w] && !isHandle(w) && !strings.HasSuffix(w, "#") && !ix.vocab.isCreator(w) {
			return true
		}
	}
	return false
}

// between calls f with what stands between the pairs of align, until f is true.
func between(pairs [][2]int, a, b []string, f func(a, b []string) bool) bool {
	i, j := 0, 0
	for _, p := range pairs {
		if f(a[i:p[0]], b[j:p[1]]) {
			return true
		}
		i, j = p[0]+1, p[1]+1
	}
	return f(a[i:], b[j:])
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

// sameWord is alike, without a changed letter between words that both occur in
// the library: "Walk" and "Talk" are no typing error.
func (ix *Index) sameWord(a, b string) bool {
	if !alike(a, b) {
		return false
	}
	return len([]rune(a)) != len([]rune(b)) || len(ix.byToken[a]) == 0 || len(ix.byToken[b]) == 0
}

// alike reports two spellings of one word or name: a common start of most of the
// shorter one ("riverstonexxx", "riverstone"), or a typing error.
func alike(a, b string) bool {
	if stuckNumbers([]string{a}, []string{b}) {
		return false
	}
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
	// One letter wrong, missing, extra or two swapped, in a word long enough. A
	// wrong first letter makes another word more often: "Lights", "Nights".
	if len(x) < 5 || same == 0 && len(x) == len(y) || len(y)-len(x) > 1 {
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

// wordsAndNumbers are the words of a name in order, and its numbers, which Tokens
// leaves out: "Quiet Harbor 5 Paper Boats" is not number 6. So are a version and
// a letter at the end: "v2", "Side B".
func wordsAndNumbers(name string) []string {
	s := cutDates(stripTail(plainDigits(cutLong(name))))
	var out []string
	last, before := "", ""
	for _, w := range words(stripTags(cutNumbers(s))) {
		if !noiseWords[w] && !noiseWordRe.MatchString(w) && !yearNumberRe.MatchString(w+"#") {
			last = w
		}
		if number := strings.TrimPrefix(w, "v"); isAllDigits(number) {
			if !lineCounts[number] {
				out = append(out, strings.TrimLeft(number, "0")+"#")
			}
			continue
		}
		if len(w) == 1 && lettered[before] {
			out = append(out, w+"#")
			last = ""
		}
		before = w
		if n := numberWords[w]; n > 1 && stopWords[w] { // ii to ix
			out = append(out, strconv.Itoa(n)+"#")
			continue
		}
		if w = titleWord(w); w != "" {
			out = append(out, w)
		}
	}
	if len(last) == 1 && isLetter(last[0]) {
		// In front of a year.
		at := len(out)
		for at > 0 && yearNumberRe.MatchString(out[at-1]) {
			at--
		}
		out = slices.Insert(out, at, last+"#")
	}
	return out
}

// isHandle reports what only an account name looks like. An unknown one in front
// of a title takes no word's place.
func isHandle(w string) bool {
	return isASCII(w) && (len(w) >= 14 || len(w) >= 6 && isDigitIn(w) && !strings.HasSuffix(w, "#"))
}

// numbersClash reports that each name has a number the other lacks, wherever it
// stands: "05 Quiet Harbor" and "Quiet Harbor 06". So do the same ones after other
// words: "Week 3 Day 2" and "Week 2 Day 3".
func numbersClash(a, b []string) bool {
	return len(loose(a, b)) > 0 && len(loose(b, a)) > 0 || stuckNumbers(a, b)
}

// loose gives the numbers in words that other lacks, without years.
func loose(words, other []string) (out []string) {
	for _, w := range words {
		if n, ok := strings.CutSuffix(w, "#"); ok && !slices.Contains(other, w) && !yearNumberRe.MatchString(w) {
			out = append(out, n)
		}
	}
	return out
}

// seriesClash finds "05 Quiet Harbor" beside "Quiet Harbor S01E06": a number that
// says nothing about itself in a, and another part or episode in b.
func seriesClash(a, b []string, nameA string, inA, inB numbers) bool {
	if inA.named() || len(inA[""]) > 0 || !inB.named() {
		return false
	}
	clash := false
	for _, n := range loose(a, b) {
		v, err := strconv.Atoi(n)
		if err != nil || v > 999 || endsCode(nameA, n) {
			continue
		}
		if inB["part"][v] || inB["episode"][v] {
			return false
		}
		clash = true
	}
	return clash
}

// otherTail reports two names that end in different ids, or in different numbers
// of a copy. stripTail takes both off, and what it takes for an id can be a word.
func otherTail(a, b string) bool {
	idA, copyA := tail(a)
	idB, copyB := tail(b)
	return idA != "" && idB != "" && idA != idB || copyA != "" && copyB != "" && copyA != copyB
}

func tail(name string) (id, copied string) {
	s, _ := SplitLang(strings.TrimSpace(cutLong(name)))
	if m := copyRe.FindString(s); m != "" {
		copied = strings.Trim(m, " ()")
		s = strings.TrimSpace(strings.TrimSuffix(s, m))
	}
	for _, re := range []*regexp.Regexp{idTailRe, idBracketRe} {
		if m := re.FindStringSubmatch(s); m != nil && looksRandom(m[1]) {
			id = m[1]
		}
	}
	return id, copied
}
