# Implementation Plan: Injectable Clock

## Slice 1: Clock abstraction and system implementation
**Goal:** Add a minimal `Clock` interface with a production system-clock
implementation and fake clock test helper.
**Files:** [CREATE] `internal/storage/clock.go` — `Clock` interface, system
clock, fake clock constructor; [CREATE] `internal/storage/clock_test.go` — fake
advance and concurrency tests.
**Test contract:** Fake clock returns deterministic `Now()`; `Advance` moves it
forward; concurrent `Now`/`Advance` is race-free; system clock close to wall
time.
**Status:** PLANNED (not yet implemented)

## Slice 2: Inject clock into MapEngine
**Goal:** Route all expiration time reads in `MapEngine` through an injected
clock while preserving `New()` behavior.
**Files:** [MODIFY] `internal/storage/mapengine/map_engine.go` — store clock,
replace `time.Now()` in `Get`/`Expire`/`Exists`/`Persist`/`Ttl`/`Keys`; add
functional option/constructor for test clock; [MODIFY]
`internal/storage/mapengine/map_engine_test.go` — clock injection test.
**Test contract:** Default constructor still uses system time; injected fake
clock drives expiry; existing mapengine tests pass.
**Status:** PLANNED (not yet implemented)

## Slice 3: Deterministic TTL contract tests
**Goal:** Convert TTL contract cases from sleeps to fake-clock advancement
without changing external semantics.
**Files:** [MODIFY] `internal/storage/storagetest/contract.go` — clock-aware
contract runner or test helper; [MODIFY]
`internal/storage/mapengine/contract_test.go` — supply fake clock; [MODIFY]
`internal/storage/storagetest/contract.go` TTL cases use explicit advancement.
**Test contract:** All existing TTL contract subtests pass without `time.Sleep`
(or with negligible fallback only for non-clock implementations); boundary tests
before/at/after deadline pass.
**Status:** PLANNED (not yet implemented)

## Dependencies
- No implementation dependency; Slice 2 depends on Slice 1, Slice 3 on Slice 2.
- `pttl-expireat-commands`, `expiration-index`, `active-ttl-reaper`, and
  `eviction-policy` plans depend on this clock abstraction for deterministic
  time.
- `consistent-expiration-semantics` tests also reuse the fake clock.

## Verification
- `go test -race ./...` passes with existing behavior unchanged.
- `go vet ./...` passes.
- Confirm no `time.Now()` remains in mapengine expiration logic (only through
  injected clock).
- Timing verification: TTL contract tests complete without real sleeps; fake
  clock boundary assertions are deterministic.
- Shared Redis probes from earlier TTL verification document expected `-1`/`-2`
  and floored seconds behavior; no wire compatibility change expected.
