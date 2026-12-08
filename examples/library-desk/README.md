# Library desk example

This example runs three turns of a library desk with the vazhi core. It calls no model: the function `suggestStep` in `main.go` returns the suggested step ID.

```sh
go run .
```

You need only the Go toolchain, version 1.27 or later. The module uses the core of this checkout, so the run needs no download.

[docs/QUICKSTART.md](../../docs/QUICKSTART.md) gives the graph, the table and the calculation of each turn by hand.

| File | Content |
|---|---|
| `graph.json` | The outcome graph: 6 outcomes and 4 steps. |
| `table.json` | The probability table. |
| `main.go` | The application: the state, the three turns and the calls of the core. |
| `expected.txt` | The stored output. `make check` compares the output of a run with this file, byte for byte. |

All names and all data are synthetic.
