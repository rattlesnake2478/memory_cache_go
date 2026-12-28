# Spec: Operation Log (Append-Only File)

## Goal
Record successful cache mutations in an append-only operation log so state can
be reconstructed/replayed after a crash using a snapshot plus subsequent log
records.

## Scope
- Define a versioned framed operation-log format with:
  - header/magic/version;
  - length-prefixed, checksummed records (to detect partial/torn writes);
  - record types covering all mutating storage operations in scope: Set
    (key, value, optional absolute expiration deadline), Del (one or more keys
    or individual deletes), Expire/absolute expiration changes, Persist, and
    canonical writes produced by future write commands (append/counters,
    multi-key set, conditional set, get-and-mutate/delete), recording the
    resulting canonical state or operation needed for replay;
  - absolute expiration deadlines rather than relative TTLs to make replay
    time-independent.
- Append path:
  - serialize mutation records and append to log after storage mutation
    semantics are determined; synchronize concurrent writers so records match a
    consistent order and are not interleaved;
  - if storing a record fails, surface error according to documented policy
    (fail command before/after mutation consistently without silently losing
    durability) and keep log parseable for subsequent records where possible;
  - support configurable file path and flush policy integration
    (`fsync-strategies`).
- Replay reader:
  - sequentially decode/validate records, apply canonical operations to storage
    (values/TTLs), stop/report clearly on partial/corrupt tail according to
    documented recovery policy;
  - skip expired keys naturally when applying absolute deadlines with injected
    clock;
  - works after snapshot load (apply log tail), full empty-log replay, and
    concurrent append writes (record framing prevents torn parse).
- Log writes are binary-safe for keys/values including NUL/high bytes.

## Non-goals
- Snapshot creation/atomic file replacement (`snapshot-persistence`,
  `atomic-snapshot-replacement`).
- Startup orchestration in binary (`startup-recovery`).
- fsync policy implementation details (`fsync-strategies`), only hook
  integration.
- Log compaction/AOF rewrite, replication, master/replica offsets, or exact
  Redis AOF textual format.
- Logging read-only commands or failed/no-op commands (for example DEL missing
  can be omitted or canonicalized; define consistently).
- Encrypting/compressing log files.

## Affected layers
- New persistence package (shared with snapshot) — record format, writer,
  reader/replay decoder, sync hooks.
- `internal/storage`/`mapengine` — mutation hooks/canonical operation results
  delivered to logger; replay application preserving TTL/binary semantics;
  sharding-safe ordering/locking.
- Command layer — mutating handlers/storage operations produce canonical
  mutation descriptions or storage invokes logger; error mapping if persistence
  failure affects command response.
- `cmd/memory-cache` — log path/config hook (startup load orchestrated by
  `startup-recovery`).
- Tests in persistence/storage/command integration.

## Behavior contract
- Each successful mutation produces zero or more complete log records in a
  deterministic canonical form (for example Delete key; Put key value with
  optional absolute deadline). No-op mutations may omit records as long as
  replay of logged state matches storage state.
- Records are framed with length + checksum/type so partial writes/truncated
  tail are detected; decoder never panics or allocates based on unchecked huge
  lengths.
- Replay on empty storage reconstructs the same live key/value/TTL state as
  the original sequence (modulo operations that expired by replay time, which
  are correctly absent); binary keys/values exact.
- Relative TTL commands log absolute deadlines (using injected clock) so replay
  delay does not extend TTL; overwrites/SET clear TTL and replay matches.
- Concurrent mutations + appends produce a valid serialized log whose replay
  yields a state consistent with final storage state (linearized record order).
- Partial tail record handling is explicit and tested: either safely ignored/
  truncated with warning and all prior complete records applied, or reported as
  fatal—consistent documented policy; prior complete records remain valid.
- Append failure surface is documented and does not corrupt existing log bytes
  (no half record treated as valid); server behavior on persistence errors is
  explicit (command error or fatal, consistent across operations).
- Log rotation/truncation is not automatic; append uses O_APPEND-style safe
  writes/sync per policy.

## Redis compatibility
Conceptually analogous to Redis AOF (append-only mutation log) but not required
to match Redis AOF text format or replication offsets. Normal command behavior
and shared Redis probes remain unchanged when persistence is disabled/not
configured; when enabled, RESP results follow the documented write-failure
policy. No new Redis command is added.

## Acceptance criteria
- Record encode/decode round-trip tests cover every mutation type, binary keys/
  values, absolute TTLs, empty/large values.
- Replay of a recorded mutation sequence produces identical live state and TTL
  behavior (verified with fake clock) including overwrites/deletes/expiry.
- Truncated/corrupt tail tests follow documented policy and prior records
  survive; fuzz decoder no panics/OOM.
- Concurrent command/storage mutation and log append stress test passes race
  detector and replay matches final state.
- Append failure tests verify log integrity and documented error behavior.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: storage contract/fuzz/race tests; command/server behavior
  tests; no AOF code/tests exist yet.
- Planned new tests: record format round-trip/every operation/binary/TTL,
  corrupt/partial/checksum/length fuzz tests, replay vs direct state equivalence
  with fake clock, concurrent append/mutation race test, append error injection/
  rollback policy tests, integration snapshot+log tail replay, benchmark append/
  replay.

## Assumptions
- The plan says "журнал операций или AOF"; this spec chooses canonical framed
  mutation records (absolute-TTL state operations) rather than raw client
  commands to avoid replay-time semantics drift and to work cleanly with
  storage APIs.
- Durability policy (fsync) is delegated to `fsync-strategies`; this feature
  provides flush/sync hooks and configurable writer.
- Exact policy for failed log append is chosen and documented during
  implementation; tests enforce consistent no-silent-data-loss behavior.
- This feature is planned and not yet implemented.
