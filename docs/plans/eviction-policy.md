# Implementation Plan: Eviction Policy (LRU)

## Slice 1: LRU access tracking metadata
**Goal:** Track recency per entry on all value access/mutation paths under
shard locking, with deterministic ordering and no races.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine.go` and shard
structure — entry LRU metadata/list or sequence, update on Get/Set/overwrite/
append/counter paths; [CREATE] `internal/storage/mapengine/eviction_test.go` —
LRU ordering unit tests.
**Test contract:** Access order tests show MRU updates on reads/writes/updates;
existing contract behavior and defense copies unchanged; race clean.
**Status:** PLANNED (not yet implemented)

## Slice 2: Budget-triggered eviction and OOM integration
**Goal:** On memory-growing writes over budget, evict LRU live candidates until
fit or reject with OOM without state corruption; count evictions.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine.go` — eviction loop
integrated with memory accounting, expired-vs-live handling, counters;
[MODIFY] `internal/storage/engine.go` — policy/config hooks; [MODIFY]
`internal/storage/storagetest/contract.go` — eviction contract tests; [MODIFY]
`internal/command`/server tests — OOM wire path if needed.
**Test contract:** Deterministic sequences evict correct keys until budget;
insufficient space returns OOM with no mutation; accounting after eviction
consistent; policy disabled path unchanged.
**Status:** PLANNED (not yet implemented)

## Slice 3: Sharding, concurrency, config, and benchmarks
**Goal:** Ensure eviction is safe across shards and concurrent clients,
expose config, and measure overhead.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine.go` — cross-shard/global
candidate selection or documented shard-local policy, concurrency safety;
[MODIFY] `internal/storage/mapengine/map_engine_test.go` — concurrent eviction
stress; [MODIFY] `cmd/memory-cache/main.go` — max-memory/policy config flags;
[MODIFY] benchmarks/docs.
**Test contract:** Concurrent eviction/access stress passes `-race` and
accounting invariants; sharded engine evicts to budget; disabled policy
benchmarks unchanged; config validation.
**Status:** PLANNED (not yet implemented)

## Dependencies
- `memory-accounting` (required for budget/usage).
- `sharded-storage` for per-shard metadata/locking integration.
- `injectable-clock` if timestamps used; deterministic sequence alternative.
- `expiration-eviction-metrics` consumes eviction counter.
- `consistent-expiration-semantics` ensures expired keys excluded.

## Verification
- `go test -race ./...` and `go vet ./...`.
- LRU ordering and OOM/budget contract tests.
- Concurrency stress and sharded eviction tests.
- Benchmarks with policy disabled (no regression >10%) and enabled overhead.
- Shared Redis probes unchanged when eviction disabled; OOM intent documented.
