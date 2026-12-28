# Spec: Benchmark Matrix with Pipelines and Key/Value Sizes

## Goal
Create a repeatable benchmark matrix comparing server performance with
`redis-benchmark` under `-P 1` and `-P 16` (and optionally additional pipeline
depths) across different key and value sizes, documenting methodology and
results so optimizations are measured consistently.

## Scope
- Provide a documented benchmark procedure/script that:
  - builds/runs the server on a dedicated local port/address;
  - runs `redis-benchmark` for SET and GET at pipeline depths `-P 1` and
    `-P 16` (same request count, localhost, quiet/CSV output);
  - varies value sizes using benchmark data-size option (`-d` with a documented
    matrix such as 16, 64, 1024, 16384 bytes);
  - varies key sizes using a custom load generator or benchmark client if
    `redis-benchmark` defaults do not change key length sufficiently; document
    exact key-size method and commands;
  - records throughput, p50/p99 latency where available, and CPU/machine
    context; results stored as reports/markdown tables outside source or in
    docs;
  - validates server is healthy during run (`redis-cli PING` once PING exists or
    basic SET/GET probe) and cleans up processes/keys; expected
    `CONFIG` warning from `redis-benchmark` is documented.
- Matrix is reproducible and runnable locally, with clear parameters for
  request count `-n`, clients `-c`, keyspace/random `-r`, and output format.
- Include baseline measurements for current server and optional comparison
  method against Redis shared server? Scope says compare redis-benchmark with
  -P 1/-P16 and sizes, not necessarily Redis server comparison; shared Redis can
  be a reference if desired but do not alter it.

## Non-goals
- CI performance gates with absolute throughput thresholds or shared-runner
  comparisons.
- Production capacity planning, multi-host/network benchmarks, TLS benchmarks.
- Implementing the optimizations being measured (separate optimization plans).
- Replacing Go microbenchmarks for parsing/storage.
- Modifying Redis server configuration.

## Affected layers
- Benchmark scripts/tooling (for example `scripts/bench_matrix.sh` or Go
  benchmark client) — matrix runner/parser, process lifecycle, cleanup.
- Documentation (`README.md`/docs) — methodology, commands, result tables,
  environment notes.
- No production server behavior changes; script uses existing flags/commands.

## Behavior contract
- A single documented command runs the matrix (or clearly enumerates commands)
  and prints/outputs results keyed by operation (SET/GET), pipeline depth (1,
  16), value size, key size, throughput, and latency percentiles.
- Runner uses unique keys/namespaces or flushes only its own keys; never runs
  `FLUSHALL` against shared Redis or unrelated servers; validates server port
  availability before starting and terminates its server process afterward.
- Defaults bound runtime and memory (request count configurable; value sizes
  limited so a run completes in reasonable time).
- The existing `redis-benchmark` `CONFIG` warning is expected/handled and does
  not fail the run.
- Results report machine/tool versions and note that numbers are
  machine-specific; no tests assert absolute throughput.
- Optional comparison notes explain differences between P1 and P16 and key/value
  sizes, consistent with README's existing P1/P16 baseline numbers.

## Redis compatibility
Uses standard Redis client tooling against this RESP2 server; requests are
ordinary SET/GET commands and expected warnings are documented. No Redis server
state is modified (shared Redis used only for behavior probes with namespaced
keys cleaned up). Benchmark keys use a dedicated namespace or isolated local
server instance.

## Acceptance criteria
- Matrix script/procedure produces a complete table for SET/GET × P1/P16 ×
  documented value sizes × key sizes with no leftover server processes or probe
  keys.
- Results reproducible across repeated local runs within normal variance and
  include environment/methodology notes.
- Script fails clearly on missing `redis-benchmark`, port conflict, or server
  startup failure, with cleanup.
- Documentation updated; no production code changes/regression.
- Existing tests/vet pass.

## Tests
- Existing baseline: `internal/protocol/resp2/bench_test.go`,
  `internal/command/bench_test.go`,
  `internal/storage/mapengine/map_engine_bench_test.go`;
  README performance numbers for P1/P16.
- Planned verification: shell/script syntax checks and dry-run/small-n test of
  matrix runner; manual full run recorded; cleanup check (no process/listener
  left, no leftover keys); documentation review.

## Assumptions
- The exact key-size mechanism may be a small Go benchmark client or preserving
  Redis key distribution while varying prefixes; spec requires documenting
  whichever method is used and keeping value-size/pipeline matrix driven by
  `redis-benchmark` where possible.
- Scripts live under `scripts/` or similar and write reports to stdout/docs;
  exact format is implementation detail.
- This feature is planned and not yet implemented.
