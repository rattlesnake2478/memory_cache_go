# Spec: fsync Strategies for Persistence

## Goal
Offer configurable durability strategies for snapshot and operation-log file
writes so operators can trade fsync overhead against potential data loss on
crash, with tested failure handling and clean shutdown flushing.

## Scope
- Define fsync policy options for persistence writers:
  - `always`: fsync the data file (and parent directory as needed) on every
    snapshot write or log append before acknowledging success;
  - `everysec`: fsync periodically about once per second in a background loop,
    coalescing syncs; writes continue buffered between syncs; on clean shutdown
    perform final sync/flush;
  - `no` (or `never`): rely on OS writeback without explicit fsync; clean
    shutdown still flushes user-space buffers/writes.
- Policy applies to both snapshot file creation (via atomic replacement helper)
  and operation-log appends; snapshot should sync temp file before rename and
  directory after rename per durability semantics.
- Inject sync/clock/ticker hooks for deterministic tests; handle and surface
  fsync errors:
  - `always` returns error to caller and preserves log/file integrity;
  - `everysec` records/logs error and exposes failure state (documented whether
    subsequent writes fail or continue);
  - clean shutdown final sync propagates errors to shutdown result/log.
- Configuration through binary flags/config with validation of allowed values;
  default documented (for example everysec or always chosen and stated).
- Background sync loop lifecycle: starts with persistence writer, stops on
  close/shutdown, no goroutine leaks, safe under concurrent appends and shutdown.

## Non-goals
- Snapshot format, AOF format, or startup recovery logic (separate features).
- Network replication/failover consistency or distributed consensus.
- Filesystem/device tuning, direct I/O, battery-backed cache detection.
- Encryption/compression.
- Measuring disk throughput beyond basic benchmarks/overhead tests.
- Requiring exact Redis `appendfsync` semantics beyond the named modes.

## Affected layers
- Persistence writer/file helper package — sync policy interface, `always`/
  `everysec`/`no` implementations, periodic sync loop, error reporting/close.
- Snapshot atomic file writer — sync temp file/dir hooks according to policy.
- Operation-log writer — fsync on append/periodic per policy.
- `cmd/memory-cache` — policy flag/config parsing/validation, wiring and
  shutdown final sync handling.
- Tests using injectable sync/clock/ticker and temp files.

## Behavior contract
- Policy names are case-insensitive or canonical lower-case and validated;
  unknown values fail startup clearly.
- `always`: after a successful append or snapshot commit returns, the relevant
  data has been fsynced (verified by injected sync observer); sync failure
  returns an error and does not falsely report success.
- `everysec`: a sync runs at most/approximately once per configured interval
  (default 1s) independent of append rate; multiple appends between ticks are
  covered by one sync; closing writer stops ticker, performs final sync, and
  reports errors; no leak.
- `no`: no data fsync calls occur on normal appends/snapshot temp write (except
  any required close/flush behavior); writes still hit OS as expected; shutdown
  flush errors reported.
- Concurrent appends while periodic sync runs are race-free; sync does not lose
  acknowledged bytes or interleave partial records; file offset/write locking
  consistent with operation-log writer.
- Snapshot sync failure aborts atomic replacement and preserves old snapshot;
  directory sync hook called after rename for durable rename semantics.
- Unexpected background sync error is observable (counter/log/return on close)
  and does not cause silent corruption; policy documented and tested.

## Redis compatibility
Analogous to Redis `appendfsync always/everysec/no` durability trade-offs for
persistence files. It does not change RESP wire behavior or command results;
shared Redis probes remain unchanged. Data-loss window semantics are documented
rather than compared byte-for-byte with Redis.

## Acceptance criteria
- Unit tests with injected sync/ticker verify `always` syncs per commit,
  `everysec` coalesces/ticks and stops cleanly, `no` avoids data fsyncs.
- Sync failure injection causes expected error propagation for `always` and
  recorded/reportable failure for background/close paths without panics.
- Background sync loop shutdown + final flush tested for goroutine leaks and
  races.
- Snapshot atomic replace and AOF append integrate policy hooks correctly.
- Config validation tests cover unknown policies and defaults.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: no persistence/fsync code exists yet; `cmd/memory-cache`
  config parsing patterns and server lifecycle tests are references.
- Planned new tests: fake syncer counting calls for each policy, deterministic
  ticker/clock tests for everysec coalescing and close, sync-error injection
  for append/snapshot/background/final-close, concurrent append+sync race test,
  goroutine leak test, config validation, temp-dir snapshot/AOF integration
  tests verifying old file preserved on sync failure.

## Assumptions
- A small SyncPolicy abstraction with injectable `SyncFile`/`SyncDir` hooks and
  ticker/clock is sufficient for deterministic tests.
- `everysec` syncs from a single writer-owned goroutine; disk errors are
  surfaced through logs/status and final close error, with exact handling
  documented in implementation.
- Default policy choice is a config decision (likely `everysec` or `no` to
  preserve current no-persistence default when disabled); persistence remains
  opt-in.
- This feature is planned and not yet implemented.
