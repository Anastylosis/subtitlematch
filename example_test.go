package subtitlematch_test

import (
	"fmt"
	"log"
	"strings"
	"time"

	subs "github.com/Anastylosis/subtitlematch"
)

func Example() {
	index := subs.NewIndex([]subs.SceneRef{
		{ID: "1", Stem: "2023-05-23_Jane.Example-Quiet.Harbour.Nights_1080p", Duration: 31*time.Minute + 4*time.Second},
		{ID: "2", Stem: "2023-06-02_Jane.Example-Winter.Garden.Party_1080p", Duration: 24 * time.Minute},
	}, subs.IndexOptions{Vocab: subs.NewVocab([]string{"Jane Example"})})

	m := index.Match(subs.Subtitle{
		Stem:    "JaneExample_Quiet-Harbour-Nights+(transcribed+on+25-Jul-2024)",
		Runtime: 30*time.Minute + 58*time.Second,
	}, subs.MatchOptions{})

	switch m.Verdict {
	case subs.Confirmed, subs.Likely:
		fmt.Println(m.Verdict, m.Best().Scene.ID)
	case subs.Ambiguous:
		fmt.Println("for a person to decide")
	case subs.Unmatched:
		fmt.Println("not in the library")
	}
	// Output: CONFIRMED 1
}

func ExampleRuntime() {
	d, err := subs.Runtime(strings.NewReader("1\n00:00:01,000 --> 00:00:03,000\nHello.\n\n2\n00:30:55,000 --> 00:30:58,000\nBye.\n"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(subs.HMS(d))
	// Output: 0:30:58
}

func ExampleSplitLang() {
	fmt.Println(subs.SplitLang("clip.pt-BR.forced"))
	// Output: clip pt
}
