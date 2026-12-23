package subtitlematch

import (
	"maps"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Verdict expresses how much trust a match deserves.
type Verdict string

const (
	// Confirmed means the evidence identifies one video, nothing contradicts
	// it and no rival comes close.
	Confirmed Verdict = "CONFIRMED"
	// Likely means good evidence, but weaker on one axis.
	Likely Verdict = "LIKELY"
	// Ambiguous means several candidates are too close to separate safely.
	Ambiguous Verdict = "AMBIGUOUS"
	// Unmatched means nothing credible in the library.
	Unmatched Verdict = "UNMATCHED"
)

// SceneRef is the subset of a Stash scene the matcher needs.
type SceneRef struct {
	ID         string
	Title      string
	Date       string
	Studio     string
	Performers []string
	// Path of the scene's primary file, as Stash reports it.
	Path string
	// Basename stem of that file, without extension.
	Stem     string
	Duration time.Duration
	// HasCaption is true when the scene already carries a caption track in
	// this subtitle's language. For the caller; the matcher ignores it.
	HasCaption bool

	// tokens is every meaningful word from filename, title, studio and cast.
	// It drives candidate lookup; creator holds the handles split out of it.
	tokens  map[string]bool
	creator map[string]bool
	codes   map[string]strength

	// Scored separately, never merged: a library carries its identifying
	// information in the title or the filename, rarely both. See
	// docs/design.md.
	titleContent map[string]bool
	stemContent  map[string]bool

	stemKey string
	date    time.Time
	dateOK  bool
	numbers numbers
	// folders are the names a folder can have to point at this scene's
	// creators: its studio and performers, squashed.
	folders map[string]bool
	// names holds the same names as sets of words.
	names []map[string]bool
}

// Subtitle is one loose subtitle file to place.
type Subtitle struct {
	// Path as reported by the backend that listed it.
	Path string
	// Stem is the basename without its extension.
	Stem string
	// Runtime is the last cue time; zero when unknown.
	Runtime time.Duration
	// Lang is the ISO-639-1 code detected from the file's text. For the
	// caller; the matcher ignores it, and Size too.
	Lang string
	// Size in bytes, for choosing between duplicate transcripts.
	Size int64
	// Dirs are the folder names between the scan root and the file. They name
	// a creator when the filename does not, and count as creator evidence
	// only.
	Dirs []string
	// Date is a YYYY-MM-DD scene date, optional. Set it when the caller has
	// one from metadata (a media manager, a fingerprint DB); when empty the
	// matcher falls back to subDate(Stem), which only fires for libraries
	// that put dates in filenames — rare. See docs/design.md.
	Date string
}

// Candidate is one scored possibility for a subtitle.
type Candidate struct {
	Scene SceneRef
	Score float64
	// Delta is sceneDuration - subtitleRuntime.
	Delta time.Duration
	// NameSim is the better of title/filename similarity, kept so a verdict
	// can require real name agreement and not a runtime-inflated score.
	NameSim float64
	// Reasons explains the score in human terms, for the report.
	Reasons []string

	fit       float64 // RuntimeFit, when both runtimes are known
	endsEarly bool    // no agreement, but it covers half of the video
	swapped   bool    // see swappedWord; set for the winner only
}

// Match is the matcher's answer for a single subtitle.
type Match struct {
	Subtitle   Subtitle
	Verdict    Verdict
	Candidates []Candidate
}

// Best returns the winning candidate, or nil when there is none.
func (m Match) Best() *Candidate {
	if len(m.Candidates) == 0 {
		return nil
	}
	return &m.Candidates[0]
}

// Index holds a preprocessed library for repeated matching.
type Index struct {
	scenes  []SceneRef
	byCode  map[string][]int
	byToken map[string][]int
	byStem  map[string][]int
	vocab   *Vocab
}

// tokenDFCap ignores tokens appearing in more scenes than this. Words like
// "mom" discriminate nothing and their postings dominate lookup cost.
const tokenDFCap = 4000

// NewIndex preprocesses scenes for matching.
//
// vocab may be nil, in which case every token counts as content — matching
// still works, it just loses the ability to tell "same creator" apart from
// "same scene".
func NewIndex(scenes []SceneRef, vocab *Vocab) *Index {
	idx := &Index{
		scenes:  make([]SceneRef, len(scenes)),
		byCode:  map[string][]int{},
		byToken: map[string][]int{},
		byStem:  map[string][]int{},
		vocab:   vocab,
	}
	copy(idx.scenes, scenes)
	for i := range idx.scenes {
		s := &idx.scenes[i]
		s.tokens, s.creator, s.codes = map[string]bool{}, map[string]bool{}, map[string]strength{}
		// Field by field: a code or a name must not form across two of them.
		field := func(text string, codes bool) (content map[string]bool) {
			stripped := stripTail(text)
			if codes {
				for code, st := range codesOf(stripped) {
					s.codes[code] = max(s.codes[code], st)
				}
			}
			toks := tokensOf(stripped)
			content, creator := vocab.Split(toks)
			maps.Copy(s.tokens, toks)
			maps.Copy(s.creator, creator)
			return content
		}
		s.titleContent, s.stemContent = field(s.Title, true), field(s.Stem, true)
		for _, name := range append([]string{s.Studio}, s.Performers...) {
			// The names in words too, not only as squashed handles.
			who := field(name, false)
			maps.Copy(s.creator, who)
			if len(who) > 0 {
				s.names = append(s.names, who)
			}
		}
		s.titleContent, _ = withoutNames(s.titleContent, s.names)
		s.stemContent, _ = withoutNames(s.stemContent, s.names)
		if s.date, s.dateOK = parseDate(s.Date); !s.dateOK {
			s.date, s.dateOK = parseDate(subDate(s.Stem))
		}
		s.numbers = nameNumbers(s.Stem, s.Title)
		s.folders = map[string]bool{}
		for _, name := range append([]string{s.Studio}, s.Performers...) {
			if k := squash(name); k != "" {
				s.folders[k] = true
			}
		}
		if s.stemKey = stemKey(s.Stem); s.stemKey != "" {
			idx.byStem[s.stemKey] = append(idx.byStem[s.stemKey], i)
		}
		for c := range s.codes {
			idx.byCode[c] = append(idx.byCode[c], i)
		}
		for t := range s.tokens {
			idx.byToken[t] = append(idx.byToken[t], i)
		}
	}
	return idx
}

// Len reports how many scenes are indexed.
func (ix *Index) Len() int { return len(ix.scenes) }

// Match scores a subtitle against the library and returns a verdict with up to
// maxCandidates ranked possibilities.
//
// Scoring is additive across independent signals, so agreement between two weak
// signals can outweigh one strong-looking name match:
//
//	studio/JAV code    +60   (near-decisive when present; +20 when it may be a
//	                         word and a number; two different codes subtract 40)
//	exact stem match   +100  (the subtitle is already named after the video)
//	title similarity   +0..70 (token F1)
//	runtime agreement  +0..45, and a contradiction subtracts 30, unless the
//	                   subtitle covers half the video and just ends early
//	part/episode number +10, and a different one subtracts 40
//	matching date (±2d) +25, and a disagreement beyond that subtracts 40
func (ix *Index) Match(sub Subtitle, maxCandidates int) Match {
	if maxCandidates <= 0 {
		maxCandidates = 5
	}
	given := sub
	byFolder := ix.folderName(sub)
	if byFolder != "" {
		sub.Stem = byFolder
	}
	subTokens := Tokens(sub.Stem)
	specific := specificName(sub.Stem, subTokens)
	subContent, subCreator := ix.vocab.Split(subTokens)
	// Folder names contribute creator evidence only, never title evidence:
	// "Subs/Some Performer/Subs/clip.srt" says who, not what. Whole names
	// only: "English" is a language folder, not "English Garden Films".
	subFolders := map[string]bool{}
	for _, d := range sub.Dirs {
		subFolders[squash(d)] = true
	}
	subCodes := findCodes(sub.Stem)
	// Metadata wins over the filename guess: most libraries have no date in
	// their filenames at all, so a caller-supplied date is the common case
	// this exists for.
	subDateT, subDateOK := parseDate(sub.Date)
	if !subDateOK {
		subDateT, subDateOK = parseDate(subDate(sub.Stem))
	}

	scores := map[int]*Candidate{}
	get := func(i int) *Candidate {
		c, ok := scores[i]
		if !ok {
			c = &Candidate{Scene: ix.scenes[i]}
			scores[i] = c
		}
		return c
	}

	// Looked up directly, not among the candidates below: a name may hold
	// nothing that counts as a token. <stem>.<lang> is the same name.
	base, _ := SplitLang(sub.Stem)
	keys := map[string]bool{stemKey(sub.Stem): true, stemKey(base): true}
	for _, key := range sortedKeys(keys) {
		for _, i := range ix.byStem[key] {
			c := get(i)
			c.Score += 100
			if specific {
				c.Reasons = append(c.Reasons, "filename match")
			} else {
				c.Reasons = append(c.Reasons, "same short name")
			}
		}
	}

	// Sorted, so reasons read the same on every run. Several shared codes are
	// still one identification and score once.
	for _, code := range sortedKeys(subCodes) {
		for _, i := range ix.byCode[code] {
			c := get(i)
			switch strong := max(subCodes[code], ix.scenes[i].codes[code]) == strongCode; {
			case strong && !hasReason(*c, "code"):
				c.Score += 60
				c.Reasons = append(c.Reasons, "code "+code)
			case strong:
				c.Reasons = append(c.Reasons, "code "+code)
			default:
				c.Score += 20
				c.Reasons = append(c.Reasons, "possible code "+code)
			}
		}
	}

	// Candidate set from shared discriminating tokens.
	hits := map[int]int{}
	for t := range subTokens {
		postings := ix.byToken[t]
		if len(postings) == 0 || len(postings) > tokenDFCap {
			continue
		}
		for _, i := range postings {
			hits[i]++
		}
	}
	for i, n := range hits {
		if n < 1 {
			continue
		}
		sc := &ix.scenes[i]
		// Similarity deliberately ignores creator words. Two clips by one
		// creator share those regardless of content, so counting them here
		// would make every clip by that creator look alike.
		//
		// The scene's title and its filename are compared independently and
		// the better one wins, so a library that titles its scenes and one
		// that encodes everything in filenames both match well.
		content, named := withoutNames(subContent, sc.names)
		titleSim := F1(content, sc.titleContent)
		stemSim := F1(content, sc.stemContent)
		sim, via := titleSim, "title"
		if stemSim > sim {
			sim, via = stemSim, "filename"
		}
		if sim < 0.2 && !hasCandidate(scores, i) {
			continue
		}
		c := get(i)
		c.Score += 70 * sim
		c.NameSim = sim
		if sim > 0 {
			c.Reasons = append(c.Reasons, via+" "+pct(sim))
		}
		// Creator agreement is real but weak evidence: it narrows the field
		// without ever deciding on its own.
		if named || Overlap(subCreator, sc.creator) > 0 || Overlap(subFolders, sc.folders) > 0 || startsWithAny(subCreator, sc.folders) {
			c.Score += 20
			c.Reasons = append(c.Reasons, "creator")
		}
	}

	subNumbers := nameNumbers(sub.Stem)
	later := subNumbers.laterInSeries()
	for i, c := range scores {
		sc := &ix.scenes[i]
		if differentCodes(subCodes, sc.codes) {
			c.Score -= 40
			c.Reasons = append(c.Reasons, "different code")
		}
		if agree, conflict := subNumbers.compare(sc.numbers); conflict != "" {
			c.Score -= 40
			c.Reasons = append(c.Reasons, "different "+conflict)
		} else if agree {
			c.Score += 10
			c.Reasons = append(c.Reasons, "same number")
		} else if later {
			c.Reasons = append(c.Reasons, "number not in the video's name")
		}
		if hasReason(*c, "code") && otherWords(subContent, subCodes, sc) {
			c.Reasons = append(c.Reasons, "other words")
		}
		c.scoreRuntime(sub.Runtime, sc.Duration)
		if subDateOK && sc.dateOK {
			c.scoreDate(subDateT, sc.date)
		}
	}

	ranked := rank(scores)
	if len(ranked) > 0 {
		ranked[0].compareWords(sub.Stem, subContent)
		if byFolder != "" {
			ranked[0].Reasons = append(ranked[0].Reasons, "named by its folder")
		}
	}
	verdict := decide(sub, ranked)
	if len(ranked) > maxCandidates {
		ranked = ranked[:maxCandidates]
	}

	return Match{Subtitle: given, Verdict: verdict, Candidates: ranked}
}

// rank puts the best candidate first.
func rank(scores map[int]*Candidate) []Candidate {
	// Library order first and a stable sort, so equal scores and ids cannot
	// swap places between runs.
	order := make([]int, 0, len(scores))
	for i := range scores {
		order = append(order, i)
	}
	sort.Ints(order)
	ranked := make([]Candidate, 0, len(scores))
	for _, i := range order {
		ranked = append(ranked, *scores[i])
	}
	sort.SliceStable(ranked, func(a, b int) bool {
		if ranked[a].Score != ranked[b].Score {
			return ranked[a].Score > ranked[b].Score
		}
		return ranked[a].Scene.ID < ranked[b].Scene.ID
	})
	// Decided on the full ranking: a rival cut from the list still counts.
	return ranked
}

// sideBySide gives the words and numbers of a subtitle's name and of the scene's
// title or filename, whichever is closer, for swappedWord. A creator that both
// name is left out; one that only the scene names stays, because "Molly's First
// Lesson" is not "Emma's First Lesson".
func sideBySide(stem string, content map[string]bool, s *SceneRef) (sub, scene []string) {
	name := s.Title
	if F1(content, s.stemContent) > F1(content, s.titleContent) {
		name = s.Stem
	}
	sub, scene = wordsAndNumbers(stem), wordsAndNumbers(name)
	given := listSet(sub)
	shared := map[string]bool{}
	for _, who := range s.names {
		if Overlap(who, given) == len(who) {
			maps.Copy(shared, who)
		}
	}
	known := func(w string) bool { return shared[w] || startsWithAny(map[string]bool{w: true}, s.folders) }
	return slices.DeleteFunc(sub, known), slices.DeleteFunc(scene, known)
}

func (c *Candidate) compareWords(stem string, content map[string]bool) {
	rest, _ := withoutNames(content, c.Scene.names)
	c.swapped = swappedWord(sideBySide(stem, rest, &c.Scene))
}

func (c *Candidate) scoreRuntime(sub, scene time.Duration) {
	if sub <= 0 || scene <= 0 {
		return
	}
	fit, delta := RuntimeFit(sub, scene)
	c.Delta, c.fit = delta, fit
	if fit > 0 {
		c.Score += 45 * fit
		c.Reasons = append(c.Reasons, "runtime "+signedSeconds(delta))
	} else {
		// Transcripts often stop long before the video does. That
		// says little; running past the end says a lot.
		if c.endsEarly = delta > 0 && sub >= scene/2; !c.endsEarly {
			c.Score -= 30
		}
		c.Reasons = append(c.Reasons, "runtime mismatch "+signedSeconds(delta))
	}
}

// scoreDate compares two dates that are known. One that cannot be parsed counts
// as absent, never as a mismatch.
func (c *Candidate) scoreDate(sub, scene time.Time) {
	delta := scene.Sub(sub)
	if delta < 0 {
		delta = -delta
	}
	if delta <= 2*24*time.Hour {
		// Scrapers and studios disagree on release vs. publish day,
		// so a day or two of skew is tolerated rather than treated
		// as evidence against the pairing.
		c.Score += 25
		c.Reasons = append(c.Reasons, "date "+sub.Format("2006-01-02"))
	} else {
		// Enough to outrank a runtime coincidence (+45 max) but not
		// a code or exact-filename hard ID (+60/+100).
		c.Score -= 40
		c.Reasons = append(c.Reasons, "date mismatch "+sub.Format("2006-01-02")+" vs "+scene.Format("2006-01-02"))
	}
}

// specificName reports a name that says enough to identify a video when another
// file has the same one. "01" and "video" do not.
func specificName(stem string, tokens map[string]bool) bool {
	if len(tokens) >= 2 || utf8.RuneCountInString(squash(stem)) >= 12 {
		return true
	}
	for _, st := range findCodes(stem) {
		if st == strongCode {
			return true
		}
	}
	return false
}

// withoutNames takes the words of the scene's own studio and performers out of
// a name that spells one of them in full: they say who, not what. named reports
// one of several words, which is sure to be meant. Words that are nothing but a
// name stay.
func withoutNames(content map[string]bool, names []map[string]bool) (rest map[string]bool, named bool) {
	rest = content
	for _, who := range names {
		if Overlap(who, content) < len(who) {
			continue
		}
		named = named || len(who) > 1
		if len(rest) == len(content) {
			rest = maps.Clone(content)
		}
		for w := range who {
			delete(rest, w)
		}
	}
	if len(rest) == 0 {
		return content, named
	}
	return rest, named
}

// startsWithAny reports a handle such as "riverstonexxx" for River Stone.
func startsWithAny(handles, names map[string]bool) bool {
	for h := range handles {
		for n := range names {
			if len(n) >= 6 && strings.HasPrefix(h, n) {
				return true
			}
		}
	}
	return false
}

// otherWords reports that a subtitle and a scene sharing a code have titles with
// next to nothing in common, as two events with one number do. A title in
// another script cannot be compared.
func otherWords(sub map[string]bool, codes map[string]strength, sc *SceneRef) bool {
	bare := func(words map[string]bool) map[string]bool {
		out := map[string]bool{}
		for w := range words {
			if !isASCII(w) {
				return nil
			}
			if len(findCodes(w)) == 0 {
				out[w] = true
			}
		}
		for code := range codes {
			prefix, _, _ := strings.Cut(code, "-")
			delete(out, singular(strings.ToLower(prefix)))
		}
		return out
	}
	a := bare(sub)
	if len(a) < 2 {
		return false
	}
	compared := false
	for _, words := range []map[string]bool{sc.titleContent, sc.stemContent} {
		b := bare(words)
		if len(b) < 2 {
			continue
		}
		if compared = true; F1(a, b) >= 0.2 {
			return false
		}
	}
	return compared
}

// differentCodes reports that both sides carry a real code and share none.
func differentCodes(a, b map[string]strength) bool {
	var inA, inB bool
	for code, st := range a {
		if b[code] != notACode {
			return false
		}
		inA = inA || st == strongCode
	}
	for _, st := range b {
		inB = inB || st == strongCode
	}
	return inA && inB
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func hasCandidate(m map[int]*Candidate, i int) bool { _, ok := m[i]; return ok }

// decide turns scores into a verdict. The gap to the runner-up matters as much
// as the absolute score: a high score with a near-tie is exactly the case where
// an automatic choice would be wrong.
func decide(sub Subtitle, ranked []Candidate) Verdict {
	if len(ranked) == 0 {
		return Unmatched
	}
	top := ranked[0]
	if top.Score < 25 {
		return Unmatched
	}
	var second float64
	if len(ranked) > 1 {
		// A rival that scored below zero must not widen the gap.
		second = max(ranked[1].Score, 0)
	}
	gap := top.Score - second

	runtimeKnown := sub.Runtime > 0 && top.Scene.Duration > 0
	runtimeAgrees := runtimeKnown && top.fit >= fitAgrees
	runtimeContradicts := runtimeKnown && top.fit == 0

	// Runtime alone is not identification: in a big library plenty of
	// unrelated videos share any given length. See docs/design.md.
	// A code or an exact filename is identification on its own; otherwise the
	// name has to genuinely agree.
	hardID := hasReason(top, "code") || hasReason(top, "filename match")
	shortName := hasReason(top, "same short name")
	identified := hardID || top.NameSim > 0.5 || shortName && runtimeAgrees

	verdict := func() Verdict {
		switch {
		case gap < 15, hasReason(top, "different"):
			return Ambiguous
		case betterRival(top, ranked[1:], hardID, runtimeKnown && !runtimeAgrees):
			return Ambiguous
		case runtimeContradicts && hasReason(top, "filename match"):
			// Named after this video, yet not made for this cut of it.
			return Likely
		case runtimeContradicts && top.endsEarly && (hardID || top.NameSim > 0.8):
			return Likely
		case runtimeContradicts:
			return Ambiguous
		case hasReason(top, "filename match"):
			return Confirmed
		case !identified || top.Score < 45:
			return Ambiguous
		case runtimeKnown && !runtimeAgrees, !hardID && top.NameSim < 0.6, shortName && !runtimeAgrees,
			!hardID && top.swapped && !hasReason(top, "date "):
			return Likely
		case top.Score >= 90 && gap >= 20, runtimeAgrees && top.Score >= 60:
			return Confirmed
		default:
			return Likely
		}
	}()
	// A candidate that outright disagrees on date has an unresolved
	// contradiction with the caller's own evidence, so it can be trusted
	// enough to act on but never enough to skip review outright.
	if verdict == Confirmed && (hasReason(top, "date mismatch") || hasReason(top, "named by") && !runtimeAgrees || hasReason(top, "other words") ||
		hasReason(top, "number not in") && !hasReason(top, "filename match")) {
		return Likely
	}
	return verdict
}

// betterRival looks for a scene whose name fits better than the winner's.
// Ruled out by its number or code, it says that the subtitle's own video is the
// missing one of that series. With an agreeing runtime where the winner has
// none, it may be the video itself.
func betterRival(top Candidate, rivals []Candidate, hardID, noRuntime bool) bool {
	for _, r := range rivals {
		if !hardID && r.NameSim > top.NameSim && hasReason(r, "different") && !hasReason(top, "same number") {
			return true
		}
		if noRuntime && r.fit >= fitAgrees && r.NameSim > 0.8 && !hasReason(r, "different") {
			return true
		}
	}
	return false
}

func hasReason(c Candidate, want string) bool {
	for _, r := range c.Reasons {
		if strings.HasPrefix(r, want) {
			return true
		}
	}
	return false
}
