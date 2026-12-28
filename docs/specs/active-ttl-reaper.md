# Spec: Active TTL Reaper

## Goal
Run background expiration cleanup so expired keys are proactively removed
instead of waiting for a client read or write.

## Scope
- Background worker/goroutine that periodically or per next-deadline removes
  expired keys from `MapEngine`.
- Reaper consults expiration index/due-key helpers (min-heap) and injected
  `Clock`; no full-map scans per tick.
- Configurable or bounded tick/next-deadline behavior and batch limits to avoid
  monopolizing storage lock.
- Clean lifecycle: start with storage, stop gracefully on server shutdown, no
  goroutine leaks.
- Manual trigger/internal method for deterministic tests if useful.
- Expiration remains logically correct via lazy checks even if reaper lags.

## Non-goals
- New Redis commands or changing TTL/PTTL response values.
- Metrics/reporting counters for expired keys (separate observability feature).
- Persistence of expiration schedule across restarts.
- Eviction policy (LRU/LFU) or memory limits; reaper only handles TTL expiry.
- Per-key notification/watch keyspace events.

## Affected layers
- `internal/storage/mapengine` — reaper loop, lifecycle start/stop, locking,
  integration with index and clock.
- `internal/storage` — optional storage lifecycle interface (`Start`/`Close` or
  equivalent) if needed.
- `cmd/memory-cache` — start storage/reaper and stop it during shutdown.
- `internal/server` — shutdown coordination only (no protocol change).
- Tests in mapengine and integration tests in `cmd`/server if lifecycle wired.

## Behavior contract
- Reaper goroutine wakes on a timer or waits until next known deadline
  (configurable interval acceptable default); under storage lock, removes keys
  whose `expiresAt` is non-zero and `clock.Now().After(expiresAt)`.
- Stale index entries are discarded without deleting a newer live value with a
  different `expiresAt` (must re-check current map entry).
- Reaper never deletes persistent keys (`expiresAt.IsZero()`).
- Lazy expiration continues to work independently: `GET`/`TTL`/`EXISTS` etc.
  still behave correctly if reaper has not yet run.
- Reaper loop exits promptly when closed/context cancelled; `Close`/stop waits
  for goroutine termination; starting twice safe or rejected clearly; no writes
  to storage after close.
- Locking discipline: reaper acquires write lock only for short batches/entries;
  no deadlock with concurrent `Set`/`Del`/`Expire`/`Keys`; race-free.
- With injected clock/fake timer, tests can deterministically trigger cleanup
  and assert `Len()` decreases without client access.

## Redis compatibility
Internal maintenance behavior modeled after Redis active expire cycle; no new
wire response. Shared Redis probes confirm expired keys are logically absent
immediately after deadlines (Redis uses lazy expiry in command paths plus active
cycle). This feature closes the gap where `Len`/memory could retain expired
records, without changing command-visible TTL semantics (`PTTL`/`TTL` values
verified against Redis earlier).

## Acceptance criteria
- Expired keys are removed in background without any client command; fake
  clock/timer test verifies removal after advancing time.
- Lazy command behavior unchanged and still correct before reaper tick.
- Reaper does not delete keys whose deadline was extended or removed by
  concurrent `EXPIRE`/`PERSIST`/`SET`; stale heap entries ignored.
- `Close`/shutdown stops reaper and wait completes within bounded time; repeated
  close safe; goroutine leak test passes.
- `go test -race ./...` passes under concurrent reaper and client operations.
- Memory/`Len` counts reflect proactive cleanup; no full-map scan per tick
  (verified by code review/benchmark).

## Tests
- Existing baseline: lazy TTL contract tests in
  `internal/storage/storagetest/contract.go`, mapengine concurrency tests,
  `internal/server/server_test.go` TTL wire tests; none test background reaping.
- Planned new tests: deterministic reaper tick with fake clock/index; extended
  TTL race (reaper vs Expire/Persist/Set); close/shutdown/goroutine leak tests
  (goleak or explicit waitgroup); batch limit test; concurrent stress test with
  race detector; benchmark of reaper tick vs map scan.

## Assumptions
- Plan does not specify tick interval, batch size, or constructor API; spec
  assumes sane defaults and injectable ticker/clock for tests. These are open
  configuration details to confirm during implementation.
- Reaper is owned by storage/mapengine and wired in `cmd/memory-cache`;
  graceful shutdown stops it before process exit.
- Logical expiry remains lazy-capable even when reaper is disabled, preserving
  existing tests/behavior.
