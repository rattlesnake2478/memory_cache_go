# Spec: Memory Accounting and Max Memory

## Goal
Track approximate per-entry and total memory usage and enforce a configured
maximum memory budget so the cache can bound its footprint and support eviction.

## Scope
- Memory accounting model for stored data:
  - count key bytes, value bytes, and a documented fixed per-entry overhead
    (metadata/expiry bookkeeping), plus any index/eviction metadata overhead
    accounted for consistently;
  - maintain an accurate aggregate `UsedMemory` counter updated on every
    insertion, overwrite, append, delete, expiration cleanup, reaper eviction,
    and eviction;
  - avoid double counting or negative drift when keys are overwritten/deleted
    through any code path.
- Expose read-only accounting API (for example `Engine.MemoryUsage`/config) and
  configure `MaxMemory` (bytes; zero means unlimited) through engine
  construction/server config and binary flags if exposed.
- Enforce max memory:
  - memory-growing writes check budget under appropriate locking;
  - integrate with eviction policy when available (evict candidates until under
    budget then apply write);
  - if no policy/candidate exists, reject write with a Redis-compatible OOM
    error (`OOM command not allowed when used memory > 'maxmemory'.`) without
    partial mutation;
  - TTL-expired entries are eligible for cleanup/accounting removal and do not
    count as live usage once removed/counted consistently.
- Accounting works per-shard (or globally via sum) under concurrency with no
  races; reads expose approximate snapshot.

## Non-goals
- Byte-exact Go runtime/map/allocator overhead or OS RSS measurement.
- Swapping, cgroups, memory-mapped storage, or compression.
- Full Redis `maxmemory`/policy configuration matrix and runtime `CONFIG SET`.
- Eviction algorithm itself (separate `eviction-policy` feature; accounting
  provides hooks/metrics).
- Persistence file size accounting.

## Affected layers
- `internal/storage` — memory usage interface, max-memory config/error
  conventions.
- `internal/storage/mapengine` — per-shard memory counters/entry sizes,
  update/rollback on every mutation, max-memory check and OOM behavior,
  integration point for eviction callback/policy; handles sharding locking.
- `internal/storage/storagetest` — contract cases for accounting deltas and
  max-memory enforcement.
- `internal/command` — write handlers map OOM/storage error to RESP error
  (if error-based) preserving command semantics.
- `cmd/memory-cache` — optional max-memory flag/config and docs.
- Future eviction, metrics, cache-size features consume accounting.

## Behavior contract
- `UsedMemory` starts at 0. After `Set(k,v)` it increases by at least key
  length + value length + documented fixed overhead; formula is deterministic
  and tested for representative sizes (including empty keys/values).
- Overwrite replaces old entry charging new key/value and removing old value
  bytes (key size same for same key; no drift); deleting/expiring/evicting a
  key subtracts its exact recorded charge and returns to prior/zero baseline.
- Multi-key operations (`Del`, future `MSET`/`MGET`) and batch mutations update
  counters atomically/correctly with rollback on rejected validation.
- `Expire`/`Persist` that only change metadata adjust fixed metadata charge if
  modeled (or keep constant documented overhead); TTL expiry removal decrements
  by the entry's recorded size.
- When `MaxMemory > 0` and a write would exceed it:
  - with eviction enabled, evict sufficient candidates per policy and then
    perform write if under budget;
  - without eviction/candidates, reject write with OOM error and leave stored
    state unchanged;
  - reads and metadata-only operations that do not grow memory are not rejected.
- `MaxMemory == 0` disables limit; negative config rejected at construction/
  startup.
- In sharded storage, aggregate usage is race-free (atomic or lock-protected)
  and enforcement respects concurrent writers without losing updates or
  allowing unbounded overshoot beyond reasonable tolerance.
- Error text for OOM is documented and tested; reads/commands remain consistent
  with shared Redis behavior otherwise.

## Redis compatibility
Redis accounts memory and enforces `maxmemory` with OOM responses / eviction;
this feature provides analogous approximate accounting. Normal behavior with
unlimited memory and all shared Redis command probes remains identical. Exact
numbers are implementation-specific approximate bytes, not required to match
Redis `INFO memory` values.

## Acceptance criteria
- Deterministic accounting tests: set/get/delete/overwrite/lazy expiry/reaper
  paths keep usage consistent; after deleting all keys usage is 0.
- Write exceeding max memory without eviction returns documented OOM error and
  does not mutate state; within-budget writes succeed.
- With eviction hook enabled, over-budget write triggers eviction and restores
  budget (tested with stub/fake policy integration).
- Concurrent mutations maintain race-free accounting and max-memory invariant
  in tests.
- Limits disabled by default preserve existing behavior/tests; config
  validation tested.
- `go test -race ./...` and `go vet ./...` pass; benchmarks overhead acceptable.

## Tests
- Existing baseline: `internal/storage/storagetest/contract.go` Set/Get/Del/
  Expire/Persist/Keys/Len cases, mapengine concurrency/fuzz tests and
  benchmarks; `internal/command/registry_test.go` write command errors;
  `internal/server/server_test.go` wire errors.
- Planned new tests: accounting formula/delta matrix (binary/empty/large
  values, overwrite, delete, expire cleanup), multi-key/rollback accounting,
  max-memory boundary/just-over/OOM-no-mutation tests, eviction-hook tests,
  concurrency accounting race test, config validation, command/server OOM wire
  test, benchmark overhead.

## Assumptions
- Metering is approximate but deterministic for stored key/value bytes plus a
  fixed entry overhead; exact constant chosen during implementation and
  documented.
- Enforcement integration with eviction is via a policy hook/callback so
  memory-accounting can land independently with reject-on-overflow behavior;
  eviction-policy extends it.
- OOM error text matches Redis's standard maxmemory OOM message; if probing
  shared Redis without changing its config cannot verify, docs note it as
  Redis-compatible intent.
- This feature is planned and not yet implemented.
