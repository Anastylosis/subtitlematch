package subtitlematch

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	// codeRe finds letters and digits that may be a code; codeStrength decides.
	codeRe = regexp.MustCompile(`([A-Za-z]{2,6})([-_ ]?)(\d{2,7})`)
	// Codes the general shape misses.
	fc2Re = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])fc2[-_ ]*(?:ppv[-_ ]*)?(\d{5,7})(?:[^0-9]|$)`)
	t28Re = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])t28[-_ ]?(\d{3})(?:[^0-9]|$)`)
	// 010123-001 and 010123_01: month, day, year and a number.
	datedRe = regexp.MustCompile(`(?:^|[^0-9A-Za-z])((?:0[1-9]|1[0-2])(?:0[1-9]|[12]\d|3[01])[0-2]\d(?:-\d{3}|_\d{2,3}))(?:[^0-9A-Za-z]|$)`)
	// QZX-123ch and QZX-123uc carry subtitles of their own.
	subtitledRe = regexp.MustCompile(`(?i)^(ch|uc)(?:[^a-z0-9]|$)`)
	yearRe      = regexp.MustCompile(`^(19|20)\d{2}$`)
)

// notCodes are words often followed by a number. Kept short on purpose: a real
// studio prefix in this list loses its codes.
var notCodes = wordSet(`mp av ppv hd uhd sd fps web part pt vol cd ep day night week
	month year season scene clip video movie film series top best of at in on to
	the and no nr num number agent room route take round level class grade age
	aged over under test file img dsc vid mov cam ver rev set act lesson track
	disc title only just hevc xvid ddp aac dts
	hdr sdr dv truehd
	jan feb mar apr may jun jul aug sep sept oct nov dec march april june july
	august`)

var months = wordSet(`jan feb mar apr may jun jul aug sep sept oct nov dec`)

type strength int

const (
	notACode   strength = iota
	weakCode            // may be a code or a word and a number
	strongCode          // has the shape only codes have
)

// Codes extracts studio/JAV identifiers, normalised to ABC-123 with leading
// zeros removed so "qzxu00765" and "QZXU-765" compare equal.
//
// A code made of a date, as in 010123-001, keeps its separator: studios that
// write 010123_001 mean other videos. The codes are sorted.
func Codes(s string) []string { return sortedKeys(findCodes(s)) }

func findCodes(s string) map[string]strength { return codesOf(stripTail(s)) }

func codesOf(stripped string) map[string]strength {
	out := map[string]strength{}
	if !isDigitIn(stripped) {
		return out
	}
	in := stripDomain(stripped)
	for _, m := range datedRe.FindAllStringSubmatch(in, -1) {
		// Only at the start is it surely no time or date with a counter.
		out[m[1]] = weakCode
		if strings.HasPrefix(in, m[1]) {
			out[m[1]] = strongCode
		}
	}
	in = datedRe.ReplaceAllString(in, "|")
	in = anyDateRe.ReplaceAllString(in, "|")
	in = resolutionRe.ReplaceAllString(in, "|")
	add := func(prefix, digits string, st strength) {
		digits = strings.TrimLeft(digits, "0")
		if digits == "" {
			digits = "0"
		}
		code := strings.ToUpper(prefix) + "-" + digits
		out[code] = max(out[code], st)
	}
	for _, m := range fc2Re.FindAllStringSubmatch(in, -1) {
		add("FC2", m[1], strongCode)
	}
	for _, m := range t28Re.FindAllStringSubmatch(in, -1) {
		add("T28", m[1], strongCode)
	}
	for _, m := range codeRe.FindAllStringSubmatchIndex(in, -1) {
		letters, sep, digits := in[m[2]:m[3]], in[m[4]:m[5]], in[m[6]:m[7]]
		if st := codeStrength(in[:m[0]], letters, sep, digits, in[m[1]:]); st != notACode {
			add(letters, digits, st)
		}
	}
	return out
}

// codeStrength judges letters and digits by their shape and by what stands
// before and after them. See docs/design.md.
func codeStrength(before, letters, sep, digits, after string) strength {
	var prev, next, next2 byte
	if before != "" {
		prev = before[len(before)-1]
	}
	if after != "" {
		next = after[0]
	}
	if len(after) > 1 {
		next2 = after[1]
	}
	lower := strings.ToLower(letters)
	if isLetter(prev) || isDigit(next) {
		return notACode
	}
	// qzxu00765, 13qzx00367hhb: zero-padded to five, as one distributor does.
	if sep == "" && len(digits) == 5 && digits[0] == '0' && !notCodes[lower] {
		return strongCode
	}
	// One letter may follow, as in QZX-123C, or a mark for subtitles.
	if isLetter(next) && (isLetter(next2) || isDigit(next2)) && (sep != "-" || !subtitledRe.MatchString(after)) {
		return notACode
	}
	upper := letters == strings.ToUpper(letters)
	// In a name all in capitals they prove nothing: "PAPER_HARBOR_120".
	if upper && sep != "-" && hasLetter(before) && before == strings.ToUpper(before) && after == strings.ToUpper(after) {
		upper = false
	}
	year := yearRe.MatchString(digits)
	switch {
	case notCodes[lower] && (!months[lower] || sep != "-" || len(digits) != 3):
		return notACode
	case year && (!upper || sep != "-"):
		return notACode
	case len(digits) == 2 && (!upper || sep == " "):
		return notACode
	case year || len(digits) == 2:
		return weakCode
	case upper:
		return strongCode
	case sep == "-" && letters == lower && prev != '-' && prev != '.' && prev != '_':
		return strongCode
	}
	return weakCode
}

func hasLetter(s string) bool { return strings.IndexFunc(s, unicode.IsLetter) >= 0 }

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
