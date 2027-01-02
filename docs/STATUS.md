# Status

2027-01-02. The repository has the governance files, the project standard, the specification, its conformance vectors, the Go core, the bridge, the device form, a quickstart and one example. This page gives the state of release v0.2.0, the second release.

## Release

- The [release notes](releases/v0.2.0.md) give the content of release v0.2.0 and its compatibility with [v0.1.0](releases/v0.1.0.md). [CHANGELOG.md](../CHANGELOG.md) has an entry for each release.
- The formats and the API are not stable before 1.0. A later release can add a rule version and new file markers. The intent is to keep the replay of the rule versions `1` and `2`.
- The repository has two tag forms. The tag `v0.2.0` is the release of the repository: the specification, the vectors and the documents. The tag `core/v0.2.0` is the version of the Go module in `core/`, because the Go tools read the version of a module in a folder from a tag with the folder name before it.
- Each tag and each release needs a separate approval of the owner.

## Specification

[SPEC.md](../SPEC.md) has the status draft. It has the clauses for these parts:

- The results and the reason codes (`X`), the numbers and the IDs (`N`) and the file rules (`F`).
- The outcome graph (`G`) and the probability table (`T`).
- The operation `check`, the check order and the limits (`C`).
- The state (`S`), the probability of an outcome (`P`) and the ranking rule with the operation `rank` (`R`).
- The turn (`U`): the turn order and its owners, the operations `act` and `suggest`, the question, the unavailable steps, the suggestion policy and the suggestion rule.
- The decision receipt and the digest (`D`), and the operation `replay` (`Y`).
- The scenario file (`K`) and the operation `compare` for two versions (`V`).
- The version record and the operation `check-version` (`W`). This part is not in a release.
- The observation record, the export record and the operations `aggregate`, `add-aggregates`, `aggregate-view` and `check-export` (`O`). This part is not in a release.
- The notes file and the operation `check-notes` (`L`). This part is not in a release.
- The change map and the operation `migrate` (`M`). This part is not in a release, and it has no migration receipt.

The specification defines the rule versions `1` and `2`. Release v0.2.0 adds the rule version `2` ([issue 46](https://github.com/mohanraj00/vazhi/issues/46)):

- The graph format `graph/2` has the member `focus_worth`, and a `rank` request can have the member `focus`. They are the input for a goal of a user that stays over turns.
- `rank` writes a receipt with the marker `receipt/2`. A receipt of the rule version `1` still passes `replay`.
- A graph file with the marker `graph/1` stays valid, and a request with no member `focus` gives the same list as before.

## Conformance

[conformance/](../conformance/README.md) has 882 vectors and their runner. Release v0.2.0 has 577 of them. Each clause, each reason code and each warning code of `SPEC.md` has one vector or more. The [requirement map](../tests/requirements.json) gives a test, an exception or a duty of another party for each clause that the vectors do not show in full. Each refusal vector has a positive pair. Each expected result comes from the specification or from a calculation by hand.

The Go core passes each vector. `make check` runs the tests of the runner, the check of the set, the runner against the null implementation, the checks of the Go module and the runner against the core. CI runs `make check` in the `suite` job.

## Core

[core/](../core) is the Go module of the core. It uses only the Go standard library, and its `go.mod` file has no requirement.

- The package has the operations `check`, `act`, `rank`, `suggest`, `replay` and `compare`. Each operation gets the exact bytes of its inputs and returns one result.
- The calculation uses exact values: a numerator of any size with a power of ten.
- The command `vazhi-conform` reads one call as JSON and writes the result as JSON, for the conformance runner.
- A test of the module runs each vector against the package with no process.

## Bridge

[bridge/](../bridge/README.md) is new in release v0.2.0 ([issue 9](https://github.com/mohanraj00/vazhi/issues/9)). The release has the source, and no build of the command.

- The Go module of the bridge has the command `vazhi`. The command reads one call of the format `bridge/1` and writes the result of the core. Each input of a call is a base64 string of the exact bytes.
- The Python caller uses only the Python standard library. It starts the command with a list of arguments, with no shell and with a time limit. A refusal raises `Refused` with the reason code. A fault of the call or of the command raises `BridgeError`.
- `make check` runs each vector through the Python caller and the command.

## Device form

[bridge/device/](../bridge/device/README.md) is new in release v0.2.0 ([issue 38](https://github.com/mohanraj00/vazhi/issues/38)).

- The device form is a WebAssembly build of the Go core, with a JavaScript caller that uses only web standards. It has the call format and the result of the bridge command. It makes no network call.
- `make check` makes two builds and compares their bytes. It runs each vector through Node.js and the JavaScript caller. It replays each receipt of the device form in the command, and each receipt of the command in the device form. A headless browser opens the library desk page with no network and gets the list.
- The repository has no build. A release step makes it with an approval of the owner.
- [bridge/device/README.md](../bridge/device/README.md#record-of-size-and-time) has the record of the size of the build and of the time of `rank`, with the method. In that record, the time of `rank` for a chain graph at the limits of C-10 in the device form is between 3.7 and 5.3 times the time in the command.

## Quickstart and example

[QUICKSTART.md](QUICKSTART.md) runs the example in [examples/library-desk/](../examples/library-desk/README.md) with only the Go toolchain.

- The example is a library desk, with a graph of 6 outcomes and 4 steps, a probability table and three turns. The third turn has a question of the user with an answer outcome.
- Each turn shows the state, the ranked list, the suggested step and the receipt. The example calls no model: a fixed function returns the suggested step ID.
- The example is a Go module that uses the public operations of the core. Its `go.mod` file names only the core of the checkout.
- The stored output `expected.txt` comes from the specification and a calculation by hand. `make check` runs the example and compares the bytes of its output with that file.

## Limits of the release

- The result of `rank` has the 8 limits of R-14 in `SPEC.md`. For example, the rule looks one step ahead, and it assumes that the needs of an outcome are independent.
- A required outcome that is not a need of the outcome of its step gets no gain through that step, and the list can be empty (limit 7 of R-14). The operation `check` gives no warning that names the step. [Issue 26](https://github.com/mohanraj00/vazhi/issues/26) has that work.
- `replay` does not check the order of the IDs in `met`, `ruled_out`, `focus` and `unavailable` of a receipt (the note after Y-5). A receipt with the same IDs in a different order passes a replay.
- The time of `rank` on a graph inside the limits of C-10 comes from single runs on one machine. The largest measured time of one call was 5.66 seconds through a command and 23.1 seconds in the device form, for a chain of outcomes ([issue 45](https://github.com/mohanraj00/vazhi/issues/45)). No proof exists that no larger time is possible. The project has no benchmark and makes no speed claim. An application that gets a graph from a source that it does not trust sets its own time limit for a call.
- One `compare` call calculates two lists for each scenario, and the core has no limit on this total work ([issue 52](https://github.com/mohanraj00/vazhi/issues/52)). In a single run, one call with 100 scenarios took 840 seconds for a chain of 1,000 outcomes. The [release notes](releases/v0.2.0.md) give the method.
- The command and the device form have no published build and no package. The command `vazhi-conform` is a tool of the conformance runner. Its call form is not an interface for an application.
- The core has a fuzz test of its operations. `make check` runs only the stored inputs of that test.
- The project has one example and no dashboard.

## Next

- A check warning for a required outcome that is not a need of the outcome of its step ([issue 26](https://github.com/mohanraj00/vazhi/issues/26)).
- A limit on the total work of one `compare` call ([issue 52](https://github.com/mohanraj00/vazhi/issues/52)).
- The other open issues give the work after this release.

## Not yet done

- CI gives only `*.yml` files to `actionlint`. Do not add a workflow file with the extension `.yaml` (#1, finding 4).
