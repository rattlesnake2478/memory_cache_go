# Implementation Plan: Consistent Expired-Key Semantics

## Slice 1: Shared expiry predicate and DEL/Len behavior
**Goal:** Centralize expired-key check and make `Del` count only live removed
keys and `Len` report live entries.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine.go` — shared expiry
helper, expiry-aware `Del` and `Len`, lazy stale cleanup; [MODIFY]
`internal/storage/storagetest/contract.go` — expired cases for `Del` and `Len`;
[MODIFY] `internal/storage/mapengine/map_engine_fuzz_test.go` — invariant with
fake clock.
**Test contract:** `Del` expired returns 0; `Del` mixed live/expired counts
only live; `Len` excludes expired after fake clock advance; existing contract
cases pass.
**Status:** PLANNED (not yet implemented)

## Slice 2: Align Expire and other operations
**Goal:** Make `Expire`/absolute expiry return 0 for expired key; preserve
lazy removal and consistent behavior in `Exists`, `Keys`, `Persist`, `Ttl`,
`Get`.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine.go` — `Expire` and
other methods use shared predicate/stale removal; [MODIFY]
`internal/storage/storagetest/contract.go` — expired precondition matrix;
[MODIFY] `internal/storage/engine.go` — method docs if needed.
**Test contract:** Contract matrix passes for all methods with fake clock;
`Expire(expired)` false; operations do not resurrect stale entries.
**Status:** PLANNED (not yet implemented)

## Slice 3: Command/server compatibility tests and probes
**Goal:** Verify command-visible behavior matches Redis and document changes.
**Files:** [MODIFY] `internal/command/registry_test.go` — `TestDelExpired`,
`TestExpireExpired`, mixed cases; [MODIFY]
`internal/server/server_test.go` — short TTL/expired-key wire tests; optional
test helper for fake clock integration.
**Test contract:** Handler and wire tests assert Redis-compatible expired
behavior; race detector clean.
**Status:** PLANNED (not yet implemented)

## Dependencies
- `injectable-clock` required for deterministic expiry without sleeps.
- `expiration-index`/`active-ttl-reaper` optional for correctness but should
  keep results consistent when both enabled.
- Existing `storage-engine` and command plans.

## Verification
- `go test -race ./...`, `go vet ./...`.
- Fuzz/invariant tests with fake clock advancement.
- Shared Redis probes: `DEL` expired → 0, `EXPIRE` expired → 0, `EXISTS`/`KEYS`
  exclude expired, `TTL`/`PTTL` `-2`; use namespaced keys and cleanup.
- Test with and without reaper enabled to ensure results identical.
