# Security boundary

This page gives the security boundary of the released code: the Go core in `core/`, the command and the Python caller in `bridge/`, and the device form in `bridge/device/`. It is the boundary of release v0.2.0. The formats and the API are not stable before 1.0, and this page changes with them.

## Inputs

Vazhi reads an outcome graph, a probability table, a state and the inputs of a turn. The inputs of a turn are the request of `act`, of `rank` or of `suggest`, and the receipt of `replay`. The inputs of `compare` are the graphs and the tables of two versions, and a scenario file. Vazhi treats each one as data. It never loads or runs code from an input. It refuses an input that is not valid, with a reason code.

A step ID from a model is data. Vazhi compares it with the ranked list and refuses an ID that is not in the list.

## What the core does

- Each operation is a pure function of the bytes of its inputs. The source of the core imports no package for a file, a network, a clock, a random source, an environment or a process. A test of the module checks the imports.
- The core uses only the Go standard library. Its `go.mod` file has no requirement.
- The core checks the size of an input before it reads the input. A file, a request or a receipt has 1,048,576 bytes maximum (C-10 in `SPEC.md`). A scenario file has the same limit, and it has 100 scenarios maximum (K-4). A notes file has the same size limit, and a `check-notes` request names 32 labels maximum (L-7). A change map has the same size limit (M-4).
- The JSON reader stops at a nesting depth of 8, so an input cannot make the call stack deep. It refuses an object with one member name two times.
- A file has 1024 outcomes maximum and 1024 steps maximum. A graph has 4096 need entries maximum, and the unfolded size of an outcome is 1000 maximum. These limits give a maximum to the size of each exact value of a calculation.
- An ID has 64 bytes maximum and a fixed grammar. A decimal has 9 digits maximum before the point and 6 digits maximum after it.
- Each string of an input that goes into a result passed a grammar of the specification first. A refusal names one ID of the input only after the ID check.

## What the core does not do

- The limits do not give a fixed time or a fixed memory size for a call. In single runs on one machine, the largest measured time of one `rank` call on a graph inside the limits was 5.66 seconds through a command and 23.1 seconds in the device form. No proof exists that no larger time is possible.
- One `compare` call calculates two lists for each scenario. The work limit of V-13 gives the number of scenarios and the sizes of the two graphs a common maximum. The limit is a count and not a time. In single runs on one machine, the largest measured time of a call at the limit was 46 seconds through a command. No proof exists that no larger time is possible.
- The core has no cancellation of a call. An application that gets a graph, a table, a request, a receipt or a scenario file from a source that it does not trust sets its own time limit and memory limit. To stop a call, the application must run it in a process or a worker that it can stop.
- `explain` calculates the gain of each open outcome, also on a graph with no step. Thus it can take seconds on a graph for which `rank` takes some milliseconds. In a single run on one machine with 1,000 outcomes, `explain` took 4.75 seconds and `rank` took 0.012 seconds with no step. With one step for each outcome, they took 4.59 and 4.56 seconds. No limit applies to the work of `explain`, so an application sets the same time limit for `explain` as for `rank`.
- A digest is the SHA-256 value of the bytes of a file. It is an identity, not a signature. A receipt has no signature. `replay` shows that a receipt agrees with the graph file and the table file that the caller gives. It does not show who wrote the receipt. A person who can change a stored receipt can also write a different receipt that passes a replay.
- `replay` does not check the order of the IDs in `met`, `ruled_out`, `focus` and `unavailable` of a receipt.
- Vazhi does not check that a fact is true, and it does not check an actor. It does not check why an outcome is in `focus`.
- Vazhi does not check that the states of a scenario file are synthetic (K-6).

## The bridge and the device form

- The command `vazhi` in `bridge/cmd/` reads one call of 64 MiB maximum from its standard input and writes one result. It opens no file and no network connection. It is not a service.
- The Python caller starts the command with a list of arguments and with no shell. It stops the command after a time limit, which is 10 seconds if the application sets no other value. It refuses a result of more than 128 MiB.
- The application selects the command that the Python caller starts. Use only a command that you built or that you trust.
- The device form runs in the page of the application. A call is synchronous, so it blocks its page or its worker until it ends. The device form has no time limit. It makes no network request.
- The refusals and the limits of the core apply to the command and to the device form in the same way.

## The tools

The command `vazhi-conform` in `core/cmd/` is a tool of the conformance runner. It reads one call of 64 MiB maximum from its standard input and writes one result. It is not a service, and its call form is not an interface for an application.

The conformance runner in `conformance/` and the scripts in `tools/` are tools of a developer and of CI. The runner starts the command that its caller gives. Run them only on a vector set that you trust.

## What the application must do

- Admit each fact before it goes into the state. Vazhi does not check that a fact is true.
- Admit each goal before it goes into `focus`, and remove it when it is not open.
- Keep the states of real users out of a scenario file.
- Check the actor and the tenant of each action before the application does it.
- Own access control, tenant isolation and deletion for the state and the receipts. A receipt has a copy of the state.
- Protect each stored receipt against a change, if a replay is evidence for the application.
- Keep credentials out of the graph, the tables, the state and the receipts.
- Set a time limit and a memory limit for a call with an input from a source that the application does not trust.

## Security review

The release candidate of v0.1.0 had a security review of each path that reads an input. The [release notes of v0.1.0](docs/releases/v0.1.0.md) give the reviewed commit and the result. Each later pull request that changes code of v0.2.0 had a Codex security review. The [release notes of v0.2.0](docs/releases/v0.2.0.md) give the reviewed commits and the results.

## Reporting

Use neutral data when you report a problem. For a possible vulnerability, use GitHub private vulnerability reporting. Do not post sensitive payloads or exploit details in a public issue. No response time is promised.
