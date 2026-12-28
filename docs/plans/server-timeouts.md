# Implementation Plan: Idle Timeout and Read/Write Deadlines

## Slice 1: Server config and per-connection deadlines
**Goal:** Add validated timeout configuration and apply idle/read/write
deadlines around connection read/write operations.
**Files:** [MODIFY] `internal/server/server.go` — Config fields, helpers to
set/clear deadlines, integrate into `handleConn`, distinguish timeout errors in
logging; [CREATE] `internal/server/timeouts_test.go` — TCP tests for idle,
partial-read, stalled-write, and active-client behavior.
**Test contract:** Tests assert idle/partial/stalled clients disconnect within
bounded time, active/pipelined clients succeed with deadlines configured, and
timeouts do not affect other connections.
**Status:** PLANNED (not yet implemented)

## Slice 2: Shutdown and lifecycle integration
**Goal:** Ensure timeout-blocked handlers exit promptly on shutdown without
goroutine leaks and keep existing graceful shutdown semantics.
**Files:** [MODIFY] `internal/server/server.go` — cleanup/watchdog interaction
with deadlines; [MODIFY] `internal/server/server_test.go` — shutdown with idle
and stalled clients; optional leak test dependency.
**Test contract:** `Shutdown(ctx)` completes within bound with idle/blocked
clients; no leaked goroutines; race detector clean.
**Status:** PLANNED (not yet implemented)

## Slice 3: Binary configuration and documentation
**Goal:** Expose timeout flags/config through `cmd/memory-cache` if selected and
document defaults/validation.
**Files:** [MODIFY] `cmd/memory-cache/main.go` — flags for timeout values,
parse durations, wire into server.Config; [MODIFY] README/docs — document
flags and defaults; optional command/main tests if testable.
**Test contract:** Invalid durations fail startup clearly; zero disables;
manual/automated startup with small timeout closes idle client.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Existing TCP server lifecycle and tests.
- `graceful-shutdown-drain` shares connection state but timeout cleanup can land
  independently.
- `connection-limits` may reuse write deadlines for slow-client protection.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Timeout tests use bounded waits and run repeatedly to check flakiness.
- Goroutine leak checks around disconnect/shutdown.
- Shared Redis probes confirm active command responses unchanged.
