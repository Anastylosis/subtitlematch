package subtitlematch

import (
	"fmt"
	"math/rand"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// A generated library and subtitles derived from it, so the right answer is
// known. Every name is invented. See docs/testing.md.

var (
	synthWords    = strings.Fields("quiet harbor paper lantern broken garden winter orchard velvet compass hidden meadow copper river silent carousel amber window crooked staircase distant thunder borrowed umbrella painted canyon frozen fountain little lighthouse midnight bakery wooden bridge golden feather lonely satellite morning ferry crystal teapot dusty accordion secret aquarium folded letter surprise birthday neighbor daughter")
	synthJapanese = strings.Fields("静かな港 紙の灯籠 冬の果樹園 秘密の水族館 真夜中のパン屋 銅の川 孤独な衛星 朝の渡し船")
	synthCyrillic = strings.Fields("тихая гавань бумажный фонарь зимний сад медная река полночная пекарня утренний паром")
	synthPeople   = []string{"River Stone", "Quinn Marsh", "Wren Ashby", "Sable Vance", "Stephanie Example", "Hana Example"}
	synthStudios  = []string{"Paper Boat", "Lantern House", "English Garden Films"}
)

// synthShares are the kinds that need not be confirmed nine times in ten: half of
// all random ids look like words, and without a runtime that agrees Likely is enough.
var synthShares = map[string]float64{"other random id": 0.7, "ends early": 0, "no runtime": 0}

type synthCase struct {
	kind string
	sub  Subtitle
	want string // id of the scene it belongs to, "" when it is not in the library
}

func synthLibrary(rng *rand.Rand, n int) []SceneRef {
	pick := func(from []string, k int) string {
		out := make([]string, k)
		for i := range out {
			out[i] = from[rng.Intn(len(from))]
		}
		return strings.Join(out, " ")
	}
	scenes := make([]SceneRef, 0, n)
	for i := 0; len(scenes) < n; i++ {
		who, studio := synthPeople[rng.Intn(len(synthPeople))], synthStudios[rng.Intn(len(synthStudios))]
		date := time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, rng.Intn(3500)).Format("2006-01-02")
		s := SceneRef{ID: fmt.Sprint(i), Studio: studio, Performers: []string{who}, Date: date,
			Duration: time.Duration(300+rng.Intn(6000)) * time.Second}
		title := pick(synthWords, 3+rng.Intn(3))
		switch i % 8 {
		case 0: // tagged library: title only
			s.Title, s.Stem = title, fmt.Sprintf("file%05d", i)
		case 1: // everything in the filename
			s.Stem = date + "_" + strings.ReplaceAll(who, " ", ".") + "-" + strings.ReplaceAll(title, " ", ".") + "_1080p"
		case 2: // film release
			s.Stem = strings.ReplaceAll(title, " ", ".") + ".2019.1080p.WEB-DL.DDP5.1.H264-GRP"
		case 3: // coded
			s.Stem = fmt.Sprintf("QZX-%03d", 100+i)
			s.Title = title
		case 4, 5: // series: three parts of much the same length
			for p := 1; p <= 3; p++ {
				q := s
				q.ID = fmt.Sprintf("%d.%d", i, p)
				q.Stem = fmt.Sprintf("%s Part %d", title, p)
				q.Duration += time.Duration(p) * time.Second
				scenes = append(scenes, q)
			}
			continue
		case 6:
			s.Stem = fmt.Sprintf("[Kumo] %s - %02d [1080p]", pick(synthJapanese, 2), 1+rng.Intn(12))
		case 7:
			s.Stem = pick(synthCyrillic, 4)
		}
		scenes = append(scenes, s)
	}
	return scenes
}

func synthCases(rng *rand.Rand, scenes []SceneRef) []synthCase {
	var out []synthCase
	for _, s := range scenes {
		name := s.Title
		if name == "" {
			name = s.Stem
		}
		if strings.HasPrefix(s.Stem, "QZX") {
			name = s.Stem + " " + s.Title
		}
		runtime := s.Duration - time.Duration(rng.Intn(15))*time.Second
		add := func(kind, stem string) {
			out = append(out, synthCase{kind, Subtitle{Stem: stem, Runtime: runtime}, s.ID})
		}
		add("same name", s.Stem)
		add("language tag", s.Stem+".en")
		add("transcriber", strings.ReplaceAll(name, " ", "+")+"+(transcribed+on+25-Jul-2024+00-23-01)")
		add("download copy", name+" (1)")
		add("separators and case", strings.ToUpper(strings.NewReplacer(" ", "_", ".", "_").Replace(name)))
		add("random id", strings.ReplaceAll(name, " ", "-")+"-hwAFtAGB")
		// Any id, half of which look like words: right or not at all, no more.
		add("other random id", strings.ReplaceAll(name, " ", "-")+"-"+randomID(rng, 8))
		add("bracketed id", name+" ["+randomID(rng, 10)+"9]")
		out = append(out,
			synthCase{"ends early", Subtitle{Stem: name + " (1)", Runtime: s.Duration * 6 / 10}, s.ID},
			synthCase{"no runtime", Subtitle{Stem: name + " (1)"}, s.ID})
		add("creator handle", strings.ToLower(strings.ReplaceAll(s.Performers[0], " ", ""))+"xxx - "+name)
	}
	return out
}

func randomID(rng *rand.Rand, n int) string {
	const from = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	out := make([]byte, n)
	for i := range out {
		out[i] = from[rng.Intn(len(from))]
	}
	return string(out)
}

// Subtitles of videos that are not in the library, next to all the others: their
// sequels, other parts and videos with nearly the same title.
func TestSyntheticCorpus_MissingVideos(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewSource(3))
	scenes := synthLibrary(rng, 1500)
	var kept, missing []SceneRef
	for i, s := range scenes {
		if i%5 == 0 {
			missing = append(missing, s)
		} else {
			kept = append(kept, s)
		}
	}
	ix := NewIndex(kept, IndexOptions{Vocab: synthVocab()})
	cases, wrong := synthCases(rng, missing), 0
	var mu sync.Mutex
	inParallel(len(cases), func(i int) {
		c := cases[i]
		m := ix.Match(c.sub, MatchOptions{})
		if m.Verdict != Confirmed {
			return
		}
		best := m.Best()
		if _, conflict := nameNumbers(c.sub.Stem).compare(nameNumbers(best.Scene.Stem)); conflict != "" {
			t.Errorf("%q confirmed as %q, another of its series", c.sub.Stem, best.Scene.Stem)
		}
		// The generator can write one title twice; those are the same video here.
		if best.NameSim < 1 {
			mu.Lock()
			wrong++
			mu.Unlock()
			t.Logf("%s: %q is not in the library, confirmed as %q %v", c.kind, c.sub.Stem, best.Scene.Stem, best.Reasons)
		}
	})
	// Most words of a title and the same length by chance: see docs/design.md.
	t.Logf("%d of %d confirmed onto another video", wrong, len(cases))
	if wrong > len(cases)/100 {
		t.Error("more than one in a hundred")
	}
}

func synthVocab() *Vocab {
	return NewVocab(append(append([]string{}, synthPeople...), synthStudios...))
}

func TestSyntheticCorpus(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewSource(1))
	scenes := synthLibrary(rng, 400)
	cases := synthCases(rng, scenes)
	full := NewIndex(scenes, IndexOptions{Vocab: synthVocab()})
	total, confirmed := map[string]int{}, map[string]int{}
	wrong := 0
	var mu sync.Mutex
	report := func(kind string, c synthCase, m Match) {
		if wrong++; wrong <= 15 {
			t.Logf("%s: %q (scene %q) %s as %q %v", kind, c.sub.Stem, c.want, m.Verdict, m.Best().Scene.Stem, m.Best().Reasons)
		}
	}
	inParallel(len(cases), func(i int) {
		c := cases[i]
		m := full.Match(c.sub, MatchOptions{})
		mu.Lock()
		defer mu.Unlock()
		total[c.kind]++
		if m.Verdict == Confirmed || m.Verdict == Likely {
			// The same words and length in two scenes cannot be told apart.
			if m.Best().Scene.ID != c.want {
				report(c.kind, c, m)
			} else if m.Verdict == Confirmed {
				confirmed[c.kind]++
			}
		}
		// The same subtitle where its video is missing but a sibling of equal
		// length is there: nothing may be confirmed.
		if i%7 == 0 {
			decoy := scenes[(i*31+8)%len(scenes)]
			if decoy.ID == c.want {
				return
			}
			sub := c.sub
			sub.Runtime = decoy.Duration - 5*time.Second
			if m := NewIndex([]SceneRef{decoy}, IndexOptions{Vocab: synthVocab()}).Match(sub, MatchOptions{}); m.Verdict == Confirmed {
				report("missing video, "+c.kind, c, m)
			}
		}
	})
	// Titles drawn from few words collide now and then.
	if wrong > len(cases)/1000 {
		t.Errorf("%d wrong matches in all", wrong)
	}
	for kind, n := range total {
		share := float64(confirmed[kind]) / float64(n)
		t.Logf("%-20s %3.0f%% confirmed", kind, share*100)
		if want, ok := synthShares[kind]; !ok && share < 0.9 || share < want {
			t.Errorf("%s: only %.0f%% confirmed", kind, share*100)
		}
	}
}

func TestMatch_Properties(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewSource(2))
	scenes := synthLibrary(rng, 80)
	cases := synthCases(rng, scenes)
	ix := NewIndex(scenes, IndexOptions{Vocab: synthVocab()})
	shuffled := append([]SceneRef{}, scenes...)
	rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
	other := NewIndex(shuffled, IndexOptions{Vocab: synthVocab()})
	inParallel(len(cases), func(i int) {
		c := cases[i]
		m := ix.Match(c.sub, MatchOptions{})
		if again := ix.Match(c.sub, MatchOptions{}); !reflect.DeepEqual(m, again) {
			t.Errorf("%q: two runs differ", c.sub.Stem)
		}
		if one := ix.Match(c.sub, MatchOptions{Candidates: 1}); one.Verdict != m.Verdict {
			t.Errorf("%q: %s with one candidate, %s with five", c.sub.Stem, one.Verdict, m.Verdict)
		}
		if o := other.Match(c.sub, MatchOptions{}); o.Verdict != m.Verdict {
			t.Errorf("%q: %s, but %s with the library in another order", c.sub.Stem, m.Verdict, o.Verdict)
		}
		if m.Verdict == Confirmed && i%5 == 0 {
			twin := m.Best().Scene
			twin.ID = "twin"
			if d := NewIndex([]SceneRef{m.Best().Scene, twin}, IndexOptions{Vocab: synthVocab()}).Match(c.sub, MatchOptions{}); d.Verdict == Confirmed {
				t.Errorf("%q: confirmed although two scenes are the same", c.sub.Stem)
			}
		}
	})
}

// inParallel also proves, under the race detector, that one Index may serve
// several goroutines.
func inParallel(n int, do func(i int)) {
	var wg sync.WaitGroup
	next := make(chan int)
	for range min(4, runtime.GOMAXPROCS(0)) {
		wg.Go(func() {
			for i := range next {
				do(i)
			}
		})
	}
	for i := range n {
		next <- i
	}
	close(next)
	wg.Wait()
}
