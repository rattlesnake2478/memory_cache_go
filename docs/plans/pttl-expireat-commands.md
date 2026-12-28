# Implementation Plan: PTTL, EXPIREAT, and PEXPIREAT Commands

## Slice 1: Storage absolute-expiry and millisecond TTL API
**Goal:** Extend `storage.Engine`/`MapEngine` to report remaining duration at
millisecond precision and set absolute deadlines using injected `Clock`.
**Files:** [MODIFY] `internal/storage/engine.go` — add absolute expiry method
and millisecond-compatible TTL API; [MODIFY]
`internal/storage/mapengine/map_engine.go` — assign `expiresAt` from absolute
timestamps, validate overflow, lazy cleanup; [MODIFY]
`internal/storage/storagetest/contract.go` — contract cases for absolute
deadlines/millisecond remaining.
**Test contract:** Contract tests with fake clock verify future/past/equal
deadlines, missing keys, persistent keys, expiry removal, and millisecond
remaining values.
**Status:** PLANNED (not yet implemented)

## Slice 2: Command handlers and validation
**Goal:** Register and implement `PTTL`, `EXPIREAT`, `PEXPIREAT` with exact
arity and integer validation errors.
**Files:** [MODIFY] `internal/command/registry.go` — register three commands;
[MODIFY] `internal/command/handlers.go` — handlers, `intparse` timestamp parsing,
duration conversion; [CREATE] `internal/command/pttl_expireat_test.go` — stub
tests for mapping, errors, forwarding; [MODIFY]
`internal/command/bench_test.go` — optional dispatch benchmarks.
**Test contract:** Unit tests cover PTTL `-2`/`-1`/ms, EXPIREAT/PEXPIREAT `1`/`0`,
past timestamps, invalid syntax/overflow, wrong arity, case-insensitive
dispatch, binary keys.
**Status:** PLANNED (not yet implemented)

## Slice 3: Wire tests and Redis compatibility probes
**Goal:** Verify commands over TCP and against shared Redis behavior.
**Files:** [MODIFY] `internal/server/server_test.go` — add wire tests for the
three commands; [CREATE] compatibility probe notes in feature docs if needed.
**Test contract:** TCP responses match RESP expectations; probes with
`__plan_spec__` namespaced keys match Redis and clean up keys.
**Status:** PLANNED (not yet implemented)

## Dependencies
- `injectable-clock` is required for deterministic absolute deadlines and PTTL
  boundary tests.
- `expiration-index`/`active-ttl-reaper` are not required for lazy correctness;
  they extend this feature later.
- Command handlers depend on storage API Slice 1.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Fake-clock contract and handler tests (no sleeps).
- Wire tests in `internal/server`.
- Shared Redis probes using namespaced keys; cleanup verified with `KEYS`.
- Check Redis error messages for invalid/overflow timestamps and arity.
- Benchmarks for new commands if added; no regression in existing
  `BenchmarkDispatch*`.
