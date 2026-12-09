# vazhi

Vazhi is a router for nondeterministic applications. It routes each turn to the step with the best expected outcome, from a declared outcome graph. The name is the Tamil word for "way".

Status: the specification is a draft. The Go core passes each conformance vector. There is no release yet. See [docs/STATUS.md](docs/STATUS.md).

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

## Plan

- A specification with clause IDs.
- Conformance vectors in JSON. Each expected outcome is calculated by hand.
- A Go core with no third-party dependency.
- A command that reads and writes JSON, with a thin Python caller.

## Documents

- [CONSTITUTION.md](CONSTITUTION.md): the purpose, the boundaries and the principles.
- [SPEC.md](SPEC.md): the specification, with clause IDs.
- [docs/QUICKSTART.md](docs/QUICKSTART.md): the quickstart, with the library desk example.
- [AGENTS.md](AGENTS.md): the workflow and the review guidelines.
- [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).

## License

Apache-2.0. See [LICENSE](LICENSE).
