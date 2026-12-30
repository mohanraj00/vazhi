# Rank, replay and compare measurements (#69)

The workload has synthetic catalogue graphs. It follows rule version 2 of
`SPEC.md`. `manifest.json` gives the frozen workload and the independent
expected result digests. The baseline is tag `v0.2.0`, commit
`47ce443eed9538f3a50c817c8ae792beb4068a73`. No new release tag is needed.

## Workload

| Shape | Outcomes and steps | Need entries | Attempts per operation and runtime |
| --- | ---: | ---: | ---: |
| Chain, any-of | 32 | 31 | 200 |
| Wide, one root | 32 | 31 | 200 |
| Nested all-of and any-of tree | 31 | 30 | 200 |
| Focus, with met, ruled-out and unavailable IDs | 16 | 0 | 200 |
| Chain, any-of | 1000 | 999 | 1 |
| Chain, all-of | 1000 | 999 | 1 |
| Chain with 24 more outcomes | 1023 | 1022 | 1 |
| Chain above the unfolded limit | 1001 | 1000 | 1 (rank refusal) |
| Wide, at the item limit | 1024 | 1023 | 1 |
| Wide, above the item limit | 1025 | 1024 | 1 (rank refusal) |

The three long chains are the shapes of #45. The long chain above the
unfolded limit and the wide graph above the item limit have valid pairs.
The workload does not make a claim about maximum time for all shapes in
C-10. It has no random input. The file size, nesting depth and total need
entry limits have conformance vectors and are outside this timing sample.

`workloads.py` calculates probabilities and expected worth with exact
fractions (P-1, P-2, R-1, R-2). For a chain, the gain of outcome i is
(1 - P(i)) times the sum of the base probability to each downstream distance.
For the wide graph, a change to its root affects each leaf by the leaf base
probability times that change. For the nested and focus graphs, the oracle
calculates the two expected worths directly (R-4). It sorts the exact scores
and then rounds them (R-5, R-7, R-9). It constructs the full rank result and
receipt independently (R-11 to R-13, D-2, D-5, D-6). A unit test checks the
oracle against the exact three-outcome calculation in #45.

For `replay`, the input is the independently constructed receipt. If a rank
result is correct, its receipt is the same JSON value as this input. A replay
with a reversed list must get `list-mismatch`. For `compare`, the two versions
have the same bytes. The scenario has the independent first-step expectation.
The result must have two complete expected lists and no changes (V-3, V-8,
V-9, V-11). The unit test plants a reversed list in a successful process result
and checks that the runner records `wrong-result`.

## Run

Give the runner a Git revision and a new directory outside this checkout.
Use the same machine, Go toolchain, Node runtime and contention conditions for
the baseline and candidate. Use the shared Go build cache.

```sh
python3 -B tools/performance/measure.py v0.2.0 "$RUN_DIR/baseline"
python3 -B tools/performance/measure.py <candidate-sha> "$RUN_DIR/candidate"
```

The runner extracts the exact revision into each run directory. It builds the
native bridge command and the device form with the release flags. It executes
one process at a time. The device process loads the revision's device caller and WASM bytes through
the measurement's Node adapter, which writes the full result synchronously. Each attempt includes process start, transport, input checks,
calculation, serialization and, for WASM, device load. Thus the numbers are
cold-call measurements of the native and device forms. They do not measure
only the time inside `core.Rank`, nor a warm browser or a phone.

A call has a 90-second external time limit. It is a limit of this runner only.
The core does not read a clock. A timeout terminates the child process group.
The runner records the duration and peak resident size of each process where
`time` can give it. It records the exit code, the output size, the result digest
and the refusal code. An absent memory measurement is null. Darwin `time -l`
gives bytes and Linux `time -v` gives KiB, converted to bytes. The time includes
the wrapper and process start. The peak is the reported process peak, not the
memory of the entire host.

The four representative shapes have 200 attempts per operation and runtime.
The large shapes have one attempt because a baseline WASM chain call can take
more than 20 seconds. A single attempt gives no percentile. The nearest-rank
p50 needs at least two correct results and p95/p99 need at least 200. The
summary gives the number of eligible `ok` attempts, the count of each other
outcome (including expected refusal), missing attempts, min/max, total time
and memory sample count. A timeout, invalid result, wrong result, abort or
unexpected refusal does not enter a success percentile and remains in the
counts. `attempts.jsonl` is written after each attempt. Failed output and error
bytes stay in the run directory. The plan and environment identify the run.
Keep the raw records until the paired report and review are complete. The
runner does not delete earlier records or reuse a run directory.

The work uses neutral data only. A real application's latency objectives,
time limits and policy for its records belong to the application.

The full run has a 1200-second budget for attempts, separate from the
per-call limit and two bounded builds. When this budget expires, the plan and
summary retain the remaining attempts as missing. `completion.json` gives
the stop reason and final load. A missed attempt does not disappear.

Compare the raw records with the report tool:

```sh
python3 -B tools/performance/paired.py "$RUN_DIR/baseline" "$RUN_DIR/candidate" > "$RUN_DIR/paired.json"
```

The report checks the version and the frozen plan, the independent keys for
successful attempts, and the result-byte sets for the same runtime. It lists
any environment differences, failures and missing attempts. It gives each
available metric as the candidate value minus the baseline value. A positive
time or memory change is an increase. The report does not apply an application
latency threshold. Compare the recorded loads as well as the hardware and
runtime fields before interpreting an increase or decrease.

The focus case also has one comparison per runtime with a changed success
probability. The independently scored first step moves to the last position,
and the first-step expectation of the old version fails in the new version.
This is a changed-version counterpart to the identical-version comparison.

The `Rank measurement` workflow runs on the hosted Ubuntu 24.04 runner with
Go 1.27.2, Node.js 26.15.0 and Python 3.14.6, and records the runner image
version, architecture, CPU, memory and load. It validates the release tag
against the pinned commit. When the #45 benchmark is present, it also measures
the direct Go package on the release and the candidate, and runs the paired
report on the same runner. The workflow retains the raw synthetic attempt
records and summaries as a GitHub Actions artifact for 30 days. It excludes
compiled binaries and the extracted source directories.

The [first hosted baseline](baseline-52691735535.md) keeps the measurements and
failures from the released asynchronous-output adapter. The corrected measurement
adapter is used for both sides of a new paired run. The first record remains valid
evidence of its actual transport and timeout outcomes.

The [corrected transport baseline](baseline-52696126998-attempt2.md) records
all 4,832 attempts after the synchronous output change. It retains one
external time-limit miss; the initial transport failures remain in the first
baseline report. The CPU differs from the first run, so the paired candidate
run is the source of a matched time and memory comparison.
