# Changelog

Each release has an entry. The newest entry is first.

## Unreleased

- A version record can name notes files with a role, a scenario file and a change map. `check-version` checks each one that the call has, and its result has the new member `absent`. The folder source returns these files. 56 vectors (#35).
- The change map `change-map/1` and the operation `migrate` for a state and for a step ID, with 88 vectors. The constitution has version 6 for the new format (#34).
- The notes file `notes/1` and the operation `check-notes`, with 84 vectors. The constitution has version 5 for the new format (#31).
- The page test of the device form waits for the result in real time. Before, it could fail with no fault in the page (#75).
- The work limit of `compare`: the number of scenarios times the sum of the squares of the two numbers of outcomes is 10,000,000 maximum (V-13). A call above it gets the new reason code `work-limit-exceeded`. A call that v0.2.0 accepted can get this refusal. The caller then gives fewer scenarios in each call (#52).
- The requirement map `tests/requirements.json`, its check in `conformance/check_set.py` and the target `make check-conformance` (#60).
- The warning `no-start` of `check` and of `compare`: an outcome whose steps can never start from a state with no met outcome, with 18 vectors. The lists, the receipts and the warnings of the other operations do not change (#58).
- The warning `required-not-need` of `check` and of `compare`: an outcome that a step requires and that is not a need of the outcome of that step (#26). The warning `shared-need-above`: an outcome above an outcome with the warning `shared-need`. Its entry has the new member `below` (#59). The two have 23 vectors. The lists, the receipts and the warnings of the other operations do not change.
- The form `duty` in the requirement map, for a part of a clause that another party must do (#60).
- The operation `explain`: the result of `rank`, with the reason for each step that is not in the list and the values of each outcome, with 30 vectors (#27).
- The vector `rank-requires-no-gain` for limit 7 of R-14. The conformance set has 578 vectors (#60).
- The version record `version/1`, the operation `check-version` and a reference source that reads a folder (#35).
- The observation record `observation/1`, the export record `export/1` and the operations `aggregate`, `add-aggregates`, `aggregate-view` and `check-export` (#36).
- 91 more vectors for the observation, aggregate and export operations. The conformance set has 712 vectors. The constitution has version 4 for the new formats (#36).

## v0.2.0

The [release notes](docs/releases/v0.2.0.md) give the content, the compatibility with v0.1.0, the limits and the security reviews of the release.

- The command `vazhi` and its Python caller in `bridge/`, with the call format `bridge/1` (#9).
- The device form in `bridge/device/`: a WebAssembly build of the core with a JavaScript caller and no network call (#38).
- The scenario file `scenarios/1` and the operation `compare`, with 29 vectors. The constitution has version 3 for the two new formats (#32).
- The member `focus` of a `rank` request, the member `focus_worth` of an outcome, the format `graph/2`, the rule version `2` and the receipt marker `receipt/2`, with 66 vectors. A receipt of the rule version `1` still passes `replay` (#46).
- The conformance set has 577 vectors.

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
