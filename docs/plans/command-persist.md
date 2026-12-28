# Implementation Plan: PERSIST Command

## Slice 1: Storage TTL removal
**Goal:** Implement `Engine.Persist(key) bool` clearing `expiresAt` on a live
expiring key, returning false for missing/persistent/expired keys and deleting
expired entries.
**Files:** [MODIFY] `internal/storage/engine.go` — add `Persist`;
[MODIFY] `internal/storage/mapengine/map_engine.go` — write-lock `Persist`;
[MODIFY] `internal/storage/storagetest/contract.go` — `PersistMissing`,
`PersistPersistent`, `PersistRemovesTTL`, `PersistExpired`.
**Test contract:** Contract tests pass; after `PersistRemovesTTL` TTL state is
`ExpiryPersistent` and second persist returns false.
**Status:** DONE (already implemented)

## Slice 2: PERSIST handler and tests
**Goal:** Register `PERSIST`, validate exactly one key, forward key bytes, and
map boolean result to RESP integer 1/0 with arity error.
**Files:** [MODIFY] `internal/command/registry.go` — register `PERSIST`;
[MODIFY] `internal/command/handlers.go` — `handlePersist`; [MODIFY]
`internal/command/exists_persist_test.go` — `TestPersistResponse` (subtests TTL
removed / nothing removed, forwarding and integer checks),
`TestPersistWrongArgs` (nil and two args, no storage call).
**Test contract:** `TestPersistResponse`, `TestPersistWrongArgs` pass; stub
captures key bytes including binary `0x00, 0xFF`.
**Status:** DONE (already implemented)

## Slice 3: Wire coverage and benchmark
**Goal:** Confirm PERSIST behavior over TCP with TTL/PERSIST sequence and
benchmark missing/persistent/expiring paths.
**Files:** [MODIFY] `internal/server/server_test.go` —
`TestExistsAndPersistOverWire` (0 → EXPIRE → 1 → TTL -1 → 0); [MODIFY]
`internal/storage/mapengine/map_engine_bench_test.go` — `BenchmarkPersist`.
**Test contract:** Wire test passes; benchmark executes.
**Status:** DONE (already implemented)

## Dependencies
- Slice 1 depends on `storage-engine` TTL field and expiry model.
- Slice 2 depends on Slice 1 and `resp2-protocol` integer/error values.
- Slice 3 depends on `tcp-server`, EXPIRE/TTL commands for sequence, and
  Slices 1–2.

## Verification
- `go test -race ./...` passes.
- `go vet ./...` passes.
- Shared Redis probes: no TTL → 0, with TTL → 1, second → 0, missing → 0,
  TTL after → -1, expired → 0; arity error matches. Probe keys removed.
- `BenchmarkPersist` runs with `-benchmem`.
