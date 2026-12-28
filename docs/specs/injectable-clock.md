# Spec: Injectable Clock

## Goal
Introduce a replaceable time source so TTL and expiration behavior can be
tested deterministically without `time.Sleep`.

## Scope
- Define a minimal `Clock` abstraction exposing current time (`Now() time.Time`).
- Provide a production system clock and a fake/manual clock for tests.
- Inject the clock into `mapengine` (or equivalent storage implementation) so
  `Expire`, `Get`, `Ttl`, `Exists`, `Persist`, `Keys`, and future expiration
  commands use the same time source.
- Convert existing TTL/contract tests that rely on sleeping to use the injected
  clock and explicit time advancement.
- Support future `PTTL`, active reaper, persistence, and eviction tests with
  deterministic time.

## Non-goals
- Time zones, monotonic-clock abstractions beyond Go `time.Time`, or wall-clock
  synchronization services.
- Changing Redis-facing second/millisecond semantics or TTL precision.
- Implementing `PTTL`, reaper, indexing, or command changes here (separate
  features depend on `Clock`).
- Injecting clocks into unrelated server/network timeout code unless needed
  later.

## Affected layers
- `internal/storage` — `Clock` interface and system clock implementation.
- `internal/storage/mapengine` — `MapEngine` stores clock; replaces direct
  `time.Now()` calls; `New` gains option/constructor path for clock injection.
- `internal/storage/storagetest` — contract cases avoid real sleeps via fake
  clock where practical.
- `internal/storage/mapengine` tests — concurrency/fuzz tests still work with
  system clock default.
- Existing command/server tests — remain behavior-compatible.

## Behavior contract
- Default `mapengine.New()` uses a system clock with `Now()` returning
  `time.Now()`; production behavior is unchanged.
- A test clock exposes deterministic `Now()` and an `Advance(d time.Duration)`
  helper so tests can move time forward safely under concurrency (protected
  synchronization).
- Every expiration read/write in storage compares against the injected clock:
  - `Expire` sets `expiresAt = clock.Now().Add(ttl)`.
  - `Get`/`Exists`/`Ttl`/`Persist`/`Keys` compare `clock.Now()` against
    `expiresAt`; expired is `!expiresAt.IsZero() && now.After(expiresAt)`.
- Tests can assert exact boundary behavior: before deadline live, at deadline
  behavior per existing comparison, after deadline expired, without sleeping.
- Clock must be safe for concurrent use (system clock stateless; fake clock uses
  mutex or atomic-compatible snapshot).
- Existing contract tests still pass; sleep-based tests are replaced or kept
  with short fallback only where injection is unavailable.

## Redis compatibility
Internal testability feature with no direct wire change. TTL response semantics
remain those verified against `redis-cli -h redis`: expired keys are logically
absent, `TTL` returns whole seconds floored (`1500ms` → `1`, `500ms` → `0`),
missing/expired → `-2`, persistent → `-1`.

## Acceptance criteria
- `mapengine.New()` works unchanged using real time; existing contract tests and
  race tests pass.
- `MapEngine` can be constructed with a fake clock; advancing fake clock expires
  keys deterministically without `time.Sleep`.
- All mapengine expiration operations use the injected clock (no direct
  `time.Now()` inside expiration logic).
- TTL contract tests (expire deadline, non-positive TTL, TTL query/removal,
  reset TTL, SET clears TTL) run deterministically with fake time.
- Concurrent use of fake clock and concurrent storage operations is race-free
  under `go test -race ./...`.
- Future `PTTL` and reaper tests can use the same clock without new time
  abstractions.

## Tests
- Existing baseline: `internal/storage/mapengine/contract_test.go` and
  `internal/storage/storagetest/contract.go` TTL cases
  (`ExpireThenGetAfterDeadline`, `ExpireNonPositiveDeletes`,
  `ExpireResetsTTL`, `TTLExpiring`, `TTLExpiredRemovesKey`,
  `TTLExpiredRemovesKey`, `PersistExpired`, `KeysExcludeExpired`,
  `ExistsExcludesExpired`, `SetClearsTTL`).
- Planned new tests: clock unit tests (system/fake advance, concurrency),
  mapengine fake-clock TTL matrix, boundary `now == expiresAt`, no-sleep
  contract variants, injection option/default behavior.

## Assumptions
- `Clock` belongs in `internal/storage` (or a small shared package) and is
  injected through a functional option on `MapEngine`; exact naming is an
  implementation detail.
- Fake clock advancement is explicit in tests; production remains wall-clock
  `time.Now()`.
- Expiration comparison (`now.After(expiresAt)`) stays unchanged in this feature
  so existing semantics are preserved; later features may revisit edge cases.
- Because a frozen fake clock makes `now == expiresAt` live under that
  comparison, `Expire` eagerly deletes the key for `ttl <= 0`. This preserves
  the existing `ExpireNonPositiveDeletes` contract deterministically and
  matches Redis non-positive `EXPIRE` removal; positive TTLs still set
  `expiresAt = clock.Now().Add(ttl)`.
- `Plan.md` lists Clock as the recommended first step alongside `PTTL`; the
  feature itself is independent and can land before `PTTL`.
