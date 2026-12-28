# Implementation Plan: Graceful Shutdown with In-Flight Command Drain

## Slice 1: Connection state tracking and idle close on shutdown
**Goal:** Track idle vs in-flight command state per connection and close idle
connections promptly when shutdown starts without canceling busy ones.
**Files:** [MODIFY] `internal/server/server.go` — per-connection state/registry,
shutdown signal channel separate from force-close context, close idle path;
[MODIFY] `internal/server/server_test.go` — idle disconnect and no-new-command
tests.
**Test contract:** Idle clients close promptly; after shutdown begins, existing
connections do not start new commands; race detector clean.
**Status:** PLANNED (not yet implemented)

## Slice 2: Deadline-bounded drain and forced close
**Goal:** Let active commands complete and flush replies within shutdown
context; force-close remaining connections and return deadline error on expiry.
**Files:** [MODIFY] `internal/server/server.go` — drain wait/force-close
algorithm, idempotent Shutdown, logging; [CREATE]
`internal/server/shutdown_drain_test.go` — controllable slow-handler tests for
successful drain and timeout force-close using real/injected handlers.
**Test contract:** Slow command reply delivered when deadline sufficient;
timeout case returns context error and closes connection; repeated shutdown and
shutdown-before-serve safe; no goroutine leaks.
**Status:** PLANNED (not yet implemented)

## Slice 3: Binary integration and lifecycle verification
**Goal:** Verify `cmd/memory-cache` signal shutdown benefits from drain and
reports timeout/cleanup clearly.
**Files:** [MODIFY] `cmd/memory-cache/main.go` if additional log/timeout config
needed; [MODIFY] README/docs — document graceful drain behavior; optional
integration test using test server.
**Test contract:** Signal path exits 0 on clean drain; timeout propagates
through `shutdown: %w`; manual check with active client confirms response
before exit.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Existing server lifecycle.
- `server-timeouts` deadlines may interrupt blocked idle reads during shutdown
  and should coordinate with shutdown signals.
- Persistence features may add shutdown flush hooks in later slices.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Deterministic slow-handler drain/timeout tests (channel-synchronized, no
  arbitrary sleeps).
- Goroutine leak checks after shutdown.
- Shared Redis probes unaffected; normal command behavior unchanged.
