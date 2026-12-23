# Upgrading to v0.4

## Code

| v0.3 | v0.4 |
|---|---|
| `NewIndex(scenes, vocab)` | `NewIndex(scenes, IndexOptions{Vocab: vocab})` |
| `ix.Match(sub, 5)` | `ix.Match(sub, MatchOptions{})`, or `MatchOptions{Candidates: 3}` |
| `c.Reasons` as strings | `c.Explain()` |
| looking for a text in `c.Reasons` | `c.Has(ReasonDateMismatch)` |
| `d, ok := Runtime(r)` | `d, err := Runtime(r)`; `ErrNoCues` when there are none |
| `lang, conf, ok := DetectLanguage(r)` | `lang, conf, err := DetectLanguage(r)`; `ErrUnknownLanguage` |
| `for t := range Tokens(s)` over a map | `for _, t := range Tokens(s)`; the same for `Codes` |
| `F1`, `Overlap`, `StripNoise`, `Vocab.IsCreator`, `Vocab.Split` | gone; nothing used them outside this package |

Set `IndexOptions.Selected` when the scenes come from a search for the subtitle's
words, and `Subtitle.VideoLength` instead of `Runtime` when what you have is the length
of a video.

## Stored tokens and codes

`KeyVersion` is 3, because `Codes` now finds codes made of a date. Compute stored values
again when the version beside them differs.

## Verdicts

Some matches go from `Confirmed` to `Likely`: about 2 in 100 right ones on generated
names. The reasons say why: `ReasonCommonWords`, `ReasonExtraCode`, `ReasonWordDiffers`.
