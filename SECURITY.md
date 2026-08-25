# Security Policy

## Untrusted input

subtitlematch is a library, not a service: it holds no credentials, makes no
network calls, and touches no filesystem. The only input is filenames,
durations, and subtitle text the caller hands it — all of it treated as
untrusted, since it typically originates from scraped metadata or files a
user downloaded. Malformed input (garbage filenames, missing durations,
corrupt subtitle contents) must score as no match, never panic or otherwise
misbehave.

## Reporting a vulnerability

If you find a security issue, please open a GitHub issue or email the
maintainer directly. There is no bug bounty program.
