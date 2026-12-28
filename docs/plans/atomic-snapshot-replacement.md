# Implementation Plan: Atomic Snapshot File Replacement

## Slice 1: Atomic file replacement helper
**Goal:** Implement same-directory temp file write, sync/close, rename, dir sync
and cleanup on failure with clear errors and injectable failure points.
**Files:** [CREATE] `internal/persistence/atomic_file.go` — atomic replace
helper and FS seams; [CREATE] `internal/persistence/atomic_file_test.go` —
success/error-injection/cleanup/permission/concurrency tests.
**Test contract:** Tests confirm target gets new bytes, temp cleaned, old target
preserved on injected write/sync/close/rename errors, and clear errors for
missing/unwritable directory.
**Status:** PLANNED (not yet implemented)

## Slice 2: Snapshot and fsync policy integration
**Goal:** Route snapshot persistence writes through atomic helper and sync
policy hooks; ensure snapshot failure leaves prior snapshot valid.
**Files:** [MODIFY] `internal/persistence/snapshot_file.go` — call atomic
helper with streaming/bytes writer and policy sync; [MODIFY] snapshot
integration tests verifying old snapshot preservation and corruption-free read.
**Test contract:** Save snapshot replaces atomically; injected failure preserves
old file; sync hooks called in required order; reload of target succeeds.
**Status:** PLANNED (not yet implemented)

## Slice 3: Concurrency and cleanup verification
**Goal:** Verify concurrent readers/writers and error paths leave no temp files
or races; document durability ordering.
**Files:** [MODIFY] atomic file tests — concurrent reader/write stress;
[MODIFY] docs — temp naming/permissions/durability notes; [MODIFY] any snapshot
lifecycle cleanup.
**Test contract:** Concurrent replacements yield only complete old/new reads;
no leftover temp files; race detector clean; cross-platform behavior documented.
**Status:** PLANNED (not yet implemented)

## Dependencies
- `snapshot-persistence` supplies snapshot bytes/writer source.
- `fsync-strategies` supplies sync hooks/policy.
- `startup-recovery` relies on target file always being complete.
- `cmd-memory-cache` supplies configured snapshot path/error handling.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Deterministic failure-injection tests at each I/O step.
- Concurrent reader/writer stress with temp directory.
- Integration snapshot round-trip tests.
- Shared Redis command behavior unaffected.
