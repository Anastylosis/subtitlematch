# Upgrading to v0.3

Everything that compiled against v0.2 still compiles. Results change.

- **Stored keys must be computed again.** `Tokens` and `Codes` return other
  values for many names. `KeyVersion` is now 2; keep it beside stored keys.
- **Fewer matches are `Confirmed`.** Two files with the same name, another part or
  episode, a different code, and a runtime that disagrees with an exact filename
  no longer are. `Likely` now needs a code or more than half the name.
- **`Runtime` returns ok=false for a stream it cannot read to the end**, where it
  used to return the last time it saw.
- **`DetectLanguage` returns ok=false when unsure**, and can return `uk`.
- **`RuntimeFit` is stricter for short videos.** How far a subtitle may outlast
  the video has not changed.
- `Reasons` has new texts: `possible code`, `different code`, `different ...
  number`, `same number`.
- There is one dependency now, `golang.org/x/text`.
