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
| `SceneRef.HasCaption` | gone; it did nothing |
| `F1`, `Overlap`, `StripNoise`, `Vocab.IsCreator`, `Vocab.Split` | gone; nothing used them outside this package |

Set `IndexOptions.Selected`, and `Library` if you can, when the scenes come from a
search for the subtitle's words, and `Subtitle.VideoLength` instead of `Runtime` when
what you have is the length of a video.

## Stored tokens and codes

`KeyVersion` is 3: `Codes` finds codes made of a date, `Tokens` gives a name without
words as it is (`01`), and more language tags are left out. Compute stored values again
when the version beside them differs. `Keys` gives both for a whole scene.

## Verdicts

Some matches go from `Confirmed` to `Likely`: about 3 in 100 right ones on generated
names, 3 of 44 in a real report. The reasons say why: `ReasonCommonWords`,
`ReasonExtraCode`, `ReasonExtraWord`, `ReasonWordDiffers`. Give the index a `Vocab`:
without one, a performer's handle in the subtitle's name is a word the video lacks.

## Languages

`DetectLanguage` reports 18 more languages: ar, bg, cs, da, el, fa, fi, he, hu, id, no, pl,
ro, sk, sv, th, tr and vi. A caller with a list of its own has to add them.
