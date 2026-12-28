# Spec: Idle Timeout and Read/Write Deadlines

## Goal
Prevent idle or stalled clients from holding connections/goroutines forever by
configuring an idle connection timeout and per-operation read/write deadlines.

## Scope
- Server configuration fields for:
  - idle timeout between complete commands (zero disables);
  - per-read deadline covering reading one RESP command;
  - per-write deadline covering writing one RESP response.
- For each connection, set/clear deadlines around reads and writes using
  `net.Conn.SetReadDeadline`/`SetWriteDeadline`; idle timeout applies while
  waiting for the next command and is refreshed after each handled command.
- On timeout, log a warning with remote address/reason and close the connection;
  close is treated as normal client timeout rather than server crash.
- Idle timeout may send no RESP response (partial command may already be in
  flight); behavior must avoid leaking goroutines/watchdogs.
- Defaults preserve existing blocking behavior unless configured, or use
  documented safe defaults chosen during implementation; configuration wiring
  (including binary flags if needed) is explicit and validated.
- Shutdown still interrupts blocked reads promptly.

## Non-goals
- Application-level `PING` keepalive loop or TCP keepalive tuning.
- Slow-client output buffering/backpressure limits (covered by
  `connection-limits`/`buffered-writer`).
- Connection limits (separate feature), authentication timeouts, or per-command
  execution deadlines.
- Changing RESP protocol or command behavior for active clients.
- Timeout of in-flight command execution itself (graceful drain separate).

## Affected layers
- `internal/server` — `Config` timeout fields, validation/defaults,
  per-connection deadline management in `handleConn`.
- `cmd/memory-cache` — flags/config parsing for timeout settings if exposed.
- Tests in `internal/server` and optionally binary flag tests.
- No storage/command/protocol encoding changes.

## Behavior contract
- Zero/negative timeout values mean disabled or are rejected by config
  validation; documented consistently (suggested: zero disables deadlines,
  negative rejected at construction/startup).
- Idle timeout: if no next command arrives within the configured duration after
  the previous response, the connection is closed and handler returns; no
  goroutine leak and waitgroup decrements.
- Read timeout: if a command frame is partially read and no progress completes
  within the read deadline, connection closes with logged timeout; other
  connections unaffected.
- Write timeout: if the client does not accept response bytes within the write
  deadline, connection closes and handler returns; server does not block
  shutdown indefinitely.
- Deadlines are reset appropriately after each successful read/write so slow
  but active pipelined clients are not falsely timed out by an old deadline.
- Timeout errors (`net.Error` timeout) are distinguished from EOF/shutdown
  close in logs; connection cleanup uses existing WaitGroup/watchdog discipline.
- Shutdown closing the connection remains prompt even when deadlines are set;
  `Shutdown(ctx)` behavior unchanged except no longer waiting forever for
  silent clients.

## Redis compatibility
Redis offers a client idle timeout (`timeout` config) closing idle clients and
network deadlines for stalled connections; wire behavior for active clients is
unchanged. Commands and RESP2 responses remain identical to shared Redis probes.
No new command is added.

## Acceptance criteria
- Configuring short idle timeout closes an idle TCP client within bounded time
  and allows new clients to connect normally.
- Configured read deadline aborts an incomplete command read; write deadline
  aborts a client that does not read a large response.
- Active command sequences and pipelining continue working with deadlines
  configured (deadlines refreshed correctly).
- Timeout tests are deterministic via short timeouts/hooks and run under
  `-race` without goroutine leaks.
- Default configuration preserves all existing server tests.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: `internal/server/server_test.go`
  (`TestSetGetRoundTrip`, `TestPipelinedCommands`, `TestConcurrentClients`,
  `TestGracefulShutdown`, `TestListenAndServeReturnsNilOnShutdown`).
- Planned new tests: idle timeout disconnect, partial-frame read timeout,
  stalled-writer write timeout, deadline refresh across multiple commands,
  shutdown with blocked readers, config validation/default tests, goroutine
  leak check (goleak or explicit waitgroup), short-timeout correctness under
  race detector.

## Assumptions
- Deadline settings live in `server.Config`; optional CLI flags follow the
  existing flag pattern. Exact flag names and default durations are design
  choices to document once implemented.
- Idle timeout is measured between commands via read deadline; per-read
  deadline can share the same mechanism when idle timeout is configured, with
  separate fields if both are needed.
- Tests may use explicit small durations (tens of milliseconds) and injected
  clocks/timers only if exposed; avoid flaky timing by using large margins and
  bounded waits.
- This feature is planned and not yet implemented.
