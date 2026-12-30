package subtitlematch

import "maps"

const (
	// smallLibrary is too few scenes to tell an ordinary word from a rare one.
	smallLibrary = 500
	// chanceLimit is how many scenes may share the same words by accident
	// before sharing them stops being proof.
	chanceLimit = 2
)

// commonWords reports that the words a subtitle and a scene share are so ordinary
// in this library that some scene was bound to share them.
func (ix *Index) commonWords(c *Candidate, content map[string]bool) bool {
	n := float64(len(ix.scenes))
	with := func(w string) int { return len(ix.byToken[w]) }
	if ix.library != nil {
		n, with = float64(ix.library.Scenes), func(w string) int { return max(ix.library.With[w], len(ix.byToken[w])) }
	}
	if ix.library == nil && ix.selected || n < smallLibrary {
		return false
	}
	scene := c.entry.titleContent
	if f1(content, c.entry.stemContent) > f1(content, scene) {
		scene = c.entry.stemContent
	}
	expected := n
	for _, w := range sortedKeys(content) { // the order changes the last digit
		if scene[w] {
			expected *= float64(with(w)) / n
		}
	}
	// The same creator or episode by accident as well is rarer still, but not in
	// a library with one creator.
	if c.Has(ReasonCreator) {
		share := 0.1
		for name := range c.entry.folders {
			share = max(share, float64(ix.byCreator[name])/n)
		}
		expected *= share
	}
	if c.Has(ReasonNumber) {
		expected /= 10
	}
	return expected > chanceLimit
}

// findOrdinary finds the handles that are used as plain words here: a performer
// called Sun Shine does not take "sunshine" out of everybody's titles. It is one
// when scenes of several other creators have it. Scenes of a single one say that
// the handle is an alias, or that a tag is missing.
func (ix *Index) findOrdinary(tokens func(scene int) []map[string]bool) {
	type use struct {
		own, others int
		creators    map[string]int // of the others
	}
	uses := map[string]*use{}
	for i := range ix.scenes {
		s := &ix.scenes[i]
		words := map[string]bool{}
		for _, set := range tokens(i) {
			maps.Copy(words, set)
		}
		for w := range words {
			if len(s.folders) == 0 || !ix.vocab.isCreator(w) {
				continue
			}
			u := uses[w]
			if u == nil {
				u = &use{creators: map[string]int{}}
				uses[w] = u
			}
			if s.hasHandle(w) {
				u.own++
				continue
			}
			u.others++
			for name := range s.folders {
				u.creators[name]++
			}
		}
	}
	ix.ordinary = map[string]bool{}
	for w, u := range uses {
		most := 0
		for _, n := range u.creators {
			most = max(most, n)
		}
		if u.others >= 3 && u.others > u.own && most*2 <= u.others {
			ix.ordinary[w] = true
		}
	}
}

// hasHandle reports that a word of a name, as Tokens gives it, is the handle of
// one of the scene's creators.
func (s *entry) hasHandle(w string) bool {
	return startsWithAny(map[string]bool{w: true}, s.folders) || s.folders[w] || s.folders[w+"s"]
}

// split is Vocab.split with the ordinary words left in the title.
func (ix *Index) split(tokens map[string]bool) (content, creator map[string]bool) {
	content, creator = ix.vocab.split(tokens)
	for w := range creator {
		if ix.ordinary[w] {
			delete(creator, w)
			content[w] = true
		}
	}
	return content, creator
}

// countNames finds the names of one word that are rarely anything else, so that
// "Molly" in a subtitle's name can speak for a scene with Molly in it. A name
// seen once or twice may be a word that nobody has used yet.
func (ix *Index) countNames() {
	named := map[string]int{}
	for i := range ix.scenes {
		for _, who := range ix.scenes[i].names {
			if len(who) == 1 {
				for w := range who {
					named[w]++
				}
			}
		}
	}
	other := map[string]int{}
	for i := range ix.scenes {
		s := &ix.scenes[i]
		for w := range s.tokens {
			if named[w] > 0 && !s.isNamed(w) {
				other[w]++
			}
		}
	}
	ix.oneName = map[string]bool{}
	for w, n := range named {
		if n >= 3 && other[w]*4 <= n {
			ix.oneName[w] = true
		}
	}
}

func (s *entry) isNamed(w string) bool {
	for _, who := range s.names {
		if who[w] {
			return true
		}
	}
	return false
}

// namesOne reports that a subtitle spells a performer or studio of the scene
// whose name is a single word.
func (ix *Index) namesOne(tokens map[string]bool, s *entry) bool {
	for _, who := range s.names {
		if len(who) != 1 {
			continue
		}
		for w := range who {
			if tokens[w] && ix.oneName[w] {
				return true
			}
		}
	}
	return false
}
