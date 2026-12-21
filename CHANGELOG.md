# Changelog

What changed in each release of subtitlematch, newest first. Breaking changes
come with before/after code in the upgrade notes where the repo has them;
how this file is kept is in [CONTRIBUTING.md](CONTRIBUTING.md#cutting-a-release).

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
