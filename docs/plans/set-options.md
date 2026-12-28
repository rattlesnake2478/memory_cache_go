# Implementation Plan: SET Options (EX, PX, NX, XX)

## Slice 1: Atomic conditional set in storage
**Goal:** Add storage API for conditional set (`NX`/`XX`) with optional TTL,
using expiry-aware existence and one write lock.
**Files:** [MODIFY] `internal/storage/engine.go` — conditional set/TTL method
and result indication; [MODIFY]
`internal/storage/mapengine/map_engine.go` — implement atomic condition check,
value copy, expiry assignment/clear; [MODIFY]
`internal/storage/storagetest/contract.go` — contract cases for NX/XX and TTL.
**Test contract:** Contract tests verify condition success/failure, no mutation
on failure, expired keys treated missing, TTL set/clear, defensive copies,
binary keys, concurrency.
**Status:** PLANNED (not yet implemented)

## Slice 2: SET option parsing and handler
**Goal:** Parse `EX`/`PX`/`NX`/`XX` tokens flexibly, validate errors, call
atomic storage operation, return `+OK` or nil bulk.
**Files:** [MODIFY] `internal/command/handlers.go` — option parser/validation
and new result mapping; [MODIFY] `internal/command/registry.go` — handler
metadata if needed; [CREATE]
`internal/command/set_options_test.go` — table tests for all options/errors/
combinations/order/binary args.
**Test contract:** Handler tests cover EX/PX TTL forwarding, NX/XX success and
nil bulk, exact errors (`syntax error`, integer error, invalid expire time),
case-insensitive options, wrong arity.
**Status:** PLANNED (not yet implemented)

## Slice 3: Wire tests, Redis probes, benchmarks
**Goal:** Verify over TCP and match shared Redis responses.
**Files:** [MODIFY] `internal/server/server_test.go` — wire tests for options
and TTL interaction; [MODIFY] `internal/command/bench_test.go` — optional
benchmarks.
**Test contract:** Wire tests pass; Redis probes for SET EX/PX/NX/XX/errors
match; namespaced keys cleaned.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Existing SET/storage/RESP plans.
- `injectable-clock` for deterministic TTL tests.
- `consistent-expiration-semantics` for expired key treated missing.
- `pttl-expireat-commands` helpful to assert millisecond TTL for PX in wire tests
  (or use storage state/clock).

## Verification
- `go test -race ./...`, `go vet ./...`.
- Shared Redis probes with namespaced keys and cleanup.
- Concurrent NX test (only one winner) under race detector.
- Benchmarks for SET with options and plain SET regression check.
