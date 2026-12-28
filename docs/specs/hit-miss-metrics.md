# Spec: Cache Hit/Miss Metrics

## Goal
Count keyspace hits and misses on read lookups so cache effectiveness can be
observed through the future metrics exposure feature.

## Scope
- Counters:
  - hits: read lookup found a live key with value (including empty string);
  - misses: read lookup found no key or key was logically expired/missing.
- Scope of lookups covered: value-returning read commands (`GET`, `MGET` per
  key, `GETDEL`, `GETEX` when implemented; future read commands using the same
  lookup path) and consistent behavior for `GET` initially. Lookup helper/
  storage or command layer increments exactly one hit or miss per requested key.
- `MGET` counts each requested key individually (order preserved, missing entries
  count misses); duplicate keys in one request count per occurrence.
- Expired entries treated as misses (and lazily removed as usual); persistent
  or TTL live key counts hit when value returned.
- Writes (`SET`, `DEL`, `EXPIRE`, etc.) do not increment hit/miss unless they
  internally perform a user-visible read lookup (not counted for capacity/
  condition checks).
- Thread-safe atomic increments, snapshot read API shared with metrics
  collector; nil/no-op disabled overhead acceptable.
- Counters reset per process, not persisted.

## Non-goals
- Per-key/per-command hit ratio labels, time-window rates, or cache admission
  policy metrics.
- Expiration/eviction counters (separate features), connection/command counts
  (separate), latency histograms (separate).
- Exposure format/INFO/endpoint (`metrics-exposure`).
- Counting `EXISTS`/`TTL` as value hits/misses unless explicitly added later
  (Plan says hit/miss counters; initial scope is value read commands and
  documented clearly).
- Persistence across restart or sharded per-shard queries.

## Affected layers
- Metrics collector — hit/miss atomic counters and snapshot fields.
- `internal/command` — read handlers (`GET`, future MGET/GETDEL/GETEX)
  increment based on lookup result; or storage lookup callback if cleaner.
- `internal/storage` — if metrics hook placed at lookup boundary, keep non-read
  internal checks (Exists/Expire/conditional) from counting; likely command
  layer coordinates.
- Tests in metrics/command/server.

## Behavior contract
- Every successful value-returning lookup of a live key increments hits by 1;
  every lookup of a missing or expired key increments misses by 1.
- Empty stored value is a hit (bulk string length 0) and nil result (missing)
  is a miss; binary keys/values unaffected.
- `GET` increments exactly once per command; `MGET` increments once per key
  argument in order; future GETDEL/GETEX increment once per key lookup
  regardless of mutation success (missing still miss).
- Error commands (wrong arity, invalid option) do not increment hit/miss.
- Expired key lookup returns miss and lazy deletion doesn't double count.
- Concurrent reads increment atomically without lost updates; snapshot returns
  consistent counts; hit+miss equals number of counted lookups.
- Disabled metrics/no collector has no behavior change and negligible overhead.

## Redis compatibility
Analogous to Redis `keyspace_hits`/`keyspace_misses` in `INFO stats`; exact
exposure fields handled by `metrics-exposure`. No RESP response change; shared
Redis probes for GET/MGET etc. behave identically. Definitions align with Redis
semantics for value lookup hits/misses where applicable.

## Acceptance criteria
- Unit tests verify hit/miss increments for existing/missing/empty/binary/
  expired keys and duplicate MGET keys.
- Error/arity cases do not change counters; writes don't count as read hits.
- Concurrent read tests pass `-race` with exact final hit+miss totals.
- Collector snapshot exposes counts safely.
- Minimal overhead; `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: `internal/command/registry_test.go`
  (`TestSetThenGet`, `TestGetMissingReturnsNilBulk`, `TestSetEmptyValue`),
  future getdel/getex plan tests, `internal/server/server_test.go` wire tests.
- Planned new tests: stubbed metric collector tests in command handlers for GET/
  MGET/GETDEL/GETEX hit/miss/error paths; metrics concurrency tests; expired
  key fake-clock miss test; server integration snapshot test; benchmark overhead.

## Assumptions
- Metrics hook is injected into command registry/handlers or shared collector
  with nil meaning no-op; command layer decides user-visible read lookups so
  internal storage checks (Exists/Persist/Expire) do not accidentally count.
- Initial Plan wording "Hit/miss counters" is interpreted as keyspace lookup
  hits/misses; `EXISTS` and `TTL` are excluded from value hit/miss accounting
  unless later requirements expand.
- This feature is planned and not yet implemented.
