# Implementation Plan: Cache Hit/Miss Metrics

## Slice 1: Hit/miss collector fields and snapshot
**Goal:** Add atomic hit/miss counters and snapshot API to shared metrics
collector with reset-per-process semantics and no-op default.
**Files:** [MODIFY] `internal/metrics/metrics.go` — hit/miss fields/increment/
snapshot; [MODIFY] `internal/metrics/metrics_test.go` — concurrent increments
and snapshot tests.
**Test contract:** Atomic increments preserve totals under concurrency; snapshot
includes hit/miss values; nil collector safe.
**Status:** PLANNED (not yet implemented)

## Slice 2: Instrument value-returning read commands
**Goal:** Increment hits/misses once per lookup on GET and planned MGET/GETDEL/
GETEX based on lookup result, excluding errors/writes/internal checks.
**Files:** [MODIFY] `internal/command/registry.go` handler construction to accept
metrics; [MODIFY] `internal/command/handlers.go` GET handler; [MODIFY]
command handlers for MGET/GETDEL/GETEX when present; [CREATE]
`internal/command/hit_miss_test.go` — stub collector/handler tests.
**Test contract:** Existing/empty/binary hit; missing/expired miss; per-key
MGET and duplicate counts; arity/invalid errors don't count; writes don't count;
exact final values.
**Status:** PLANNED (not yet implemented)

## Slice 3: Integration, expiry, and overhead verification
**Goal:** Verify hit/miss behavior over server/expired keys and ensure
negligible overhead; expose via snapshot for metrics-exposure.
**Files:** [MODIFY] `internal/server/server_test.go` or metrics integration
tests — server-level hit/miss counts; [MODIFY] benchmarks for read dispatch
overhead; docs semantics.
**Test contract:** Wire GET sequence yields expected hit/miss snapshot; fake
clock expired read counts miss once; race clean; benchmark no >10% regression.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Shared metrics collector from `connection-command-metrics`.
- `injectable-clock`/`consistent-expiration-semantics` for expired misses.
- `getdel-getex-commands`, `mget-mset-commands` for additional read commands.
- `metrics-exposure` consumes snapshot.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Handler/integration tests for all counted read paths and error exclusions.
- Concurrency/snapshot tests and dispatch benchmark.
- Shared Redis command probe behavior unchanged.
