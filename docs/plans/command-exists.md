# Implementation Plan: EXISTS Command

## Slice 1: Storage existence counting with lazy expiry
**Goal:** Implement `Engine.Exists(keys ...[]byte) int` counting live
occurrences, counting duplicates, and removing expired entries encountered.
**Files:** [MODIFY] `internal/storage/engine.go` — add `Exists`;
[MODIFY] `internal/storage/mapengine/map_engine.go` — write-lock loop deleting
expired entries and incrementing count per live occurrence; [MODIFY]
`internal/storage/storagetest/contract.go` — `ExistsMissing`,
`ExistsCountsLiveKeys`, `ExistsExcludesExpired`.
**Test contract:** Contract tests pass, including duplicate live keys counted
per occurrence, binary key case, and expired key excluded/deleted.
**Status:** DONE (already implemented)

## Slice 2: EXISTS handler and registry wiring
**Goal:** Register `EXISTS` case-insensitively, reject zero arguments without
calling storage, forward all args unchanged, and return RESP integer count.
**Files:** [MODIFY] `internal/command/registry.go` — register `EXISTS`;
[MODIFY] `internal/command/handlers.go` — `handleExists` arity check and
`resp2.Integer(int64(e.Exists(args...)))`; [CREATE]
`internal/command/exists_persist_test.go` — stub assertions for forwarding and
error case.
**Test contract:** `TestExistsResponse` (count 2, one storage call, args
forwarded including duplicates/binary), `TestExistsWrongArgs` (exact error, no
storage call).
**Status:** DONE (already implemented)

## Slice 3: Wire coverage and benchmark
**Goal:** Confirm EXISTS works over TCP together with EXPIRE/PERSIST and
benchmark missing/single/multiple key lookups.
**Files:** [MODIFY] `internal/server/server_test.go` —
`TestExistsAndPersistOverWire` (`EXISTS a missing a b` → 3); [MODIFY]
`internal/storage/mapengine/map_engine_bench_test.go` — `BenchmarkExists`.
**Test contract:** Wire test passes; benchmark executes.
**Status:** DONE (already implemented)

## Dependencies
- Slice 1 depends on `storage-engine` interface, map, and expiry model.
- Slice 2 depends on Slice 1, `resp2-protocol` integer/error values.
- Slice 3 depends on `tcp-server` dispatch and Slices 1–2.

## Verification
- `go test -race ./...` passes.
- `go vet ./...` passes.
- Shared Redis probes: `EXISTS a missing a b` → `3`, `EXISTS missing missing` →
  `0`, wrong arity error identical; expired key excluded; probe keys cleaned.
- `BenchmarkExists` runs via `go test -run '^$' -bench=BenchmarkExists
  -benchmem ./internal/storage/mapengine`.
