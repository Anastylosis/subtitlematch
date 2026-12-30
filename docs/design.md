# How the matcher decides

Every rule here was measured against real libraries rather than reasoned from
first principles. This document holds that evidence so the code can stay short.

## The problem

A media manager attaches a caption only when the file sits beside the video and
is named `<stem>.srt` or `<stem>.<lang>.srt`. Subtitles downloaded under a
scraper's original filename — or orphaned when the video moved — are never seen.

Reconnecting them is not string comparison. Real pairs:

```
StudioHandleXXX_Mommy-and-Son-Nesting-Season+(transcribed+on+25-Jul-2024).srt
  → 2023-05-23_Some.Performer-stepMommy.and.stepSon.Nesting.Season_1080p.mp4

thehousenextdoor2024 - The Reluctant Dog Sitter - Compressed.srt
  → The-Reluctant-Pet-Sitter-Part-1.mp4
```

## Scoring

Additive across independent signals, so two weak agreements can outweigh one
strong-looking name match:

| signal | contribution |
|---|---|
| studio / JAV code | +60 — near-decisive when present; +20 when it may be a word and a number; two different codes subtract 40 |
| exact stem match | +100 — already named after the video; only case, apostrophes, separators and a language part are ignored |
| | a name such as `01` or `video` scores the same but identifies nothing: it needs two words, a code or 12 letters and digits |
| title similarity | +0…70 (token F1); below 20% the scene is not considered |
| runtime agreement | +0…45; a contradiction subtracts 30, or nothing when the subtitle covers half of the video and only ends early |
| creator (handle in the name, or folder) | +20 |
| part, episode or trailing number | +10 when the same; a different one subtracts 40 |
| matching date (±2 days) | +25; a wider disagreement subtracts 40 |

## Runtime separates what names cannot

Two scenes can share a title, a performer and a studio. Their runtimes differ.

In one library the correct match landed within **a couple of seconds** while a
same-titled decoy was **23 minutes** away. No amount of filename similarity
separates those; runtime does it immediately.

The whole stream is scanned rather than just the tail, because cues are not
always stored chronologically and a trailing credit line can carry a timestamp
earlier than the true end.

How close is close depends on the length of the video, since 55 seconds are
nothing in a film and most of a short clip. `RuntimeFit` scores the time left
after the last cue:

| time left | score | read as |
|---|---|---|
| up to 20 s, or 5% of the video if shorter | 1 | agreement |
| up to 60 s, or 10% | 0.6 | agreement |
| up to 180 s, or 15% | 0.25 | neither; long credits look like this |
| more | 0 | contradiction |

No limit goes below 5 seconds. A subtitle may outlast the video by 20 seconds,
or 5% of a shorter one.

Ending early and running over are not the same. Many transcripts stop long before
the video does, so a subtitle that covers at least half of it can still be
`Likely` when the code or more than 80% of the name agrees. One that runs past
the end was made for something else.

A runtime that cannot be read to the end of the file is unknown rather than
short: a cut-off one could agree with the wrong, shorter video.

## Numbers in a series

"Quiet Harbor Part 1" and "Part 3" have the same words, often the same cast and
much the same length. Numbers are kept out of title similarity, where they would
be noise, and compared by kind instead: part, volume, chapter, season, episode,
disc, half of a code (`QZX-123A`, `QZX-123-B`), or a bare number closing the name, opening it
(`05 - Title`) or standing between dashes. A bare number is compared with an
episode or part when the other name has only that. A different number means
another video of the series, so the verdict is never better than `Ambiguous`.

A number on one side only is no contradiction. But `Title 2` next to a lone
`Title` is more often the missing sequel, so a subtitle numbered above one is
`Likely` at best when the video has no number.

Two numbers that have no such place are compared wherever they stand: `05 Quiet Harbor`
and `Quiet Harbor 06`, `QZX-123 Scene 1` and `QZX-123 Scene 2`. That is less certain, so it
means `Likely` at best, also with a shared code. Years and the digits of a code are left out.

A scene ruled out by its number or code still counts as a rival. When its name
fits better than the winner's, the library has the subtitle's series and not its
video, and the verdict is `Ambiguous`.

## Common words prove little

Two of three words and a runtime that happens to agree used to be enough. In a
library with hundreds of titles about a quiet harbor, some scene is bound to share
those two words. So the matcher works out how many scenes would share the same words
by accident, from how often each word occurs. Above two, the verdict is `Likely` at
best (`ReasonCommonWords`). An agreeing episode number makes an accident
ten times rarer, and so does a creator, unless much of the library is theirs. Names that agree in every
word are not doubted.

This needs the whole library, or its counts in `IndexOptions.Library`. Below 500 scenes,
or with `IndexOptions.Selected` alone, it is off. On 2,500 generated scenes, titles that differ by one word from the subtitle's
were wrongly confirmed 66 times in 191 when the runtime agreed as well. With this and
the rules for swapped and extra words below it is 7, 5 of them videos with the very same
name. It cost 54 of 1,940 right confirmations, which became `Likely`.

A code that only the subtitle has counts against a partly matching name in the same
way: `QZX-114 Velvet Orchard Compass` is probably not `Velvet Compass`.

## Date is a discriminator, not just a bonus

Studios title lazily: the same title, the same performers and a duration
within seconds of each other recur across a catalog, so name and runtime
agreement alone will eventually produce a false positive at scale. The scene
date is what breaks that tie when it is available.

`Subtitle.Date` (YYYY-MM-DD) is optional. Most libraries carry no date in
their filenames at all, and only `2023-05-23`, `20230523` and `23.05.2023` (with a day
above the 12th, or it could be the month) are read from one, so a caller with a date from anywhere else (a media
manager, a fingerprint database) should set the field explicitly rather than
rely on the filename fallback.

Agreement within **2 days** scores +25, unless both filenames have a date and they
differ: a daily show has another video for each, so that is a mismatch without the
penalty. Anything wider
scores **−40**, enough to outrank a runtime coincidence (+45 max) but not a
hard identification (a code at +60 or an exact filename at +100). The
tolerance exists because scrapers and studios routinely disagree by a day or
two on release date versus publish date — that is noise, not evidence.

A date disagreement is real evidence against a pairing, but not proof against
one: `decide()` caps a candidate carrying a date mismatch at `Likely`, never
`Confirmed`, even when every other signal (including an exact filename) would
otherwise confirm it outright. An unparseable or missing date on either side
is treated as absent, never as a mismatch — garbage input must not penalise a
candidate that simply lacks the evidence.

## What counts as a code

A shared code identifies a video without any agreement between the names, so a
false one is costly: `Travel Season 02` and `Cooking Season 02` share nothing but
`SEASON-2`. Letters and digits are judged by their shape:

| shape | example | treated as |
|---|---|---|
| a date and a number | `010123-001`, `010123_01` | code at the start of the name, elsewhere a possible one, since times and dates with a counter look the same; the separator is part of it, since studios that write the other one mean other videos |
| capitals and three or more digits | `QZX-123`, `QZX 123`, `QZX123C` | code |
| small letters, hyphen, three or more digits, at the start or after a space or bracket | `qzx-123` | code |
| capitals in a name that is all capitals, unless a hyphen joins them | `PAPER_HARBOR_120` | possible code |
| zero-padded to five | `qzx00123` | code |
| other letters with three or more digits, capitals with a year or two digits | `qzx123`, `Quiet-harbor-120`, `SUMMER-2024` | possible code |
| a common word, a month, a year, two digits after a word | `Day 12`, `25-Jul-2024`, `Night 2019` | no code |

A possible code is worth +20 and identifies nothing by itself. It becomes a code
when the other side writes it in a sure shape. A shared code whose two names
have next to no other word in common is `Likely` at best: two events can have one
number. Codes are read from the title and
the filename one at a time, never across the two.

The list of common words (`notCodes`) is short on purpose: a studio whose prefix
is on it loses its codes.

## How names become words

Case and accents are folded and separators dropped, so `Señora` and `senora` are
one word. A closing `s` goes in most words, because `Mommy's`, `Mommys` and
`Mommy-s` are all written for the same title. Release tags, resolutions and what
download tools and transcribers add are not words of the title. Two different
films from one release group share plenty of those.

Japanese, Chinese and Thai put no spaces between words, so these scripts give
overlapping pairs of characters: `夏の海` becomes `夏の` and `の海`. A creator name
in such a script is not recognised as a handle.

Numbers that are compared as such leave the title together with their word, so
`S02E05` and `Season 02 Episode 05` do not make one title look like two.

An id that a download tool adds at the end is taken off, and so is the `(1)` of a copy.
The rule for ids also takes some words, such as `stepAunt`. So two names that both end in one,
and not the same, are `Likely` at best.

A language part is one of a fixed list. Most of them are also words, so only the
sure ones may follow a hyphen: `Tai-Chi` is not `Tai` in Chinese. `SplitLang` is
the same code for callers.

An 8-character ending such as `-hwAFtAGB` is an id some downloaders add. Ordinary
words have 8 letters too, so it goes only when its capitals or digits are mixed
the way no word has them.

## Title and filename are scored separately

They are deliberately **not** merged. Libraries carry the identifying
information in one place or the other, not both:

- In a measured **61k-scene** library, **52% of scenes had no title at all** and
  relied entirely on a structured filename.
- A Stash-Box tagged library is the reverse: good titles beside filenames like
  `1080p.wmv`.

Merging them means a junk filename dilutes a good title, and a long filename
drags similarity down through sheer token count. Taking the better of the two
lets each convention work on its own terms.

## The creator vocabulary

Names of performers and studios are built into a vocabulary from the library
itself, replacing a hand-maintained handle list that could only grow. It also
keeps personal names out of committed source.

**Creator words are not discarded.** Some aliases are ordinary words — for
example *Molly* or *Vanity* — and dropping them would destroy
genuine title words like "Molly Catches Her Step-Son". Instead every name splits
into two token sets. For a subtitle any known creator counts, for a scene its own:

| set | meaning | use |
|---|---|---|
| content | what the scene is called | title similarity |
| creator | who made or appears in it | a separate, bounded signal |

A name written out in words (`River Stone - Taxi Garden`) is taken out of the
title for the scenes of that creator only, and only when all of it is there.

That split stops a creator handle inflating similarity between two unrelated
clips by the same creator, without throwing the information away.

### Names that are also words

A handle can be a word: `Sun Shine` gives "sunshine". When several other creators have
it in their scenes, more often than the creator does, it stays a title word in that
library. Scenes of one other creator are not enough: then it is an alias. The other way round, a name of one word (`Molly`) counts as creator
evidence when at least three scenes have it and the library hardly uses it as anything
else.

### Only squashed handles, never individual words

The vocabulary holds whole names with separators removed — `riverstone`,
`thehousenextdoor` — as scrapers write them.

This restriction was found the hard way. Taking every word from every alias in a
real **4,298-performer** library produced **~9,500 creator words**, which swept
up ordinary vocabulary — *sinful*, *aunt*, *slut* all appear in someone's alias
list — and gutted the content tokens title matching depends on. Measured against
the live library, it pushed a correct candidate (runtime +1s) **out of the top
three entirely**.

Squashed handles are what actually needed suppressing, and they are inherently
distinctive, so they carry the benefit without the collateral damage.

### Length thresholds

A multi-word name is distinctive once it is long enough; a single-word one has
to be longer still, or a short common word (*molly*, *vanity*) captures every
token starting with it.

| name | minimum squashed length |
|---|---|
| multi-word | 6 |
| single word | 8 |

Scrapers concatenate handles and bolt suffixes on (`riverstonexxx`,
`thehousenextdoor2024`), so a token also counts as a creator when it *starts*
with a known handle. Only prefixes match, so a handle cannot match mid-word.

## Folder names

People file subtitles under a performer or studio folder, which names the
creator even when the filename does not. Those folder names contribute
**creator evidence only, never title evidence** — otherwise a directory name
would inflate title similarity for everything inside it. The folder must be the
whole name of the scene's studio or a performer: by single words, a language
folder called "English" would point at every studio with that word in its name.

One layout turns this round. In `Quiet.Harbor.2019/Subs/English.srt` the file is
named after nothing but its language, so the nearest folder that is not a generic
one stands in for the name. It has to be specific, and the match is `Likely` at best
without a runtime that agrees. A folder such as `Season 1` ends the search, since
the one above it holds many videos.

## Cost control

Tokens appearing in more scenes than `tokenDFCap` (4000) are ignored during
lookup. Words like *mom* carry no discriminating power in a library where
thousands of titles contain them, and scanning their postings dominates the
cost.

## Verdicts

| verdict | meaning |
|---|---|
| `Confirmed` | the evidence identifies one video, nothing contradicts it, no rival comes close |
| `Likely` | good evidence, weaker on one axis |
| `Ambiguous` | several candidates too close to separate safely |
| `Unmatched` | nothing credible in the library |

`Ambiguous` is load-bearing. It exists so a caller can decline to act rather
than guess — moving a subtitle onto the wrong video is worse than leaving it
where it is. A boolean API would have forced a coin flip.

They are decided in this order, on the full ranking whatever number of
candidates the caller asked for:

1. best score under 25: `Unmatched`
2. a lead of less than 15 over the runner-up, a different series number, or a
   rival whose name fits better (see above): `Ambiguous`
3. runtime contradicts: `Likely` when the file has the video's exact name, or
   when it only ends early and the code or 80% of the name agrees; otherwise
   `Ambiguous`
4. the exact name: `Confirmed`
5. no code and name similarity of 50% or less, or a score under 45: `Ambiguous`
6. runtime known but neither agreeing nor contradicting, or no code and name
   similarity under 60%: `Likely`
   So is a short exact name such as `video` without a runtime that agrees
7. score of 90 with a lead of 20, or 60 with an agreeing runtime: `Confirmed`
8. anything else: `Likely`

A date that disagrees turns `Confirmed` into `Likely`. So do a number that only
the subtitle has and a shared code between two unlike titles.

A word swapped for another in the same place holds a match back too, unless a code or
the exact name agrees. The date is not enough: a studio can publish two videos on one
day. `Quiet Harbor Morning` shares two words of three
with `Quiet Harbor Evening`, and episodes of a show often have one length. The names
are laid side by side in order. A word that only the subtitle has counts too
(`Tai-Chi` is not `Tai`): its own video may be missing. Spelling variants, creator handles, and what
people and tools add (`[Site]` in front, `full video`, `English`, `HQ` behind the title)
do not count. `French Harbor` is a title, `Harbor French` a language. A year counts
against another year only, when the two agree on a number. A changed
letter is a variant only when it is not the first and the library does not have both
words. Numbers inside a title are compared the same way, and a performer's name
that is part of the title counts as a word: `Molly's First Lesson` is not
`Emma's First Lesson`. Looking only at which words each side lacks was tried first and
turned ten of 44 right matches of a real library into `Likely`, all of them over a
handle in front of the title.

A date or number that disagrees when the names share one word at most
(`Riverstone_2023_05_23`, `DSC_0012`) leaves nothing to go by: `Ambiguous`.

`Part 3` and `S01E03` are not the same number.

### What this does not catch

A lone `Quiet Harbor Evening` for a subtitle called `Quiet Harbor`, when both have the
same length by chance. People shorten names all the time: holding these back as well
turned ten of 44 right matches of a real library into `Likely`.

## Language

A media manager takes the language from the filename, so a wrong one is worse than
none. Scripts settle most of it, and letters that only some languages have the rest
(`ї`, `ъ`, `پ`). For the Latin script the share of each language's 120
most frequent words is compared. They were counted in half of the sentences of
[Tatoeba](https://tatoeba.org) and tried on the other half. Of 300 samples per
language with 60 lines each, all came out right or unknown, and 99% or
more right, Indonesian 94% since Malay is so close; with 12 lines 92%, Danish 82% and
Indonesian 71%.

Exclamations are left out, because "Oh. Oh. No. Oh." is no English, and a word that is
said again and again counts less each time. At least two different words have to be
from no other list. When another language has half as many words of its own in it, the
text is in two languages, and unknown. A few foreign lines in an English film leave it
English. Half and half with English came out unknown in most samples, but languages with many
word endings were still called English: Slovak in about half, Czech, Hungarian, Finnish,
Polish and Turkish in 10 to 40 of 100.

Languages it does not report, such as Catalan, Croatian or Estonian, have lists too.
Without them Catalan passed for Spanish and Afrikaans for Dutch.

Files that are not UTF-8 are read with each of the older encodings that fit. The right
one gives a text made of its script's frequent letters, a wrong one of rare letters, of
boxes, or of words that change script in the middle.
Shift-JIS, EUC-JP, GBK, Big5, EUC-KR, KOI8, ISO 8859-5 and
the code pages 866, 874, 1250 to 1256 and 1258 are known.
