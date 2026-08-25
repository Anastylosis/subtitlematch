# Contributing

## Cutting a release

Releases are tagged `vMAJOR.MINOR.PATCH`. Pushing the tag runs
[`.github/workflows/release.yml`](.github/workflows/release.yml), which calls
the shared `go-release.yml` with `artifacts: false`.

```bash
git tag -a v0.3.0 -m "v0.3.0"
git push origin v0.3.0
```

There is no gate and no release asset: a Go module is consumed straight from
its git tag through the module proxy, so there is nothing to build or approve
— the release page exists for the changelog, generated from the tag's
annotation and the commits since the last one.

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
