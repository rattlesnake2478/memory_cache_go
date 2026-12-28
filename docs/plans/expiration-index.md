# Implementation Plan: Expiration Index

## Slice 1: Heap-backed expiration index and invariants
**Goal:** Add an internal min-heap/index of `(expiresAt, key)` with lazy stale
validation and operations to insert/remove/peek/pop.
**Files:** [CREATE] `internal/storage/mapengine/expiry_heap.go` — heap type,
push/pop/peek, stale validation helpers; [CREATE]
`internal/storage/mapengine/expiry_heap_test.go` — ordering, duplicate deadline,
stale entry, empty cases; [MODIFY]
`internal/storage/mapengine/map_engine.go` — hold index in `MapEngine`.
**Test contract:** Heap tests verify min ordering, stale discard, duplicate
deadlines, and no panic on stale/empty pops; mapengine still compiles with
existing semantics.
**Status:** PLANNED (not yet implemented)

## Slice 2: Maintain index across all storage mutations
**Goal:** Synchronize index with `data` on Set/Expire/Persist/Del/lazy-delete
and future absolute-expiry methods.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine.go` — update index in
`Set`, `Expire`, `Persist`, `Del`, `Get`/`Exists`/`Ttl`/`Keys` lazy deletion;
add due-peek/pop helpers; [MODIFY]
`internal/storage/mapengine/map_engine_fuzz_test.go` — invariant oracle against
map scan; [MODIFY]
`internal/storage/mapengine/contract_test.go` — run existing contract with index
enabled; add index-specific tests.
**Test contract:** Existing contract tests pass; fake-clock tests assert due
keys; randomized sequences compare index results with brute-force scan oracle;
overwrite/TTL-change/persist/delete stale cases pass.
**Status:** PLANNED (not yet implemented)

## Slice 3: Verification and optimization measurement
**Goal:** Prove no race/deadlock and measure update/query cost; prepare helper
for active reaper.
**Files:** [MODIFY]
`internal/storage/mapengine/map_engine_bench_test.go` — index update/peek/pop
benchmarks; [MODIFY] `internal/storage/mapengine/map_engine_test.go` —
concurrent expiry/index race case.
**Test contract:** Race tests pass; benchmarks cover expiring-heavy workload;
due-key scanning avoids full map iteration as shown by benchmark/complexity
review.
**Status:** PLANNED (not yet implemented)

## Dependencies
- `injectable-clock` for deterministic due checks.
- Existing `storage-engine` contract tests and mapengine implementation.
- `active-ttl-reaper` and `consistent-expiration-semantics` depend on this
  index's due-key helpers.

## Verification
- `go test -race ./...` and `go vet ./...`.
- `go test -fuzz=FuzzOperationsSequence ./internal/storage/mapengine` with
  invariant oracle added.
- Benchmarks for expiration-heavy workloads compared against baseline map scan.
- Shared Redis TTL behavior probes remain unchanged; feature is internal.

## Notes / open decisions
- Exact indexed structure (heap with lazy stale entries vs indexed heap with
  removal) is open; acceptance requires semantics and acceptable complexity.
