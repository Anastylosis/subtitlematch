# Changelog

What changed in each release of subtitlematch, newest first. Breaking changes
come with before/after code in the upgrade notes where the repo has them;
how this file is kept is in [CONTRIBUTING.md](CONTRIBUTING.md#cutting-a-release).

## v0.4.1 (2026-12-30) — fewer wrong confirmations, and MIT

The API is the same, and so are `Tokens`, `Codes` and `Keys`: nothing stored needs a reindex.

**No longer `Confirmed`**, but `Likely` at best:

- Names that differ only in `Ⅱ` and `Ⅲ`, or `①` and `②`. They counted as one filename and
  were confirmed without a runtime
- One shared code with another scene or part beside it: `QZX-123 Scene 1` and `QZX-123 Scene 2`
- Different numbers in different places (`05 Quiet Harbor`, `Quiet Harbor 06`), Roman ones
  in the middle of a name, `Part A` and `Side A` at its start, `p1` and `p2`, and digits of
  other scripts
- A number that only the filename has, when the title fits as well
- `qzxu1234` and `qzxu1235`
- Names that end in two different ids or copy numbers: `[aB3dE5gH7jK]`, `(2)`. Two
  downloads of one video are `Likely` now too
- `Full Video` and `Season 01 Episode 02` without a runtime: they say no more than `01`

**Fixed**

- In a library with common words, one subtitle could be `Confirmed` in one run and `Likely`
  in the next
- `Conflicts` sets `Different` for two dates, so that a daily show keeps both subtitles
- `Runtime` and `DetectLanguage` read a UTF-16 file with a stray byte at its end

The license is MIT. Releases up to v0.4.0 stay under the GPL.

## v0.4.0 (2026-12-23) — typed reasons, and common words no longer confirm

The API changes: see [upgrading to v0.4](docs/upgrading-to-v0.4.md).

- **Fewer wrong `Confirmed`.** Sharing only words that many videos of the library share,
  a code or a word that only the subtitle has, or a repeated word in the place of
  another, is `Likely` at best. So is `Part 3` for `S01E03`. Names that differ only in
  their date, a long number or `session12` are `Likely` at best, and `Ambiguous` when
  there is no title beside it (`DSC_0012`)
- Dates such as `20230523` and `23.05.2023`, `2 of 3`, and code halves such as `QZX-123-B`
- **Languages.** `DetectLanguage` called Romanian and Catalan Spanish, Belarusian Russian,
  and often Danish German. It now knows 30 languages, answers "unknown" for their
  neighbours and for files with little but exclamations, and reads files in older
  encodings and UTF-16 without a mark
- `IndexOptions.Library`, for callers that match against a part of a library
- `Keys` gives the tokens and codes a scene is filed under. A name without words, such
  as `01`, is its own token
- `Subtitle.VideoLength`, for callers that know the length of the subtitle's video
- Codes made of a date: `010123-001`, `010123_01`
- A performer with a name of one word counts as evidence, and a creator called like an
  ordinary word no longer takes that word out of other titles
- `Reason` has a `Kind`; `Candidate.Has` and `Candidate.Explain`
- `NewIndex` and `Match` take options; `Runtime` and `DetectLanguage` return errors;
  `Tokens` and `Codes` return sorted slices
- `KeyVersion` is 3: compute stored tokens and codes again
- Removed: `SceneRef.HasCaption`, `F1`, `Overlap`, `StripNoise`, `Vocab.IsCreator`, `Vocab.Split`

## v0.3.0 (2026-12-23) — safer verdicts, names in any script, episode numbers

Read [docs/upgrading-to-v0.3.md](docs/upgrading-to-v0.3.md) first if you store the
output of `Tokens` or `Codes`: both give other values now.

- **Verdicts.** The number of candidates asked for no longer changes the verdict,
  and equal input always gives the same answer
- Another part, episode, volume or half of a code is never confirmed, however it is
  written: `Part 2`, `S01E05`, `1x05`, `E05`, `III`, `05 - Title`, `QZX-123B`
- A missing video is no longer confirmed as a scene with a shorter title when others
  of its series are in the library
- A title with one word swapped for another (`Morning`, `Evening`) is `Likely` at best
- `Film/Subs/English.srt` is matched by the name of its folder
- `Confirmed` and `Likely` need more agreement; an exact name with another runtime,
  or one that says little such as `01`, is not enough for `Confirmed`
- A subtitle that covers at least half of the video and ends early can be `Likely`
- **Names.** Japanese, Chinese, Cyrillic and other scripts are compared. Accents
  are folded
- Only text shaped like a code counts as one, no longer `Season 02` or `Day 12`
- Ordinary last words of eight letters are not taken for a random id, `.Com` at the
  start of a word not for a domain, and `-chi` not for a language
- A performer's name written in the filename does not count as title words
- Release tags, bracketed download ids and more language tags are left out
- **Runtime.** WebVTT without hours, UTF-16 files, old line endings; times in
  dialogue are ignored; windows follow the length of the video
- `Runtime` returns ok=false for a stream it cannot read to the end
- **Language.** Ukrainian is new; unsure answers are ok=false, so Polish or
  Norwegian is not called English
- **API.** `KeyVersion` tells callers when stored keys are out of date; `SplitLang`
  takes the language part off a stem; `Conflicts` finds subtitles that claim one
  video and says when they cannot be the same transcript
- Matching is about ten times faster in large libraries; very long names are cut
- New dependency: `golang.org/x/text`

## v0.2.0 (2026-08-19) — explicit scene date, date-mismatch penalty, JSON corpus replay

- Grant id-token so the shared workflow can start
- Add a release workflow
- Report coverage to Codecov
- Add badges and fix the stale README heading
- watch the shared workflow refs for a major bump
- Score an explicit scene date and penalise a contradicting one
- Replay JSON corpus reports with scene dates

## v0.1.0 (2026-08-07) — initial release

- Add GPL-3.0-only license
- Subtitle matcher extracted from Custodian and MoanSubs
