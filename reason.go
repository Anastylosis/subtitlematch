package subtitlematch

import "slices"

// ReasonKind says what a Reason is about, for callers that act on it.
type ReasonKind string

// What speaks for a candidate.
const (
	ReasonFilename     ReasonKind = "filename"      // named like the video
	ReasonShortName    ReasonKind = "short-name"    // the same, but the name says little
	ReasonCode         ReasonKind = "code"          // a shared studio code
	ReasonPossibleCode ReasonKind = "possible-code" // shared, but may be a word and a number
	ReasonName         ReasonKind = "name"          // similar title or filename
	ReasonCreator      ReasonKind = "creator"
	ReasonNumber       ReasonKind = "number" // the same part or episode
	ReasonRuntime      ReasonKind = "runtime"
	ReasonDate         ReasonKind = "date"
)

// What speaks against it, or asks for care.
const (
	ReasonDifferentCode   ReasonKind = "different-code"
	ReasonDifferentNumber ReasonKind = "different-number"
	ReasonRuntimeMismatch ReasonKind = "runtime-mismatch"
	ReasonDateMismatch    ReasonKind = "date-mismatch"
	ReasonExtraNumber     ReasonKind = "extra-number"   // only the subtitle has a number above one
	ReasonExtraCode       ReasonKind = "extra-code"     // only the subtitle has a code
	ReasonTitleMismatch   ReasonKind = "title-mismatch" // the code agrees, the titles do not
	ReasonWordDiffers     ReasonKind = "word-differs"   // one word stands where the video has another
	ReasonExtraWord       ReasonKind = "extra-word"     // only the subtitle has a word
	ReasonCommonWords     ReasonKind = "common-words"   // many videos share these words
	ReasonFolderName      ReasonKind = "folder-name"    // the name is the folder's, not the file's
)

// Reason is one piece of evidence. Text is for people and may change between
// versions.
type Reason struct {
	Kind ReasonKind
	Text string
}

func (r Reason) String() string { return r.Text }

// Has reports a reason of one of these kinds.
func (c Candidate) Has(kinds ...ReasonKind) bool {
	return slices.ContainsFunc(c.Reasons, func(r Reason) bool { return slices.Contains(kinds, r.Kind) })
}

// Explain gives the reasons as text, for a report.
func (c Candidate) Explain() []string {
	out := make([]string, len(c.Reasons))
	for i, r := range c.Reasons {
		out[i] = r.Text
	}
	return out
}

func (c *Candidate) because(kind ReasonKind, text string) {
	c.Reasons = append(c.Reasons, Reason{kind, text})
}
