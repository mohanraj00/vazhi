# Device form

The device form is the core for an application on a device of a user, for example a page in a web browser. It is a WebAssembly build of the Go core, with a caller in plain JavaScript. It makes no network call, it reads no file and it reads no clock (C-1, C-2).

- [main.go](main.go): the program of the build. It sets the global function `vazhiCall`. The function takes one call of the format `bridge/1` as a string and returns the result of the core as a JSON string.
- [vazhi.js](vazhi.js): the JavaScript caller. It uses only web standards: `WebAssembly`, `TextEncoder` and `btoa`. It is a classic script that sets `globalThis.vazhiDevice`.
- [example/page.html](example/page.html) and [make_page.py](make_page.py): the library desk page. It has each input inline, so it needs no network.
- [conform.mjs](conform.mjs): the adapter of the conformance runner, for Node.js.
- [test_device.py](test_device.py): the cross replay test and the page test.
- [measure.mjs](measure.mjs): the record of the size and the time.

The device form uses the call format and the result of the [bridge command](../README.md#call-format-bridge1). For the same inputs, the device form, the command and the core give the same JSON value. The specification needs no new encoding for this: a comparison of two results compares JSON values.

## Build

The build needs only the Go tool chain. Use the same flags as `make check`. These flags remove the file paths, the version control data and the symbol table from the build. `make check` makes two builds on one machine and compares their bytes:

```sh
cd bridge && GOOS=js GOARCH=wasm GOPROXY=off go build -trimpath -buildvcs=false -ldflags=-s -o /path/to/vazhi.wasm ./device
```

The page also needs `wasm_exec.js` of the same Go version, at `$(go env GOROOT)/lib/wasm/wasm_exec.js`. A build of one Go version does not work with `wasm_exec.js` of a different version.

The repository has no build and no `wasm_exec.js`. A release step makes the build with the command above and the Go version of CI, and publishes it only with an approval of the owner.

## Use in a page

```html
<script>/* wasm_exec.js */</script>
<script>/* vazhi.js */</script>
<script>
(async function () {
  const device = await vazhiDevice.load(wasmBytes);  // the bytes of vazhi.wasm, a Uint8Array
  try {
    const result = device.rank(graphBytes, tableBytes, {state: {met: [], ruled_out: []}});
    // result.list is the ranked list, and result.receipt is the receipt.
  } catch (error) {
    if (error instanceof vazhiDevice.Refused) {
      // error.reason, error.input and error.subject
    }
  }
})();
</script>
```

- `vazhiDevice.load(bytes)` starts the device form from the bytes of the build. The application gives the bytes, so the caller makes no request. Start the device form one time for each page.
- The methods `checkVersion`, `aggregate`, `addAggregates`, `aggregateView` and `checkExport` take the pair and a request as defined in sections 16 and 17 of the specification. `checkVersion` has an optional fourth argument: an object with the members `notes_files`, `scenarios`, `base`, `base_graph` and `map` (W-7).
- The methods `check`, `act`, `rank`, `explain`, `suggest`, `replay` and `compare` return the result when its status is `ok`. `compare(graphA, tableA, graphB, tableB, scenarios)` takes the files of two versions and optionally a scenario file. The receipt of `explain` is the receipt of `rank`, and the cross replay test also checks it.
- `checkNotes(graph, table, notes, request)` takes the two files, a notes file and optionally the request of L-7 of the specification.
- `migrate(graphA, graphB, changeMap, request)` takes the old graph, the new graph, the change map and the request of M-5 of the specification.
- A refusal throws `vazhiDevice.Refused`, with `reason`, `input`, `subject` (or `null`) and `result`.
- A fault of the call or of the device form throws `vazhiDevice.BridgeError`. It has no reason code, because it is not a refusal (X-8).
- The graph and the table are a `Uint8Array` or a string. A string becomes its UTF-8 bytes. A request and a receipt can also be an object, which the caller encodes with `JSON.stringify`.
- The method `call` returns the result of any status and throws no `Refused`.

The limits of C-10 apply in the same way as in the core. A refusal never depends on the memory or the speed of the device. If the device has not sufficient memory, the Go program stops, and each later call throws `BridgeError`. Start the device form again in a new page.

## Tests

`make check` runs these checks of the device form:

1. The vet of `bridge/device` for `GOOS=js GOARCH=wasm`.
2. Two builds of the same source, with a comparison of their bytes.
3. Each conformance vector through `conform.mjs`, the JavaScript caller and the build.
4. The cross replay test: for each vector of `rank` and `suggest` with the status `ok`, the device form and the command give the same result. The receipt of the device form passes `replay` of the command, and the receipt of the command passes `replay` of the device form.
5. The page test: a headless browser opens the library desk page with no network and gets the list `ask-address`, `ask-identity`, `offer-newsletter`. The receipt of the page passes `replay` of the command. The test waits for the result of the page with a limit of 120 seconds of real time. It reads the result through the debugging pipe of the browser, which opens no port. Other tests show that a page with an error, a wrong list or no result fails. The test finds Chrome or Chromium, or uses the browser in `VAZHI_BROWSER`.
6. The record of the size of the build and of the start time, with `measure.mjs --start`.

The page test closes the network in three ways: the policy of the page permits no request, the browser resolves each host name to no address, and the browser sends each request to a closed port. If the browser sandbox cannot start on a host, set `VAZHI_BROWSER_NO_SANDBOX=1`. CI sets it, because its runner image does not permit the user namespaces of the sandbox.

## Record of size and time

Record of 2026-12-11, from one run of `make device-record` on one machine: an Apple M4 with 24 GB of memory, macOS, Node.js 25.8.0 and Go 1.27.2. The numbers are a record, not a claim of speed. Each time is from one run, with no repeat and no statistics, except the start time.

| Item | Value |
|---|---|
| Size of the build | 5,228,520 bytes |
| Size of the build with gzip, level 9 | 1,441,081 bytes |
| Start time, the first `vazhiDevice.load` | 13 ms |
| Start time, the median of 5 `vazhiDevice.load` calls | 4 ms |

The start time is the time of `vazhiDevice.load` with the bytes of the build in memory. It includes the compilation of the module and the start of the Go program. It does not include the transfer of the build to the device.

| Graph of `rank`, empty state | Bytes of the graph | Steps in the list | Device form | Command |
|---|---|---|---|---|
| Library desk | 852 | 3 | 11 ms | 97 ms |
| Chain of 1000 outcomes, `any_of` | 107,010 | 1000 | 21,105 ms | 5,664 ms |
| Chain of 1000 outcomes, `all_of` | 107,010 | 1000 | 13,098 ms | 2,456 ms |
| Chain of 999 outcomes and 24 more outcomes, `any_of` | 109,471 | 1023 | 23,107 ms | 4,495 ms |

Method:

- `measure.mjs` loads the build in Node.js and calls `rank` through the JavaScript caller. It measures each time with `performance.now()`.
- The chain graphs have the shapes of [issue 45](https://github.com/mohanraj00/vazhi/issues/45), at the limits of C-10. Each outcome has the worth 1 and needs the outcome before it, and one step meets each outcome.
- The column "Command" is the time of the same call through the bridge command, with the start of its process. For each graph, the result of the command and the result of the device form are the same JSON value.
- `make check` runs `measure.mjs --start`, which gives the size, the start time and the library desk only.

In this record, the time of `rank` for a chain graph in the device form is between 3.7 and 5.3 times the time in the command. A web browser can give different times from Node.js. The record has no measurement on a phone. Issue 38 permits a second implementation in JavaScript only if a record shows that the WebAssembly build is not sufficient. That decision belongs to the owner.
