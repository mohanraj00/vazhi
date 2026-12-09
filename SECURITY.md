# Security boundary

This page gives the security boundary of the released code: the Go core in `core/`. Release v0.1.0 is the first release with this boundary. The formats and the API are not stable before 1.0, and this page changes with them.

## Inputs

Vazhi reads an outcome graph, a probability table, a state and the inputs of a turn. The inputs of a turn are the request of `act`, of `rank` or of `suggest`, and the receipt of `replay`. Vazhi treats each one as data. It never loads or runs code from an input. It refuses an input that is not valid, with a reason code.

A step ID from a model is data. Vazhi compares it with the ranked list and refuses an ID that is not in the list.

## What the core does

- Each operation is a pure function of the bytes of its inputs. The source of the core imports no package for a file, a network, a clock, a random source, an environment or a process. A test of the module checks the imports.
- The core uses only the Go standard library. Its `go.mod` file has no requirement.
- The core checks the size of an input before it reads the input. A file, a request or a receipt has 1,048,576 bytes maximum (C-10 in `SPEC.md`).
- The JSON reader stops at a nesting depth of 8, so an input cannot make the call stack deep. It refuses an object with one member name two times.
- A file has 1024 outcomes maximum and 1024 steps maximum. A graph has 4096 need entries maximum, and the unfolded size of an outcome is 1000 maximum. These limits give a maximum to the size of each exact value of a calculation.
- An ID has 64 bytes maximum and a fixed grammar. A decimal has 9 digits maximum before the point and 6 digits maximum after it.
- Each string of an input that goes into a result passed a grammar of the specification first. A refusal names one ID of the input only after the ID check.

## What the core does not do

- The limits do not give a fixed time or a fixed memory size for a call. In single runs on one machine, the largest measured time of one `rank` call on a graph inside the limits was 5.00 seconds. No proof exists that no larger time is possible. An application that gets a graph, a table or a request from a source that it does not trust sets its own time limit and memory limit for a call.
- A digest is the SHA-256 value of the bytes of a file. It is an identity, not a signature. A receipt has no signature. `replay` shows that a receipt agrees with the graph file and the table file that the caller gives. It does not show who wrote the receipt. A person who can change a stored receipt can also write a different receipt that passes a replay.
- `replay` does not check the order of the IDs in `met`, `ruled_out` and `unavailable` of a receipt.
- Vazhi does not check that a fact is true, and it does not check an actor.

## The command and the tools

The command `vazhi-conform` in `core/cmd/` is a tool of the conformance runner. It reads one call of 16 MiB maximum from its standard input and writes one result. It is not a service, and its call form is not an interface for an application.

The conformance runner in `conformance/` and the scripts in `tools/` are tools of a developer and of CI. The runner starts the command that its caller gives. Run them only on a vector set that you trust.

## What the application must do

- Admit each fact before it goes into the state. Vazhi does not check that a fact is true.
- Check the actor and the tenant of each action before the application does it.
- Own access control, tenant isolation and deletion for the state and the receipts. A receipt has a copy of the state.
- Protect each stored receipt against a change, if a replay is evidence for the application.
- Keep credentials out of the graph, the tables, the state and the receipts.
- Set a time limit and a memory limit for a call with an input from a source that the application does not trust.

## Security review

The release candidate of v0.1.0 had a security review of each path that reads an input. The [release notes](docs/releases/v0.1.0.md) give the reviewed commit and the result.

## Reporting

Use neutral data when you report a problem. For a possible vulnerability, use GitHub private vulnerability reporting. Do not post sensitive payloads or exploit details in a public issue. No response time is promised.
