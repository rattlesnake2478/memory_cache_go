# Implementation Plan: Storage Engine (Engine + mapengine)

## Slice 1: Engine interface and basic MapEngine
**Goal:** Define the storage contract and implement a mutex-protected map with
basic get/set/delete/expire behavior and TTL metadata.
**Files:** [CREATE] `internal/storage/engine.go` — `Engine` interface and
`ExpiryState`; [CREATE] `internal/storage/mapengine/map_engine.go` — `entry`,
`MapEngine`, `New`, locking, basic operations; [CREATE]
`internal/storage/mapengine/map_engine_test.go` — behavioral and concurrency
tests; [CREATE] `internal/storage/mapengine/map_engine_fuzz_test.go` —
invariants; [CREATE]
`internal/storage/mapengine/map_engine_bench_test.go` — operation and parallel
benchmarks.
**Test contract:** MapEngine behavior covered directly: get/set/delete/expire,
mutex safety (`TestConcurrentAccess`, `TestConcurrentSameKey`), fuzz invariants
(`FuzzSetGetInvariant`, `FuzzSetCopiesInput`, `FuzzGetCopiesOutput`,
`FuzzOperationsSequence`), benchmarks run.
**Status:** DONE (already implemented)

## Slice 2: Shared reusable contract test suite
**Goal:** Extract behavior checks into `storagetest.RunContractTests` so any
future `Engine` implementation can be validated identically.
**Files:** [CREATE] `internal/storage/storagetest/contract.go` — contract suite
and individual cases; [CREATE]
`internal/storage/mapengine/contract_test.go` — runs suite against
`mapengine.New`; [MODIFY]
`internal/storage/mapengine/map_engine_test.go` — keep concurrency tests.
**Test contract:** `TestMapEngineContract` runs all contract subtests for
get/set/del/expire/keys/exists/persist/ttl/len/copies.
**Status:** DONE (already implemented)

## Slice 3: Binary-safe keys/values with defensive copying
**Goal:** Move storage boundary to `[]byte` keys and values with copies at
`Set` input, `Get` output, and `Keys` output; keep internal map keyed by string
with string conversion copying keys.
**Files:** [MODIFY] `internal/storage/engine.go` — all methods accept/return
`[]byte`; [MODIFY]
`internal/storage/mapengine/map_engine.go` — `string(key)` conversion,
`copyBytes`, `Set` zero-TTL replacement; [MODIFY]
`internal/storage/storagetest/contract.go` — binary key/pattern and copy tests;
[MODIFY] `internal/storage/mapengine/map_engine_fuzz_test.go` — copy/sequence
fuzzing; [MODIFY]
`internal/storage/mapengine/map_engine_bench_test.go` — byte-key benchmarks;
[CREATE] `internal/command/bench_test.go` — dispatch benchmarks around stable
API (shared with command plans).
**Test contract:** `BinaryKey`, `SetCopiesInput`, `SetCopiesKey`,
`GetCopiesOutput`, `KeysPatterns` binary pattern, `FuzzSetCopiesInput`,
`FuzzGetCopiesOutput`; benchmarks execute.
**Status:** DONE (already implemented)

## Slice 4: EXISTS, PERSIST, TTL, and KEYS support
**Goal:** Extend interface and MapEngine with live-key counting, TTL removal,
TTL introspection, and glob-filtered key listing with lazy expiry cleanup.
**Files:** [MODIFY] `internal/storage/engine.go` — add `Exists`, `Persist`,
`Ttl`, `Keys`, `Len` methods and `ExpiryState`; [MODIFY]
`internal/storage/mapengine/map_engine.go` — implement methods with
write-lock lazy deletion and `glob.Match` filtering; [MODIFY]
`internal/storage/storagetest/contract.go` — add Keys/Exists/Persist/TTL/Len
contract cases; [MODIFY]
`internal/storage/mapengine/map_engine_bench_test.go` — add benchmarks for new
methods; [DEPENDS ON] `internal/glob` plan for matcher.
**Test contract:** Contract cases listed in `storage-engine.md` (all 34
subtests) pass; `BenchmarkExists`, `BenchmarkPersist`, `BenchmarkTTL`,
`BenchmarkKeys`, `BenchmarkLen` run.
**Status:** DONE (already implemented)

## Dependencies
- Slices 2–4 depend on Slice 1.
- Slice 4 depends on `internal/glob` `Match` plan; command plans depend on the
  corresponding Engine methods (slice 3 for GET/SET/DEL binary keys, slice 4 for
  EXISTS/PERSIST/TTL/KEYS).
- RESP2 plan is independent; command/server layers connect both.

## Verification
- `go test -race ./...` passes storage and all dependent packages.
- `go vet ./...` passes.
- `go test -run '^$' -bench=. -benchmem ./internal/storage/mapengine`
  exercises sequential, parallel, and hot-key benchmarks (README command).
- Fuzz harnesses runnable for invariants; direct unit/contract tests cover all
  documented semantics.
- Shared Redis probes documented in `storage-engine.md` show matching semantics
  for normal operations and identify the lazy-expiry `DEL`/`EXPIRE` differences.
