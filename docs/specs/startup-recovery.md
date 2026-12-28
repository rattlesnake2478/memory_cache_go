# Spec: Startup Recovery

## Goal
Restore persisted cache state at server startup from a snapshot plus any
subsequent operation-log records before accepting client traffic, handling
missing, expired, or corrupt persistence artifacts predictably.

## Scope
- Startup persistence configuration: snapshot path and operation-log path (both
  optional; missing paths mean fresh empty cache unless configured required).
- Recovery sequence:
  1. Configure logger/storage/clock and persistence paths from flags/config.
  2. If snapshot file exists: open, validate header/version, decode entries
     with absolute TTL deadlines, import into a fresh engine (skip entries
     already expired at startup).
  3. If operation log exists: validate/read records and replay tail on top of
     restored snapshot (or empty engine), applying mutation records with
     absolute TTL semantics.
  4. Validate/surface corruption and partial-tail handling per documented
     policy before starting listener; never serve partially loaded/corrupt state
     silently.
  5. On successful recovery start server and (if enabled) persist new mutations
     to log.
- Missing files are normal fresh start; empty snapshot/log valid but no data.
- Startup failures return clear wrapped errors through `run`/`main` and nonzero
  exit without binding/listening (or close resources cleanly).
- Cleanup/close handles persistence resources on error/shutdown.
- Recovery is time-aware using injected/real clock so expired keys are skipped
  rather than resurrected; TTL remaining reflects original deadlines.
- Startup recovery works with sharding and memory accounting (restored keys
  charged correctly, respecting max memory semantics if configured; document
  behavior if restored data exceeds maxmemory/eviction).

## Non-goals
- Snapshot format, AOF framing, fsync policy, or atomic rename implementation
  (separate features).
- Log compaction/rewrite or background snapshot scheduling beyond invoking
  existing snapshot API if configured.
- Online hot reload, replication/failover, cross-version migration beyond format
  version rejection.
- Recovering arbitrary corrupted files; only documented partial-tail handling
  and validation errors.
- HTTP admin/recovery endpoints or new Redis commands.

## Affected layers
- `cmd/memory-cache` — persistence flags/config, orchestration of snapshot/AOF
  load before server listen, fatal error handling, shutdown resource cleanup.
- `internal/persistence` — snapshot reader, AOF reader/replay orchestration
  helpers (path validation, loader).
- `internal/storage/mapengine` — fresh engine construction, import/apply APIs,
  clock and memory accounting integration.
- Tests in persistence/storage/cmd integration.

## Behavior contract
- Startup with no persistence paths/files: empty cache, server starts normally
  (existing behavior unchanged).
- Startup with snapshot only: all live non-expired snapshot entries restored
  with exact binary keys/values and remaining TTL; expired entries omitted.
- Startup with snapshot + log: snapshot state loaded first, then all valid log
  records after snapshot applied in order; result matches state at last durable
  record (with expiry evaluated at startup clock).
- Startup with log only: replay from empty storage yields logged state.
- Corrupt snapshot header/checksum/version or fatal log corruption: startup
  fails with descriptive error identifying file/issue; server does not start.
- Truncated/partial final log record: follows operation-log documented tail
  policy (safe truncation/ignore with warning or fatal error), consistently
  tested; complete preceding records restored.
- Configured path unreadable due to permissions/I/O error fails startup with
  wrapped error.
- Restored data updates memory accounting/shard placement correctly; if max
  memory is configured, policy during load is documented and does not crash or
  silently drop live keys unexpectedly.
- Shutdown after startup closes any persistent files safely.

## Redis compatibility
Redis loads RDB/AOF at startup before serving commands and skips expired keys;
this feature provides analogous lifecycle with this project's own persistence
formats. No RESP behavior or command semantics change; once started, shared
Redis probes match expected server behavior. Startup failures report via stderr
fatal/exit code like existing `cmd/memory-cache` errors.

## Acceptance criteria
- Integration tests (calling run/loader with temp dirs) verify fresh start,
  snapshot-only, log-only, and snapshot+log recovery including binary/TTL data
  and expiry at startup.
- Expired persisted keys are absent after recovery; TTLs of live keys reflect
  original deadlines using the configured clock.
- Missing files fresh-start; corrupt/version-mismatch/unreadable files return
  clear errors without binding a listener.
- Partial log tail policy tested.
- No resource leaks/file handles left open on success/failure; race tests pass
  with concurrent startup? Startup before serve is sequential, persistence
  reader tests race-clean.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: `cmd/memory-cache/main.go` startup wiring and
  `internal/server/server_test.go` lifecycle; no persistence/recovery tests yet.
- Planned new tests: persistence loader unit/integration tests with temp files
  for missing/empty/valid/corrupt cases; snapshot+AOF combined recovery;
  fake-clock expiry filtering; binary/large data; resource cleanup error paths;
  binary run test (or helper-level equivalent) asserting no listen on corrupt
  persistence; partial tail cases.

## Assumptions
- Both snapshot and log paths are optional config; default no persistence files
  keeps existing behavior unchanged.
- Recovery runs synchronously before `ListenAndServe`; failures wrap with
  context through existing `run` error pattern and exit code 1.
- Exact partial-tail policy follows `operation-log-aof`; tests align with it.
- This feature is planned and not yet implemented.
