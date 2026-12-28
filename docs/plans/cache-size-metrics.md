# Implementation Plan: Cache Size Metrics

## Slice 1: Key count and memory usage snapshot wiring
**Goal:** Expose live key count and accounted memory bytes through metrics
collector/storage provider and snapshot API.
**Files:** [MODIFY] `internal/metrics/metrics.go` — cache size fields/provider;
[MODIFY] `internal/storage`/`mapengine` — expose live count and memory usage
using existing/planned `Len` and accounting; [CREATE/MODIFY] metrics/storage
tests for snapshot access and nil metrics.
**Test contract:** Snapshot returns accurate count/bytes at quiescent points;
nil metrics no-op; sharded aggregation sums correctly.
**Status:** PLANNED (not yet implemented)

## Slice 2: Mutation/expiry/eviction integration tests
**Goal:** Verify gauges across all storage lifecycle operations including fake
clock expiry, reaper, and eviction.
**Files:** [MODIFY] storage/metrics integration tests — set/overwrite/del/
GETDEL/lazy expiry/reaper/eviction sequences; [MODIFY] concurrency/race tests.
**Test contract:** Live count excludes expired; usage tracks accounting;
returns to zero after cleanup; concurrent reads/writes race-free and
non-negative.
**Status:** PLANNED (not yet implemented)

## Slice 3: End-to-end exposure hook and docs
**Goal:** Make metrics values available to `metrics-exposure` and verify
server/command flow with overhead checks.
**Files:** [MODIFY] metrics integration/server tests — snapshot after commands;
[MODIFY] docs; optional benchmark.
**Test contract:** Wire command sequence yields expected metrics snapshot;
exposure handler later can read values; no >10% regression; race/vet pass.
**Status:** PLANNED (not yet implemented)

## Dependencies
- `consistent-expiration-semantics` for live `Len`.
- `memory-accounting` for byte accounting.
- `sharded-storage` for aggregate reads.
- Shared metrics collector from `connection-command-metrics`; consumed by
  `metrics-exposure`, plus reaper/eviction lifecycle.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Storage/metrics integration sequences with fake clock.
- Concurrent snapshot/race tests and sharded aggregation.
- Shared Redis command probes unchanged.
