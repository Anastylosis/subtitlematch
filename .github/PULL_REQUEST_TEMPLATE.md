## What

<!-- One or two sentences: what does this change do? -->

## Why

<!-- The problem it solves or the behavior it fixes. Link issues. -->

## Checklist

- [ ] `go test ./...` passes with no network
- [ ] `golangci-lint run` clean
- [ ] A matching change has a test with invented names, for the pair that should match and one that should not
- [ ] `KeyVersion` raised if stored tokens or codes change
- [ ] Docs updated if the surface changed (README, docs/)
