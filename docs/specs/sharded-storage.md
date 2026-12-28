# Spec: Sharded Storage

## Goal
Scale storage concurrency by splitting the key map into multiple shards, each
with its own mutex, choosing shards by a hash of the binary key.

## Scope
- Replace the single map+mutex in `MapEngine` with a fixed number of shards
  (configurable, default power-of-two suitable for tests/production); each
  shard holds a map and independent `sync.RWMutex`.
- Shard selection uses a deterministic hash over binary key bytes (for example
  FNV-1a) modulo shard count; all key operations use identical selection.
- Single-key operations (`Get`, `Set`, `Expire`, `Persist`, `Ttl`, `Exists` for
  one key, lazy deletes) lock only the target shard(s).
- Multi-key operations (`Del`, `Exists` with multiple keys, future `MGET`/
  `MSET`) lock only required shards using a globally consistent lock order to
  avoid deadlocks; preserve existing semantics (duplicate counting, unique
  delete count, atomic batch expectations).
- Aggregate operations (`Keys`, `Len`, memory accounting, expiration index/
  reaper) iterate/lock all shards safely with defined consistency and no
  deadlocks; snapshot-like operations avoid holding all locks longer than
  necessary if feasible while preserving contract semantics.
- Expiration index (when implemented) is per-shard or integrated with shard
  locking; reaper processes due keys per shard.
- Preserve `storage.Engine` contract, binary keys, defensive copies, lazy
  expiration, and all command-visible semantics.

## Non-goals
- Distributed storage or resharding live keys at runtime; shard count is fixed
  at construction (or requires explicit migration).
- Lock-free/atomic maps, custom allocators, or Go map replacement.
- Changing persistence format or snapshot atomicity (sharding must expose
  consistent data to persistence features).
- Eviction policy/LRU accounting (separate features), though metadata hooks
  must remain per-shard safe.
- Changing command semantics or RESP behavior.

## Affected layers
- `internal/storage/mapengine` — shard struct/array, hash function, per-shard
  maps/mutexes/indexes, updated methods and constructor options for shard count.
- `internal/storage` — `Engine` interface unchanged externally (constructor may
  gain options).
- `internal/storage/storagetest` — contract suite parameterized over shard
  counts (e.g., 1, 2, 16) and multi-key concurrency.
- `internal/storage/mapengine` tests/benchmarks/fuzz — shard distribution,
  hot-key contention, race/deadlock tests.
- Command/server APIs unchanged; integration tests persist.

## Behavior contract
- Given same key bytes, shard selection is deterministic and all operations see
  the same shard; equal keys route together, different keys distribute across
  shards.
- Single-key reads/writes acquire only one shard mutex; a slow/contended key on
  one shard does not block unrelated shards at the locking level.
- Multi-key methods lock needed shards in ascending shard-index order (or use a
  documented deadlock-free protocol); no partial updates where existing
  contract requires atomic batch operations.
- Duplicate keys in del/exists remain handled correctly (counted once for
  deletion, per occurrence for exists); expired-key cleanup and behavior match
  current contract.
- `Keys` returns all matching live keys across all shards (order unspecified),
  excludes/cleans expired entries, returns fresh copies.
- `Len` returns live/total count according to consistent-expiration semantics
  across shards.
- `Set` overwrite semantics and TTL clearing remain; lazy expiry and injected
  clock work under shard locking.
- Constructor supports shard counts including 1 (behaves like current engine)
  and validates invalid counts/falls back to documented default.
- No data races/deadlocks under concurrent mixed operations and shutdown/reaper.

## Redis compatibility
Command-visible behavior remains identical to current implementation and shared
Redis probes for all implemented commands. `KEYS` order remains unspecified as
in Redis; TTL/expiry semantics unchanged. Sharding is internal concurrency
optimization and must not alter wire responses, error strings, or binary safety.

## Acceptance criteria
- Existing contract suite passes for shard counts 1, 4, and 16 (or documented
  values), including binary keys, copies, TTL/expiry, multi-key operations.
- Race/deadlock stress tests with concurrent conflicting multi-key ops pass
  (`go test -race`) without deadlock/timeouts.
- Shard distribution test shows keys map deterministically and reasonably
  distributed; hot-key contention benchmark exists and metrics reflect
  independent shards.
- Single-key ops lock only one shard (verified by code review/tests using
  blocked shard or instrumentation).
- Fuzz sequence invariants pass across shard counts.
- No >10% regression on single-key benchmarks with default shard count; no
  semantic regression.
- Shared Redis probes unchanged.

## Tests
- Existing baseline: all `internal/storage/storagetest/contract.go` cases,
  `internal/storage/mapengine/map_engine_test.go`
  (`TestConcurrentAccess`, `TestConcurrentSameKey`),
  `map_engine_fuzz_test.go` (`FuzzOperationsSequence`),
  `map_engine_bench_test.go`, command/server integration tests.
- Planned new tests: shard selection/distribution unit tests; contract runs per
  shard count; concurrent multi-key lock-order/deadlock tests (timeout guard);
  concurrent mixed ops + lazy expiry race tests; Keys/Len across shards; fuzz
  with shard counts; benchmarks parallel distinct keys vs hot key.

## Assumptions
- Fixed shard count configured at construction is sufficient; runtime resizing
  is out of scope.
- Hash choice only needs deterministic distribution for binary keys; security
  against hash flooding is not required in this learning project (could use a
  seeded hash if documented).
- `Keys`, `Len`, and persistence snapshot can use safe all-shard locking or
  per-shard snapshots according to contract; exact approach chosen to avoid
  deadlocks while matching tests.
- This feature is planned and not yet implemented.
