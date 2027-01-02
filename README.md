# vazhi

Vazhi is a router for nondeterministic applications. It routes each turn to the step with the best expected outcome, from a declared outcome graph. The name is the Tamil word for "way".

Status: the current release is v0.2.0. It has the specification of the rule versions `1` and `2`, the conformance vectors, the Go core, a JSON command with a Python caller, a device form, a quickstart and one example. The formats and the API are not stable before 1.0. See [docs/STATUS.md](docs/STATUS.md) and the [release notes](docs/releases/v0.2.0.md).

## The problem

A web application has routes. A backend has workflows. That code decides the next step, and it gives the same result each time.

An application with a language model in each turn has no such code. The model decides what to ask next. You cannot replay that decision, test it with an exact check, or set its direction as the owner of the application.

## The idea

You declare the outcomes of your application in a graph:

- An outcome is a state that gives value, for example "the member has a library card".
- An outcome has needs. A need is also an outcome, for example "the member gave proof of address".
- You give a worth to the outcomes that have a direct value for you. Each other outcome gets its effect from the outcomes that need it. A cost is a deduction in the same unit.
- A step can meet an outcome: a question to the user, an upload or an action.
- A table gives a probability to each outcome and each step.

In each turn, vazhi reads the admitted facts of the current state. For each possible step, it calculates the gain: how much the step increases the expected worth. The score is the gain times the success probability of the step, minus the cost of the step. Vazhi returns the steps in the order of their scores, with a receipt.

Your application gives the list to a model. The model answers the question of the user and suggests a step from the list. It returns the ID of that step, and vazhi refuses an ID that is not in the list. With the default policy, vazhi accepts only the first step. You can set a policy that accepts each step of the list. If the list is empty, the model answers with no step.

## What it is not

- It does not call a model. The ranked list is a pure function of its inputs.
- It does not admit facts, store state or do a step. Your application owns these.
- It is not a rule engine, a workflow engine or an agent framework.

## Quickstart

You need only the Go toolchain. The example is a library desk with three turns, and it calls no model.

```sh
git clone https://github.com/mohanraj00/vazhi.git
cd vazhi/examples/library-desk
go run .
```

[docs/QUICKSTART.md](docs/QUICKSTART.md) explains the output and gives the calculation of each score by hand.

## Use the core

The core is a Go module with no third-party dependency. The Go tools read the version of this module from the tag `core/v0.2.0`. With that tag, this command adds the core to your module:

```sh
go get github.com/mohanraj00/vazhi/core@v0.2.0
```

The package has the operations `Check`, `Act`, `Rank`, `Explain`, `Suggest`, `Replay` and `Compare`. Each operation gets the exact bytes of the graph file and of the table file. `Act`, `Rank`, `Explain` and `Suggest` also get the bytes of a request, and `Replay` gets the bytes of a receipt. `Compare` gets the files of two versions and optionally a scenario file. Each operation returns one result. [examples/library-desk/main.go](examples/library-desk/main.go) shows the calls of a turn.

## What the release has

- A specification with clause IDs. It defines the rule versions `1` and `2`.
- 1022 conformance vectors in JSON. Each expected outcome comes from the specification or from a calculation by hand.
- A Go core with no third-party dependency. It passes each vector.
- A command that reads and writes JSON, with a Python caller, in [bridge/](bridge/README.md). You build the command from a checkout.
- A device form for a web browser, in [bridge/device/](bridge/device/README.md). You build it from a checkout.
- A quickstart and one example.

[docs/STATUS.md](docs/STATUS.md) gives the limits of the release.

## Documents

- [CONSTITUTION.md](CONSTITUTION.md): the purpose, the boundaries and the principles.
- [SPEC.md](SPEC.md): the specification, with clause IDs.
- [docs/QUICKSTART.md](docs/QUICKSTART.md): the quickstart, with the library desk example.
- [docs/STATUS.md](docs/STATUS.md): the state of the project and the limits of the release.
- [docs/releases/v0.2.0.md](docs/releases/v0.2.0.md): the release notes of v0.2.0. The notes of [v0.1.0](docs/releases/v0.1.0.md) stay in the same folder.
- [CHANGELOG.md](CHANGELOG.md): the entry of each release.
- [AGENTS.md](AGENTS.md): the workflow and the review guidelines.
- [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).

## License

Apache-2.0. See [LICENSE](LICENSE).
