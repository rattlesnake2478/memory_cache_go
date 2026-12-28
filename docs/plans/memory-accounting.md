# Implementation Plan: Memory Accounting and Max Memory

## Slice 1: Per-entry accounting and aggregate usage
**Goal:** Define deterministic memory charge for each entry and maintain
race-free aggregate usage across all storage mutation/removal paths.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine.go` (and shard
structure) — charge calculation, counters, updates on Set/Del/expiry/Persist;
[MODIFY] `internal/storage/engine.go` — memory usage query/config interface;
[MODIFY] `internal/storage/storagetest/contract.go` — accounting delta cases.
**Test contract:** Tests assert exact expected deltas for set/overwrite/delete/
get-empty/binary/large values; usage returns to zero after cleanup; lazy expiry
and persistence operations update counts consistently; concurrency race clean.
**Status:** PLANNED (not yet implemented)

## Slice 2: Max-memory enforcement and OOM errors
**Goal:** Enforce configured budget on memory-growing writes with atomic
rollback/no-mutation behavior and Redis-compatible OOM error.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine.go` — max-memory
config/check under lock, reject path, eviction-policy hook; [MODIFY]
`internal/storage/engine.go` / `internal/command` — error propagation mapped to
`OOM command not allowed when used memory > 'maxmemory'.`; [MODIFY]
`internal/command` tests and `internal/server/server_test.go` — OOM wire test
where applicable; [MODIFY] `cmd/memory-cache/main.go` — max-memory flag/config.
**Test contract:** Boundary/over-budget writes fail without state mutation;
reads allowed; config validation; eviction hook invoked when present; command/
server error string verified.
**Status:** PLANNED (not yet implemented)

## Slice 3: Concurrency, metrics hooks, and benchmarks
**Goal:** Ensure accounting remains accurate under parallel writes and wire
usage into cache-size/metrics features; measure overhead.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine_test.go` —
concurrent accounting stress; [MODIFY]
`internal/storage/mapengine/map_engine_bench_test.go` — accounting overhead
benchmarks; hooks for `cache-size-metrics`/`expiration-eviction-metrics`.
**Test contract:** Parallel mixed operations preserve consistent non-negative
usage; max-memory invariant holds; benchmarks show acceptable overhead and no
correctness race.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Existing storage/sharding and expiration lifecycle.
- `injectable-clock` and `consistent-expiration-semantics` for expiry removal
  accounting.
- `eviction-policy` consumes accounting and provides candidate selection;
  `cache-size-metrics`/`expiration-eviction-metrics` consume counters.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Accounting contract/concurrency tests; max-memory/OOM command/server tests.
- Benchmarks for set/del/large values compared with baseline.
- Shared Redis probes for normal commands unchanged; document OOM intent.
