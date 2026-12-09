# Status

2026-12-08. The repository has the governance files, the project standard, the specification of v0.1, its conformance vectors, the Go core, a quickstart and one example. It has no release.

## Specification

[SPEC.md](../SPEC.md) is a draft. It has the clauses for these parts:

- The results and the reason codes (`X`), the numbers and the IDs (`N`) and the file rules (`F`).
- The outcome graph (`G`) and the probability table (`T`).
- The operation `check`, the check order and the limits (`C`).
- The state (`S`), the probability of an outcome (`P`) and the ranking rule with the operation `rank` (`R`).
- The turn (`U`): the turn order and its owners, the operations `act` and `suggest`, the question, the unavailable steps, the suggestion policy and the suggestion rule.
- The decision receipt and the digest (`D`), and the operation `replay` (`Y`).

The specification defines the rule version `1`.

## Conformance

[conformance/](../conformance/README.md) has 482 vectors and their runner. Each clause, each reason code and each warning code of `SPEC.md` has one vector or more. Each refusal vector has a positive pair. Each expected result comes from the specification or from a calculation by hand.

The Go core passes each vector. `make check` runs the tests of the runner, the check of the set, the runner against the null implementation, the checks of the Go module and the runner against the core. CI runs `make check` in the `suite` job.

## Core

[core/](../core) is the Go module of the core. It uses only the Go standard library, and its `go.mod` file has no requirement.

- The package has the operations `check`, `act`, `rank`, `suggest` and `replay`. Each operation gets the exact bytes of its inputs and returns one result.
- The calculation uses exact values: a numerator of any size with a power of ten.
- The command `vazhi-conform` reads one call as JSON and writes the result as JSON, for the conformance runner.
- A test of the module runs each vector against the package with no process.

## Quickstart and example

[QUICKSTART.md](QUICKSTART.md) runs the example in [examples/library-desk/](../examples/library-desk/README.md) with only the Go toolchain.

- The example is a library desk, with a graph of 6 outcomes and 4 steps, a probability table and three turns. The third turn has a question of the user with an answer outcome.
- Each turn shows the state, the ranked list, the suggested step and the receipt. The example calls no model: a fixed function returns the suggested step ID.
- The example is a Go module that uses the public operations of the core. Its `go.mod` file names only the core of the checkout.
- The stored output `expected.txt` comes from the specification and a calculation by hand. `make check` runs the example and compares the bytes of its output with that file.

## Next

The first release, v0.1, has this scope:

- The specification: the outcome graph, the probability table, the state, the score rule, the turn order, the check of a step ID and the decision receipt. This part is a draft in `SPEC.md`.
- The conformance vectors in JSON. This part is in `conformance/`.
- The Go core, which passes each vector. This part is in `core/`.

The Python bridge comes with v0.1 or after it.

## Not yet done

- The Claude review workflow needs its environment and its secret. The owner adds them.
- The ruleset `main` requires the 4 gate checks. The owner adds the Actions event policy for `.github/workflows/gates.yml`. Without it, the 3 gate checks do not run.
- The gates pin is 05c2fba. Release v2026.12.0 of the shared gates reads the config of the current base for an open PR. Repin with the other projects (#1, finding 3).
- CI gives only `*.yml` files to `actionlint`. Do not add a workflow file with the extension `.yaml` (#1, finding 4).
