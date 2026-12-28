# Spec: Expiration Index (Min-Heap or Equivalent)

## Goal
Maintain expiring keys in an ordered index (e.g., min-heap) so the earliest
deadline can be found in O(1) and expiration work avoids full-map scans.

## Scope
- Add an expiration index to `MapEngine` ordered by `expiresAt` ascending.
- Update index on `Set`, `Expire`, `PERSIST`, `Del`, `GET` lazy deletion,
  future `EXPIREAT`/`PEXPIREAT`, overwrite, and eviction/removal.
- Support stale-entry handling (lazy deletion/heap cleanup) so overwritten or
  removed entries do not cause incorrect expiry actions.
- Expose internal helper to pop/peek expired keys using injected `Clock` for
  lazy cleanup and future active reaper.
- Keep `MapEngine` behavior and external `storage.Engine` contract unchanged.

## Non-goals
- Starting a background reaper goroutine (separate `active-ttl-reaper` feature);
  index may provide primitives for it.
- Sharding, persistence serialization, metrics, or eviction policy.
- Changing TTL precision or Redis-facing command behavior.
- Guaranteeing strict ordering among keys with identical deadlines.

## Affected layers
- `internal/storage/mapengine` — index data structure, entry versioning/stale
  handling, updates in all mutating operations, lazy cleanup helpers.
- `internal/storage` — no wire API change; may expose minimal internal helper
  types if needed.
- `internal/storage/storagetest` / mapengine tests — index invariants and race
  safety.
- Future `active-ttl-reaper` — consumes index peek/pop operations.

## Behavior contract
- Index contains entries for keys with non-zero `expiresAt`; persistent keys
  are not indexed.
- Operations maintain index consistency with `data`:
  - `Set` replaces entry with zero TTL → remove any old indexed deadline.
  - `Expire`/`EXPIREAT`/`PEXPIREAT` set deadline → insert/update index entry.
  - `Persist` clears deadline → remove from index.
  - `Del`/lazy removal/eviction removes key → index entry becomes stale or is
    removed.
  - Re-expiring a key with earlier/later deadline updates ordering.
- Stale entries are tolerated: before acting on a popped/peeked key, verify
  current `data` entry still exists and has matching `expiresAt` (version or
  timestamp check); discard stale index entries safely.
- With injected clock, peeking/poping due entries returns keys with
  `!expiresAt.IsZero() && now.After(expiresAt)`.
- No panic on duplicate deadlines or repeated expirations; map and index do not
  diverge under concurrent operations.
- Complexity target: insert/update/remove O(log n) (or amortized acceptable
  lazy removal); peek due O(1) amortized.

## Redis compatibility
Internal index with no direct wire behavior; externally visible TTL/expiry
semantics must remain as probed against `redis-cli -h redis`: normal TTL
`-1`/`-2`/remaining seconds, expired keys not visible, `PERSIST` clears TTL,
`SET` clears TTL, late/past expiration deadlines expire keys. Index should also
make future active expiration behave like Redis's active cycle without altering
command results.

## Acceptance criteria
- All existing storage contract tests pass unchanged with index-enabled
  `MapEngine`.
- Randomized/fuzz operation sequences preserve invariant: index contains no
  live stale deadline that hides a key and no missing deadline for expiring key;
  after advancing fake clock, due-key helper returns exactly expired keys.
- Overwrite (`SET`), TTL replacement (`EXPIRE`), `PERSIST`, `DEL`, and lazy
  removal leave index consistent (verified by invariant tests).
- Concurrent operations under `-race` pass; no deadlocks or leaks when index
  helpers operate under existing mutex.
- Peeking/pop due keys avoids scanning full map; benchmark shows no regression
  for existing operations and improvement for bulk expiry scanning where
  applicable.

## Tests
- Existing baseline: contract suite in
  `internal/storage/storagetest/contract.go` (all TTL/Del/Set/Persist cases),
  mapengine fuzz invariants (`FuzzOperationsSequence`), concurrency tests,
  benchmarks.
- Planned new tests: index invariant tests after each operation, stale-entry
  cases (overwrite/expire/persist/delete), duplicate deadlines, fake-clock
  due-key peek/pop matrix, randomized sequence fuzz test comparing map scan
  oracle vs index result; benchmarks for expire/insert/removal.

## Assumptions
- Plan allows “min-heap or other index”; implementation may use a min-heap with
  lazy stale-entry validation or a more advanced indexed structure as long as
  semantics/acceptance hold.
- Index operations occur under the existing `MapEngine` mutex; per-shard
  indexing arrives with `sharded-storage`.
- Active reaping is intentionally deferred to the separate reaper feature; this
  feature delivers index primitives and lazy correctness only.
- `Clock` injection from `injectable-clock` is used for deterministic due
  checks.
