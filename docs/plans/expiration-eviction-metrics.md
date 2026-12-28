# Implementation Plan: Expiration and Eviction Metrics

## Slice 1: Expired/evicted counters and storage hooks
**Goal:** Add atomic counters to shared metrics collector and thread a safe
deletion-event hook into storage expiry/removal paths.
**Files:** [MODIFY] `internal/metrics/metrics.go` — expired/evicted fields,
increments/snapshot; [MODIFY] `internal/storage/mapengine` — hook/callback in
expired-delete helper and storage delete sites; [CREATE/MODIFY] metrics and
storage tests with fake clock/count assertions.
**Test contract:** Lazy expiry via Get/Exists/Persist/Ttl/Keys/Expire increments
once; explicit Del/Set overwrite don't increment; race double-observe increments
only once; nil metrics no-op.
**Status:** PLANNED (not yet implemented)

## Slice 2: Reaper and eviction integration
**Goal:** Count each key removed by active reaper as expired and each removal
by eviction policy as evicted, separating expired cleanup during eviction.
**Files:** [MODIFY] reaper code from `active-ttl-reaper` and eviction code from
`eviction-policy` — invoke metrics hooks at actual deletion; [MODIFY] their
tests to assert counts/stale-entry non-counts.
**Test contract:** Reaper N due keys increments expired N (stale entries none);
eviction M keys increments evicted M; expired keys during eviction count
expired; concurrent reaper+client cleanup no double count; race clean.
**Status:** PLANNED (not yet implemented)

## Slice 3: Exposure hooks and verification
**Goal:** Expose counters via snapshot for metrics-exposure and verify command/
server scenarios and overhead.
**Files:** [MODIFY] metrics/server integration tests — end-to-end expired/
evicted counts; [MODIFY] docs semantics; optional benchmark.
**Test contract:** Wire/fake-clock tests show expected counter snapshot; snapshot
API safe; no >10% performance regression; vet/race pass.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Shared metrics collector (`connection-command-metrics`).
- `consistent-expiration-semantics`, `injectable-clock`,
  `expiration-index`, `active-ttl-reaper`, `memory-accounting`,
  `eviction-policy` for deletion paths.
- `metrics-exposure` for reading counters.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Fake-clock storage/reaper/eviction metric tests.
- Concurrency exactly-once deletion count tests.
- Shared Redis command behavior unchanged; document Redis INFO analog.
