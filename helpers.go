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
	dateRe = regexp.MustCompile(`(20\d{2})[-_.](\d{2})[-_.](\d{2})`)
	// langExtRe is the language part of <stem>.<lang>.srt.
	langExtRe = regexp.MustCompile(`(?i)[._-](en|es|jp|ja|zh|cn|ko|fr|de|it|pt|ru|uk|nl|eng|spa|jpn|chi)$`)
)

// subDate pulls a YYYY-MM-DD date out of a filename stem, if present.
func subDate(stem string) string {
	m := dateRe.FindStringSubmatch(stem)
	if m == nil {
		return ""
	}
	return m[1] + "-" + m[2] + "-" + m[3]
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
func stemKey(s string) string {
	var b strings.Builder
	gap := false
	for _, r := range strings.ToLower(norm.NFC.String(s)) {
		switch {
		case r == '\'' || r == '’':
			continue
		case unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r):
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
