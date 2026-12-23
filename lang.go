package subtitlematch

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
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

// DetectLanguage returns an ISO-639-1 code for a subtitle's text, plus a
// confidence margin over the runner-up. The error is ErrUnknownLanguage when no
// language could be told with any confidence, a near-tie included, since a missing
// tag is better than a wrong one. Otherwise it is the one that stopped the reading.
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
	// minMargin is the lead over the runner-up, as a share of the best score.
	minMargin = 0.1
	// minScript is the share of letters a script needs, so that a translator's
	// credit line does not relabel the file.
	minScript = 0.2
)

// detectWords tells languages in the Latin script apart by their most frequent
// words. It returns nothing when unsure.
func detectWords(text string) (lang string, margin float64) {
	words := tokenizeWords(text)
	if len(words) < minWords {
		return "", 0
	}
	counts := map[string]int{}
	for _, w := range words {
		counts[w]++
	}
	var best, second float64
	var distinct int
	for l, set := range languageWords {
		var hits, different int
		for _, w := range set {
			if n := counts[w]; n > 0 {
				hits += n
				different++
			}
		}
		if s := float64(hits) / float64(len(words)); s > best {
			second, best, lang, distinct = best, s, l, different
		} else if s > second {
			second = s
		}
	}
	if best < minShare || distinct < minDistinct || best-second < minMargin*best || neighbours[lang] {
		return "", 0
	}
	return lang, best - second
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
	// Belarusian, Macedonian, Serbian.
	case count("ўјљњѓќџћђѕ")*200 > total:
		return ""
	case ukrainian > russian:
		return "uk"
	case russian > 0:
		return "ru"
	// Bulgarian has it in the place of a vowel, Russian hardly ever.
	case seen['ъ']*150 > total:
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
	}
	return "ar"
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
