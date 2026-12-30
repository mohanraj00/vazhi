# Corrected transport baseline (#69)

The [run](https://github.com/mohanraj00/vazhi/actions/runs/52696126998/attempts/2) measured release `v0.2.0` at `47ce443eed9538f3a50c817c8ae792beb4068a73`, with harness head `ced24b36ddc9205602de86f25faa9bd9f523c8d7`. Artifact `rank-measurement-52696126998-2` expires on 2027-01-29. The workload digest `sha256:e03c7f40ab0f89a7d513296c72d40b22c1244753a7f3d3e1765787022783f850` equals the first baseline key. The released native and WASM binary digests also agree with the first baseline.

## Environment

- Linux-7.0.0-1020-azure-x86_64-with-glibc2.39, runner image ubuntu24 20261129.29.1.
- AMD EPYC 9V74 80-Core Processor, 4 logical processors, 16760320000 bytes RAM.
- go version go1.27.2 linux/amd64, Node v26.15.0, Python 3.14.6.
- Native binary 3219616 bytes, WASM binary 5416808 bytes.
- Start 2026-12-30 08:02:47 UTC, finish 08:16:57 UTC. Serial fresh processes, 90 s per call.

All 4832 planned attempts occurred. 4825 correct `ok` results, 6 expected refusals and 1 timeout. No invalid results, wrong results or missing attempts. The workflow failed for the one timeout. Each representative cell has 200 eligible results. The corrected adapter returned complete output bytes for the large rank calls that had truncated outputs in the first run.

The first baseline used a different CPU. The results of these two runs do not give a matched speed comparison. The paired run of #45 measures its two binaries on one runner.

## Representative cells

Each row has n=200 correct `ok` results. Durations include cold process start and transport. Memory is the maximum reported resident size (MiB).

| Runtime | Shape | Operation | p50 ms | p95 ms | p99 ms | Peak MiB |
|---|---|---|---:|---:|---:|---:|
| native | chain-any-32 | rank | 4.957 | 6.400 | 8.383 | 5.24 |
| native | chain-any-32 | replay | 4.647 | 5.298 | 6.291 | 5.36 |
| native | chain-any-32 | compare | 6.493 | 7.105 | 7.440 | 6.61 |
| native | wide-32 | rank | 3.251 | 3.490 | 3.603 | 4.24 |
| native | wide-32 | replay | 3.308 | 3.543 | 4.805 | 4.36 |
| native | wide-32 | compare | 3.749 | 3.975 | 4.415 | 4.74 |
| native | nested-31 | rank | 3.417 | 4.103 | 6.289 | 4.36 |
| native | nested-31 | replay | 3.410 | 3.591 | 3.716 | 4.49 |
| native | nested-31 | compare | 3.975 | 4.335 | 4.672 | 4.86 |
| native | focus-16 | rank | 2.895 | 3.123 | 3.285 | 3.99 |
| native | focus-16 | replay | 2.908 | 3.066 | 3.178 | 3.99 |
| native | focus-16 | compare | 3.153 | 3.310 | 3.395 | 4.24 |
| wasm | chain-any-32 | rank | 123.828 | 132.230 | 136.086 | 97.41 |
| wasm | chain-any-32 | replay | 122.874 | 131.934 | 135.212 | 97.71 |
| wasm | chain-any-32 | compare | 136.809 | 146.468 | 160.559 | 99.27 |
| wasm | wide-32 | rank | 113.921 | 121.587 | 124.507 | 96.36 |
| wasm | wide-32 | replay | 115.819 | 122.058 | 126.674 | 96.86 |
| wasm | wide-32 | compare | 122.974 | 131.907 | 143.223 | 97.45 |
| wasm | nested-31 | rank | 115.918 | 122.823 | 125.677 | 96.37 |
| wasm | nested-31 | replay | 114.093 | 122.744 | 134.974 | 96.30 |
| wasm | nested-31 | compare | 125.312 | 134.019 | 145.736 | 98.06 |
| wasm | focus-16 | rank | 107.200 | 114.223 | 119.512 | 94.70 |
| wasm | focus-16 | replay | 107.190 | 115.511 | 121.475 | 94.91 |
| wasm | focus-16 | compare | 110.458 | 118.268 | 122.099 | 96.35 |

## Single-attempt cells

No percentile is calculated for n=1. A timeout has no memory sample.

| Runtime | Shape | Operation | Outcome | Seconds | Result bytes | Peak MiB |
|---|---|---|---|---:|---:|---:|
| native | chain-any-32 | replay-changed | expected-refusal | 0.005 | 64 | 5.24 |
| native | focus-16 | compare-changed | ok | 0.003 | 2093 | 4.05 |
| native | chain-any-1000 | rank | ok | 8.161 | 156888 | 27.57 |
| native | chain-any-1000 | replay | ok | 8.258 | 30 | 27.51 |
| native | chain-any-1000 | compare | ok | 17.010 | 111087 | 29.99 |
| native | chain-all-1000 | rank | ok | 4.920 | 156888 | 23.91 |
| native | chain-all-1000 | replay | ok | 5.013 | 30 | 24.24 |
| native | chain-all-1000 | compare | ok | 9.646 | 111087 | 25.98 |
| native | chain-fan-1023 | rank | ok | 8.580 | 160460 | 27.84 |
| native | chain-fan-1023 | replay | ok | 8.692 | 30 | 27.50 |
| native | chain-fan-1023 | compare | ok | 17.159 | 113601 | 31.24 |
| native | chain-any-1001 | rank | expected-refusal | 0.010 | 114 | 8.49 |
| native | wide-1024 | rank | ok | 0.022 | 160128 | 10.01 |
| native | wide-1024 | replay | ok | 0.022 | 30 | 9.93 |
| native | wide-1024 | compare | ok | 0.043 | 113223 | 12.14 |
| native | wide-1025 | rank | expected-refusal | 0.010 | 63 | 8.43 |
| wasm | chain-any-32 | replay-changed | expected-refusal | 0.131 | 64 | 95.97 |
| wasm | focus-16 | compare-changed | ok | 0.106 | 2093 | 89.41 |
| wasm | chain-any-1000 | rank | ok | 43.668 | 156888 | 126.00 |
| wasm | chain-any-1000 | replay | ok | 44.336 | 30 | 126.64 |
| wasm | chain-any-1000 | compare | ok | 88.989 | 111087 | 135.04 |
| wasm | chain-all-1000 | rank | ok | 26.389 | 156888 | 126.11 |
| wasm | chain-all-1000 | replay | ok | 26.284 | 30 | 125.55 |
| wasm | chain-all-1000 | compare | ok | 53.450 | 111087 | 128.51 |
| wasm | chain-fan-1023 | rank | ok | 46.643 | 160460 | 130.83 |
| wasm | chain-fan-1023 | replay | ok | 46.889 | 30 | 129.87 |
| wasm | chain-fan-1023 | compare | timeout | 90.059 | 0 | absent |
| wasm | chain-any-1001 | rank | expected-refusal | 0.165 | 114 | 99.96 |
| wasm | wide-1024 | rank | ok | 0.247 | 160128 | 104.96 |
| wasm | wide-1024 | replay | ok | 0.247 | 30 | 105.25 |
| wasm | wide-1024 | compare | ok | 0.317 | 113223 | 109.92 |
| wasm | wide-1025 | rank | expected-refusal | 0.149 | 63 | 99.45 |

## Retained failures

The chain-fan-1023 WASM compare exceeded the 90-second external limit. The first baseline had six truncated outputs and two timeouts, and remains in [its report](baseline-52691735535.md) and its own raw artifact. No result or timeout was replaced.
