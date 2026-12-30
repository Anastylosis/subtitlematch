package subtitlematch

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// Part, episode and similar numbers. They are kept out of Tokens because they
// say nothing about what a video is called, only which one of a series it is.
var (
	seasonEpisodeRe = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])s(\d{1,2})[\s._-]*e(\d{1,3})(?:[^0-9]|$)`)
	numberedRe      = regexp.MustCompile(`(?i)(?:^|[^a-z])(part|pt|vol|volume|chapter|season|episode|ep|disc|cd)(?:[\s._+-]*(\d{1,3})|[\s._+-]+(one|two|three|four|five|six|seven|eight|nine|ten|viii|vii|vi|iv|v|ix|x|iii|ii|i))(?:[^a-z0-9]|$)`)
	// "E05" and "1x05" on their own.
	episodeRe = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])(?:e|(\d{1,2})x)(\d{2,3})(?:[^a-z0-9]|$)`)
	// "Part A" closing a name, and the halves of a code: QZX-123A, qzx00123hhb1.
	letterPartRe = regexp.MustCompile(`(?i)(?:^|[^a-z])(?:part|pt|cd|disc)[\s._+-]+([a-f])$`)
	codeHalfRe   = regexp.MustCompile(`(?i)(?:^|[^a-z])[a-z]{2,6}(?:[-_ ]?\d{3,5}([a-f])|0\d{4}[a-z]{1,4}(\d))(?:[^a-z0-9]|$)`)
	// "QZX-123-B", and "QZX-123 B" at the end, where it is no article.
	codeLetterRe = regexp.MustCompile(`(?i)(?:^|[^a-z])[a-z]{2,6}[-_ ]?\d{3,5}(?:[-_]([a-f])(?:[^a-z0-9]|$)|\s([a-f])$)`)
	// "2 of 3".
	partOfRe = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])(\d{1,2})[\s._]*of[\s._]*\d{1,2}(?:[^a-z0-9]|$)`)
	// "05 - Quiet Harbor" and "Quiet Harbor - 05 - Paper Lantern".
	betweenRe = regexp.MustCompile(`(?:^\s*|\s-\s)(\d{1,3})\s-\s`)
	// "Quiet Harbor 3 - River Stone".
	beforeDashRe = regexp.MustCompile(`[^\s_.+#-][\s_.]+(\d{1,3})\s-\s`)
	// releaseRe is where a title ends and what the file is begins.
	releaseRe = regexp.MustCompile(`(?i)[\s_.+-]+(?:(?:19|20)\d{2}|[48]k|[uf]?hd|blu-?ray|web(?:[-. ]?dl|rip)?|(?:br|bd|dvd|hd)rip|hdtv|remux|repack|[xh][. ]?26[45]|hevc|compressed)(?:[^a-z0-9].*)?$`)
	// trailingRe is a bare number closing a name: "Quiet Harbor 3".
	trailingRe = regexp.MustCompile(`[^\s_.+#-][\s_.+#-]+(\d{1,3}|I{2,3}|I[VX]|VI{1,3})$`)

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
		if isASCII(name) && !isDigitIn(name) && !strings.ContainsAny(name, " _.-") {
			continue
		}
		name = plainDigits(cutLong(name))
		for _, m := range seasonEpisodeRe.FindAllStringSubmatch(name, -1) {
			out.add("season", m[1])
			out.add("episode", m[2])
		}
		for _, m := range episodeRe.FindAllStringSubmatch(name, -1) {
			if m[1] != "" {
				out.add("season", m[1])
			}
			out.add("episode", m[2])
		}
		eachNumbered(name, func(kindAt, valueAt, end int) {
			kind := strings.ToLower(strings.TrimRight(name[kindAt:valueAt], " \t\r\n\f\v._+-"))
			if k, ok := numberKinds[kind]; ok {
				kind = k
			}
			out.add(kind, name[valueAt:end])
		})
		for _, m := range codeHalfRe.FindAllStringSubmatch(name, -1) {
			out.add("code part", letterNumber(m[1])+m[2])
		}
		if m := partOfRe.FindStringSubmatch(name); m != nil {
			out.add("part", m[1])
		}
		// "(1)" is what a browser adds to a second download, not a number.
		s := partOfRe.ReplaceAllString(stripTail(name), "|")
		s = anyDateRe.ReplaceAllString(s, "|")
		s = resolutionRe.ReplaceAllString(s, "|")
		s = strings.TrimRight(bracketsRe.ReplaceAllString(s, " "), " _.+-|")
		if m := codeLetterRe.FindStringSubmatch(s); m != nil {
			out.add("code part", letterNumber(m[1])+letterNumber(m[2]))
		}
		if m := letterPartRe.FindStringSubmatch(s); m != nil {
			out.add("part", letterNumber(m[1]))
		}
		if m := betweenRe.FindStringSubmatch(s); m != nil {
			out.add("", m[1])
		}
		if m := beforeDashRe.FindStringSubmatch(s); m != nil && !endsCode(name, m[1]) {
			out.add("", m[1])
		}
		title := strings.TrimRight(releaseRe.ReplaceAllString(s, ""), " _.+-|")
		for _, end := range []string{s, title} {
			if m := trailingRe.FindStringSubmatch(end); m != nil && !lineCounts[m[1]] && !endsCode(name, m[1]) {
				out.add("", m[1])
			}
		}
	}
	return out
}

// lineCounts are resolutions written without their p.
var lineCounts = wordSet("360 480 540 576 720 1080 1440 2160 4320")

// letterNumber turns a to f into 1 to 6.
func letterNumber(s string) string {
	if s == "" {
		return ""
	}
	return strconv.Itoa(int(s[0]|0x20-'a') + 1)
}

// eachNumbered finds "Part 2", "Episode 05" and the like. Neighbours may share a
// separator, so each search goes on right after the last number.
func eachNumbered(s string, found func(kindAt, valueAt, end int)) {
	for from := 0; ; {
		m := numberedRe.FindStringSubmatchIndex(s[from:])
		if m == nil {
			return
		}
		value := m[4:6]
		if value[0] < 0 {
			value = m[6:8]
		}
		found(from+m[2], from+value[0], from+value[1])
		from += value[1]
	}
}

// cutNumbers takes out what nameNumbers reads with a word beside it. Two
// spellings of one episode must not differ in their title words.
func cutNumbers(s string) string {
	if !isDigitIn(s) && !strings.ContainsAny(s, " _.-") {
		return s
	}
	var b strings.Builder
	last := 0
	eachNumbered(s, func(kindAt, _, end int) {
		b.WriteString(s[last:kindAt])
		last = end
	})
	b.WriteString(s[last:])
	s = partOfRe.ReplaceAllString(b.String(), " ")
	s = seasonEpisodeRe.ReplaceAllString(s, " ")
	return episodeRe.ReplaceAllString(s, " ")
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
	if agree {
		return true, ""
	}
	// "Diary - 05" and "Diary S01E06" number the same thing in two ways.
	for _, pair := range [][2]numbers{{n, other}, {other, n}} {
		bare, named := pair[0][""], pair[1]
		if len(bare) == 0 {
			continue
		}
		for _, k := range []string{"episode", "part"} {
			if len(named[k]) == 0 {
				continue
			}
			for v := range bare {
				if named[k][v] {
					// "Part 3" ends in a bare 3 too, and is no episode.
					return !pair[0].named(), ""
				}
			}
			return false, k + " number"
		}
	}
	return false, ""
}

// named reports a number with "part" or "episode" beside it.
func (n numbers) named() bool { return len(n["part"]) > 0 || len(n["episode"]) > 0 }

// laterInSeries reports a number above one: the name is of a sequel, a second
// part or a later episode.
func (n numbers) laterInSeries() bool {
	for kind, values := range n {
		if kind == "season" || kind == "code part" {
			continue
		}
		for v := range values {
			if v > 1 {
				return true
			}
		}
	}
	return false
}

// plainDigits writes Ⅱ, ２, ② and ٢ in ASCII.
func plainDigits(s string) string {
	if isASCII(s) {
		return s
	}
	return strings.Map(func(r rune) rune {
		for _, zero := range "٠۰०๐" { // Arabic, Persian, Devanagari, Thai
			if r >= zero && r <= zero+9 {
				return '0' + r - zero
			}
		}
		return r
	}, norm.NFKC.String(s))
}
