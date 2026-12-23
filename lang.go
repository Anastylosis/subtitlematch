package subtitlematch

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Language detection matters because Stash reads the code from the filename:
// <stem>.en.srt becomes an "en" caption, while a bare <stem>.srt is filed as
// language "00" (unknown). Unknown-language captions cannot coexist — a second
// track would collide on the same filename — so stamping the real code is what
// makes multi-language subtitles possible at all.
//
// Rather than trust the filename (which is frequently wrong or absent), the
// language is detected from the subtitle's own text.

// ErrUnknownLanguage means that the text is too short, or fits no known language
// or several.
var ErrUnknownLanguage = errors.New("subtitlematch: unknown language")

// DetectLanguage returns an ISO-639-1 code for a subtitle's text. The confidence is
// how far the next best language is behind, from 0.1 to 1, and 1 when the script or
// its letters settle it. The error is ErrUnknownLanguage when no language could be
// told, a near-tie included, since a missing tag is better than a wrong one.
// Otherwise it is the one that stopped the reading.
//
// Script is checked first: CJK, Hangul and Cyrillic do not need word
// statistics.
func DetectLanguage(r io.Reader) (lang string, confidence float64, err error) {
	text, err := readSample(r, 64*1024)
	if err != nil {
		return "", 0, fmt.Errorf("subtitlematch: reading text: %w", err)
	}
	if strings.TrimSpace(text) == "" {
		return "", 0, ErrUnknownLanguage
	}
	if !validUTF8(text) {
		if lang, confidence = detectLegacy(text); lang == "" {
			return "", 0, ErrUnknownLanguage
		}
		return lang, confidence, nil
	}
	if l, found := detectScript(text); found {
		if l == "" {
			return "", 0, ErrUnknownLanguage
		}
		return l, 1, nil
	}
	if lang, confidence = detectWords(text); lang == "" {
		return "", 0, ErrUnknownLanguage
	}
	return lang, confidence, nil
}

// validUTF8 forgives a few bad bytes, and a letter cut at the end of the sample.
func validUTF8(s string) bool {
	bad := 0
	for i, r := range s {
		if r == utf8.RuneError && !strings.HasPrefix(s[i:], string(utf8.RuneError)) {
			bad++
		}
	}
	return bad <= 1+len(s)/1000
}

const (
	// minWords is the least text that can be told apart.
	minWords = 5
	// minShare is how much of a text the frequent words of its language make up
	// at least. In real sentences it is nearly half.
	minShare = 0.2
	// minDistinct is how many different ones of them it needs. One repeated word
	// ("come", "no") belongs to several languages.
	minDistinct = 3
	// minOwn is how many of those no other list has.
	minOwn = 2
	// maxOther is how many words only the other list has there may be, for each that
	// only the best one has. With more, the text is in two languages.
	maxOther = 0.5
	// minMargin is the lead over the runner-up, as a share of the best score.
	minMargin = 0.1
	// minScript is the share of letters a script needs, so that a translator's
	// credit line does not relabel the file.
	minScript = 0.2
)

// interjections are the same in too many languages, and some subtitles have little
// else. "Oh. Oh. No. Oh." is no English.
var interjections = wordSet(`oh ooh ah aah uh um hm hmm mm mmm mhm ha haha hey hi hello
	eh ey ay aw ow wow ok okay no bye baby god`)

// listed has the words of languageWords as sets, listOrder their languages in a
// fixed order, and telling the words only one of the lists has.
var (
	listed    = map[string]map[string]bool{}
	listOrder = sortedLanguages()
	telling   = map[string]bool{}
)

func sortedLanguages() []string {
	lists := map[string]int{}
	var out []string
	for l, set := range languageWords {
		out = append(out, l)
		listed[l] = listSet(set)
		for w := range listed[l] {
			lists[w]++
		}
	}
	for w, n := range lists {
		if n == 1 {
			telling[w] = true
		}
	}
	slices.Sort(out)
	return out
}

// detectWords tells languages in the Latin script apart by their most frequent
// words. It returns nothing when unsure.
func detectWords(text string) (lang string, confidence float64) {
	counts := map[string]int{}
	words := 0
	for _, w := range tokenizeWords(text) {
		if !interjections[w] {
			counts[w]++
			words++
		}
	}
	if words < minWords {
		return "", 0
	}
	// A word said again and again counts less each time. In order, since a sum of
	// fractions depends on it.
	weight := func(w string) float64 { return math.Sqrt(float64(counts[w])) }
	said := slices.Sorted(maps.Keys(counts))
	total := 0.0
	hits := map[string]float64{}
	for _, w := range said {
		total += weight(w)
		for _, l := range listOrder {
			if listed[l][w] {
				hits[l] += weight(w)
			}
		}
	}
	var best, second float64
	for _, l := range listOrder {
		if s := hits[l] / total; s > best {
			second, best, lang = best, s, l
		} else if s > second {
			second = s
		}
	}
	distinct, own := 0, 0
	for _, w := range said {
		if listed[lang][w] {
			distinct++
			if telling[w] {
				own++
			}
		}
	}
	confidence = 1 - second/best
	if best < minShare || distinct < minDistinct || own < minOwn || confidence < minMargin || neighbours[lang] {
		return "", 0
	}
	for _, l := range listOrder {
		// Counted twice: near relatives share most words, so few are in one list
		// only, and few of an inflected language's words are in a list at all.
		var here, there, ownHere, ownThere float64
		for _, w := range said {
			switch {
			case listed[lang][w] && !listed[l][w]:
				here += weight(w)
				if telling[w] {
					ownHere += weight(w)
				}
			case listed[l][w] && !listed[lang][w]:
				there += weight(w)
				if telling[w] {
					ownThere += weight(w)
				}
			}
		}
		if there > maxOther*here || ownThere > maxOther*ownHere {
			return "", 0
		}
	}
	return lang, confidence
}

// detectScript identifies languages by writing system. found with an empty
// language means the script is known but the language is not.
func detectScript(text string) (lang string, found bool) {
	var han, kana, hangul, cyrillic, arabic, greek, hebrew, thai, total int
	seen := map[rune]int{}
	for _, r := range strings.ToLower(text) {
		if !unicode.IsLetter(r) {
			continue
		}
		total++
		switch {
		case r < 0x250:
		case unicode.In(r, unicode.Hiragana, unicode.Katakana):
			kana++
		case unicode.Is(unicode.Han, r):
			han++
		case unicode.Is(unicode.Hangul, r):
			hangul++
		case unicode.Is(unicode.Cyrillic, r):
			cyrillic++
			seen[r]++
		case unicode.Is(unicode.Arabic, r):
			arabic++
			seen[r]++
		case unicode.Is(unicode.Greek, r):
			greek++
		case unicode.Is(unicode.Hebrew, r):
			hebrew++
			seen[r]++
		case unicode.Is(unicode.Thai, r):
			thai++
		}
	}
	enough := func(n int) bool { return total > 0 && float64(n) >= minScript*float64(total) }
	switch {
	case enough(hangul):
		return "ko", true
	case enough(han + kana):
		// Kana proves Japanese even when Han dominates, unless it is a stray
		// line in a Chinese file. Japanese without any kana reads as Chinese.
		if float64(kana) > 0.05*float64(han+kana) {
			return "ja", true
		}
		return "zh", true
	case enough(cyrillic):
		return cyrillicLanguage(seen, cyrillic), true
	case enough(arabic):
		return arabicLanguage(seen, arabic), true
	case enough(greek):
		return "el", true
	case enough(hebrew):
		// Yiddish writes its vowels: with double letters and many alefs.
		if n := strings.Count(text, "וו") + strings.Count(text, "יי") + strings.Count(text, "ײ") + strings.Count(text, "װ"); n*25 > hebrew && seen['א']*11 > hebrew {
			return "", true
		}
		return "he", true
	case enough(thai):
		return "th", true
	}
	return "", false
}

// cyrillicLanguage goes by the letters only some languages have.
func cyrillicLanguage(seen map[rune]int, total int) string {
	count := func(letters string) (n int) {
		for _, r := range letters {
			n += seen[r]
		}
		return n
	}
	ukrainian, russian := count("іїєґ"), count("ыэё")
	switch {
	// Belarusian, Macedonian, Serbian, Kazakh, Kyrgyz, Mongolian, Tatar, Tajik.
	case count("ўјљњѓќџћђѕәғқңөүұһӣӯҳҷ")*200 > total:
		return ""
	// Only Belarusian has letters of both.
	case min(ukrainian, russian)*10 > max(ukrainian, russian):
		return ""
	case ukrainian > russian && ukrainian >= 2:
		return "uk"
	case russian > ukrainian && russian >= 2:
		return "ru"
	// Bulgarian has it in the place of a vowel, Russian hardly ever.
	case seen['ъ']*150 > total && russian == 0:
		return "bg"
	}
	return ""
}

func arabicLanguage(seen map[rune]int, total int) string {
	switch {
	// Urdu, Kurdish, Uyghur, Pashto.
	case (seen['ٹ']+seen['ڈ']+seen['ں']+seen['ے']+seen['ۆ']+seen['ە']+seen['ې']+seen['ړ'])*200 > total:
		return ""
	case (seen['پ']+seen['چ']+seen['ژ']+seen['گ']+seen['ی'])*50 > total:
		return "fa"
	// Arabic has these all the time. Persian in an old encoding may show none of
	// the letters above.
	case (seen['ة']+seen['ى']+seen['أ']+seen['إ'])*100 > total:
		return "ar"
	}
	return ""
}

var (
	markupRe = regexp.MustCompile(`<[^>]*>|\{[^}]*\}`)
	// headerRe matches WebVTT and ASS lines that are not dialogue.
	headerRe = regexp.MustCompile(`^(WEBVTT|NOTE\b|Kind:|Language:|Style:|Format:|\[[^\]]+\]$)`)
)

// readSample reads up to n bytes, skipping cue numbers and timestamps so the
// statistics see dialogue rather than markup.
func readSample(r io.Reader, n int) (string, error) {
	var b strings.Builder
	sc := bufio.NewScanner(io.LimitReader(decodeText(r), int64(n)))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	sc.Split(scanLines)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || isAllDigits(line) || strings.Contains(line, "-->") || headerRe.MatchString(line) {
			continue
		}
		// An ASS event keeps its text after nine comma-separated fields.
		if rest, isEvent := strings.CutPrefix(line, "Dialogue:"); isEvent {
			if f := strings.SplitN(rest, ",", 10); len(f) == 10 {
				line = strings.ReplaceAll(f[9], `\N`, " ")
			}
		}
		b.WriteString(markupRe.ReplaceAllString(line, " "))
		b.WriteByte('\n')
	}
	// A line too long to read ends the sample, no more.
	if err := sc.Err(); err != nil && !errors.Is(err, bufio.ErrTooLong) {
		return "", err
	}
	return b.String(), nil
}

// tokenizeWords lowercases and splits on non-letters, keeping apostrophes so
// English contractions ("don't", "it's") stay intact as signals.
func tokenizeWords(text string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) || r == '\'' || r == '’' {
			if r == '’' {
				r = '\''
			}
			cur.WriteRune(r)
			continue
		}
		flush()
	}
	flush()
	return out
}

// isAllDigits reports whether s is non-empty and all ASCII digits.
func isAllDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return len(s) > 0
}
