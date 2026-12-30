package subtitlematch

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var (
	// 2023-05-23 and 20230523.
	dateRe = regexp.MustCompile(`(?:^|[^0-9])(20\d{2})(?:[-_. ](\d{2})[-_. ](\d{2})|(\d{2})(\d{2}))(?:[^0-9]|$)`)
	// 23.05.2023. With a day up to the 12th it may as well be the month.
	dayFirstRe = regexp.MustCompile(`(?:^|[^0-9])(1[3-9]|2\d|3[01])[-_. ](\d{2})[-_. ](20\d{2})(?:[^0-9]|$)`)
)

// subDate pulls a date out of a filename stem, as YYYY-MM-DD.
func subDate(stem string) string {
	stem = cutLong(stem)
	if m := dateRe.FindStringSubmatch(stem); m != nil {
		return m[1] + "-" + m[2] + m[4] + "-" + m[3] + m[5]
	}
	if m := dayFirstRe.FindStringSubmatch(stem); m != nil {
		return m[3] + "-" + m[2] + "-" + m[1]
	}
	return ""
}

// cutDates takes out a date that begins with the year. Other numbers in the shape
// of one stay: a time, or a date that the other name may write in another order.
func cutDates(stem string) string {
	at := dateRe.FindStringSubmatchIndex(stem)
	if at == nil {
		return stem
	}
	if _, ok := parseDate(subDate(stem)); !ok {
		return stem
	}
	return stem[:at[2]] + " " + stem[max(at[7], at[11]):]
}

// parseDate parses a strict YYYY-MM-DD date. ok is false for empty or
// malformed input, which callers must treat as "no evidence" rather than as
// a mismatch — a scraper's junk string must never count against a candidate.
func parseDate(s string) (t time.Time, ok bool) {
	if s == "" {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// stemKey reduces a stem to its words in any script, for deciding that two
// files have the same name. Only case, apostrophes and separators are ignored:
// equality is an identification, so nothing that could tell two names apart may
// be dropped.
func stemKey(s string) string { return keyOf(s, unicode.IsDigit) }

// nameKey is stemKey with numbers such as Ⅱ, ② and ½ kept. Tokens needs stemKey as
// it is: callers store them.
func nameKey(s string) string { return keyOf(s, unicode.IsNumber) }

func keyOf(s string, number func(rune) bool) string {
	var b strings.Builder
	gap := false
	for _, r := range strings.ToLower(norm.NFC.String(s)) {
		switch {
		case r == '\'' || r == '’':
			continue
		case unicode.IsLetter(r) || unicode.IsMark(r) || number(r):
			if gap && b.Len() > 0 {
				b.WriteByte(' ')
			}
			gap = false
			b.WriteRune(r)
		default:
			gap = true
		}
	}
	return b.String()
}

// squash is stemKey without the spaces, as folders and handles write names.
func squash(s string) string { return strings.ReplaceAll(stemKey(s), " ", "") }

func pct(f float64) string { return fmt.Sprintf("%d%%", int(f*100+0.5)) }

// signedSeconds renders a duration delta compactly: "+7s", "-14s", "+23m".
func signedSeconds(d time.Duration) string {
	s := int(d.Round(time.Second).Seconds())
	if s > -120 && s < 120 {
		return fmt.Sprintf("%+ds", s)
	}
	return fmt.Sprintf("%+dm", s/60)
}

// HMS renders a duration as H:MM:SS for reports.
func HMS(d time.Duration) string {
	if d <= 0 {
		return "?"
	}
	t := int(d.Round(time.Second).Seconds())
	return fmt.Sprintf("%d:%02d:%02d", t/3600, (t%3600)/60, t%60)
}
