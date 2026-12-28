# Spec: Atomic Snapshot File Replacement

## Goal
Replace snapshot files atomically so readers and startup recovery see either
the previous complete snapshot or the new complete snapshot, never a partially
written file, and failures leave the old snapshot intact.

## Scope
- Provide a helper that writes snapshot data to a temporary file in the same
  directory as the target:
  - create temp file securely with appropriate permissions (0600 or documented);
  - write full snapshot bytes through configured sync policy;
  - close/flush and sync temp file before rename;
  - atomically rename temp over target;
  - sync parent directory after rename where supported;
  - cleanup temp file on any error path.
- Guarantee old target file remains untouched if any write/flush/sync/close/
  rename step fails; errors wrap context (path/operation) and are returned.
- Handle target directory missing/unwritable, existing target, concurrent
  replacement attempts, and temp naming collisions safely; no leftover temp
  files on failure.
- Integrate with snapshot persistence export/encoder and fsync policy hooks;
  replacement helper accepts writer/bytes input or path+callback suitable for
  streaming the snapshot format.

## Non-goals
- Snapshot format encoding/decoding (`snapshot-persistence`) or startup loading
  (`startup-recovery`).
- Fsync policy selection (`fsync-strategies`) beyond invoking sync hooks.
- Atomic multi-file transactions (snapshot + AOF together).
- Filesystem-specific crash consistency guarantees beyond standard
  `Write`+`Sync`+`Rename`+dir sync; cross-filesystem renames not supported.
- AOF log rotation/replacement.

## Affected layers
- Persistence package — new atomic file writer helper using OS file APIs and
  injectable filesystem operations if needed for tests.
- Snapshot writer integration — use helper instead of direct file writes.
- `cmd/memory-cache` — configured snapshot path passed through; errors propagate
  to fatal/shutdown logging.
- Tests in persistence package using temp directories and failure injection.

## Behavior contract
- On success, target path contains complete new snapshot data and temp file no
  longer exists; directory sync invoked per policy/helper contract.
- On write/sync/close/rename failure, target path retains exact previous bytes
  (if existed) or remains absent (if new), and temp file is removed or clearly
  unreferenced/cleaned.
- Readers opening target concurrently during replacement observe either old or
  new complete file (rename atomic on same filesystem/local OS).
- Temp file is created in target directory (same filesystem) with unique name
  to avoid rename EXDEV and collisions; permissions documented.
- If target directory does not exist or is unwritable, helper returns clear
  wrapped error without leaving junk.
- Helper supports replacement of empty/large snapshots and preserves data bytes
  exactly; idempotent-ish repeated calls succeed sequentially.
- Concurrent snapshot replacement attempts are serialized or resolve to a valid
  complete file without interleaved/partial content; no panic/leak.

## Redis compatibility
Redis writes RDB snapshots to a temp file and atomically renames them into
place; this feature follows the same durability pattern for the project's own
snapshot format. No RESP command/wire behavior changes; shared Redis probes
remain unaffected. Internal file format compatibility is not a goal.

## Acceptance criteria
- Tests verify successful replacement leaves target with new bytes and no temp
  files; previous file preserved on injected errors at write/sync/close/rename
  stages and temp cleaned.
- Concurrent reader test confirms no partial snapshot is ever observed.
- Missing directory/permission errors return clear errors without leftover
  temps.
- Temp file same-directory and permissions assertions where testable.
- Integrated with snapshot save path and fsync policy hooks; race/vet pass.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: no persistence/atomic file helper exists yet; temp-file
  usage patterns only in tests if any.
- Planned new tests: success/replace/new file/empty/large data; failure
  injection (write, flush/sync, close, rename) preserves old target and cleans
  temp; concurrent readers/writers with race detector; permission/missing-dir
  errors; atomic snapshot integration test; cleanup of temp files on panic/error
  paths.

## Assumptions
- Implementation uses `os.CreateTemp` in target directory, sync/close per
  `fsync-strategies`, `os.Rename`, and directory sync helper; failure injection
  through small injectable FS interface or test seams.
- Same-filesystem rename semantics are assumed (temp in target dir); cross-
  device limitations are documented.
- This feature is planned and not yet implemented.
