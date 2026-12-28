# Spec: TCP Server and Dispatch

## Goal
Accept TCP connections, read one RESP2 command per loop iteration, dispatch to
the command registry, write the RESP response, and support graceful shutdown
with per-connection goroutines.

## Scope
- `server.Config{Addr string}`, `server.New(cfg, registry, logger) *Server`.
- `ListenAndServe` binds `net.Listen("tcp", cfg.Addr)`, stores listener/address
  under mutex, logs listening address, and accepts connections in a loop.
- One goroutine per connection tracked by `sync.WaitGroup`; `Addr()` returns
  actual bound `net.Addr` (useful for port `0` tests) or nil before bind.
- Handler loop:
  - Creates one `resp2.Reader` and one `resp2.Writer` over `net.Conn`.
  - Reads one top-level RESP2 value repeatedly; executes commands sequentially
    per connection; pipelines naturally because reader consumes buffered bytes.
  - Converts value to command via `toCommand`: requires `ArrayValue`,
    non-empty items, first item `BulkStringValue` command name, all remaining
    items `BulkStringValue` args.
  - Dispatches through `command.Registry.Dispatch(cmd, args)`.
  - Writes RESP result immediately with `Writer.WriteValue` (no app buffering).
- Protocol-structure error: sends RESP error and closes connection because
  stream may be desynchronized.
- Read errors: EOF or `net.ErrClosed` return silently; other read errors log
  warning and close without RESP response. Write errors log warning and close.
- Shutdown:
  - Closes listener, cancels server context, closes active connections via
    per-connection watchdog goroutine, waits for handlers bounded by supplied
    context.
  - `Shutdown` idempotent via `sync.Once`.
  - `ListenAndServe` returns nil on graceful shutdown (`net.ErrClosed`) and on
    shutdown-before-serve; returns wrapped bind/accept errors otherwise.
- Command registry:
  - Case-insensitive command map with handlers for `GET`, `SET`, `DEL`,
    `EXPIRE`, `EXISTS`, `PERSIST`, `TTL`, `KEYS`.
  - Unknown command returns `ERR unknown command '<original>'`; handlers return
    RESP errors for wrong arity/arguments without closing connection.

## Non-goals
- Inline protocol / telnet; requests must be RESP2 arrays of bulk strings.
- Authentication, TLS, Unix sockets, IPv6-specific config, or custom listener
  injection.
- Connection limits, idle timeouts, read/write deadlines, backpressure, or
  slow-client protection.
- Maximum RESP nesting depth or simple/error line length limits.
- Application-level output buffering or explicit flush control.
- Draining in-flight commands during shutdown; watchdog closes active
  connections immediately when server context is cancelled.
- `PING`, `QUIT`, `HELLO`, `CONFIG`, `SCAN`, `INFO`, `AUTH`, transactions,
  pub/sub, or RESP3.
- Metrics/observability beyond slog logs.

## Affected layers
- `internal/server` — `server.go`: listener lifecycle, `Serve`, `handleConn`,
  `toCommand`, watchdog, `Shutdown`, `Addr`, `Config`.
- `internal/command` — `registry.go`: `Handler`, `Registry`, `New(e)`,
  `Dispatch(cmd, args)`; `handlers.go` command implementations.
- `internal/protocol/resp2` — `Reader.ReadValue`, `Writer.WriteValue`, RESP
  error/value construction.
- `internal/storage`, `internal/storage/mapengine` — state accessed through
  handlers.
- `cmd/memory-cache` — constructs server, runs `ListenAndServe` in goroutine,
  calls `Shutdown` on signal.

## Behavior contract

### Lifecycle

- `New` creates cancellable context, stores config/registry/logger; does not
  bind network.
- `ListenAndServe`:
  - Bind failure → `fmt.Errorf("listen %s: %w", cfg.Addr, err)`.
  - Stores listener/addr, checks context; if already cancelled closes listener
    and returns nil.
  - Logs `server listening` with `addr`.
  - Accept loop: on `errors.Is(err, net.ErrClosed)` returns nil; other accept
    errors return `fmt.Errorf("accept: %w", err)`.
  - Each accepted conn increments waitgroup and runs `handleConn`.
- `Shutdown(ctx)`:
  - Uses `once.Do`: logs `shutting down`; closes listener if non-nil (ignores
    `net.ErrClosed`, wraps other close errors); cancels context; waits for
    handlers; returns `nil` on completion, ctx error on timeout. Second calls
    return nil (once skipped).
- `Addr()` is lock-protected; nil until listener bound.

### Connection handling

- `handleConn` defers `conn.Close()`; logger sublogger includes `remote`.
- Watchdog goroutine selects on `s.ctx.Done()` (closes conn) or `stop` channel
  (closed on return) to avoid leaking goroutine.
- Read loop:
  - `io.EOF` → return cleanly (client closed).
  - `net.ErrClosed` → return quietly (shutdown closed conn).
  - Any other read/parse error → log warning `read error`, return without
    sending RESP.
  - `toCommand` error → write RESP error value and return (connection closes).
  - Else dispatch and `WriteValue(result)`; on write error log warning and
    return.
- Commands on one connection are strictly sequential; different connections
  run concurrently, with storage mutex serializing state changes.

### `toCommand` validation

| Input | RESULT |
| --- | --- |
| non-array top-level value | `ERR Protocol error: expected array` |
| empty array | `ERR Protocol error: empty command` |
| first item not bulk string | `ERR Protocol error: command name must be a bulk string` |
| any later item not bulk string | `ERR Protocol error: argument must be a bulk string` |
| valid array of bulk strings | `(string(first), remaining bytes)` |

Command name bytes are converted to `string`; argument `[]byte` slices reference
parser buffers. Validation error writes the RESP error and closes connection.

### Dispatch

- `Dispatch(cmd string, args [][]byte) resp2.Value`:
  - `strings.ToUpper(cmd)` lookup in handler map.
  - Unknown → `resp2.Error(fmt.Sprintf("ERR unknown command '%s'", cmd))`.
  - Handler invoked with args excluding command name; handlers return RESP values
    (including RESP errors) and never Go errors.
- Known command wrong arity → command-specific RESP error, connection stays
  open (verified over wire).
- Incomplete RESP input yields parser error, logged and connection closed
  without RESP response (except structural `toCommand` errors above which send
  RESP error first).

## Redis compatibility
- `redis-cli -h redis` probes confirmed command arity error strings match for
  `GET`, `SET`, `DEL`, `EXISTS`, `EXPIRE`, `PERSIST`, `TTL`, `KEYS`.
- Unknown command difference observed: Redis 7 replies
  `ERR unknown command 'FOO', with args beginning with: ` while this server
  replies `ERR unknown command 'FOO'` (the command name is preserved in its
  original case). Both are RESP errors and preserve the connection.
- Standard redis-cli works against this server (README quickstart); pipelined
  commands are processed sequentially and replies written in order.
- `redis-benchmark` connects and benchmarks `SET`/`GET`; it prints
  `WARNING: Could not fetch server CONFIG` because `CONFIG` is not implemented
  (documented in README).
- Protocol errors (`expected array`, etc.) are server-specific hardening beyond
  normal RESP2 command traffic; behavior is to reply with RESP error then close.
- Unix inline protocol and Redis 7 `HELLO`/RESP3 negotiation are unsupported;
  redis-cli falls back to RESP2 array commands.

## Acceptance criteria
- Server binds configured address, exposes `Addr()` after bind, and serves
  multiple sequential commands on one connection.
- `SET`/`GET`, `DEL` multi-key, `TTL`, `KEYS`, `EXISTS`, `PERSIST` work over
  real TCP as tested in `server_test.go`.
- Pipelined commands written back-to-back produce ordered responses.
- Unknown command returns RESP error and keeps connection usable; wrong arity
  returns exact command error and keeps connection usable.
- Non-array top-level input returns `Protocol error` RESP error and server
  closes connection on next read.
- Multiple concurrent clients complete without races; `-race` passes.
- `Shutdown` causes `ListenAndServe` to return nil; cleanup works; active
  connection handlers exit; second shutdown call safe.
- `go vet ./...` passes.

## Tests
- `internal/server/server_test.go`: `TestSetGetRoundTrip`, `TestGetMissing`,
  `TestDel`, `TestDelMultipleOverWire`, `TestTTLOverWire`, `TestKeysOverWire`,
  `TestExistsAndPersistOverWire`, `TestPipelinedCommands`,
  `TestUnknownCommandOverWire`, `TestWrongArgCountOverWire`,
  `TestProtocolErrorClosesConnection`, `TestConcurrentClients`,
  `TestGracefulShutdown`, `TestListenAndServeReturnsNilOnShutdown`
  (plus helpers `startServer`, `dial`, `send`, `recv`).
- `internal/command/registry_test.go`: `TestUnknownCommand`,
  `TestCommandCaseInsensitive`, all command tests (`TestSetThenGet`,
  `TestGetMissingReturnsNilBulk`, `TestSetWrongArgs`, `TestGetWrongArgs`,
  `TestDelWrongArgs`, `TestDel`, `TestDelMultipleKeys`,
  `TestDelDuplicateKeysCountedOnce`, `TestExpire`,
  `TestExpireNonPositiveDeletes`, `TestExpireInvalidInteger`,
  `TestExpireIntegerSyntaxAndRange`, `TestExpireOverflow`, `TestSetEmptyValue`).
- Command-specific test files: `exists_persist_test.go`, `ttl_test.go`,
  `keys_test.go`.
- Benchmarks: `internal/command/bench_test.go` (`BenchmarkDispatchGetHit`,
  `BenchmarkDispatchGetMiss`, `BenchmarkDispatchSet`,
  `BenchmarkDispatchExpire`, `BenchmarkDispatchDelMissing`,
  `BenchmarkDispatchKeys`); README reports `redis-benchmark` results for
  `SET`/`GET` with and without pipelining.

## Assumptions
- No automated test directly asserts logs or watchdog behavior beyond shutdown
  completion; `TestGracefulShutdown` mostly exercises normal connection cleanup
  and `TestListenAndServeReturnsNilOnShutdown` checks server stop.
- Shutdown closing active connections immediately (rather than letting
  in-flight commands finish) is documented as current behavior/trade-off in
  `ARCHITECTURE.md`; accepted for this learning project.
- README's benchmark numbers are machine-specific observations; not automated
  acceptance thresholds.
- README's pipelining paragraph says "responses are flushed once per command
  batch"; code has no buffered writer or flush layer — `Writer.WriteValue`
  writes each reply directly to `net.Conn` (TCP may coalesce writes), which
  matches `ARCHITECTURE.md`'s note that there is no application-level flush.
- `ARCHITECTURE.md` is stale regarding available commands, but its server
  lifecycle and wire-path description matches current `server.go`.
