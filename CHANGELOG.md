# Changelog

Each release has an entry. The newest entry is first.

## Unreleased

## v0.1.0

Release v0.1.0 is the first release. The formats and the API are not stable before 1.0. The [release notes](docs/releases/v0.1.0.md) give the content, the limits and the security review of the release.

- The governance files and the project standard.
- The specification of the outcome graph, the probability table and the operation `check` (#3).
- The specification of the state, the probability of an outcome and the ranking rule (#4).
- The specification of the turn: the action check, the question, the unavailable steps and the suggestion rule (#5).
- The specification of the decision receipt, the digest, the replay and the operation `suggest` (#6).
- The conformance vectors, their runner and the check of the set (#7). The set has 482 vectors (#25).
- The Go core, which passes each conformance vector, and its command for the conformance runner (#8).
- The quickstart and the library desk example, which calls no model and downloads no package (#10).
- Limit 7 of R-14 in `SPEC.md`, with an example: a required outcome that is not a need of the outcome of its step gets no gain through that step, and the list can be empty. The change is text only. It changes no result and no vector (#11).
- The security boundary of the released code in `SECURITY.md`, and the security review of the release candidate (#11).
