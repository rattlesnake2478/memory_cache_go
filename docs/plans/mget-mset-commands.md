# Implementation Plan: MGET and MSET Commands

## Slice 1: Storage batch operations
**Goal:** Add atomic multi-key read/write primitives to `Engine`/`MapEngine`
with TTL clearing, lazy expiration, and defensive copies.
**Files:** [MODIFY] `internal/storage/engine.go` — batch `MGet`/`MSet`
signatures or equivalent; [MODIFY]
`internal/storage/mapengine/map_engine.go` — one-lock implementations;
[MODIFY] `internal/storage/storagetest/contract.go` — batch contract cases.
**Test contract:** Contract tests cover ordered values/nils, binary keys,
overwrite/TTL clear, duplicate keys last-wins, expired keys as missing,
defensive copies; race detector clean.
**Status:** PLANNED (not yet implemented)

## Slice 2: MGET/MSET handlers and registry wiring
**Goal:** Register commands and implement argument validation and RESP
array/OK responses.
**Files:** [MODIFY] `internal/command/registry.go` — register `MGET`, `MSET`;
[MODIFY] `internal/command/handlers.go` — handlers; [CREATE]
`internal/command/mget_mset_test.go` — stub tests for ordering, nils, arity,
validation-before-mutation, binary args, case-insensitivity.
**Test contract:** Handler unit tests pass with stub Engine asserting one batch
call and exact RESP values/errors.
**Status:** PLANNED (not yet implemented)

## Slice 3: Wire tests, compatibility probes, benchmarks
**Goal:** Verify over TCP and against Redis; benchmark multi-key dispatch.
**Files:** [MODIFY] `internal/server/server_test.go` — wire tests for MGET/MSET
including nil bulks and TTL clearing; [MODIFY]
`internal/command/bench_test.go` — batch benchmarks; docs/compat notes.
**Test contract:** TCP tests pass; Redis probe results match; probe keys
deleted; benchmarks recorded.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Existing RESP2/command/server/storage plans.
- `injectable-clock` for deterministic expired-key MGET tests.
- `consistent-expiration-semantics` ensures expired keys treated missing.
- `command-metadata` may later validate MSET even-arity centrally.

## Verification
- `go test -race ./...`, `go vet ./...`.
- Shared Redis probes: MSET `OK`, MGET nil/order, odd/empty arity errors, MSET
  clears TTL; namespaced keys cleaned with `KEYS`/`DEL`.
- Wire tests assert RESP `$-1` nil elements (not just CLI blank output).
- Benchmarks for MGET/MSET batch sizes.
