# Spec: Expiration and Eviction Metrics

## Goal
Count keys removed by TTL expiration and by eviction policy so operators can
distinguish natural expiration from memory-pressure eviction.

## Scope
- Monotonic counters in the shared metrics collector:
  - `expired_keys`: keys removed because their TTL deadline passed, whether
    removed by lazy cleanup on any access path, expiration command semantics
    (non-positive TTL deleting a live key per existing EXPIRE behavior), or the
    active reaper;
  - `evicted_keys`: keys removed by the LRU eviction policy due to max-memory
    pressure.
- Each key removal increments the appropriate counter exactly once; explicit
  `DEL`, `GETDEL`, `SET` overwrite (without expiry), `PERSIST`, or normal
  snapshot cleanup do not increment either counter.
- Lazy expiration paths (`Get`, `Exists`, `Persist`, `Ttl`, `KEYS`, `Expire`,
  future commands consistent-expiration) report removals to metrics without
  double counting when multiple methods observe same expired key (only the
  actual delete increments).
- Reaper batch removals increment expired once per deleted key; stale index
  entries that are not deleted do not count.
- Eviction increments evicted once per key actually removed; expired keys
  cleaned during eviction search count as expired, not evicted; keys skipped
  because renewed do not count.
- Counters thread-safe/atomic, snapshot available; nil/no-op collector
  supported; metrics reset at process start.

## Non-goals
- Bytes reclaimed, eviction reasons beyond expired-vs-evicted, per-shard
  breakdowns, or rate histograms.
- Exposure format/INFO/endpoint (`metrics-exposure`).
- Counting expirations that never actually delete a key (e.g. TTL query on live
  key) or counting manual deletes as expired.
- Persistence/reload of counters.
- Distinguishing all internal expiration reasons unless documented.

## Affected layers
- Shared metrics collector — expired/evicted atomic counters/snapshot.
- `internal/storage/mapengine` (and sharded storage) — expiration helper paths,
  lazy delete sites, reaper, eviction deletion sites invoke metrics callback/
  increment exactly when removal happens.
- `internal/command` — non-positive EXPIRE path if it deletes via relative TTL
  flow; verify metrics tracking occurs at actual storage deletion.
- Tests in metrics/storage (contract/fake clock)/reaper/eviction/server.

## Behavior contract
- Lazy delete of an expired entry increments expired exactly once even if
  several goroutines race to observe it (only one actual map delete succeeds).
- Explicit DEL of missing/expired key: if it removes physically present expired
  entry under consistent-expiration semantics, count as expired cleanup (or
  documented not-counted if cleanup occurs without expiration event); tests and
  docs define consistently—no double counting.
- Active reaper deleting N due keys increments expired by N; stale heap entries
  skipped without increment.
- Eviction policy deleting M keys increments evicted by M; expired cleanup
  during candidate scan increments expired not evicted.
- Counters monotonic, never negative; snapshots thread-safe; concurrent
  operations/race detector clean.
- No counter increments when expiration disabled? Expiration always active; if
  removal is explicit DEL/overwrite, only expired path counts.
- Zero overhead/no behavior change with nil metrics.

## Redis compatibility
Analogous to Redis `expired_keys`/`evicted_keys` fields in `INFO stats`; exact
exposure handled by `metrics-exposure`. No wire behavior change; shared Redis
command probes unchanged. Semantics aim to match Redis's distinction between
expired and evicted deletion.

## Acceptance criteria
- Fake-clock contract/integration tests assert expired counter increments on
  every lazy deletion path and reaper; explicit deletes/overwrites do not count
  as expired.
- Eviction tests with memory-accounting/policy assert evicted counter per
  removed key and expired cleanup separated.
- Concurrent expiration/eviction operations never double count or race; totals
  match actual deletions.
- Snapshot API exposes counters; nil collector safe; benchmarks no significant
  overhead.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: storage TTL contract cases, mapengine concurrency/fuzz
  tests, `internal/command/ttl_test.go`/`registry_test.go` expiration semantics,
  future reaper/eviction/accounting tests.
- Planned new tests: metric-injected storage tests for each lazy delete path,
  fake clock/reaper counts, eviction counts vs expired cleanup, concurrent
  double-delete race/dedup test, explicit DEL/overwrite non-count checks,
  snapshot metrics unit tests, command/server integration counter assertions.

## Assumptions
- Storage owns deletion events and calls a nil-able metrics interface/atomically
  increments counters at the actual delete site, ensuring exactly-once even with
  races.
- Shared metrics collector API from `connection-command-metrics` is reused.
- Exact classification of non-positive EXPIRE deletion counts as expired (TTL
  set <=0 causes expiration/removal per current command behavior) unless
  implementation docs choose explicit delete; tests pin the chosen behavior.
- This feature is planned and not yet implemented.
