# Spec: Cache Size Metrics

## Goal
Report current cache size in terms of live key count and accounted memory usage
through the metrics subsystem, reflecting insertions, deletions, expiration, and
eviction accurately.

## Scope
- Metrics snapshot fields:
  - current live key count (equivalent to storage `Len` semantics after
    consistent-expiration change; expired entries not counted as live even if
    reclaim pending);
  - current accounted memory usage in bytes from `memory-accounting`
    (approximate deterministic charge for keys, values, and overhead).
- Values update/reflect consistently after every mutation:
  - Set/overwrite/append/counter updates change memory usage;
  - Del/GETDEL/expiration/reaper/eviction decrement key count and memory; expired
    entries excluded from live count;
  - sharded storage sums per-shard counts/usage safely.
- Metrics collector snapshot exposes key count and bytes (or reads them from
  engine via provider callback); safe under concurrency, race-free.
- Optional historical totals are out of scope; these are current gauges.
- Nil/disabled metrics collector doesn't alter storage behavior; overhead
  acceptable (atomic counters or engine-accounted values read at snapshot time).

## Non-goals
- Bytes transferred, persistence file size, OS RSS/heap profiling stats.
- Per-namespace/per-shard size breakdown or largest-key reports.
- Eviction policy decision-making (memory-accounting handles limits; this exposes
  metrics).
- Historical growth charts/time series or persistence of metrics.
- Exposure format (`metrics-exposure`).

## Affected layers
- Shared metrics collector — snapshot fields/provider interface for cache key
  count and used bytes.
- `internal/storage`/`mapengine` — expose live key count and memory usage
  (reusing `Len` and `memory-accounting`); sharded aggregation.
- `internal/command`/server — no direct changes unless metrics provider wired in
  startup composition.
- Tests in metrics/storage/integration.

## Behavior contract
- Live key count gauge starts at 0; after inserting N distinct live keys is N;
  duplicate Set overwrite leaves count unchanged; Del removes count; GETDEL
  removes count; expiration (lazy/reaper) excludes/decrements expired keys;
  explicit delete of missing key leaves unchanged.
- Memory usage gauge starts at 0 and equals storage accounting total at snapshot
  time; after all keys deleted/expired it returns to 0 (assuming no fixed
  bookkeeping counted or documented baseline); overwrite/update values adjust by
  delta; eviction decrements to remaining live keys.
- Expired-but-not-yet-reclaimed entries must not inflate live key count per
  consistent expiration semantics; if `Len`/metrics performs cleanup or relies
  on reaper, result must be live-only and race-safe.
- Values are non-negative, monotonic only as actual state changes (gauges can
  decrease); snapshot reads are race-free and internally consistent enough
  (count/bytes may be from same lock/snapshot if possible; document if separate
  atomics).
- Works with sharding by summing shard counts/usage; no deadlock with snapshots
  under concurrent writes.

## Redis compatibility
Corresponds conceptually to Redis `DBSIZE` (key count) and `INFO memory`
`used_memory` (bytes), though our accounting is approximate and custom. No wire
command behavior changes; exposure via `metrics-exposure` (INFO/endpoint) is
separate. Shared Redis probes for existing commands remain unchanged.

## Acceptance criteria
- Storage/metrics tests with fake clock verify live key count and memory usage
  across set/overwrite/del/lazy expiry/reaper/eviction sequences; zero after
  cleanup.
- Sharded engine aggregation tested; concurrent mutations/snapshots race-free.
- Snapshot API returns non-negative values and matches engine state at quiescent
  points.
- Nil metrics/no-op behavior; no behavior regression; overhead acceptable.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: storage contract suite (`Len`, `Keys`, expiry cases),
  mapengine concurrency/fuzz/benchmarks; memory-accounting planned tests.
- Planned new tests: metrics cache-size unit tests; storage integration
  sequences with fake clock; expired excluded count tests; concurrent gauge
  snapshot race test; sharded aggregation test; command/server snapshot
  integration; zero-return cleanup.

## Assumptions
- `Len` live-key semantics come from `consistent-expiration-semantics`;
  memory usage comes from `memory-accounting`; this feature is mostly wiring and
  snapshot exposure rather than new accounting logic.
- Snapshot concurrency may read atomic count and byte gauges separately; tests
  assert correctness at quiescent points and non-negative values under race,
  with documented consistency if not transactionally atomic.
- This feature is planned and not yet implemented.
