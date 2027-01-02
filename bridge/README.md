# Bridge

The bridge lets an application call the core with no Go code. It has two parts:

- [cmd/vazhi](cmd/vazhi/main.go): the command `vazhi`. It reads one call as JSON from the standard input and writes one result as JSON to the standard output.
- [python/vazhi.py](python/vazhi.py): a Python caller. It starts the command with a list of arguments, with no shell and with a time limit. It uses only the Python standard library.

The [device form](device/README.md) is a WebAssembly build of the core with the same call format, for a page in a web browser.

The command and the core give the same result for the same inputs. `make check` runs each conformance vector through the Python caller and the command.

## Build the command

The module uses the core of this checkout, so the build needs no download:

```sh
cd bridge && GOPROXY=off go build -o /path/to/vazhi ./cmd/vazhi
```

## Call format `bridge/1`

A call is one JSON object with these members:

| Member | Value |
|---|---|
| `vazhi` | The marker `bridge/1` |
| `operation` | `check`, `act`, `rank`, `explain`, `suggest`, `replay`, `compare`, `check-version`, `aggregate`, `add-aggregates`, `aggregate-view`, `check-export`, `check-notes` or `migrate` |
| `graph` | The graph file |
| `table` | The table file |
| `request` | The bytes of the request of each operation except `check`, `replay` and `compare`. Optional for `check-notes` (L-7). |
| `receipt` | The receipt of `replay` |
| `graph_a`, `table_a`, `graph_b`, `table_b` | The files of version A and of version B, for `compare` (V-1). `migrate` has only `graph_a` and `graph_b` (M-4). |
| `scenarios` | The scenario file of `compare` and of `check-version` (K-1), optional |
| `notes` | The notes file of `check-notes` (L-1) |
| `notes_files` | Only for `check-version`, and optional: an object with one notes file for each role (W-7). Each value is a base64 string. |
| `base`, `base_graph` | Only for `check-version`, and optional: the base version record and its graph file (W-7) |
| `map` | The change map of `migrate` (M-1). Optional for `check-version`. |

Each input is a base64 string (RFC 4648, section 4, with padding) of the exact bytes. An operation takes the exact bytes of each file (C-2), and the digest of a file is the digest of its bytes (D-6). A JSON string cannot hold bytes that are not strict UTF-8, and the core must refuse such bytes (F-1). Thus the call does not use the text of a file as a JSON string.

`check` has no `request` and no `receipt`. `replay` has a `receipt` and no `request`. `compare` has `graph_a`, `table_a`, `graph_b` and `table_b`, optionally `scenarios`, and no other input. `check-notes` has `graph`, `table`, `notes` and optionally a `request`. `migrate` has `graph_a`, `graph_b`, `map` and a `request`. `check-version` has `graph`, `table`, a `request` and optionally the files of W-7. Each other operation has `graph`, `table` and a `request`, and no `receipt`. A call has no other member, and the command reads at most 64 MiB.

Example: the call of `rank` with the files of the library desk and an empty state. The base64 strings are cut here.

```json
{"vazhi": "bridge/1", "operation": "rank", "graph": "ewogICJ2YXpoaSI6...", "table": "ewogICJ2YXpoaSI6...", "request": "eyJzdGF0ZSI6eyJt..."}
```

## Result and exit codes

| Exit code | Meaning |
|---|---|
| 0 | The standard output has the result of the operation (X-1), as one JSON object and a line feed. The status of the result is `ok` or `refused`. |
| 2 | The call has a fault, for example a missing member or a wrong marker. The standard output is empty, and the standard error has a text for a person. A fault of the call is not a refusal (X-8). |

A refusal of the core is a result, not a fault. It has the exit code 0 and the status `refused`.

## Python caller

```python
from vazhi import Refused, Vazhi

vazhi = Vazhi(['/path/to/vazhi'], timeout=10)
graph = open('graph.json', 'rb').read()
table = open('table.json', 'rb').read()
try:
    result = vazhi.rank(graph, table, {'state': {'met': [], 'ruled_out': []}})
except Refused as refusal:
    print(refusal.reason, refusal.input, refusal.subject)
```

- The methods `check`, `act`, `rank`, `explain`, `suggest`, `replay` and `compare` return the result as a dict when its status is `ok`. `compare(graph_a, table_a, graph_b, table_b, scenarios=None)` takes the files of two versions and optionally a scenario file.
- A refusal raises `Refused`. Its members are `reason`, the reason code of X-9, `input`, `subject` (or `None`) and `result`, the full result.
- A fault of the call or of the command raises `BridgeError`. Examples are a command that does not start, an exit code that is not 0, a result that is not one strict JSON value and a command that does not end in the time limit. `BridgeError` has no reason code.
- The graph and the table are `bytes` or `str`. A `str` becomes its UTF-8 bytes. A dict is not permitted for a file, because the digest of a file is the digest of its bytes.
- A request and a receipt can also be a dict. The caller encodes it as compact JSON in UTF-8.
- `check_version`, `aggregate`, `add_aggregates`, `aggregate_view` and `check_export` take a graph, table and the record or request of sections 16 and 17 of [SPEC.md](../SPEC.md). Each gives a dict for an `ok` result. Pass version records as exact bytes when their version ID matters.
- `check_version` also has the optional arguments `notes_files`, a dict with one notes file for each role, `scenarios`, `base`, `base_graph` and `change_map` (W-7). Each file is `bytes` or `str`.
- `check_notes(graph, table, notes, request=None)` takes the two files, a notes file and optionally the request of L-7. The notes file is `bytes` or `str`.
- `migrate(graph_a, graph_b, change_map, request)` takes the old graph, the new graph, the change map and the request of M-5. The change map is `bytes` or `str`.
- The method `call` returns the result of any status as a dict and raises no `Refused`. [python/conform.py](python/conform.py) uses it for the conformance runner.

## Limits

- The command and the call format are not stable before 1.0.
- The module uses the core of this checkout with a `replace` line. Thus `go install` with a version cannot build the command. Build it from a checkout.
- The caller starts one process for each call.
- The project publishes no Python package and no built command.

## Version source

[python/versions.py](python/versions.py) implements the read-only folder source
of W-5. The caller supplies a folder, a selector-to-version mapping and a
`Vazhi` checker. `select` returns the ID and exact record bytes. `files`
returns the checked record and pair bytes, each other file of the version that
the folder has, and `absent` with the files that it does not have (W-9). `base` returns the checked base
record or `no-base`. The source checks the digest of each file it reads. It
does not resolve evidence or decide version approval.

The fixture in [docs/designs/observation-version.md](../docs/designs/observation-version.md)
names the neutral earlier and later versions. The test of the reference
source selects them across three turns and checks replay with the old pair.
The application owns selection, storage and retention.
