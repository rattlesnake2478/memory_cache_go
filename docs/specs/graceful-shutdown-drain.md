# Spec: Graceful Shutdown with In-Flight Command Drain

## Goal
Make graceful shutdown honest: stop accepting new connections, let currently
executing commands finish within the shutdown deadline, then explicitly
interrupt remaining connections if the deadline expires instead of silently
canceling all connections immediately.

## Scope
- Shutdown sequence:
  1. Stop accepting new connections and close the listener.
  2. Prevent new commands from starting on existing connections while allowing
     the currently executing command (if any) to complete and send its reply.
  3. Close connections that are idle/waiting for input promptly.
  4. Wait for active command handlers until the supplied shutdown context
     deadline; if it expires, force-close remaining connections and return the
     deadline/context error.
  5. Return nil when all handlers finish within the deadline, maintaining
     idempotent `Shutdown(ctx)` behavior.
- Track per-connection state (idle vs in-flight command) and expose safe
  cancellation/close hooks so watchdog logic cannot cut off an in-flight command
  before the grace deadline.
- `ListenAndServe` continues returning nil on graceful shutdown and wrapped
  errors on listener failures.
- `cmd/memory-cache` continues using a bounded 5-second shutdown context (or
  configurable timeout) and logs clean/timeout outcomes; server binary exits
  accordingly without hanging.

## Non-goals
- Persistence flush/checkpoint on shutdown (persistence features own their own
  lifecycle hooks).
- Zero-downtime socket handoff, hot restart, systemd socket activation.
- Draining clients that keep sending new commands during shutdown indefinitely.
- Changing command execution cancellation semantics: individual storage
  operations remain atomic and fast; no mid-command rollback protocol.
- HTTP health endpoints or load balancer integration.

## Affected layers
- `internal/server` — connection lifecycle/state tracking, `Shutdown(ctx)`
  drain algorithm, watchdog/close coordination, logging.
- `cmd/memory-cache` — shutdown timeout configuration/logging if exposed;
  already calls `Shutdown` on signal.
- Tests in `internal/server` and optionally binary integration.
- No RESP/storage/command wire changes.

## Behavior contract
- On `Shutdown(ctx)`:
  - Listener is closed; accept loop exits returning nil.
  - Idle connections waiting in `ReadValue` are closed/woken promptly.
  - A connection executing a command is allowed to finish dispatch and write
    its RESP response; after that the connection is closed (no new command
    starts once shutdown begins).
  - If all active commands finish before `ctx` is done, `Shutdown` returns nil
    and all handler goroutines exit.
  - If `ctx` expires first, remaining connections are force-closed, handlers
    return/unblock, and `Shutdown` returns `ctx.Err()` (or wrapped equivalent)
    indicating forced termination.
- Shutdown called before `ListenAndServe` binds still causes serve to return
  nil and shuts down cleanly.
- Repeated `Shutdown` calls are safe; behavior consistent with current
  `sync.Once` semantics (first result or documented idempotent nil).
- No new commands accepted after shutdown starts; race between accept and
  shutdown either cleanly rejects/closes connection or completes handshake then
  closes without invoking command.
- No goroutine leaks/watchdog leaks; waitgroup reaches zero; race detector
  clean under concurrent clients and shutdown.
- Log messages indicate shutdown start, completion, and timeout/forced close.

## Redis compatibility
Redis handles SIGTERM with controlled shutdown; this feature preserves all
RESP command responses and simply improves connection lifecycle during server
stop. Shared Redis probes are unaffected. `cmd/memory-cache` still exits 0 on
clean signal-driven shutdown and nonzero on server/listener errors per existing
binary contract.

## Acceptance criteria
- A test handler blocked on a controllable channel completes during shutdown
  when deadline is sufficient and its response is received by the client.
- With deadline expiring first, the blocked handler/connection is forced closed
  and `Shutdown` returns a deadline/context error within bounded time.
- Idle clients disconnect promptly; no new commands execute after shutdown
  starts.
- Concurrent clients + shutdown passes `-race`; goroutine leak tests pass.
- Existing `TestGracefulShutdown` and
  `TestListenAndServeReturnsNilOnShutdown` remain green (updated if semantics
  require).
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: `internal/server/server_test.go`
  (`TestGracefulShutdown`, `TestListenAndServeReturnsNilOnShutdown`,
  `TestConcurrentClients`, `TestPipelinedCommands`),
  `cmd/memory-cache/main.go` signal/shutdown path.
- Planned new tests: controlled slow command finishes within deadline and reply
  delivered; deadline expiry forces close and returns error; idle connection
  closed; no new command starts after shutdown; shutdown-before-serve; repeated
  shutdown; race/goroutine leak test; binary shutdown timeout note/manual check.

## Assumptions
- A command is "in-flight" from after full RESP parse/toCommand through writing
  its response; shutdown allows that unit to complete.
- The existing synchronous per-connection loop means drain requires tracking
  idle vs busy state rather than canceling mid-handler context.
- Current 5-second timeout in `cmd/memory-cache` remains the default binary
  drain bound unless made configurable.
- This feature is planned and not yet implemented; current code closes active
  connections immediately via its watchdog.
