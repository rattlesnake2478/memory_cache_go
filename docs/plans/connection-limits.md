# Implementation Plan: Connection Limits and Slow-Client Protection

## Slice 1: Active connection cap and accounting
**Goal:** Add configurable max connections, enforce admission cap without
blocking the accept loop, and account active connections across all exit paths.
**Files:** [MODIFY] `internal/server/server.go` — Config field/validation,
admission gate, accounting/cleanup around `handleConn`, rejection path and
logging; [CREATE] `internal/server/connection_limits_test.go` — cap, slot reuse,
concurrency, and race tests.
**Test contract:** Tests verify N admitted / N+1 rejected, slot release after
disconnect/error, accept loop continues, config validation, and no leaks.
**Status:** PLANNED (not yet implemented)

## Slice 2: Slow-client protection integration
**Goal:** Ensure stalled readers/writers are bounded by shared read/write
deadlines and no unbounded per-connection response buffering exists.
**Files:** [MODIFY] `internal/server/server.go` — wire write deadline and close
path for slow readers; [MODIFY] `internal/server/connection_limits_test.go` —
slow-reader and partial-request tests; depends on `server-timeouts` and
`resp-limits`.
**Test contract:** Slow response reader disconnects within deadline; partial
request times out/limits; concurrent healthy clients and shutdown unaffected.
**Status:** PLANNED (not yet implemented)

## Slice 3: Config/CLI and metrics hooks
**Goal:** Expose max connections/limits via binary flags and prepare optional
rejection counters for observability.
**Files:** [MODIFY] `cmd/memory-cache/main.go` — flags/config validation and
wiring; [MODIFY] README/docs — document capacity behavior; optional metrics
hook in server.
**Test contract:** Startup rejects invalid config; manual/test run enforces
configured cap; future metrics tests can observe rejections.
**Status:** PLANNED (not yet implemented)

## Dependencies
- `server-timeouts` for read/write deadline enforcement.
- `resp-limits` for oversized/slow input bounds.
- `buffered-writer` for bounded output strategy integration.
- `connection-command-metrics` can consume connection/rejection counters.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Stress test connect/disconnect churn and rejection bursts with race detector.
- Goroutine leak checks around shutdown/timeouts.
- Shared Redis probes verify normal command responses unchanged.
