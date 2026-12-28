# Spec: Snapshot Persistence

## Goal
Persist a complete point-in-time snapshot of the cache (keys, values, and TTL
deadlines) to a versioned file/stream that can be restored after restart.

## Scope
- Define a versioned, binary-safe snapshot format containing:
  - magic/format identifier and format version;
  - entries with length-prefixed key bytes, value bytes, and expiration
    metadata (absolute deadline in Unix time with chosen precision, or no TTL);
  - end marker/checksum or integrity validation sufficient to detect partial/
    corrupted snapshots;
  - explicit handling of zero-length binary keys/values and large entries.
- Storage export/import support:
  - capture a consistent view of live keys (exclude logically expired entries,
    or preserve absolute deadlines such that expired entries are skipped on
    load); values/keys copied safely;
  - restore entries into an empty engine preserving values and absolute
    expiration deadlines relative to injected clock; entries already expired at
    load time are skipped;
  - version/format errors, truncated files, malformed lengths, and checksum
    failures return clear errors without partially corrupting an existing
    engine/state.
- Trigger mechanism for snapshot creation (internal API/command/periodic hook
  chosen; writes via temp file and atomic replacement from
  `atomic-snapshot-replacement`, flushed per `fsync-strategies`).
- Snapshot excludes inconsistent half-writes by writing to temp and swapping
  only after full successful encode/flush.

## Non-goals
- Operation log/AOF (`operation-log-aof`), startup orchestration
  (`startup-recovery`), fsync policy implementation
  (`fsync-strategies`), atomic rename helper (`atomic-snapshot-replacement`).
- Redis RDB binary format compatibility or loading Redis RDB files.
- Online incremental snapshots/streaming replication, compression, encryption.
- Persistence of runtime metrics or connection state.

## Affected layers
- New persistence package (for example `internal/persistence` or
  `internal/storage/snapshot`) — format types, encoder/decoder, validation.
- `internal/storage`/`mapengine` — export consistent live entries and import
  entries with absolute expiry using injected clock, shard-safe iteration.
- `cmd/memory-cache` — configuration/hook for snapshot path/trigger (full
  startup wiring in `startup-recovery`).
- Tests in persistence package and storage contract/integration.

## Behavior contract
- Snapshot header contains magic + version; unknown magic/version fails with a
  clear error before modifying state.
- Every entry encodes key length, key bytes, value length, value bytes, and TTL
  deadline/presence; binary data preserved exactly including NUL/high bytes and
  empty values/keys if supported by storage.
- Export captures a consistent set of live entries (under appropriate locks or
  snapshot protocol) and excludes keys already expired at capture time; live
  TTL keys preserve their absolute expiration deadline so remaining TTL after
  reload is correct (not reset to full duration).
- Import validates all lengths/bounds/checksum before or while loading with
  clear error on truncated/corrupt input; no panics/over-allocation on hostile
  lengths. On failure, caller's pre-existing state is unchanged (import into
  temporary state or transactionally replace).
- Round-trip: writing then loading restores keys/values/TTL states; persistent
  keys remain persistent; expired-at-load keys are omitted/deleted; loading an
  empty snapshot yields empty cache.
- Snapshot file replacement is atomic from readers' perspective (via atomic
  temp+rename helper): old valid snapshot remains until new complete snapshot
  replaces it; failed write/sync leaves old file untouched and temp cleaned.
- Errors wrap context (path/format) and are returned to caller; no silent
  partial persistence.
- Snapshot creation is safe under concurrent client traffic and sharding; no
  data races or deadlocks.

## Redis compatibility
Redis persists snapshots via RDB; this feature provides analogous internal
durability without claiming RDB file compatibility. No RESP command or response
is changed unless a future explicit trigger command is chosen (outside this
plan's listed scope). Shared Redis command probes remain identical during normal
operation; persistence is an internal/storage lifecycle capability.

## Acceptance criteria
- Format unit tests cover header/version, binary keys/values, empty values,
  large values, TTL/persistent entries, malformed/truncated/checksum failures.
- Round-trip storage test verifies exact keys/values and remaining absolute TTL
  (fake clock) after save/load; expired entries skipped on load.
- Concurrent snapshot under writes/reads passes `-race` and produces a
  consistent point-in-time result (each key present with a valid value/TTL).
- Failed writes/corrupt input do not corrupt existing state or prior snapshot.
- Atomic replacement integration verified with old-file preservation tests.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: storage contract and mapengine tests for binary/copies/
  expiry; no persistence code/tests exist yet.
- Planned new tests: encoder/decoder golden/binary/empty/large cases; version/
  corruption/truncation/checksum failure tests; storage export/import TTL fake-
  clock round-trip; concurrent snapshot consistency/race tests; atomic file
  preservation integration tests; fuzz decoder (no panics/OOM on arbitrary
  bytes); benchmark encode/decode.

## Assumptions
- Format is custom versioned binary format (not Redis RDB); entries include
  absolute expiry timestamps so replay/restore is time-correct.
- Snapshot trigger can be an internal API/lifecycle hook rather than a Redis
  command because `Plan.md` does not specify a command.
- Integrity uses checksum/end marker; exact format details chosen during
  implementation and versioned.
- This feature is planned and not yet implemented.
