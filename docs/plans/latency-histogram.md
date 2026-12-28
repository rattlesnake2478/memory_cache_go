# Implementation Plan: Command Latency Histogram

## Slice 1: Histogram data structure and snapshot calculations
**Goal:** Implement fixed-bucket thread-safe latency histogram with atomic/
low-contention recording, overflow bucket, sum/count, and percentile snapshot
calculation.
**Files:** [CREATE] `internal/metrics/histogram.go` — bucket definitions,
record/snapshot/percentile logic; [CREATE]
`internal/metrics/histogram_test.go` — boundary/overflow/empty/percentile/
concurrency tests.
**Test contract:** Tests verify exact bucket assignment, total/sum accounting,
overflow, monotonic percentiles, empty behavior, and race-free concurrent
record/snapshot with exact totals.
**Status:** PLANNED (not yet implemented)

## Slice 2: Server command execution instrumentation
**Goal:** Measure dispatched command execution latency in server loop with
injectable timer/clock for tests, excluding protocol errors and idle wait.
**Files:** [MODIFY] `internal/server/server.go` — timing around dispatch and
histogram recording; [MODIFY] metrics/server integration tests — verify
classification/counts with real and stub commands, concurrent clients.
**Test contract:** Every dispatched command (including unknown/arity errors)
records once; protocol errors don't; deterministic injected durations land in
expected buckets; race clean.
**Status:** PLANNED (not yet implemented)

## Slice 3: Exposure integration and overhead verification
**Goal:** Provide snapshot to metrics-exposure and verify recording overhead/
allocations in benchmarks.
**Files:** [MODIFY] `internal/command/bench_test.go` / server benchmark or new
histogram benchmark — allocations/ns per record; [MODIFY] docs semantics;
[CREATE] integration test with metrics-exposure formatting when available.
**Test contract:** Recording allocates zero times; benchmark overhead acceptable
and no >10% dispatch regression; exposure output reflects snapshot counts;
race/vet pass.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Shared metrics collector from `connection-command-metrics`.
- `metrics-exposure` returns histogram values via INFO/endpoint.
- Existing server dispatch loop and test helpers.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Histogram boundary/concurrency unit tests.
- Server integration classification tests.
- Allocation/benchmark check for record path.
- Shared Redis command behavior unchanged.
