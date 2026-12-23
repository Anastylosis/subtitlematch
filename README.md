# subtitlematch

[![CI](https://github.com/Anastylosis/subtitlematch/actions/workflows/ci.yml/badge.svg)](https://github.com/Anastylosis/subtitlematch/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/Anastylosis/subtitlematch/branch/master/graph/badge.svg)](https://codecov.io/gh/Anastylosis/subtitlematch)
[![Go Reference](https://pkg.go.dev/badge/github.com/Anastylosis/subtitlematch.svg)](https://pkg.go.dev/github.com/Anastylosis/subtitlematch)
[![Go Report Card](https://goreportcard.com/badge/github.com/Anastylosis/subtitlematch)](https://goreportcard.com/report/github.com/Anastylosis/subtitlematch)

Matches loose subtitle files to the videos they belong to, when the two names
share almost nothing.

```
StudioHandleXXX_Mommy-and-Son-Nesting-Season+(transcribed+on+25-Jul-2024).srt
  → 2023-05-23_Some.Performer-stepMommy.and.stepSon.Nesting.Season_1080p.mp4
```

Names alone cannot resolve that. The matcher combines studio/JAV codes,
normalised title tokens, and the subtitle's own runtime against
the scene duration.

## Install

```sh
go get github.com/Anastylosis/subtitlematch
```

It needs Go 1.26 or later.

## Quick start

```go
package main

import (
	"fmt"
	"time"

	// The package name is long; alias it and call sites stay readable.
	subs "github.com/Anastylosis/subtitlematch"
)

func main() {
	index := subs.NewIndex([]subs.SceneRef{
		{ID: "1", Stem: "2023-05-23_Jane.Example-Quiet.Harbour.Nights_1080p", Duration: 31*time.Minute + 4*time.Second},
		{ID: "2", Stem: "2023-06-02_Jane.Example-Winter.Garden.Party_1080p", Duration: 24 * time.Minute},
	}, subs.IndexOptions{Vocab: subs.NewVocab([]string{"Jane Example"})})

	m := index.Match(subs.Subtitle{
		Stem:    "JaneExample_Quiet-Harbour-Nights+(transcribed+on+25-Jul-2024)",
		Runtime: 30*time.Minute + 58*time.Second, // from subs.Runtime
	}, subs.MatchOptions{})

	fmt.Println(m.Verdict)
	if best := m.Best(); best != nil {
		fmt.Println(best.Scene.ID, best.Explain())
	}
}
```

It answers with a `Verdict`, not a boolean:

| verdict | meaning |
|---|---|
| `Confirmed` | the evidence identifies one video, nothing contradicts it, no rival comes close |
| `Likely` | good evidence, weaker on one axis |
| `Ambiguous` | too close to separate safely |
| `Unmatched` | nothing credible in the library |

`Ambiguous` is the point: a caller can decline to act rather than guess, because
moving a subtitle onto the wrong video is worse than leaving it alone.

## Scope

Nothing here touches a media manager, database or filesystem. The input is
filenames, durations and subtitle contents; the output is a verdict per
candidate pair. Callers supply the library listing and act on the result.

That is what lets a local-filesystem consumer and a fingerprint-database
consumer share it unchanged.

## Documentation

- [docs/usage.md](docs/usage.md) — the API, and which fields carry more weight
  than they look
- [pkg.go.dev](https://pkg.go.dev/github.com/Anastylosis/subtitlematch) — every function and type
- [docs/testing.md](docs/testing.md) — the tests, and what a new rule needs
- Upgrading: [to v0.4](docs/upgrading-to-v0.4.md), [to v0.3](docs/upgrading-to-v0.3.md)
- [docs/design.md](docs/design.md) — why it decides the way it does, and the
  measurements behind each rule
- [CHANGELOG.md](CHANGELOG.md) — what changed in each release
- [CONTRIBUTING.md](CONTRIBUTING.md) — cutting a release

## Status

Before 1.0: the Go API and the verdicts may still change between minor versions. The
changelog and the upgrade notes say how.

## License

MIT — see [LICENSE](LICENSE). Releases up to v0.4.0 were GPL-3.0-only.
