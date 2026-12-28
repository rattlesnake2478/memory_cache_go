# Implementation Plan: Connection and Processed Command Metrics

## Slice 1: Metrics collector primitives and snapshot API
**Goal:** Add thread-safe connection/command counters with atomic operations
and immutable snapshot reads, extensible for later metrics features.
**Files:** [CREATE] `internal/metrics/metrics.go` (or similar) — collectors,
snapshot struct/read API, nil/no-op handling; [CREATE]
`internal/metrics/metrics_test.go` — concurrency, increments/decrements,
snapshot tests.
**Test contract:** Concurrent updates/read snapshots race-free; counters
monotonic; active count zero/never negative under balanced updates; snapshot
values exact.
**Status:** PLANNED (not yet implemented)

## Slice 2: Server lifecycle and dispatch instrumentation
**Goal:** Increment active connections on admitted handler start, decrement on
all exits, and count commands at dispatch point according to documented
definition.
**Files:** [MODIFY] `internal/server/server.go` — metrics config/field, hooks in
connection lifecycle and command loop; [MODIFY] `internal/server/server_test.go`
or [CREATE] `internal/server/metrics_test.go` — integration tests across
normal/error/protocol/shutdown paths.
**Test contract:** Active count tracks clients and returns to zero; processed
count includes valid-dispatch commands/unknown/arity errors and excludes
malformed frames per definition; protocol error/shutdown decrement exactly once;
race clean.
**Status:** PLANNED (not yet implemented)

## Slice 3: Performance verification and exposure hook
**Goal:** Verify instrumentation overhead and expose collector snapshot for
`metrics-exposure`; no wire response change yet.
**Files:** [MODIFY] `internal/command/bench_test.go` / server benchmarks or
metrics tests — overhead measurement; docs define metric fields/definitions.
**Test contract:** Benchmarks show acceptable overhead/no >10% regression;
snapshot API available to future INFO/endpoint handler; vet/race pass.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Existing server command loop/lifecycle and test helpers.
- `connection-limits`/`graceful-shutdown-drain` lifecycle paths must call
  metrics consistently.
- `metrics-exposure` consumes collector snapshot; other metrics features share
  the collector package.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Server integration metrics test matrix and shutdown-to-zero check.
- Benchmarks for dispatch/connection overhead.
- Shared Redis command probes unchanged.
