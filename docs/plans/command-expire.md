# Implementation Plan: EXPIRE Command

## Slice 1: Storage absolute expiration
**Goal:** Implement `Engine.Expire(key, ttl)` setting/replacing absolute
`expiresAt` in MapEngine and returning whether key was present; lazy expiry
removes keys on later reads.
**Files:** [MODIFY] `internal/storage/engine.go` — `Expire` signature;
[MODIFY] `internal/storage/mapengine/map_engine.go` — write-lock `Expire`
(deletes already-expired entry returning true; otherwise sets
`time.Now().Add(ttl)`); [MODIFY]
`internal/storage/storagetest/contract.go` — `ExpireThenGetAfterDeadline`,
`ExpireMissing`, `ExpireNonPositiveDeletes`, `ExpireResetsTTL`,
`SetClearsTTL`.
**Test contract:** Contract tests pass: expiry after deadline, missing false,
non-positive deletes, reset TTL extension, SET clears TTL.
**Status:** DONE (already implemented)

## Slice 2: EXPIRE handler and intparse validation
**Goal:** Register `EXPIRE`, enforce two arguments, parse seconds using
`intparse.ParseInt32`, map invalid input to Redis error, convert seconds to
duration, and return integer 1/0.
**Files:** [MODIFY] `internal/command/registry.go` — register `EXPIRE`;
[MODIFY] `internal/command/handlers.go` — `handleExpire` arity check,
`intparse.ParseInt32`, `time.Second*time.Duration(ttl)`, error mapping;
[MODIFY] `internal/command/registry_test.go` — `TestExpire`,
`TestExpireNonPositiveDeletes`, `TestExpireInvalidInteger`,
`TestExpireIntegerSyntaxAndRange`, `TestExpireOverflow`; [CREATE] `internal/intparse`
plan for `ParseInt32`.
**Test contract:** Handler tests pass including exact error string and key
intact after failed EXPIRE, + sign acceptance, int32 boundaries, int64 overflow.
**Status:** DONE (already implemented)

## Slice 3: Wire coverage and benchmark
**Goal:** Verify TTL/EXPIRE behavior over TCP, including non-positive expiration,
and measure dispatch cost.
**Files:** [MODIFY] `internal/server/server_test.go` — `TestTTLOverWire`,
`TestExistsAndPersistOverWire`; [MODIFY]
`internal/command/bench_test.go` — `BenchmarkDispatchExpire`; [MODIFY]
`internal/storage/mapengine/map_engine_bench_test.go` — `BenchmarkExpire`,
`BenchmarkGetExpired`.
**Test contract:** Wire tests pass (TTL 9/10 after EXPIRE 10; EXPIRE 0 → TTL -2);
benchmarks execute.
**Status:** DONE (already implemented)

## Dependencies
- Slice 1 depends on `storage-engine` map/lazy-expiry model.
- Slice 2 depends on Slice 1, `intparse` Slice 2 (`ParseInt32`), `resp2` values.
- Slice 3 depends on `tcp-server` and Slices 1–2.

## Verification
- `go test -race ./...` passes.
- `go vet ./...` passes.
- Shared Redis probes documented in `command-expire.md`: missing 0, live 1,
  0/-1 → 1, bad syntax/overflow error message match; identified deviations:
  leading `+` accepted, int32 range enforced (Redis wider), stale physical
  expired key returns 1. Probe keys removed.
- `BenchmarkDispatchExpire`, `BenchmarkExpire`, `BenchmarkGetExpired` run.
