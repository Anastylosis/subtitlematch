# Contributing

## Cutting a release

Releases are tagged `vMAJOR.MINOR.PATCH`. Pushing the tag runs
[`.github/workflows/release.yml`](.github/workflows/release.yml), which calls
the shared `go-release.yml` with `artifacts: false`. The run waits for an approval in
the `release` environment before it publishes the release page. The tag is public
before that: a Go module is consumed straight from its git tag through the module
proxy. A published version cannot be withdrawn; the fix for a bad one is a new patch
release.

### Release notes: CHANGELOG.md

The release notes are written by hand, once per release, in `CHANGELOG.md`;
nobody writes them per commit, contributors included. The tag carries the same
text, and the release workflow refuses a tag that has no section there.

1. Draft from the commits since the last release:

   ```sh
   git log --reverse --format='- %s' "$(git describe --tags --abbrev=0)"..HEAD
   ```

2. Add `## vX.Y.Z (YYYY-MM-DD) — a few words` at the top of `CHANGELOG.md`
   and say what changed for someone using the library: new, fixed, changed,
   and breaking (with the upgrade notes, where the repo has them). Leave out
   what only touches tests, CI or docs. Commit it: `changelog for vX.Y.Z`.
3. Tag with that section as the message, signed, and push the tag:

   ```sh
   v=vX.Y.Z
   { echo "$v"; echo; awk -v h="## $v " 'index($0, h) == 1 {f = 1; next} /^## v/ {f = 0} f' CHANGELOG.md; } |
       git tag -s "$v" -F -
   git push origin "$v"
   ```

## Tests

`go test ./...` must pass with **no outbound network** — nothing in this
module ever makes one, and CI enforces it with `offline-isolation`.

`TestCorpusReplay` is the exception: it replays a match report generated
against a real subtitle library and diffs the verdicts against a golden file,
so a scoring change that quietly reshuffles real matches shows up as a diff.
The corpus itself is never committed — the filenames are live library data —
so the test skips unless you point it at one:

```sh
SUBS_CORPUS=/path/to/report.json go test ./...
```
