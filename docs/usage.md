# Usage

```go
import "github.com/Anastylosis/subtitlematch"
```

The package name matches the module. It is deliberately explicit — this sits
beside several Go libraries that parse and retime subtitle *files*, and the
distinguishing job here is deciding which video a subtitle belongs to.

Most callers alias it, which is normal Go and costs one line:

```go
import subs "github.com/Anastylosis/subtitlematch"
```

## Shape of the API

The package is pure: it never touches a media manager, a database or a
filesystem. Callers supply the library listing and act on the verdict.

```
[]SceneRef ──NewIndex──▶ *Index ──Match(Subtitle)──▶ Match{Verdict, Candidates}
```

## Building the index

Preprocess the library once, then match many subtitles against it.

```go
index := subs.NewIndex(scenes, subs.IndexOptions{
    Vocab: subs.NewVocab(performerAndStudioNames),
})
```

- **`Vocab`** may be left out, in which case every token counts as content. Matching
  still works — it just loses the ability to tell "same creator" from "same
  scene". See [design.md](design.md) for why that distinction matters.
- **`Selected`** says that the scenes were already picked for this subtitle, for
  example by a database query for its words. How common a word is among them then
  means nothing, and is not used. Give the whole library when you can, or its counts:
- **`Library`** has the size of the library and in how many of its scenes each of the
  subtitle's `Tokens` occurs. A query over the stored tokens gives both. Count only
  scenes that have a name, and no word less than a tenth of them if it has more: a
  count that stops early makes a common word look rare.

Scenes are described by `SceneRef`: the stem, title, studio, performers and
duration your backend already knows.

## Describing a subtitle

```go
sub := subs.Subtitle{
    Path:    p,
    Stem:    stem,                  // basename without extension
    Runtime: runtime,               // last cue; zero when unknown
    Lang:    lang,                  // Match ignores it, Conflicts does not
    Size:    size,                  // for the caller; the matcher ignores it
    Dirs:    dirs,                  // folders between scan root and file
    Date:    date,                  // YYYY-MM-DD, optional
}
```

These fields carry more weight than they look:

- **`Runtime`** separates videos whose names cannot. Populate it via `subs.Runtime(r)`, which
  reads the last cue time from an SRT, VTT or ASS stream.
- **`VideoLength`** replaces `Runtime` when you know how long the video is that the
  subtitle was made for. It has to agree more closely: a transcript may stop early,
  a video does not.
- **`Dirs`** contributes creator evidence only, unless the file is named after its
  language alone (`Subs/English.srt`). People file subtitles under a
  performer or studio folder, which names the creator even when the filename
  does not. A folder counts only when it is the whole name.
- **`Date`** is a second discriminator alongside runtime: same title, same
  performers and a runtime within seconds recur across a studio's catalog, and
  the scene date is what tells those apart. Set it when you have one from
  metadata — a media manager, a fingerprint database. When empty, the matcher
  falls back to a YYYY-MM-DD parsed out of `Stem`, which only ever fires for
  the one dated-filename convention this package was originally built against;
  most libraries carry no date in their filenames at all, so callers with a
  metadata date should set the field rather than lean on that fallback. See
  [design.md](design.md) for the tolerance and the verdict cap on disagreement.

## Matching

```go
m := index.Match(sub, subs.MatchOptions{}) // up to 5 ranked candidates

switch m.Verdict {
case subs.Confirmed:
    apply(m.Best())
case subs.Likely:
    apply(m.Best())          // or queue for review
case subs.Ambiguous:
    review(m.Candidates)     // do not guess
case subs.Unmatched:
    skip()
}
```

**Handle `Ambiguous` explicitly.** It exists so you can decline to act — moving
a subtitle onto the wrong video is worse than leaving it alone. Treating it as
"no" is safe; treating it as "yes" is not.

`Match.Best()` returns the top candidate or `nil`. Each `Candidate` carries
`Score`, `Delta` (scene duration minus subtitle runtime), `NameSim` and
`Reasons`.

A `Reason` has a `Kind` to act on and a `Text` for people, which may change between
versions. `Candidate.Explain()` gives only the texts, and `Candidate.Has(kinds...)`
asks for a kind:

```go
if m.Best().Has(subs.ReasonDateMismatch) {
    // same name, another day
}
```

## Helpers

| function | purpose |
|---|---|
| `Runtime(r)` | last cue time from an SRT, VTT or ASS stream; `ErrNoCues` when it has none, another error when it cannot be read to its end |
| `RuntimeFit(sub, scene)` | agreement score and delta for two durations |
| `DetectLanguage(r)` | ISO-639-1 code from subtitle text, in UTF-8, UTF-16 or an older encoding; `ErrUnknownLanguage` when none fits, or two about equally. The confidence is how far the next best language is behind. Knows ar, bg, cs, da, de, el, en, es, fa, fi, fr, he, hu, id, it, ja, ko, nl, no, pl, pt, ro, ru, sk, sv, th, tr, uk, vi and zh |
| `Tokens(s)`, `Codes(s)` | normalised words and studio/JAV codes, sorted; only the first 4 KiB of `s` are read |
| `Keys(scene)` | the tokens and codes that lead to a scene |
| `Conflicts(matches)` | videos that several subtitles of one language claim, and whether those can be transcripts of one video |
| `SplitLang(stem)` | the stem without its language part, and the language: `clip.pt-BR.forced` gives `clip` and `pt` |
| `HMS(d)` | duration as `H:MM:SS`, for reports |

## Storing tokens and codes

The output of `Keys` can be stored, to find candidates with a database index before
matching. Look a subtitle up by the `Keys` of a `SceneRef` with its names. `Tokens` and
`Codes` do the same for a single name. The output changes when the rules for names do.
`KeyVersion` changes with it: keep the value beside the stored keys, and compute
them again when it differs.

An `Index` may be used by several goroutines at once.

## Regression corpus

The synthetic corpus runs with every `go test`; see [testing.md](testing.md).

`corpus_test.go`'s `TestCorpusReplay` replays a match report generated
against a real library and pins the verdicts to a golden file, so a scoring
change that quietly reshuffles thousands of real matches shows up as a diff.
Neither the report nor the golden file is committed — regenerate your own
from a live library:

```sh
custodian captions scan --dir <loose subs> --json report.json
SUBS_CORPUS=report.json go test -run TestCorpusReplay -update ./...
```

That writes `report.json.golden.json` beside the report. From then on, point
`SUBS_CORPUS` at `report.json` (no `-update`) to check the ported scorer
against it. The `.json` extension selects Custodian's `subs scan --json`
shape, which is the only report format carrying scene dates — an older,
Markdown-styled human report this replay used to target is still accepted
(same mechanism, `.md` extension) for corpora already captured in that
shape, but it predates the date signal entirely and can never exercise it.

## Who uses it

- **Custodian** matches against a local filesystem, then moves files into place.
- **MoanSubs** matches against a fingerprint database and serves the result over
  an API.

Neither is visible from this package, which is what lets them share it
unchanged.
