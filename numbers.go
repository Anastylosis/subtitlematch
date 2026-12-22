package subtitlematch

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Part, episode and similar numbers. They are kept out of Tokens because they
// say nothing about what a video is called, only which one of a series it is.
var (
	seasonEpisodeRe = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])s(\d{1,2})[\s._-]*e(\d{1,3})(?:[^0-9]|$)`)
	numberedRe      = regexp.MustCompile(`(?i)(?:^|[^a-z])(part|pt|vol|volume|chapter|season|episode|ep|disc|cd)[\s._+-]*(\d{1,3}|one|two|three|four|five|six|seven|eight|nine|ten|viii|vii|vi|iv|v|ix|x|iii|ii|i)(?:[^a-z0-9]|$)`)
	// trailingRe is a bare number closing a name: "Quiet Harbor 3".
	trailingRe = regexp.MustCompile(`[^\s_.+#-][\s_.+#-]+(\d{1,3})$`)

	// What may follow a trailing number, or look like one.
	anyDateRe    = regexp.MustCompile(`\d{2,4}[-_.]\d{2}[-_.]\d{2,4}`)
	resolutionRe = regexp.MustCompile(`(?i)\b\d{3,4}p`)
	bracketsRe   = regexp.MustCompile(`\([^()]*\)|\[[^\[\]]*\]`)
)

var numberKinds = map[string]string{"pt": "part", "volume": "vol", "ep": "episode", "cd": "disc"}

var numberWords = map[string]int{
	"one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
	"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
	"i": 1, "ii": 2, "iii": 3, "iv": 4, "v": 5,
	"vi": 6, "vii": 7, "viii": 8, "ix": 9, "x": 10,
}

// numbers maps a kind ("part", "episode", or "" for a bare trailing number) to
// the numbers a name gives for it.
type numbers map[string]map[int]bool

func (n numbers) add(kind, value string) {
	v, ok := numberWords[strings.ToLower(value)]
	if !ok {
		v, _ = strconv.Atoi(value)
	}
	if n[kind] == nil {
		n[kind] = map[int]bool{}
	}
	n[kind][v] = true
}

// nameNumbers collects the numbers of several names for one video.
func nameNumbers(names ...string) numbers {
	out := numbers{}
	for _, name := range names {
		if !isDigitIn(name) && !strings.ContainsAny(name, " _.-") {
			continue
		}
		for _, m := range seasonEpisodeRe.FindAllStringSubmatch(name, -1) {
			out.add("season", m[1])
			out.add("episode", m[2])
		}
		// Separators may be shared by neighbours, so search on from each number.
		for rest := name; ; {
			m := numberedRe.FindStringSubmatchIndex(rest)
			if m == nil {
				break
			}
			kind := strings.ToLower(rest[m[2]:m[3]])
			if k, ok := numberKinds[kind]; ok {
				kind = k
			}
			out.add(kind, rest[m[4]:m[5]])
			rest = rest[m[5]:]
		}
		// "(1)" is what a browser adds to a second download, not a number.
		s := langExtRe.ReplaceAllString(name, "")
		s = anyDateRe.ReplaceAllString(s, "|")
		s = resolutionRe.ReplaceAllString(s, "|")
		s = strings.TrimRight(bracketsRe.ReplaceAllString(s, " "), " _.+-|")
		if m := trailingRe.FindStringSubmatch(s); m != nil && !endsCode(name, m[1]) {
			out.add("", m[1])
		}
	}
	return out
}

// endsCode reports that the number belongs to a code, which is compared as one.
func endsCode(name, digits string) bool {
	for code, st := range findCodes(name) {
		if st == strongCode && strings.HasSuffix(code, "-"+strings.TrimLeft(digits, "0")) {
			return true
		}
	}
	return false
}

// compare looks at the kinds both sides number. conflict names the first kind
// with no number in common; agree is true when one is shared and none conflict.
func (n numbers) compare(other numbers) (agree bool, conflict string) {
	kinds := make([]string, 0, len(n))
	for k := range n {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	for _, k := range kinds {
		if len(other[k]) == 0 {
			continue
		}
		shared := false
		for v := range n[k] {
			shared = shared || other[k][v]
		}
		if !shared {
			return false, strings.TrimSpace(k + " number")
		}
		agree = true
	}
	return agree, ""
}
