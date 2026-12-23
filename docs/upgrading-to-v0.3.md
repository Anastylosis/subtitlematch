# Upgrading to v0.3

Everything that compiled against v0.2 still compiles. Results change.

- **Stored keys must be computed again.** `Tokens` and `Codes` return other
  values for many names. `KeyVersion` is now 2; keep it beside stored keys.
- **Fewer matches are `Confirmed`.** Two files with the same name, another part or
  episode, a different code, and a runtime that disagrees with an exact filename
  no longer are. Neither are a sequel against a lone first part, and a name that
  says little (`01`, `video`) without a runtime that agrees. A number that only the
  subtitle has, a playlist's `03 - Title` included, makes it `Likely` at best. `Likely` now needs a
  code or more than half the name.
- **A subtitle named only after its language** (`Film/Subs/English.srt`) takes the
  name of its folder from `Subtitle.Dirs`.
- **A subtitle that ends early can be `Likely`** when it covers half of the video
  and the name or code agrees.
- **An exact name matches in any script**, and with a language part the library
  did not know before (`.pl`, `.pt-BR.forced`). `Title en`, with a space, is not a
  language part any more, and neither is a word such as `Tai-Chi` ends in.
- **A date in the scene's filename counts** when `SceneRef.Date` is empty, so a
  match can now be held back by it.
- **`Runtime` returns ok=false for a stream it cannot read to the end**, where it
  used to return the last time it saw.
- **`DetectLanguage` returns ok=false when unsure**, and can return `uk`.
- **`RuntimeFit` is stricter for short videos**, also for how far a subtitle may
  outlast them. A caller that refuses a subtitle on its result refuses more now.
- `Reasons` has new texts: `possible code`, `different code`, `different ...
  number`, `same number`, `number not in the video's name`, `same short name`,
  `other words`, `named by its folder`.
- `Conflicts` is new. Before keeping one of several subtitles for a video, look at
  `Different`: the others may belong to parts that are missing.
- `SplitLang` is new: the base name and language of a subtitle's stem.
- There is one dependency now, `golang.org/x/text`.
