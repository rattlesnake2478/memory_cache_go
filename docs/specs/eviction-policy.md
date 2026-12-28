# Spec: Eviction Policy (LRU)

## Goal
Evict least-recently-used keys when the configured max-memory budget is
exceeded, reclaiming space automatically while preserving normal command
semantics.

## Scope
- Implement LRU eviction policy integrated with memory accounting:
  - track last access/use recency per entry on reads and writes (Get, Set
    overwrite, Append/INCR when present, and any value access);
  - maintain eviction candidate order/metadata (for example intrusive list or
    timestamp/counter updated under shard lock) without races;
  - when a memory-growing write would exceed `MaxMemory`, select and delete
    least-recently-used eligible live keys until the write can be admitted;
  - expired entries are preferred/cleaned naturally and must not be returned as
    live eviction victims;
  - if insufficient candidates remain (write itself cannot fit), follow
    memory-accounting OOM behavior without corrupting state.
- Integration across sharded storage: each shard tracks its own LRU metadata,
  eviction chooses global LRU candidate or documented shard-local policy that
  still satisfies budget; choose and document one deterministic approach.
- Expose eviction count to observability hooks (expired/evicted metrics).
- Config enable/disable and max memory via existing config; default no eviction
  unless max memory/policy configured.

## Non-goals
- LFU, random, volatile-lru/ttl, allkeys-random, noeviction policy matrix.
- Sample-based approximate LRU tuning matching Redis exactly; a deterministic
  correct LRU implementation is acceptable.
- Persistence of access metadata across restarts.
- Evicting keys without a memory limit or preemptively below limit.
- Changing TTL/expiry semantics or command responses (except OOM when
  impossible to fit).

## Affected layers
- `internal/storage/mapengine` — entry access metadata, LRU update on every
  access path, eviction victim selection/deletion, per-shard/global
  coordination, counters.
- `internal/storage` — policy/config hooks and optional eviction interface.
- `internal/storage/storagetest` — contract/eviction tests with fake clock/
  deterministic sequence.
- `internal/command` — OOM error mapping when write cannot fit after eviction;
  no new command required unless policy configuration command is in scope (not
  here).
- `cmd/memory-cache` — configure max memory/policy enable via flags/config.
- Metrics hooks (`expiration-eviction-metrics`) observe eviction count.

## Behavior contract
- Access updates recency deterministically: a read (`Get`) or write (`Set`/
  overwrite/append/counter mutation) marks key most-recently-used; metadata-
  only operations that do not access value may be documented (e.g., TTL/Persist
  do not change LRU or update only if explicitly defined).
- When over memory budget on a write:
  - evict LRU live keys one by one, deleting them from storage and memory
    accounting, until adding the new entry fits;
  - never evict the key being overwritten before applying replacement unless it
    is a candidate; replacement accounting must not double count;
  - if no live keys can be evicted and new entry still exceeds budget, reject
    with OOM error and leave existing state unchanged;
  - eviction preserves binary keys/values and defensive copies.
- TTL-expired keys must not be evicted as live entries; lazy/reaper cleanup
  handles them without counting as policy evictions (metrics distinguish).
- Eviction works under concurrent operations with locking/atomicity: no
  duplicate eviction, no data race, no negative accounting; concurrent writes
  each either fit or return OOM and state remains consistent.
- LRU order is observable through deterministic tests: after accessing A then
  B, adding over budget evicts A before B; updating A makes B the victim.
- Policy disabled/unlimited memory means zero evictions and unchanged baseline
  behavior.

## Redis compatibility
Redis supports `maxmemory` + LRU eviction policies; this feature provides the
LRU option with analogous behavior. When disabled/unlimited, all shared Redis
command probes and responses are unchanged. Eviction is internal; clients see
keys disappear as under Redis, and writes that cannot fit receive the standard
maxmemory OOM error. Exact eviction sampling/approximation need not match Redis.

## Acceptance criteria
- Deterministic tests demonstrate LRU ordering on reads/writes and correct
  victim eviction until budget satisfied.
- Memory accounting after eviction matches remaining keys; no drift; evicted
  count increments once per key.
- Writes that cannot fit return exact OOM error with no mutation; success path
  evicts enough keys and stores new value.
- Expired keys are not counted as evictions; cleanup integration preserved.
- Concurrent access/eviction stress tests pass with `-race`, no deadlocks or
  invariant violations (including sharded engine).
- Policy disabled default passes all existing tests/benchmarks; no >10%
  regression with policy disabled.
- Shared Redis probes unchanged.

## Tests
- Existing baseline: storage contract suite, mapengine concurrency/fuzz tests,
  command/server error/wire tests, memory-accounting planned tests.
- Planned new tests: LRU access-order matrix (deterministic key sequences),
  overwrite/read update ordering, budget boundary and insufficient-space OOM,
  expired-key handling, eviction metrics count, concurrent eviction+access
  race/stress tests, sharded eviction test, config validation, benchmark
  overhead when policy enabled/disabled.

## Assumptions
- Plan permits "LRU or LFU"; this spec chooses LRU as the initial policy and
  treats LFU as out of scope unless a later plan revision selects it.
- Eviction selection may be exact LRU (list/map) rather than Redis's sampled
  approximate LRU; acceptance is correctness and bounded memory, not exact
  Redis eviction sequence.
- Policy activation requires a configured `MaxMemory`; whether an explicit
  policy name flag is exposed is a config detail documented at implementation.
- This feature is planned and not yet implemented.
