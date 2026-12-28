# Implementation Plan: Counter Commands (INCR, DECR, INCRBY)

## Slice 1: Atomic storage increment primitive
**Goal:** Add checked int64 increment-by operation preserving TTL and handling
missing/expired/invalid stored values.
**Files:** [MODIFY] `internal/storage/engine.go` — counter operation signature
and error taxonomy; [MODIFY]
`internal/storage/mapengine/map_engine.go` — lock, strict parse, checked
add, format, TTL preserve; [MODIFY]
`internal/storage/storagetest/contract.go` — increment cases.
**Test contract:** Contract tests cover missing/negative/sign, TTL preserve,
invalid stored value unchanged, overflow/underflow, expired key handling,
concurrency sum; race clean.
**Status:** PLANNED (not yet implemented)

## Slice 2: INCR/DECR/INCRBY command handlers
**Goal:** Register commands, validate arity, parse INCRBY delta, map storage
errors to exact RESP errors, return integer result.
**Files:** [MODIFY] `internal/command/registry.go` — register three commands;
[MODIFY] `internal/command/handlers.go` — handlers; [CREATE]
`internal/command/counter_commands_test.go` — stub tests for arity, delta
validation, error strings, forwarding, case-insensitivity.
**Test contract:** Handler tests pass with stubs; error messages match Redis
exactly.
**Status:** PLANNED (not yet implemented)

## Slice 3: Concurrency, wire tests, probes, benchmarks
**Goal:** Verify atomic behavior over TCP/parallel clients and against Redis.
**Files:** [MODIFY] `internal/server/server_test.go` — wire tests;
[CREATE/MODIFY] concurrency tests in mapengine or server; [MODIFY]
`internal/command/bench_test.go` — dispatch benchmark if added.
**Test contract:** Parallel INCR integration produces expected total; TCP
responses/errors match; Redis probes with namespaced keys match; cleanup.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Existing storage/command/server plans and `internal/intparse`.
- `injectable-clock` for deterministic expired-key behavior.
- `consistent-expiration-semantics` for expired-key handling.

## Verification
- `go test -race ./...`, `go vet ./...`.
- Shared Redis probes for values, errors, overflow, TTL preservation; keys
  deleted after.
- Parallel goroutine increment test with race detector.
- Benchmarks for counter dispatch/storage.
