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
	// Path of the scene's primary file. For the caller; the matcher reads Stem.
	Path string
	// Basename stem of that file, without extension.
	Stem     string
	Duration time.Duration
}

// entry is a scene and what NewIndex reads from it.
type entry struct {
	SceneRef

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
	inName  string // the date in the filename
	numbers numbers
	// folders are the names a folder can have to point at this scene's
	// creators: its studio and performers, squashed.
	folders map[string]bool
	// names holds the same names as sets of words.
	names []map[string]bool
}

// Subtitle is one loose subtitle file to place.
type Subtitle struct {
	// Path as reported by the backend that listed it. For the caller.
	Path string
	// Stem is the basename without its extension.
	Stem string
	// Runtime is the last cue time; zero when unknown.
	Runtime time.Duration
	// VideoLength is the length of the video the subtitle was made for, when
	// it is known. It is used instead of Runtime and has to agree more closely,
	// since a transcript may stop early but a video does not.
	VideoLength time.Duration
	// Lang is the ISO-639-1 code detected from the file's text. Match ignores
	// it, and Size too; Conflicts compares subtitles of one language.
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
	Reasons []Reason

	entry     *entry
	fit       float64 // RuntimeFit, when both runtimes are known
	endsEarly bool    // no agreement, but it covers half of the video
	numbers   bool    // the names have different numbers
	nameless  bool    // a date or a number is all that could tell, and it disagrees
}

// length is what is compared with a scene's duration.
func (s Subtitle) length() time.Duration {
	if s.VideoLength > 0 {
		return s.VideoLength
	}
	return s.Runtime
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
	scenes  []entry
	byCode  map[string][]int
	byToken map[string][]int
	byStem  map[string][]int
	vocab   *Vocab

	selected bool            // see IndexOptions
	library  *WordCounts     // see IndexOptions
	ordinary map[string]bool // see findOrdinary
	oneName  map[string]bool // see countNames
	// byCreator counts the scenes of each studio and performer.
	byCreator map[string]int
}

// IndexOptions says more about a library. The zero value works.
type IndexOptions struct {
	// Vocab tells creators' handles from title words. Without one, every word
	// counts as part of the title.
	Vocab *Vocab
	// Selected means the scenes were already picked for the subtitle, by its
	// words for example. How often a word occurs among them then says nothing
	// about how rare it is, and is not used. Set Library instead when you can.
	Selected bool
	// Library says how common words are in all of the library, for scenes that
	// were picked from it.
	Library *WordCounts
}

// WordCounts is how often words occur in a library.
type WordCounts struct {
	// Scenes is the size of the library.
	Scenes int
	// With has the number of scenes for each of the subtitle's Tokens. One that is
	// missing is counted among the scenes of the Index.
	With map[string]int
}

// MatchOptions changes how one subtitle is matched. The zero value works.
type MatchOptions struct {
	// Candidates is how many to return at most, 5 when 0. It does not change
	// the verdict.
	Candidates int
}

// tokenDFCap ignores tokens appearing in more scenes than this. Words like
// "mom" discriminate nothing and their postings dominate lookup cost.
const tokenDFCap = 4000

// NewIndex preprocesses scenes for matching. The Index can be used by several
// goroutines at once.
func NewIndex(scenes []SceneRef, opts IndexOptions) *Index {
	idx := &Index{
		scenes:  make([]entry, len(scenes)),
		byCode:  map[string][]int{},
		byToken: map[string][]int{},
		byStem:  map[string][]int{},
		vocab:   opts.Vocab,

		selected:  opts.Selected,
		library:   opts.Library,
		byCreator: map[string]int{},
	}
	for i := range scenes {
		idx.scenes[i].SceneRef = scenes[i]
	}
	type field struct {
		stripped string
		tokens   map[string]bool
	}
	read := func(text string) field {
		stripped := stripTail(text)
		return field{stripped, tokensOf(stripped)}
	}
	titles, stems := make([]field, len(scenes)), make([]field, len(scenes))
	for i := range idx.scenes {
		s := &idx.scenes[i]
		titles[i], stems[i] = read(s.Title), read(s.Stem)
		s.folders = map[string]bool{}
		for _, name := range append([]string{s.Studio}, s.Performers...) {
			if k := squash(name); k != "" && !s.folders[k] {
				s.folders[k] = true
				idx.byCreator[k]++
			}
		}
	}
	if idx.vocab.Len() > 0 {
		idx.findOrdinary(func(i int) []map[string]bool {
			return []map[string]bool{titles[i].tokens, stems[i].tokens}
		})
	}
	for i := range idx.scenes {
		s := &idx.scenes[i]
		s.tokens, s.creator, s.codes = map[string]bool{}, map[string]bool{}, map[string]strength{}
		// Field by field: a code or a name must not form across two of them.
		add := func(f field, codes bool) (content map[string]bool) {
			if codes {
				for code, st := range codesOf(f.stripped) {
					s.codes[code] = max(s.codes[code], st)
				}
			}
			content, creator := idx.split(f.tokens)
			maps.Copy(s.tokens, f.tokens)
			maps.Copy(s.creator, creator)
			return content
		}
		s.titleContent, s.stemContent = add(titles[i], true), add(stems[i], true)
		for _, name := range append([]string{s.Studio}, s.Performers...) {
			// The names in words too, not only as squashed handles.
			who := add(read(name), false)
			maps.Copy(s.creator, who)
			if len(who) > 0 {
				s.names = append(s.names, who)
			}
		}
		s.titleContent, _ = withoutNames(s.titleContent, s.names)
		s.stemContent, _ = withoutNames(s.stemContent, s.names)
		s.inName = subDate(s.Stem)
		if s.date, s.dateOK = parseDate(s.Date); !s.dateOK {
			s.date, s.dateOK = parseDate(s.inName)
		}
		s.numbers = nameNumbers(s.Stem, s.Title)
		if s.stemKey = nameKey(s.Stem); s.stemKey != "" {
			idx.byStem[s.stemKey] = append(idx.byStem[s.stemKey], i)
		}
		for c := range s.codes {
			idx.byCode[c] = append(idx.byCode[c], i)
		}
		for t := range s.tokens {
			idx.byToken[t] = append(idx.byToken[t], i)
		}
	}
	idx.countNames()
	return idx
}

// Len reports how many scenes are indexed.
func (ix *Index) Len() int { return len(ix.scenes) }

// Match scores a subtitle against the library and returns a verdict with the best
// possibilities, best first.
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
func (ix *Index) Match(sub Subtitle, opts MatchOptions) Match {
	maxCandidates := opts.Candidates
	if maxCandidates <= 0 {
		maxCandidates = 5
	}
	given := sub
	byFolder := ix.folderName(sub)
	if byFolder != "" {
		sub.Stem = byFolder
	}
	subTokens := tokensOf(stripTail(sub.Stem))
	specific := specificName(sub.Stem, subTokens)
	subContent, subCreator := ix.split(subTokens)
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
	inName := subDate(sub.Stem)
	subDateT, subDateOK := parseDate(sub.Date)
	if !subDateOK {
		subDateT, subDateOK = parseDate(inName)
	}

	scores := map[int]*Candidate{}
	get := func(i int) *Candidate {
		c, ok := scores[i]
		if !ok {
			c = &Candidate{Scene: ix.scenes[i].SceneRef, entry: &ix.scenes[i]}
			scores[i] = c
		}
		return c
	}

	ix.lookUp(sub.Stem, specific, subCodes, get)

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
		titleSim := f1(content, sc.titleContent)
		stemSim := f1(content, sc.stemContent)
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
			c.because(ReasonName, via+" "+pct(sim))
		}
		// Creator agreement is real but weak evidence: it narrows the field
		// without ever deciding on its own.
		if named || ix.namesOne(subTokens, sc) || overlap(subCreator, sc.creator) > 0 || overlap(subFolders, sc.folders) > 0 || startsWithAny(subCreator, sc.folders) {
			c.Score += 20
			c.because(ReasonCreator, "creator")
		}
	}

	subNumbers := nameNumbers(sub.Stem)
	later, strongCodes := subNumbers.laterInSeries(), hasStrong(subCodes)
	for i, c := range scores {
		sc := &ix.scenes[i]
		if differentCodes(subCodes, sc.codes) {
			c.Score -= 40
			c.because(ReasonDifferentCode, "different code")
		} else if strongCodes && !hasStrong(sc.codes) {
			c.because(ReasonExtraCode, "code not in the video's name")
		}
		if agree, conflict := subNumbers.compare(sc.numbers); conflict != "" {
			c.Score -= 40
			c.because(ReasonDifferentNumber, "different "+conflict)
		} else if agree {
			c.Score += 10
			c.because(ReasonNumber, "same number")
		} else if later {
			c.because(ReasonExtraNumber, "number not in the video's name")
		}
		if c.Has(ReasonCode) && otherWords(subContent, subCodes, sc) {
			c.because(ReasonTitleMismatch, "other words")
		}
		c.scoreRuntime(sub, sc.Duration)
		if subDateOK && sc.dateOK {
			c.scoreDate(subDateT, sc.date, inName != "" && sc.inName != "" && inName != sc.inName)
		}
	}

	ranked := rank(scores)
	if len(ranked) > 0 {
		ix.compareWords(&ranked[0], sub.Stem, subContent)
		if byFolder != "" {
			ranked[0].because(ReasonFolderName, "named by its folder")
		}
	}
	verdict := decide(sub, ranked)
	if len(ranked) > maxCandidates {
		ranked = ranked[:maxCandidates]
	}

	return Match{Subtitle: given, Verdict: verdict, Candidates: ranked}
}

// lookUp scores the scenes with the subtitle's very name or one of its codes.
func (ix *Index) lookUp(stem string, specific bool, codes map[string]strength, get func(int) *Candidate) {
	// Looked up directly, not among the candidates below: a name may hold
	// nothing that counts as a token. <stem>.<lang> is the same name.
	base, _ := SplitLang(stem)
	keys := map[string]bool{nameKey(stem): true, nameKey(base): true}
	for _, key := range sortedKeys(keys) {
		for _, i := range ix.byStem[key] {
			c := get(i)
			c.Score += 100
			if specific {
				c.because(ReasonFilename, "filename match")
			} else {
				c.because(ReasonShortName, "same short name")
			}
		}
	}

	// Sorted, so reasons read the same on every run. Several shared codes are
	// still one identification and score once.
	for _, code := range sortedKeys(codes) {
		for _, i := range ix.byCode[code] {
			c := get(i)
			if max(codes[code], ix.scenes[i].codes[code]) != strongCode {
				c.Score += 20
				c.because(ReasonPossibleCode, "possible code "+code)
				continue
			}
			if !c.Has(ReasonCode) {
				c.Score += 60
			}
			c.because(ReasonCode, "code "+code)
		}
	}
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

// sideBySide gives the words and numbers of a subtitle's name and of a name of the
// scene, for swappedWord. A creator that both
// name is left out; one that only the scene names stays, because "Molly's First
// Lesson" is not "Emma's First Lesson".
func sideBySide(stem, name string, s *entry) (sub, scene []string) {
	sub, scene = wordsAndNumbers(stem), wordsAndNumbers(name)
	given := listSet(sub)
	shared := map[string]bool{}
	for _, who := range s.names {
		if overlap(who, given) == len(who) {
			maps.Copy(shared, who)
		}
	}
	known := func(w string) bool { return shared[w] || startsWithAny(map[string]bool{w: true}, s.folders) }
	return slices.DeleteFunc(sub, known), slices.DeleteFunc(scene, known)
}

// compareWords looks at the winner's words more closely than a similarity can.
func (ix *Index) compareWords(c *Candidate, stem string, content map[string]bool) {
	rest, _ := withoutNames(content, c.entry.names)
	// With the scene's title or filename, whichever is closer.
	name, other := c.entry.Title, c.entry.Stem
	byTitle, byStem := f1(rest, c.entry.titleContent), f1(rest, c.entry.stemContent)
	if byStem > byTitle {
		name, other = other, name
	}
	sub, scene := sideBySide(stem, name, c.entry)
	swapped := ix.swappedWord(sub, scene, c.Has(ReasonNumber))
	if !swapped && byStem == byTitle { // the title may leave out what tells them apart
		a, b := sideBySide(stem, other, c.entry)
		if swapped = ix.swappedWord(a, b, c.Has(ReasonNumber)); swapped || numbersClash(a, b) {
			sub, scene = a, b
		}
	}
	numbers := nameNumbers(stem)
	switch {
	case numbersClash(sub, scene) || seriesClash(sub, scene, stem, numbers, c.entry.numbers) || seriesClash(scene, sub, c.entry.Stem, c.entry.numbers, numbers):
		swapped, c.numbers = true, true
		c.because(ReasonWordDiffers, "another number")
	case otherTail(stem, c.entry.Stem):
		swapped = true
		c.because(ReasonWordDiffers, "another id at the end")
	case swapped:
		c.because(ReasonWordDiffers, "another word in one place")
	}
	if ix.extraWord(sub, scene, stem, c.entry.tokens) {
		c.because(ReasonExtraWord, "word not in the video's name")
	}
	c.nameless = len(rest) < 2 && (swapped || c.Has(ReasonDateMismatch))
	// The year of a release is often in one of the names only.
	filler := func(w string) bool { return fillers[w] || yearNumberRe.MatchString(w) }
	same := slices.Equal(slices.DeleteFunc(sub, filler), slices.DeleteFunc(scene, filler))
	if c.NameSim > 0 && !same && ix.commonWords(c, rest) {
		c.because(ReasonCommonWords, "common words only")
	}
}

func (c *Candidate) scoreRuntime(s Subtitle, scene time.Duration) {
	sub := s.length()
	if sub <= 0 || scene <= 0 {
		return
	}
	fit, delta := RuntimeFit(sub, scene)
	if s.VideoLength > 0 {
		fit = lengthFit(sub, scene)
	}
	c.Delta, c.fit = delta, fit
	if fit > 0 {
		c.Score += 45 * fit
		c.because(ReasonRuntime, "runtime "+signedSeconds(delta))
	} else {
		// Transcripts often stop long before the video does. That
		// says little; running past the end says a lot.
		if c.endsEarly = s.VideoLength <= 0 && delta > 0 && sub >= scene/2; !c.endsEarly {
			c.Score -= 30
		}
		c.because(ReasonRuntimeMismatch, "runtime mismatch "+signedSeconds(delta))
	}
}

// scoreDate compares two dates that are known. One that cannot be parsed counts
// as absent, never as a mismatch. twoNames says that both filenames have a date,
// and not the same.
func (c *Candidate) scoreDate(sub, scene time.Time, twoNames bool) {
	delta := scene.Sub(sub)
	if delta < 0 {
		delta = -delta
	}
	switch {
	case delta <= 2*24*time.Hour && twoNames && delta > 0:
		// Two filenames of one video have one date, and a daily show another
		// video for each.
		c.because(ReasonDateMismatch, "date mismatch "+sub.Format("2006-01-02")+" vs "+scene.Format("2006-01-02"))
	case delta <= 2*24*time.Hour:
		// Scrapers and studios disagree on release vs. publish day,
		// so a day or two of skew is tolerated rather than treated
		// as evidence against the pairing.
		c.Score += 25
		c.because(ReasonDate, "date "+sub.Format("2006-01-02"))
	default:
		// Enough to outrank a runtime coincidence (+45 max) but not
		// a code or exact-filename hard ID (+60/+100).
		c.Score -= 40
		c.because(ReasonDateMismatch, "date mismatch "+sub.Format("2006-01-02")+" vs "+scene.Format("2006-01-02"))
	}
}

// specificName reports a name that says enough to identify a video when another
// file has the same one. "01", "Full Video" and "Season 01 Episode 02" do not.
func specificName(stem string, tokens map[string]bool) bool {
	words := 0
	for t := range tokens {
		if !fillers[t] {
			words++
		}
	}
	if words == 0 {
		if len(tokens) > 0 { // "Full Video"
			return hasStrong(findCodes(stem))
		}
		stem = cutNumbers(stem) // "Season 01 Episode 02"
	}
	return words >= 2 || utf8.RuneCountInString(squash(stem)) >= 12 || hasStrong(findCodes(stem))
}

// withoutNames takes the words of the scene's own studio and performers out of
// a name that spells one of them in full: they say who, not what. named reports
// one of several words, which is sure to be meant. Words that are nothing but a
// name stay.
func withoutNames(content map[string]bool, names []map[string]bool) (rest map[string]bool, named bool) {
	rest = content
	for _, who := range names {
		if overlap(who, content) < len(who) {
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
func otherWords(sub map[string]bool, codes map[string]strength, sc *entry) bool {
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
		if compared = true; f1(a, b) >= 0.2 {
			return false
		}
	}
	return compared
}

func hasStrong(codes map[string]strength) bool {
	for _, st := range codes {
		if st == strongCode {
			return true
		}
	}
	return false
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
	if len(m) == 0 {
		return nil
	}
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

	runtimeKnown := sub.length() > 0 && top.Scene.Duration > 0
	runtimeAgrees := runtimeKnown && top.fit >= fitAgrees
	runtimeContradicts := runtimeKnown && top.fit == 0

	// Runtime alone is not identification: in a big library plenty of
	// unrelated videos share any given length. See docs/design.md.
	// A code or an exact filename is identification on its own; otherwise the
	// name has to genuinely agree.
	hardID := top.Has(ReasonCode, ReasonFilename)
	shortName := top.Has(ReasonShortName)
	identified := hardID || top.NameSim > 0.5 || shortName && runtimeAgrees

	verdict := func() Verdict {
		switch {
		case gap < 15, top.Has(ReasonDifferentCode, ReasonDifferentNumber), top.nameless && !hardID:
			return Ambiguous
		case betterRival(top, ranked[1:], hardID, runtimeKnown && !runtimeAgrees):
			return Ambiguous
		case runtimeContradicts && top.Has(ReasonFilename):
			// Named after this video, yet not made for this cut of it.
			return Likely
		case runtimeContradicts && top.endsEarly && (hardID || top.NameSim > 0.8):
			return Likely
		case runtimeContradicts:
			return Ambiguous
		case top.Has(ReasonFilename):
			return Confirmed
		case !identified || top.Score < 45:
			return Ambiguous
		case runtimeKnown && !runtimeAgrees, !hardID && top.NameSim < 0.6, shortName && !runtimeAgrees,
			!hardID && top.doubtfulName():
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
	if verdict == Confirmed && (top.Has(ReasonDateMismatch, ReasonTitleMismatch) || top.Has(ReasonFolderName) && !runtimeAgrees ||
		(top.numbers || top.Has(ReasonExtraNumber)) && !top.Has(ReasonFilename)) {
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
		if !hardID && r.NameSim > top.NameSim && r.Has(ReasonDifferentCode, ReasonDifferentNumber) && !top.Has(ReasonNumber) {
			return true
		}
		if noRuntime && r.fit >= fitAgrees && r.NameSim > 0.8 && !r.Has(ReasonDifferentCode, ReasonDifferentNumber) {
			return true
		}
	}
	return false
}

// doubtfulName reports a name that agrees by its measure only. An agreeing date
// makes up for it, but not for another word: a studio can publish two on one day.
func (c Candidate) doubtfulName() bool {
	return c.Has(ReasonWordDiffers) || !c.Has(ReasonDate) &&
		(c.Has(ReasonExtraWord, ReasonCommonWords) || c.Has(ReasonExtraCode) && c.NameSim < 0.9)
}
