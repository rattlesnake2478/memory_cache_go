# Implementation Plan: TCP Server and Dispatch

## Slice 1: Command registry and dispatch layer
**Goal:** Provide case-insensitive command lookup, handler abstraction, argument
forwarding, and RESP error for unknown commands and wrong arity.
**Files:** [CREATE] `internal/command/registry.go` — `Handler`, `Registry`,
`New`, `Dispatch`; [CREATE] `internal/command/handlers.go` — GET/SET/DEL/EXPIRE
handlers initially; [CREATE] `internal/command/registry_test.go` — dispatch,
case-insensitivity, unknown command, arity/error tests.
**Test contract:** `TestUnknownCommand`, `TestCommandCaseInsensitive`,
`TestDelWrongArgs`, `TestGetWrongArgs`, `TestSetWrongArgs`, initial command
behavior tests pass.
**Status:** DONE (already implemented)

## Slice 2: TCP listener, per-connection loop, and RESP command conversion
**Goal:** Bind TCP listener, accept connections concurrently, parse RESP2 values,
validate array-of-bulk-string command structure, dispatch synchronously per
connection, write replies; expose `Addr()`.
**Files:** [CREATE] `internal/server/server.go` — `Config`, `Server`, `New`,
`ListenAndServe`, accept loop, `handleConn`, `toCommand`;
[CREATE] `internal/server/server_test.go` — helpers `startServer`, `dial`,
`send`, `recv`; round-trip, missing, DEL, TTL, KEYS, EXISTS/PERSIST,
pipelining, unknown/wrong-arg, protocol error, concurrent clients tests.
**Test contract:** `TestSetGetRoundTrip`, `TestGetMissing`, `TestDel`,
`TestDelMultipleOverWire`, `TestTTLOverWire`, `TestKeysOverWire`,
`TestExistsAndPersistOverWire`, `TestPipelinedCommands`,
`TestUnknownCommandOverWire`, `TestWrongArgCountOverWire`,
`TestProtocolErrorClosesConnection`, `TestConcurrentClients` pass.
**Status:** DONE (already implemented)

## Slice 3: Graceful shutdown, watchdog, and lifecycle robustness
**Goal:** Support idempotent `Shutdown(ctx)` closing listener, cancelling context,
closing active connections via watchdog, and waiting for handlers bounded by
context; handle shutdown-before-serve and return nil from `ListenAndServe` on
graceful close.
**Files:** [MODIFY] `internal/server/server.go` — context/cancel, `once`, `mu`,
`wg`, watchdog goroutine, shutdown select; [MODIFY]
`internal/server/server_test.go` — `TestGracefulShutdown`,
`TestListenAndServeReturnsNilOnShutdown`; [CREATE]
`cmd/memory-cache/main.go` (separate plan) wires signal -> shutdown.
**Test contract:** Shutdown tests pass; cleanup in `startServer` asserts
`Shutdown` no error and `ListenAndServe` returns nil; race detector clean.
**Status:** DONE (already implemented)

## Slice 4: Command set expansion (cross-plan integration)
**Goal:** Register and wire new commands (`EXISTS`, `PERSIST`, `TTL`, `KEYS`)
through same dispatch path without server protocol changes.
**Files:** [MODIFY] `internal/command/registry.go` — register new handlers;
[MODIFY] `internal/command/handlers.go` — new handlers; [MODIFY]
`internal/server/server_test.go` — add wire tests for TTL, KEYS,
EXISTS/PERSIST; [CREATE] `internal/command/exists_persist_test.go`,
`ttl_test.go`, `keys_test.go`.
**Test contract:** Corresponding command and server tests pass; README updated
with command table (documentation only).
**Status:** DONE (already implemented)

## Dependencies
- Slice 2 depends on Slice 1, `resp2-protocol` reader/writer, and
  `storage-engine`/`mapengine` for handlers.
- Slice 3 depends on Slice 2 and is consumed by `cmd-memory-cache` plan.
- Slice 4 depends on command-specific plans (EXISTS, PERSIST, TTL, KEYS) and
  Slice 2 dispatch.

## Verification
- `go test -race ./...` passes, including concurrent clients and shutdown.
- `go vet ./...` passes.
- Real TCP tests in `internal/server/server_test.go` cover pipelining and
  protocol error connection close.
- Shared Redis probes verified arity error messages match; unknown command error
  differs (Redis adds args suffix), documented.
- README `redis-benchmark` runs against binary (SET ~96k req/s, GET ~86k req/s;
  pipelined `-P 16` ~440k/~173k); `CONFIG` warning expected.
