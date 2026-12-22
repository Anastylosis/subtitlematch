# Testing

`go test ./...` needs no network and no files of your own.

| test | what it holds |
|---|---|
| `TestSyntheticCorpus` | A generated library of invented names, and subtitles derived from it in the ways real ones differ. No wrong scene may be `Confirmed` or `Likely`, no missing video `Confirmed`, and at least 90% of each kind must be `Confirmed`, except where a runtime is missing or too short. One wrong match in a thousand is allowed, since titles drawn from few words collide. |
| `TestSyntheticCorpus_MissingVideos` | A fifth of the library is taken out and its subtitles matched against the rest, with sequels and near titles in it. None may be `Confirmed` as another of its series, and at most one in a hundred as anything else. |
| `TestMatch_Properties` | The verdict is the same on every run, in any library order and for any number of candidates, and two identical scenes are never `Confirmed`. |
| `verdict_test.go` | One case per way a wrong pair used to be accepted. |
| `TestCorpusReplay` | A report from a real library, when `SUBS_CORPUS` names one. See [usage.md](usage.md#regression-corpus). |

After changing how names are read or scored, run the fuzz targets too:

```sh
go test -fuzz FuzzMatch -fuzztime 30s .
go test -fuzz FuzzSubtitleText -fuzztime 30s .
```

A new rule needs a case in the synthetic corpus or in `verdict_test.go`, with
invented names only.
