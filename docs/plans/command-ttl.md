# Implementation Plan: TTL Command

## Slice 1: ExpiryState and storage TTL query
**Goal:** Expose remaining duration and expiry state from storage, distinguish
missing/persistent/expiring keys, and lazily delete expired entries on query.
**Files:** [MODIFY] `internal/storage/engine.go` — `ExpiryState` enum and
`Ttl(key) (time.Duration, ExpiryState)`; [MODIFY]
`internal/storage/mapengine/map_engine.go` — `Ttl` implementation with
`expiresAt.Sub(now)`; [MODIFY]
`internal/storage/storagetest/contract.go` — `TTLMissing`, `TTLPersistent`,
`TTLExpiring`, `TTLExpiredRemovesKey`.
**Test contract:** Contract tests pass including `Len() == 0` after TTL query on
expired key and remaining duration within `(59m, 1h]` for one-hour TTL.
**Status:** DONE (already implemented)

## Slice 2: TTL handler and state mapping
**Goal:** Register `TTL`, enforce one key argument, map states to -2/-1/whole
seconds with truncation, and return exact arity error for 0 or 2 args.
**Files:** [MODIFY] `internal/command/registry.go` — register `TTL`;
[MODIFY] `internal/command/handlers.go` — `handleTTL` switch on state and
`remaining / time.Second`; [CREATE] `internal/command/ttl_test.go` — stub
`ttlEngineStub`, `TestTTLResponse` (missing, persistent, whole seconds,
1500ms→1, 500ms→0), `TestTTLWrongArgs`.
**Test contract:** `TestTTLResponse` subtests and `TestTTLWrongArgs` pass.
**Status:** DONE (already implemented)

## Slice 3: Wire coverage and benchmarks
**Goal:** Verify TTL over real TCP and benchmark missing/persistent/expiring
paths.
**Files:** [MODIFY] `internal/server/server_test.go` — `TestTTLOverWire`,
`TestExistsAndPersistOverWire`; [MODIFY]
`internal/storage/mapengine/map_engine_bench_test.go` — `BenchmarkTTL`.
**Test contract:** `TestTTLOverWire` passes (`-2` missing, `-1` persistent,
integer 9/10 after EXPIRE 10, `-2` after EXPIRE 0); benchmark runs.
**Status:** DONE (already implemented)

## Dependencies
- Slice 1 depends on `storage-engine` map/entry structure.
- Slice 2 depends on Slice 1, `resp2-protocol` integer/error values.
- Slice 3 depends on `tcp-server`, EXPIRE/SET/PERSIST commands, Slices 1–2.

## Verification
- `go test -race ./...` passes.
- `go vet ./...` passes.
- Shared Redis probes: missing `-2`, persistent `-1`, PEXPIRE 1500ms → `1`,
  PEXPIRE 500ms → `0`, wrong arity exact error; behavior matches; probe keys
  deleted.
- `BenchmarkTTL` runs with `-benchmem`.
