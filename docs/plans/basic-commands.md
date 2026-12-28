# Implementation Plan: Basic Commands (PING, TYPE, STRLEN, APPEND)

## Slice 1: PING and TYPE handlers
**Goal:** Register `PING` and `TYPE`; implement RESP replies and arity errors.
**Files:** [MODIFY] `internal/command/registry.go` — register `PING`, `TYPE`;
[MODIFY] `internal/command/handlers.go` — handlers using dispatch/arity;
[MODIFY] `internal/storage/engine.go` and
`internal/storage/mapengine/map_engine.go` — existence/type query if needed;
[CREATE] `internal/command/basic_commands_test.go` — unit tests.
**Test contract:** PING no-arg `+PONG`, PING message bulk, PING >1 error; TYPE
`none`/`string`; wrong arity errors; case-insensitive dispatch.
**Status:** PLANNED (not yet implemented)

## Slice 2: STRLEN and append storage primitive
**Goal:** Add byte-length query and atomic TTL-preserving append operation to
storage; expose `STRLEN` and `APPEND` commands.
**Files:** [MODIFY] `internal/storage/engine.go` — `StrLen`/`Append` (or
equivalent) interface methods; [MODIFY]
`internal/storage/mapengine/map_engine.go` — implementation with lock,
defensive copy, TTL preservation; [MODIFY] `internal/command/registry.go` and
`handlers.go` — register handlers; [MODIFY]
`internal/storage/storagetest/contract.go` — append/strlen contract cases;
[MODIFY] `internal/command/basic_commands_test.go` — handler tests.
**Test contract:** STRLEN byte lengths/missing 0; APPEND create/append/length/
TTL preserved/binary/empty cases; contract tests and race pass.
**Status:** PLANNED (not yet implemented)

## Slice 3: Wire and compatibility verification
**Goal:** Add TCP tests and Redis comparison probes for all four commands.
**Files:** [MODIFY] `internal/server/server_test.go` — basic command wire
tests; [MODIFY] `internal/command/bench_test.go` — dispatch benchmarks if
added.
**Test contract:** Wire replies match RESP expectations; Redis probes PING/
TYPE/STRLEN/APPEND match documented table; namespaced keys deleted.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Existing RESP2 and command registry/server plans.
- `injectable-clock`/expiration semantics for deterministic expired-key TYPE
  behavior.
- `command-metadata` may later centralize arity checks (this feature can keep
  handler checks first).

## Verification
- `go test -race ./...`, `go vet ./...`.
- Storage contract suite additions pass.
- Shared Redis probes with namespaced keys and cleanup (`PING`, `PING msg`,
  `PING a b`, `TYPE`, `STRLEN`, `APPEND` TTL preservation).
- Benchmarks for dispatch/APPEND/STRLEN if added.
