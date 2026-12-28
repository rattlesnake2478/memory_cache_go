# Implementation Plan: Snapshot Persistence

## Slice 1: Versioned snapshot format and encoder/decoder
**Goal:** Define snapshot file format with magic/version, binary-safe entries,
absolute TTL deadline, integrity validation, and robust decoder errors.
**Files:** [CREATE] `internal/persistence/snapshot.go` — format constants,
record/header types, encode/decode functions; [CREATE]
`internal/persistence/snapshot_test.go` — round-trip/binary/empty/large/TTL/
corruption/truncation/version tests and fuzz decoder.
**Test contract:** Encode/decode round-trips identical binary keys/values/TTLs;
malformed/truncated/version/checksum inputs return errors without panic or
excess allocation; empty snapshot valid.
**Status:** PLANNED (not yet implemented)

## Slice 2: Storage export/import with expiry and locking
**Goal:** Add consistent snapshot export from live storage and safe import into
empty/temporary state using injected clock and sharding-safe iteration.
**Files:** [MODIFY] `internal/storage`/`mapengine` — export live entries/TTL
deadlines and import with expiration filtering; [MODIFY]
`internal/storage/storagetest/contract.go` — snapshot round-trip/TTL cases
(optional separate test harness).
**Test contract:** Fake-clock round-trip preserves values and remaining TTL;
expired entries excluded/skipped; concurrent snapshot under writes/readers is
race-free and yields consistent entries; failed import leaves target unchanged.
**Status:** PLANNED (not yet implemented)

## Slice 3: Snapshot writer integration, atomic replace and config hooks
**Goal:** Write snapshots safely to disk via temp + flush + atomic rename helper
and expose trigger/path configuration wiring.
**Files:** [CREATE] `internal/persistence/snapshot_file.go` — save/load file
orchestration using sync policy and atomic replace; [MODIFY]
`atomic-snapshot-replacement` helper integration; [MODIFY] `cmd/memory-cache`
config/trigger hook; [MODIFY] tests for old-file preservation and error clean-up.
**Test contract:** Full save/load file round-trip; failed write/sync/rename
leaves old snapshot untouched and cleans temp; concurrent readers never see
partial file; config errors clear; race clean.
**Status:** PLANNED (not yet implemented)

## Dependencies
- `injectable-clock` and consistent expiry semantics for TTL capture/load.
- `sharded-storage` for consistent cross-shard export (if sharding landed).
- `atomic-snapshot-replacement` for safe file swap and `fsync-strategies` for
  durability policy.
- `startup-recovery` consumes decoder/import for boot restoration.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Snapshot format fuzz test and malformed-input tests.
- Concurrent snapshot consistency test.
- Benchmarks for encode/decode large/typical key counts.
- Shared Redis command behavior probes unchanged.
