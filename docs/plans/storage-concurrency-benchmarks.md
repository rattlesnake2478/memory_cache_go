# Implementation Plan: Storage Concurrency Benchmarks and Hot-Key Contention Tests

## Slice 1: Benchmark matrix and helpers
**Goal:** Add configurable parallel benchmark workloads for distinct keys,
small hot sets, and single hot key across reads/writes/mixed operations and
shard counts.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine_bench_test.go` —
workload helpers, benchmark matrix with `RunParallel`, `-benchmem`; [CREATE]
optional testdata/key generator; docs benchmark command notes.
**Test contract:** Benchmarks compile/run cleanly with `-cpu=1,2,4,8` and
`-benchmem`; distinct/hot-key results measurable; no leftover goroutines.
**Status:** PLANNED (not yet implemented)

## Slice 2: Concurrency correctness and deadlock tests
**Goal:** Add high-contention correctness/stress tests with expected final
states and deadlock guards for multi-key and hot-key operations.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine_test.go` — parallel
Set/Get/Del/Exists/TTL/mixed tests, concurrent atomic flush/counter tests where
available, conflicting multi-key lock-order stress with timeout; [MODIFY]
fuzz tests for parallel invariant if useful.
**Test contract:** Tests pass under `-race`; final state matches expected
semantics; no deadlock/timeouts; race detector clean.
**Status:** PLANNED (not yet implemented)

## Slice 3: Results documentation and comparison workflow
**Goal:** Document how to run/compare benchmarks with benchstat, record sample
hot-key vs distinct-key findings, and integrate shard-count comparisons.
**Files:** [MODIFY] README/docs — commands, sample results, hardware context,
interpretation; [MODIFY] benchmarks for single-shard vs multi-shard when
sharding available.
**Test contract:** Sample runs reproducible; no absolute thresholds asserted;
benchmark suite remains stable.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Existing storage tests/benchmarks.
- `sharded-storage` provides multi-shard configuration for comparisons.
- `memory-accounting`/`eviction-policy`/`active-ttl-reaper` add overhead
  workloads once implemented.
- `cpu-allocation-profiling` may capture profiles for contended paths.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Run benchmark matrix with `-cpu=1,2,4,8 -benchmem`; compare via benchstat.
- Deadlock stress tests with bounded timeout.
- Shared Redis behavior probes unaffected.
