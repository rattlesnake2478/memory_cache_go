# Implementation Plan: Sharded Storage

## Slice 1: Shard structure and single-key operations
**Goal:** Introduce fixed shards with independent mutexes, deterministic
key-byte hash selection, and migrate single-key methods preserving behavior.
**Files:** [CREATE] `internal/storage/mapengine/shard.go` — shard struct/
constructor/hash selection; [MODIFY]
`internal/storage/mapengine/map_engine.go` — use shards for Get/Set/Expire/
Persist/Ttl/Exists single-key paths; [MODIFY]
`internal/storage/mapengine/map_engine_test.go` — shard selection and
single-shard locking tests.
**Test contract:** Existing single-key behavior passes for shard counts 1 and
N; deterministic distribution test; default constructor unchanged externally;
race clean.
**Status:** PLANNED (not yet implemented)

## Slice 2: Multi-key, aggregate, and expiration operations
**Goal:** Implement deadlock-free multi-shard locking for Del/Exists/batch
methods and shard-aware Keys/Len/lazy expiry/index hooks.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine.go` — sorted shard
locking, multi-key semantics, Keys/Len iteration, expiry helpers; [MODIFY]
`internal/storage/mapengine/map_engine_fuzz_test.go` — invariants across shard
counts; [MODIFY] `internal/storage/storagetest/contract.go` — parameterized
shard-count runs and multi-key concurrency contracts.
**Test contract:** Contract suite passes for 1/4/16 shards; concurrent
conflicting multi-key operations complete without deadlock; expired cleanup and
copy guarantees hold; fuzz sequences preserve map semantics.
**Status:** PLANNED (not yet implemented)

## Slice 3: Concurrency stress tests and benchmarks
**Goal:** Verify contention scaling and hot-key behavior; document shard count
configuration.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine_test.go` — concurrent
stress/deadlock timeout tests; [MODIFY]
`internal/storage/mapengine/map_engine_bench_test.go` — sharded parallel/hot-key
benchmarks; [MODIFY] docs/constructor docs.
**Test contract:** Race stress tests pass; benchmarks compare single-shard vs
multi-shard distinct-key throughput and hot-key contention; no >10% regression
single-key baseline.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Existing storage engine/contract suite.
- `injectable-clock`, `consistent-expiration-semantics`, and
  `expiration-index`/`active-ttl-reaper` must integrate with shard locking.
- `memory-accounting`/`eviction-policy` and persistence read shard state;
  sequence design carefully.
- `storage-concurrency-benchmarks` measures sharding gains.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Contract suite at multiple shard counts; fuzz invariants.
- Deadlock stress test with bounded timeout.
- `go test -bench` comparisons for parallel distinct/hot keys.
- Shared Redis probe behavior unchanged.
