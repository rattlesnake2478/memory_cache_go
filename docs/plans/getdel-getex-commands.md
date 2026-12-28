# Implementation Plan: GETDEL and GETEX Commands

## Slice 1: Atomic storage operations for get-and-mutate
**Goal:** Add `Engine`/`MapEngine` primitives that atomically return a value
while deleting it or applying a TTL change/persist under one write lock.
**Files:** [MODIFY] `internal/storage/engine.go` — add get-del and get-with-
expiry methods and result types; [MODIFY]
`internal/storage/mapengine/map_engine.go` — implement with expiry checks,
clock, lazy cleanup, TTL set/clear, defensive copies; [MODIFY]
`internal/storage/storagetest/contract.go` — contract cases for live/missing/
expired/binary/TTL behavior.
**Test contract:** Contract tests verify atomic delete/return, TTL unchanged
without option, TTL set/replace/persist, expired key returns missing and is
removed, missing key not created, and caller slices cannot mutate storage.
**Status:** PLANNED (not yet implemented)

## Slice 2: Command handlers and option parsing
**Goal:** Register `GETDEL` and `GETEX`, validate arity, parse options and
integers, map storage results, and return exact Redis-compatible errors.
**Files:** [MODIFY] `internal/command/registry.go` — register both commands;
[MODIFY] `internal/command/handlers.go` — handlers and GETEX option parser
using `intparse`; [CREATE] `internal/command/getdel_getex_test.go` — stub
Engine tests for forwarding, expiration conversion, errors, case-insensitivity.
**Test contract:** Handler tests cover GETDEL value/nil/arity; GETEX no-option,
EX/PX/EXAT/PXAT/PERSIST, syntax errors, invalid/non-positive TTL values,
missing keys, and exact error strings.
**Status:** PLANNED (not yet implemented)

## Slice 3: Wire tests, compatibility probes, benchmarks
**Goal:** Verify commands over TCP and against shared Redis behavior.
**Files:** [MODIFY] `internal/server/server_test.go` — wire tests for GETDEL
and GETEX including nil bulk; [MODIFY] `internal/command/bench_test.go` —
optional dispatch benchmarks; [MODIFY] docs — record probe results if needed.
**Test contract:** TCP tests pass with RESP2 framing; Redis probes documented
in the spec match; namespaced probe keys are deleted.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Existing `command-get`/`command-set`/`command-expire` behavior and RESP plans.
- `injectable-clock` for deterministic TTL calculations.
- `pttl-expireat-commands` provides absolute-time conventions and PTTL for
  wire assertions.
- `consistent-expiration-semantics` for expired-key behavior.

## Verification
- `go test -race ./...` and `go vet ./...` pass.
- `redis-cli -h redis` probes use `__plan_spec__` namespaced keys; verify
  GETDEL removal, GETEX option/TTL matrix, and arity/syntax errors; delete
  probe keys and confirm `KEYS __plan_spec__:*` is empty.
- Benchmarks for dispatch and storage get-mutate operations run with
  `-benchmem`.
