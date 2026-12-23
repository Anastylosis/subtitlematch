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
	if ix.selected || n < smallLibrary {
		return false
	}
	scene := c.Scene.titleContent
	if f1(content, c.Scene.stemContent) > f1(content, scene) {
		scene = c.Scene.stemContent
	}
	expected := n
	for w := range content {
		if scene[w] {
			expected *= float64(len(ix.byToken[w])) / n
		}
	}
	// The same creator or episode by accident as well is rarer still.
	if c.Has(ReasonCreator) {
		expected /= 10
	}
	if c.Has(ReasonNumber) {
		expected /= 10
	}
	return expected > chanceLimit
}

// findOrdinary finds the handles that are used as plain words here: a performer
// called Sun Shine does not take "sunshine" out of everybody's titles. A scene
// without any creator says nothing, the handle may be right and the tag missing.
func (ix *Index) findOrdinary(tokens func(scene int) []map[string]bool) {
	type use struct{ own, others int }
	uses := map[string]*use{}
	for i := range ix.scenes {
		s := &ix.scenes[i]
		if len(s.folders) == 0 {
			continue
		}
		words := map[string]bool{}
		for _, set := range tokens(i) {
			maps.Copy(words, set)
		}
		for w := range words {
			if !ix.vocab.isCreator(w) {
				continue
			}
			u := uses[w]
			if u == nil {
				u = &use{}
				uses[w] = u
			}
			if startsWithAny(map[string]bool{w: true}, s.folders) {
				u.own++
			} else {
				u.others++
			}
		}
	}
	ix.ordinary = map[string]bool{}
	for w, u := range uses {
		if u.others >= 2 && u.others > u.own {
			ix.ordinary[w] = true
		}
	}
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
// "Molly" in a subtitle's name can speak for a scene with Molly in it.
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
		if other[w]*4 <= n {
			ix.oneName[w] = true
		}
	}
}

func (s *SceneRef) isNamed(w string) bool {
	for _, who := range s.names {
		if who[w] {
			return true
		}
	}
	return false
}

// namesOne reports that a subtitle spells a performer or studio of the scene
// whose name is a single word.
func (ix *Index) namesOne(tokens map[string]bool, s *SceneRef) bool {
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
