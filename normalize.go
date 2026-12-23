// Package subtitlematch matches loose subtitle files to the videos they
// belong to.
//
// A subtitle not named after its video is invisible to a media manager, which
// attaches a caption only when the file sits beside the video as <stem>.srt or
// <stem>.<lang>.srt. Reconnecting the two is not string comparison — the names
// often share nothing — so the matcher combines studio/JAV codes, normalised
// title tokens, and the subtitle's own runtime against the scene duration.
// The name or a code says which video it may be; the runtime confirms or refutes.
//
// Nothing here talks to a media manager, database or filesystem. The input is
// filenames, durations and subtitle contents; the output is a verdict per
// candidate pair. Callers supply the library listing and act on the result.
//
// See docs/design.md for why it decides the way it does, and docs/usage.md for
// the API.
package subtitlematch

import (
	"maps"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// KeyVersion changes whenever Tokens or Codes may return something else for the
// same name. A caller that stores their output must compute it again then.
const KeyVersion = 3

var (
	// What tools add to the end of a name, taken off until none is left.
	transcribedRe = regexp.MustCompile(`(?i)\(\s*transcribed\b[^)]*\)?\s*$`)
	copyRe        = regexp.MustCompile(`\s*\(\d{1,2}\)\s*$`)
	groupRe       = regexp.MustCompile(`(?i)\b([xh][. ]?26[45]|hevc|avc|xvid|divx)-[a-z0-9]+$`)
	// An opaque 8-character id, "-hwAFtAGB". Words have 8 letters too, so
	// looksRandom decides.
	idTailRe = regexp.MustCompile(`[-_]([A-Za-z0-9]{8})$`)
	// The 11-character id a common downloader adds, "[dQw4w9WgXcQ]".
	innerCapitalRe = regexp.MustCompile(`[a-z0-9][A-Z]`)
	idBracketRe    = regexp.MustCompile(`\s*\[([A-Za-z0-9_-]{11})\]$`)
	// Words looksRandom would take for an id: "iPhone15", "Part1of2".
	wordTailRe = regexp.MustCompile(`^([a-z]?[A-Z][a-z]{3,}\d*|(?i:part)\d+of\d+)$`)

	domainRe = regexp.MustCompile(`(?i)\b[a-z0-9]+\.com(?:[^a-z0-9]|$)`)
	// Release tags that span separators; single words are in noiseWords.
	tagRe = regexp.MustCompile(`(?i)\b(dts[-. ]?hd([-. ]?ma)?|web[-. ]?(dl|rip)|blu-ray|sub[\s-]?merge|[xh][. ]26[45]|(ddp?|aac|e?ac3|dts)[. ]?\d[. ]\d)\b`)
	// Resolutions and sound formats with a number stuck to them.
	noiseWordRe = regexp.MustCompile(`^(\d{3,4}[pi]\d*|[248]k|\d+bit|\d{2,3}fps|\d{4,5}k|(ddp?|aac|e?ac3|dts)\d+)$`)

	// Scrapers write é as _C3_A9.
	hexRunRe = regexp.MustCompile(`(_[0-9A-Fa-f]{2}){2,}`)
)

var noiseWords = wordSet(`compressed whisper fhd uhd hd webdl webrip bluray brrip
	bdrip dvdrip hdrip hdtv remux x264 x265 h264 h265 hevc avc xvid divx aac ac3
	eac3 ddp dts hdr hdr10 sdr dv truehd atmos repack`)

// stopWords are too common to carry meaning in a title. Part, pt, vol and the
// Roman numerals are here because nameNumbers compares them.
var stopWords = wordSet(`the an and with your you my me of to in on for is it at
	by from part pt vol ii iii iv vi vii viii ix`)

// synonyms fold the vocabulary that differs between a subtitle's name and the
// scene title for the same video.
var synonyms = map[string]string{
	"mommy": "mom", "mother": "mom", "momma": "mom", "mum": "mom",
	"sister": "sis",
	"dog":    "pet", // "Dog Sitter" and "Pet Sitter" are the same series
}

// stepKin are the words "step" is taken off: "stepMommy" and "Mommy" are the
// same for matching, "Stephanie" and "stepping" are not step-anything.
var stepKin = wordSet(`mom mommy momma mother mum sis sister son brother bro dad
	daddy father daughter family sibling siblings`)

func wordSet(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(s) {
		out[w] = true
	}
	return out
}

// unescapeHex turns runs like _C3_A9 back into the characters they stand for.
// Plain numbers such as _01_02 are left alone: they are never valid UTF-8 beyond
// ASCII.
func unescapeHex(s string) string {
	if !strings.Contains(s, "_") {
		return s
	}
	return hexRunRe.ReplaceAllStringFunc(s, func(run string) string {
		raw := make([]byte, 0, len(run)/3)
		for i := 0; i < len(run); i += 3 {
			raw = append(raw, hexDigit(run[i+1])<<4|hexDigit(run[i+2]))
		}
		var b strings.Builder
		for i := 0; i < len(raw); {
			r, size := utf8.DecodeRune(raw[i:])
			if r == utf8.RuneError || size < 2 {
				b.WriteString(run[i*3 : i*3+3])
				i++
				continue
			}
			b.WriteRune(r)
			i += size
		}
		return b.String()
	})
}

func hexDigit(c byte) byte {
	switch {
	case c >= 'a':
		return c - 'a' + 10
	case c >= 'A':
		return c - 'A' + 10
	}
	return c - '0'
}

// maxName is far above what a file system allows. Names come from strangers in
// some callers, and reading one costs time by its length.
const maxName = 4096

func cutLong(s string) string {
	if len(s) <= maxName {
		return s
	}
	n := maxName
	for n > maxName-utf8.UTFMax && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// stripTail undoes escapes and takes off what tools add to the end of a name.
func stripTail(s string) string {
	s = unescapeHex(cutLong(s))
	s = strings.ReplaceAll(s, "+", " ")
	s = strings.TrimSpace(strings.ReplaceAll(s, "%20", " "))
	// A real name carries a few of these. The limit keeps a hostile one cheap.
	for range 8 {
		before := s
		if strings.Contains(s, "(") {
			s = transcribedRe.ReplaceAllString(s, "")
			s = copyRe.ReplaceAllString(s, "")
		}
		s, _ = SplitLang(s)
		if strings.Contains(s, "-") {
			s = groupRe.ReplaceAllString(s, "")
		}
		if m := idTailRe.FindStringSubmatch(s); m != nil && looksRandom(m[1]) {
			s = s[:len(s)-len(m[0])]
		}
		if m := idBracketRe.FindStringSubmatch(s); m != nil && looksRandom(m[1]) {
			s = s[:len(s)-len(m[0])]
		}
		if s = strings.TrimSpace(s); s == before {
			break
		}
	}
	return s
}

// looksRandom tells "hwAFtAGB" and "hKlU6KJT" from "Surprise", "LookAtMe" and
// "Season02": capitals run together inside a mixed-case word or follow a small
// first letter, or digits and letters alternate more than once.
func looksRandom(id string) bool {
	if wordTailRe.MatchString(id) {
		return false
	}
	var capitals, lower, changes int
	run := 0
	for i := 0; i < len(id); i++ {
		c := id[i]
		if c >= 'A' && c <= 'Z' {
			if run++; run == 2 && i > 1 || isLower(id[0]) {
				capitals++
			}
		} else {
			run = 0
		}
		if isLower(c) {
			lower++
		}
		if i > 0 && isDigit(c) != isDigit(id[i-1]) {
			changes++
		}
	}
	return changes >= 2 || capitals > 0 && lower > 0
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
func isLower(c byte) bool { return c >= 'a' && c <= 'z' }

// stripTags removes what says how a file was made, not what it shows.
func stripTags(s string) string {
	s = strings.ReplaceAll(s, "_", " ")
	s = stripDomain(s)
	s = tagRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func stripDomain(s string) string {
	if strings.Contains(strings.ToLower(s), ".com") {
		return domainRe.ReplaceAllString(s, " ")
	}
	return s
}

// Tokens reduces a name to its comparable words: noise stripped, case and
// accents folded, stop words and numbers dropped, synonyms folded. Scripts
// written without spaces give overlapping pairs of characters instead of words.
// Creators' names stay in. The words are sorted, each once. A name without any,
// such as "01" or a time, is a word itself, so that a search can find it.
func Tokens(s string) []string {
	if out := sortedKeys(tokensOf(stripTail(s))); len(out) > 0 {
		return out
	}
	return wholeName(s)
}

func wholeName(s string) []string {
	base, _ := SplitLang(s)
	if key := stemKey(cutLong(base)); key != "" {
		return []string{key}
	}
	return nil
}

// Keys returns the words and codes that lead Match to a scene: the words of all its
// names, and the codes of its filename and title. A filename or title without words
// counts as one, as in Tokens. A caller that searches a database for
// the scenes to match can store them, and look up a subtitle by those of a SceneRef
// with its names. Either is nil when there are none. See KeyVersion.
func Keys(scene SceneRef) (tokens, codes []string) {
	words, found := map[string]bool{}, map[string]bool{}
	// Name by name: joined, a code could form across two of them.
	for _, name := range []string{scene.Stem, scene.Title} {
		maps.Copy(words, listSet(Tokens(name)))
		maps.Copy(found, listSet(Codes(name)))
	}
	for _, name := range append([]string{scene.Studio}, scene.Performers...) {
		maps.Copy(words, tokensOf(stripTail(name)))
	}
	return sortedKeys(words), sortedKeys(found)
}

func tokensOf(stripped string) map[string]bool { return listSet(tokenList(stripped)) }

// tokenList gives the same words in the order of the name.
func tokenList(stripped string) []string {
	var out []string
	for _, w := range words(stripTags(cutNumbers(stripped))) {
		if w = titleWord(w); w != "" {
			out = append(out, w)
		}
	}
	return out
}

// titleWord is a word as names are compared by, or "" when it says nothing.
func titleWord(w string) string {
	if stopWords[w] || noiseWords[w] || isAllDigits(w) || isDigitIn(w) && noiseWordRe.MatchString(w) {
		return ""
	}
	if utf8.RuneCountInString(w) < 2 && !isUnspaced(firstRune(w)) {
		return ""
	}
	w = singular(w)
	if rest, ok := strings.CutPrefix(w, "step"); ok && (rest == "" || stepKin[rest]) {
		w = rest
	}
	if syn, ok := synonyms[w]; ok {
		return syn
	}
	return w
}

// singular drops a closing s, so that "mommy's", "mommys" and "mommy-s" are one
// word. It leaves endings where the s usually belongs to the word.
func singular(w string) string {
	n := len(w)
	if n < 4 || w[n-1] != 's' || strings.IndexByte("aeious", w[n-2]) >= 0 {
		return w
	}
	return w[:n-1]
}

// words splits a name at everything but letters, marks and digits.
func words(s string) []string {
	var out []string
	var word, unspaced []rune
	flush := func() {
		if len(word) > 0 {
			out = append(out, string(word))
			word = word[:0]
		}
		if len(unspaced) == 1 {
			out = append(out, string(unspaced))
		}
		for i := 0; i+1 < len(unspaced); i++ {
			out = append(out, string(unspaced[i:i+2]))
		}
		unspaced = unspaced[:0]
	}
	for _, r := range fold(s) {
		switch {
		case isUnspaced(r):
			if len(word) > 0 {
				flush()
			}
			unspaced = append(unspaced, r)
		case unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r):
			if len(unspaced) > 0 {
				flush()
			}
			word = append(word, r)
		default:
			flush()
		}
	}
	flush()
	return out
}

func firstRune(s string) rune { r, _ := utf8.DecodeRuneInString(s); return r }

// isUnspaced reports letters of scripts that do not put spaces between words.
func isUnspaced(r rune) bool {
	return r > 0x0E00 && (r == 'ー' || unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana,
		unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar))
}

var foldLetters = strings.NewReplacer("ß", "ss", "æ", "ae", "œ", "oe", "ø", "o", "ł", "l", "đ", "d", "ð", "d", "þ", "th", "ı", "i")

// fold lowercases and takes accents off. Only the general accents go: the marks
// of other scripts make different letters.
func fold(s string) string {
	s = strings.ToLower(s)
	if isASCII(s) {
		return s
	}
	s = strings.Map(func(r rune) rune {
		if r >= 0x0300 && r <= 0x036F {
			return -1
		}
		return r
	}, norm.NFKD.String(s))
	return foldLetters.Replace(norm.NFC.String(s))
}

func isDigitIn(s string) bool { return strings.ContainsAny(s, "0123456789") }

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// f1 is the harmonic mean of precision and recall between two token sets. It
// is symmetric-ish and penalises both missing and extra words, which suits
// comparing a filename against a title where either may carry more detail.
func f1(a, b map[string]bool) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	var inter int
	for w := range a {
		if b[w] {
			inter++
		}
	}
	if inter == 0 {
		return 0
	}
	p := float64(inter) / float64(len(b))
	r := float64(inter) / float64(len(a))
	return 2 * p * r / (p + r)
}

// overlap counts tokens present in both sets.
func overlap(a, b map[string]bool) int {
	var n int
	for w := range a {
		if b[w] {
			n++
		}
	}
	return n
}
