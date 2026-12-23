package subtitlematch

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
)

// Language detection matters because Stash reads the code from the filename:
// <stem>.en.srt becomes an "en" caption, while a bare <stem>.srt is filed as
// language "00" (unknown). Unknown-language captions cannot coexist — a second
// track would collide on the same filename — so stamping the real code is what
// makes multi-language subtitles possible at all.
//
// Rather than trust the filename (which is frequently wrong or absent), the
// language is detected from the subtitle's own text.

// stopwordSets are high-frequency function words per language. Function words
// are used because they are short, extremely common, and largely disjoint
// across these languages, which makes them reliable on small samples.
var stopwordSets = map[string][]string{
	"en": {"the", "and", "you", "that", "your", "have", "this", "with", "for", "not",
		"are", "was", "what", "just", "like", "know", "don't", "i'm", "it's", "she",
		"they", "but", "get", "him", "her", "how", "why", "can't",
		"is", "it", "to", "of", "my", "me", "we", "be", "so", "do", "here", "yes", "good",
		"come"},
	"es": {"que", "de", "la", "el", "los", "las", "un", "una", "por", "con", "para",
		"no", "es", "en", "mi", "tu", "su", "te", "se", "lo", "como", "pero", "muy",
		"está", "estoy", "eres", "quiero", "más", "bien", "sí"},
	"pt": {"que", "não", "de", "você", "para", "com", "uma", "meu", "minha", "isso",
		"está", "eu", "ele", "ela", "mas", "muito", "bem", "sim", "por", "como"},
	"fr": {"que", "de", "le", "la", "les", "un", "une", "pour", "avec", "pas", "je",
		"tu", "il", "elle", "est", "dans", "mon", "ma", "mais", "très", "oui", "vous"},
	"de": {"und", "der", "die", "das", "ich", "du", "nicht", "ist", "zu", "den",
		"mit", "ein", "eine", "auf", "für", "aber", "sehr", "ja", "was", "wie"},
	"it": {"che", "di", "il", "la", "un", "una", "per", "con", "non", "sono", "mio",
		"tuo", "ma", "molto", "sì", "come", "questo", "cosa"},
	"nl": {"het", "een", "van", "je", "niet", "dat", "en", "ik", "is", "met", "maar",
		"heel", "wat", "hoe", "voor"},
}

// onlyEnglish are words of the English list no neighbour uses. Polish, Czech and
// Norwegian are full of "to", "do", "my" and "for", and have no list here.
var onlyEnglish = strings.Fields("the and you that your have this with what are they not don't i'm it's can't here yes good just know she him how because should think")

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
	if l, found := detectScript(text); found {
		if l == "" {
			return "", 0, ErrUnknownLanguage
		}
		return l, 1, nil
	}

	words := tokenizeWords(text)
	if len(words) < 5 {
		return "", 0, ErrUnknownLanguage
	}
	counts := map[string]int{}
	for _, w := range words {
		counts[w]++
	}

	var best string
	var bestScore, second float64
	var bestDistinct int
	for l, set := range stopwordSets {
		var hits, distinct int
		for _, sw := range set {
			hits += counts[sw]
			if counts[sw] > 0 {
				distinct++
			}
		}
		if s := float64(hits) / float64(len(words)); s > bestScore {
			second, bestScore, best, bestDistinct = bestScore, s, l, distinct
		} else if s > second {
			second = s
		}
	}
	// Below this the sample is too thin or the text is not one of the known
	// languages; guessing would produce a wrong caption tag.
	if bestScore < 0.03 || bestDistinct < minDistinct || bestScore-second < minMargin*bestScore {
		return "", 0, ErrUnknownLanguage
	}
	if best == "en" {
		seen := 0
		for _, w := range onlyEnglish {
			if counts[w] > 0 {
				seen++
			}
		}
		if seen < 2 {
			return "", 0, ErrUnknownLanguage
		}
	}
	return best, bestScore - second, nil
}

const (
	// minDistinct is how many different function words a language needs. One
	// repeated word ("come", "no") belongs to several languages.
	minDistinct = 3
	// minMargin is the lead over the runner-up, as a share of the best score.
	minMargin = 0.1
	// minScript is the share of letters a script needs, so that a translator's
	// credit line does not relabel the file.
	minScript = 0.2
)

// detectScript identifies languages by writing system. found with an empty
// language means the script is known but the language is not.
func detectScript(text string) (lang string, found bool) {
	var han, kana, hangul, cyrillic, ukrainian, russian, total int
	for _, r := range strings.ToLower(text) {
		if !unicode.IsLetter(r) {
			continue
		}
		total++
		switch {
		case unicode.In(r, unicode.Hiragana, unicode.Katakana):
			kana++
		case unicode.Is(unicode.Han, r):
			han++
		case unicode.Is(unicode.Hangul, r):
			hangul++
		case unicode.Is(unicode.Cyrillic, r):
			cyrillic++
			switch r {
			case 'і', 'ї', 'є', 'ґ':
				ukrainian++
			case 'ы', 'э', 'ё':
				russian++
			}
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
		switch {
		case ukrainian > russian:
			return "uk", true
		case russian > 0:
			return "ru", true
		}
		return "", true
	}
	return "", false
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
