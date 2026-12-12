# Agent workflow

Read [CONSTITUTION.md](CONSTITUTION.md), this file, then [docs/STATUS.md](docs/STATUS.md). GitHub issues own current work.

## Shared harness setup

Codex reads this entry point. `CLAUDE.md` and `GEMINI.md` import the constitution and this file, for Claude Code and agy (Antigravity). Shared skills live in `.agents/skills/`. `.claude/skills` is a relative link to that folder. If your harness does not find a skill, read its `SKILL.md` directly. Edit shared instructions only at their owning path.

For spec, vector or core work, read [.agents/skills/spec-workflow/SKILL.md](.agents/skills/spec-workflow/SKILL.md).

## Layout

The repository has the specification, the conformance vectors, the Go core, the bridge and one example. This is the layout. The folder `docs/contracts/` is planned:

- `SPEC.md` and `docs/contracts/`: the normative specification, with clause IDs.
- `conformance/`: the JSON vectors and their runner.
- `core/`: the Go module of the core, with the command `vazhi-conform` that the conformance runner starts.
- `bridge/`: the Go module of the command that reads and writes JSON, its Python caller, and the device form in `bridge/device/`.
- `examples/`: neutral synthetic examples. Each example is a Go module that uses the core of the checkout.
- `tests/`: the tests that the vectors cannot express.
- `tools/`: the project check and the Claude review tool.
- `docs/`: the status and the review rules.

Do not add a model call, a rule engine or a state store to the core.

## Work

1. Start from a GitHub issue with a workflow and completion criteria.
2. Inspect the working tree. Keep unrelated edits.
3. Use a task branch and a PR. The branch prefix names the harness: `claude/`, `codex/` or `agy/`.
4. Change the spec before the code. Cite clause IDs in vectors, code and PRs.
5. Write the expected outcome of a vector before you run an implementation against it.

After each change, run:

```sh
make check
```

The `check` target needs Python 3, the `go` command, Node.js and Chrome or Chromium. It runs the project check, the tests of the runner, the check of the vector set and the checks of the Go module. It also runs the vectors against the null implementation, which must fail, and against the core, which must pass each vector. It runs the checks of the bridge module, the tests of the Python caller, and each vector through the Python caller and the bridge command. It runs the checks of the device form: two builds with the same bytes, each vector through Node.js, the cross replay of the receipts and the example page in a headless browser. Then it runs the example and compares its output with the stored output.

Keep scratch work and raw runs outside the checkout and outside synced folders, for example iCloud.

## Review

A harness does not review its own change. Ask the other harness for a review in a PR comment on GitHub: Claude Code writes `@codex review`. Codex and agy write `@claude review this PR. Use the Review guidelines in AGENTS.md.` If that reviewer is not available, run the shared agy fallback, `gates/cross_review.py` of `mohanraj00/.github` at the gate pin. A security-relevant change also needs a security review. [docs/REVIEW.md](docs/REVIEW.md) owns the request rules, the fallback, fork PR acceptance and the CI scope.

## Review guidelines

Flag these as high priority in a PR review:

- A model call, or a value from a model, in the calculation of a ranked list.
- A default in place of a missing value, or a refusal that changes into a result.
- A vector whose expected outcome came from an implementation run.
- A refusal vector with no positive pair.
- A receipt that does not have each input that changes the list.
- Arithmetic that is not exact, or an order that depends on the platform.
- A third-party dependency in the core.
- A name of a real product, brand, customer or person in the spec, the vectors or the examples.
- Private material, credentials or generated binaries.
- A removed failure case.

End a code review with one line. If `.github/gates.json` or the shared categories of the gates mark a changed path as security-relevant, write `Security review: needed`, with the reason. If not, write `Security review: not needed`. A security review does not end with this line.

## Records and publication

The governance block of the [constitution](CONSTITUTION.md#governance) owns the approval rule for each tag, release, package publication and outreach. An engineering task does not approve a promotion or a change to a different repository. Report security concerns as [SECURITY.md](SECURITY.md) says.

## Writing

Docs, issues, commits and comments use ASD-STE100 Simplified Technical English. Normative clauses use RFC 2119 keywords. Do not use em dashes or filler words.
