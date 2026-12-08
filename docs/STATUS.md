# Status

2026-12-07. The project starts. The repository has the governance files and the project standard. It has no specification, no source code and no release.

## Next

The first release, v0.1, has this scope:

- The specification: the outcome graph, the probability table, the state, the score rule, the turn order, the check of a step ID and the decision receipt.
- The conformance vectors in JSON.
- The Go core, which passes each vector.

The Python bridge comes with v0.1 or after it.

## Not yet done

- The Claude review workflow needs its environment and its secret. The owner adds them.
- The ruleset `main` requires the 4 gate checks. The owner adds the Actions event policy for `.github/workflows/gates.yml`. Without it, the 3 gate checks do not run.
- The gates pin is 05c2fba. Release v2026.12.0 of the shared gates reads the config of the current base for an open PR. Repin with the other projects (#1, finding 3).
- CI gives only `*.yml` files to `actionlint`. Do not add a workflow file with the extension `.yaml` (#1, finding 4).
