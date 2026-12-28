# Implementation Plan: Active TTL Reaper

## Slice 1: Reaper core loop and deterministic tick
**Goal:** Add a background expiration loop that uses index due-key helpers,
injected clock, and timer/tick injection to remove expired entries safely.
**Files:** [CREATE] `internal/storage/mapengine/reaper.go` — reaper lifecycle,
loop, batch expiry removal, stale-entry re-check; [CREATE]
`internal/storage/mapengine/reaper_test.go` — fake clock/timer deterministic
tests, extended-TTL race, close behavior.
**Test contract:** Reaper removes expired keys after fake time advance; does
not remove persistent/renewed keys; close stops goroutine and wait returns;
race detector clean.
**Status:** PLANNED (not yet implemented)

## Slice 2: Storage lifecycle integration
**Goal:** Expose start/stop lifecycle for storage reaper and wire cleanup into
server/binary shutdown.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine.go` — constructor
option to enable reaper, Close/stop method; [MODIFY]
`internal/storage/engine.go` or lifecycle interface if needed; [MODIFY]
`cmd/memory-cache/main.go` — start reaper, stop on shutdown error path;
[CREATE/MODIFY] lifecycle tests in `cmd` or mapengine.
**Test contract:** Integration test starts storage with reaper, expires keys
without client access, stops cleanly; binary graceful shutdown invokes reaper
stop; no goroutine leaks.
**Status:** PLANNED (not yet implemented)

## Slice 3: Concurrency, batch limits, and benchmarks
**Goal:** Stress concurrent reaper + client ops, tune batch bounds, verify no
full-map scan and measure overhead.
**Files:** [MODIFY]
`internal/storage/mapengine/map_engine_bench_test.go` — expiry churn/reaper
benchmark; [MODIFY] `internal/storage/mapengine/map_engine_test.go` —
concurrent reaper/client test.
**Test contract:** High-contention stress test passes with `-race`; benchmark
documents cost; batch bounds prevent long lock holds.
**Status:** PLANNED (not yet implemented)

## Dependencies
- `injectable-clock` for deterministic time.
- `expiration-index` for due-key peek/pop; without index fallback could scan,
  but plan requires index.
- Shutdown integration depends on `shutdown-drain`/existing server shutdown
  lifecycle.
- Observability metrics for expired counts hooks later.

## Verification
- `go test -race ./...`, `go vet ./...`.
- Goroutine leak checks in reaper lifecycle tests.
- Fake clock tests verify no sleeps.
- Shared Redis probes ensure command-visible semantics remain identical while
  background cleanup only changes internal `Len`/memory state.
- Benchmarks compare reaper tick overhead and confirm index-based cleanup.
