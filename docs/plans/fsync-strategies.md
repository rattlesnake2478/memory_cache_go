# Implementation Plan: fsync Strategies for Persistence

## Slice 1: Sync policy abstraction and deterministic implementations
**Goal:** Define file/directory sync hooks and `always`/`everysec`/`no` policy
logic with injectable ticker/clock and close/final-sync behavior.
**Files:** [CREATE] `internal/persistence/sync_policy.go` — policy type/parsing,
syncer interfaces, always/everysec/no implementations, periodic loop lifecycle;
[CREATE] `internal/persistence/sync_policy_test.go` — fake syncer tests for
call counts, coalescing, errors, stop/leak checks.
**Test contract:** `always` synces every operation; `everysec` coalesces per
tick and stops with final sync; `no` performs no data fsync; injected sync
errors propagate/record as specified; race/leak clean.
**Status:** PLANNED (not yet implemented)

## Slice 2: Integrate with snapshot and AOF writers
**Goal:** Apply policy hooks to snapshot temp-file/dir sync and AOF append/
periodic/close sync, preserving old snapshot on sync failure.
**Files:** [MODIFY] `internal/persistence/snapshot_file.go` and `aof_writer.go`
(or coordinates with those plans) — call policy sync at correct points,
propagate errors; [MODIFY] persistence integration tests — sync failure
preserves old snapshot/log parseability.
**Test contract:** Snapshot failure before rename/sync leaves old file intact
and temp cleaned; AOF sync call placement correct; policy modes observable via
fake syncer; data intact after reopen.
**Status:** PLANNED (not yet implemented)

## Slice 3: Binary config, shutdown wiring, benchmarks
**Goal:** Expose validated policy config through `cmd/memory-cache`, ensure
clean shutdown final sync errors are handled, and measure sync overhead.
**Files:** [MODIFY] `cmd/memory-cache/main.go` — policy flag/config parse/
validation and shutdown final sync handling; [MODIFY] tests/manual check;
[MODIFY] docs policy semantics; optional benchmark with fake/real fsync.
**Test contract:** Invalid policy fails startup clearly; shutdown final-sync
error logged/returned; no goroutine leaks; race/vet clean.
**Status:** PLANNED (not yet implemented)

## Dependencies
- `snapshot-persistence` and `operation-log-aof` writers consume sync hooks.
- `atomic-snapshot-replacement` coordinates temp-file/dir sync ordering.
- `startup-recovery` unaffected but benefits durable files.
- `cmd-memory-cache` config/shutdown.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Fake syncer unit tests for all policies and injected failures.
- Temp-file integration tests verifying old snapshot preservation and log
  readability after sync failure.
- Goroutine leak checks around everysec writer close.
- Shared Redis command behavior unchanged.
