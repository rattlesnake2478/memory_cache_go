# Implementation Plan: Startup Recovery

## Slice 1: Persistence loader and storage restore integration
**Goal:** Provide loader that reads optional snapshot and operation log into a
fresh storage engine using injected clock, skipping expired entries and
applying log tail records.
**Files:** [CREATE] `internal/persistence/recover.go` — path validation, snapshot
load, log replay orchestration, error wrapping, tail policy; [MODIFY]
`internal/storage`/mapengine — restore/import and apply record APIs if not
already exposed; [CREATE] `internal/persistence/recover_test.go` — fresh/empty/
snapshot-only/log-only/combined/corrupt tests with temp files and fake clock.
**Test contract:** Loader produces expected keys/values/TTLs for all scenarios;
expired keys omitted; corrupt/version/unreadable files return clear errors;
partial tail handled per documented policy.
**Status:** PLANNED (not yet implemented)

## Slice 2: Binary wiring before serve
**Goal:** Add startup config flags/paths and invoke recovery before binding
listener, propagating errors through existing fatal/exit path and cleaning up
resources.
**Files:** [MODIFY] `cmd/memory-cache/main.go` — persistence flags/config,
recovery call, error wrapping, resource close on errors/shutdown; [CREATE]
`cmd/memory-cache/main_test.go` or run-level integration test for startup
recovery/failure/no-listen-on-corruption.
**Test contract:** Fresh start unchanged; valid persistence restored before
first client; corrupt file prevents listen and exits with clear error; flags
validated.
**Status:** PLANNED (not yet implemented)

## Slice 3: Sharding/accounting integration and verification
**Goal:** Ensure restored data respects shard distribution and memory
accounting/max-memory behavior and closes files cleanly.
**Files:** [MODIFY] persistence/storage integration code; [MODIFY] tests for
restored memory accounting and maxmemory policy; docs recovery behavior.
**Test contract:** Restored usage matches data; sharded load works; file/resource
handles closed on success/error; race/vet clean.
**Status:** PLANNED (not yet implemented)

## Dependencies
- `snapshot-persistence` decoder/import API.
- `operation-log-aof` replay/format.
- `injectable-clock` for startup time/expiry evaluation.
- `fsync-strategies`/`atomic-snapshot-replacement` for file durability/swap
  integration.
- `sharded-storage`/`memory-accounting` for post-load consistency.
- `cmd-memory-cache` binary lifecycle.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Temp-directory integration tests for all recovery combinations and failure
  modes.
- Binary run test verifies no listener starts on corrupt persistence.
- Shared Redis probes after startup confirm normal behavior unchanged.
