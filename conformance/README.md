# Conformance vectors

This folder has the conformance vectors of [SPEC.md](../SPEC.md) and their runner. An implementation of vazhi in any language conforms when it passes each vector.

Each expected result comes from the specification or from a calculation by hand with exact fractions. No expected result comes from an implementation run.

## Files

| Path | Content |
|---|---|
| `vectors/<section>/<id>.json` | One vector in each file. The folder name is the section of `SPEC.md` that the vector mainly tests. |
| `fixtures/` | The graph files and the table files that two or more vectors use. Fixtures A, B, C and E are the fixtures of `SPEC.md`. |
| `run.py` | The runner. It starts a command for each vector and compares the result. |
| `check_set.py` | The check of the set against `SPEC.md`. It starts no implementation. |
| [`../tests/requirements.json`](../tests/requirements.json) | The requirement map: an entry for each clause that the vectors do not show in full. |
| `null.py` | The null implementation. It gives an empty result, and it must fail each vector. |

`.gitattributes` sets `-text` on this folder. Thus a change of the line ends cannot change the digest of a file.

## Vector

A vector is one JSON object with these members:

| Member | Value |
|---|---|
| `id` | The ID of the vector. It is equal to the file name without `.json`. |
| `clauses` | The clause IDs of `SPEC.md` that the vector tests. |
| `title` | One or more sentences that tell what the vector shows. For a calculated result, the title gives the calculation. |
| `operation` | `check`, `act`, `rank`, `suggest`, `replay`, `check-version`, `aggregate`, `add-aggregates`, `aggregate-view`, `check-export`, `check-notes`, `migrate` or `compare` (C-1). |
| `graph`, `table` | The two files, each as an input (see below). |
| `request` | The request, as an input. Only for `act`, `rank`, `suggest`, `check-version`, `aggregate`, `add-aggregates`, `aggregate-view`, `check-export` and `migrate`, and optional for `check-notes`. |
| `notes` | The notes file, as an input. Only for `check-notes` (L-6). |
| `map` | The change map, as an input. Only for `migrate` (M-4), and optional for `check-version`. |
| `notes_files` | An object with one input for each role. Optional, and only for `check-version` (W-7). The call has an object with one base64 string for each role. |
| `base`, `base_graph` | The base version record and its graph file, each as an input. Optional, and only for `check-version` (W-7). |
| `receipt` | The receipt, as an input. Only for `replay`. |
| `graph_a`, `table_a`, `graph_b`, `table_b` | The files of the two versions, each as an input. Only for `compare` (V-1). `migrate` has only `graph_a` and `graph_b` (M-4). |
| `scenarios` | The scenario file, as an input. Optional, and only for `compare` and `check-version`. |
| `expected` | The expected result, in the JSON form of the specification. |
| `pair` | Only in a refusal vector: the ID of its positive pair. The pair has the same operation and the status `ok`. |

## Input

An input gives the exact bytes of a file, a request or a receipt. It is an object with exactly one of these forms:

| Form | Bytes |
|---|---|
| `file` | The bytes of a file in this folder. The path is relative. The member `sha256` gives the SHA-256 value of the file, and the runner checks it. |
| `text` | The UTF-8 bytes of the string. |
| `base64` | The bytes that the base64 string gives. This form is for bytes that are not valid UTF-8. |
| `json` | The UTF-8 bytes of a JSON text of the value, with no white space. A vector uses this form only when the result does not depend on the exact bytes. |
| `parts` | The UTF-8 bytes of the parts, one after the other. A part is a string or a repeat object. |

A repeat object has the members `repeat`, `count` and `separator`. The count is a number from 0 to 9999. It gives the string of `repeat` for each index from 1 to `count`, with the separator between two items. In each item, the character `#` becomes the index as 4 digits, for example `0001`.

The forms `file`, `text` and `parts` can have the member `pad_to`. The runner then adds space bytes after the input until it has that number of bytes.

Example: this input is a graph file with 1025 outcomes.

```json
{"parts": ["{\"vazhi\":\"graph/1\",\"outcomes\":[", {"repeat": "{\"id\":\"book-#\",\"worth\":\"0\"}", "count": 1025, "separator": ","}, "],\"steps\":[]}"]}
```

## Command

The runner starts the command one time for each vector, and each vector has its own process. The option `--jobs` gives the maximum number of processes at one time. The default is the number of processors, with a maximum of 4. The result has the order of the vectors for each value of `--jobs`. The runner does not use a shell. The command reads one JSON object from the standard input. That object has the member `operation` and one member for each input of the vector: `graph`, `table`, and `request` or `receipt`, or for `compare` the four files and the scenario file if the vector has it. Each input is a base64 string of the exact bytes. The command takes no file path.

The command writes the result of the operation as one JSON object to the standard output, and it ends with the exit code 0.

A vector passes when the result is equal to `expected` as a JSON value. The runner ignores a member `detail` of the result that is a string (X-6). A vector fails when the results are different, when the output is not one strict JSON value, when the exit code is not 0, or when the command does not end in the time limit.

## Run

```sh
python3 -B conformance/run.py --command "<command of the implementation>"
```

The runner writes one JSON object: `command`, `total`, `passed` (the IDs of the vectors that passed) and `failed`. Each entry of `failed` has the `id`, a `reason` and the `actual` result. The option `--out` writes this object to a file.

| Exit code | Meaning |
|---|---|
| 0 | Each vector passed. |
| 1 | One vector or more failed. |
| 2 | The set or the command line has a fault. No result is valid. |

`make check-conformance` runs the tests of the runner, the check of the set and the runner against the null implementation. The null implementation must give the exit code 1. It also runs the tests of the Go core, builds the command of the Go core in `core/cmd/vazhi-conform` and runs the runner against it. The core must give the exit code 0. `make check` includes `make check-conformance` one time.

## Check of the set

```sh
python3 -B conformance/check_set.py --complete
```

The check reads each vector and `SPEC.md`. It fails for these faults:

- A vector that does not have the members above, or an input that does not give bytes.
- A clause ID, a reason code or a warning code that `SPEC.md` does not define.
- A refusal vector with no positive pair.
- An `ok` vector of `rank` whose receipt does not have the digests of its two files.
- An `ok` vector of `compare` whose members `a` and `b` do not have the digests of its four files.
- An entry of the requirement map with a clause ID that `SPEC.md` does not define, with a missing or an empty member, or with a test that does not exist.
- A `duty` whose `text` is not in the clause. A `duty` whose `text` is the complete clause, if the clause has more than one MUST or SHOULD.
- With `--complete`: a clause with no vector and no entry in the requirement map, or a reason code or a warning code with no vector.

The report gives the number of clauses, of those that only vectors cite, of those with a test entry, of exceptions and of duties. An entry with two forms counts in each of them. The report also gives the number of entries with only a `duty`.

## Add or change a vector

1. Change `SPEC.md` first, if the behavior changes.
2. Write the vector by hand. Calculate each score and each probability with exact fractions, and write the calculation in the title.
3. For a refusal vector, name its positive pair.
4. If one call cannot show a clause in full, add an entry to the requirement map.
5. Run `make check`.

Do not write an expected result from the output of an implementation. If an implementation and a vector differ, find the cause in `SPEC.md`.

## Requirement map

A vector tests one call of an operation. One call cannot show some clauses in full, for example a rule about two calls or a duty of the application. The file [tests/requirements.json](../tests/requirements.json) has an entry for each of these clauses. The entry replaces the citations of the vectors for that clause. An entry has one or more of these three forms:

| Members | Meaning |
|---|---|
| `tests` and `fault` | `tests` names one or more tests that observe the clause. `fault` names one wrong behavior and the assertion that then fails. |
| `reason` and `issue` | An exception: the project has open work for the clause, and `issue` names this work. |
| `duty` | A part of the clause that another party must do, for example the application. `party` names the party. `text` is the exact sentence of the clause that gives the duty. `reason` tells why no test of this repository can observe it. A requirement with more than one duty uses a nonempty list of these objects, with distinct texts. |

Do not use `duty` for a rule that vazhi must obey. If the clause also has such a rule, the entry also needs one of the two other forms.

A test has a `tier` and a `test`. For the tier `vector`, `test` is the ID of a vector. For the tier `unit`, `test` is `<file>::<function>`, with the path from the root of the repository.

The check proves that each clause has a test, an exception or a duty, and that each test exists. It does not prove that the test observes the clause. For each new or changed entry, read `fault` and find the assertion in the test. If the assertion cannot fail for that fault, the entry is wrong. For each new or changed `duty`, read the full clause. The check does not find a rule for vazhi that the entry does not name.
