# Spec: Storage Engine (Engine interface + mapengine)

## Goal
Provide a thread-safe, binary-safe key-value storage abstraction with optional
TTL and a single in-memory map implementation shared by all commands.

## Scope
- `storage.Engine` interface with `Get`, `Set`, `Del`, `Expire`, `Exists`,
  `Persist`, `Ttl`, `Keys`, `Len`.
- `storage.ExpiryState` enum: `ExpiryMissing`, `ExpiryPersistent`,
  `ExpiryExpiring`.
- `mapengine.MapEngine` backed by `map[string]entry` guarded by one
  `sync.RWMutex`, with `entry{expiresAt time.Time, value []byte}`.
- Binary-safe keys and values using `[]byte` at the storage boundary and
  `string` keys internally; defensive copying at the boundary.
- Expiration semantics: absolute `expiresAt`, lazy deletion on expiry-aware
  operations, no background reaper, `Count only live keys` in `Exists`.
- Shared contract test suite in `internal/storage/storagetest` reusable by any
  future `Engine` implementation.
- `Keys` uses `internal/glob.Match` for Redis-style pattern filtering.

## Non-goals
- Persistence, snapshots, AOF, or eviction/max-memory limits.
- Sharding or multiple mutexes; the engine is a single global map.
- Active/background TTL reaper, min-heap expiration index, or injectable clock.
- TTL precision beyond `time.Duration` with `time.Now()` sampled directly.
- Storing non-string types, counters, transactions, or pub/sub.
- Deterministic key ordering from `Keys`.
- Deleting lazily expired entries from `Len` or filtering them in `Del`'s count.

## Affected layers
- `internal/storage` — `engine.go`: `Engine` interface and `ExpiryState`.
- `internal/storage/mapengine` — `map_engine.go`: `MapEngine` implementation,
  `New`, locking, lazy expiration, defensive copies.
- `internal/storage/storagetest` — `contract.go`: shared contract suite
  (`RunContractTests`) and all individual contract cases.
- `internal/command` — handlers call `Engine` methods (`GET`, `SET`, `DEL`,
  `EXPIRE`, `EXISTS`, `PERSIST`, `TTL`, `KEYS`).
- `internal/glob` — `Keys` matches patterns with `glob.Match`.
- `internal/server` — dispatch invokes command handlers that ultimately call
  storage; no direct dependency on mapengine.

## Behavior contract

### Interface

```go
type Engine interface {
    Get(key []byte) (value []byte, ok bool)
    Set(key, value []byte)
    Del(keys ...[]byte) (deleted int)
    Expire(key []byte, ttl time.Duration) (ok bool)
    Exists(keys ...[]byte) (count int)
    Persist(key []byte) (removed bool)
    Ttl(key []byte) (remaining time.Duration, state ExpiryState)
    Keys(pattern []byte) [][]byte
    Len() int
}
```

### MapEngine semantics

- `New()` returns a `MapEngine` with an initialized empty map.
- An entry is expired when `!expiresAt.IsZero() && now.After(expiresAt)`.
  A zero `expiresAt` means persistent (no TTL).
- `Get(key)`:
  - Missing key returns `(nil, false)`.
  - Persistent entry: copied under `RLock`, value copy returned after unlock.
  - Expiring entry: TTL checked; if expired, re-acquires write `Lock`, rechecks
    the current entry so a concurrently written newer value is not deleted, and
    deletes only if still expired; returns `(nil, false)`.
  - Live entry returns a fresh copy of the value and `true`; empty value
    round-trips as present with a non-nil zero-length slice.
- `Set(key, value)`:
  - Copies the input value bytes before locking.
  - Replaces the whole entry with `entry{value: copy}`, which clears any prior
    TTL (new `expiresAt` is zero).
  - Stores the key through `string(key)` conversion, so the internal map owns a
    string copy independent of the caller's key slice.
  - Overwriting an existing key does not change `Len`.
- `Del(keys...)`:
  - Deletes every supplied key that is physically present; returns
    `before - after` (number of unique keys actually removed).
  - Duplicate arguments count once; missing keys count zero; no arguments
    returns zero.
  - Does not inspect TTL: a physically present but logically expired entry is
    deleted and counted as 1.
- `Expire(key, ttl)`:
  - Missing key returns `false`.
  - If the physically present entry is already expired, deletes it and returns
    `true` (the handler calls this a successful EXPIRE while removing the stale
    entry).
  - For `ttl > 0`, sets `expiresAt = clock.Now().Add(ttl)` using the engine's
    injected clock and returns `true`.
  - Overwrites any previous TTL. For `ttl <= 0` on a live key, eagerly deletes
    the key and returns `true` (Redis `EXPIRE 0`/negative also removes the
    key). This keeps non-positive TTL behavior deterministic under a frozen
    fake clock while the positive-TTL boundary comparison stays unchanged.
- `Exists(keys...)`:
  - Uses write `Lock` because it may delete expired entries.
  - Counts each argument occurrence that is live; duplicates of a live key are
    counted each time.
  - Missing keys are skipped; expired keys are deleted and not counted.
- `Persist(key)`:
  - Missing or expired key: returns `false` (expired key is deleted).
  - Persistent key (zero `expiresAt`): returns `false`.
  - Expiring live key: clears `expiresAt` to zero, returns `true`.
- `Ttl(key)`:
  - Missing key: `(0, ExpiryMissing)`.
  - Persistent key: `(0, ExpiryPersistent)`.
  - Expired key: deletes entry, returns `(0, ExpiryMissing)`.
  - Live expiring key: returns `(expiresAt.Sub(now), ExpiryExpiring)`; handler
    converts to whole seconds by truncation.
- `Keys(pattern)`:
  - Uses write `Lock`; iterates the entire map in unspecified order.
  - Deletes expired entries encountered; skips them in the result.
  - Returns a new slice of copied key bytes (`[]byte(key)`) matching
    `glob.Match(string(pattern), key)`.
  - Returns a non-nil empty slice when nothing matches.
  - Never returns internal mutable slices; mutating result entries does not
    affect stored keys.
- `Len()`:
  - Uses `RLock` and returns `len(data)`; includes physically present but
    lazily expired entries because it does not check TTL.

### Concurrency and defensive copy invariants

- Read operations: `Get` fast path and `Len` hold `RLock`.
- Mutating/lazy-deleting operations: `Set`, `Del`, `Expire`, `Exists`,
  `Persist`, `Ttl`, `Keys` hold the write `Lock`.
- `Set` copies value bytes; `Get` copies value bytes; `Keys` copies key bytes.
- `Get` copies the value after releasing `RLock`; this is safe because `Set`
  replaces the entry's slice rather than mutating it in place.
- A single `RWMutex` serializes writes globally; there is no sharding.

## Redis compatibility
Probed against shared Redis (`redis-cli -h redis`) with namespaced keys:

| Operation | Redis observation | MapEngine observation |
| --- | --- | --- |
| `GET` missing | nil bulk / empty raw output | `(nil, false)` → nil bulk |
| `SET` over key with TTL | TTL becomes `-1` | `Set` clears `expiresAt` |
| `DEL` existing keys / missing / duplicate | `2` / `0` / `1` | matches |
| `EXISTS` duplicates | counted per live occurrence (`3` in probe) | matches |
| `PERSIST` no TTL / expiring / missing | `0` / `1` / `0` | matches |
| `TTL` missing / persistent / leaving | `-2` / `-1` / integer seconds | matches after handler conversion |
| `EXPIRE` on missing key | `0` | `false` → 0 |
| `EXPIRE` non-positive on live key | `1`, key removed | `true`, key eagerly deleted |
| `DEL` on logically expired key | `0` (probe after PEXPIRE 1 + sleep) | `1` because `Del` counts physical presence |
| `EXPIRE` on logically expired key | `0` (probe after PEXPIRE 1 + sleep) | `1` because `Expire` deletes stale physical entry and returns true |
| `KEYS` ordering | unspecified | unspecified map iteration order |

Known compatibility differences are due to the lazy-expiration design: no
active reaper exists, and `Del`/`Expire` check physical presence. `Keys`,
`Exists`, `Get`, `Ttl`, and `Persist` exclude or lazily remove expired entries.

## Acceptance criteria
- `MapEngine` satisfies `storage.Engine` structurally and passes the full
  `storagetest.RunContractTests` and `storagetest.RunContractTestsWithClock`
  suites.
- Every contract case passes under `go test -race ./...`.
- `Set` clears TTL; `Get` returns defensive copies; `Set`/`Keys` defend against
  caller mutation of keys/values; `Expire(0)` and negative TTL eagerly delete a
  live key.
- `Exists` counts duplicate live arguments and excludes expired keys.
- `Persist` removes TTL only for a live expiring key.
- `Ttl` reports missing/persistent/expiring states and removes expired keys.
- `Keys` applies glob patterns, excludes expired entries, copies output keys,
  and handles binary keys/patterns.
- Concurrent `Set`/`Get`/`Expire`/`Del` across goroutines and on the same key
  triggers no race detector failures.
- `go vet ./...` passes.

## Tests
- `internal/storage/mapengine/contract_test.go`: `TestMapEngineContract`
  (runs `storagetest.RunContractTestsWithClock` with
  `mapengine.New(mapengine.WithClock(clock))`) and
  `TestMapEngineLegacyContract` (runs `storagetest.RunContractTests` with
  `mapengine.New()` and the real-clock fallback).
- `internal/storage/storagetest/contract.go` subtests: `GetMissing`, `SetGet`,
  `SetOverwrite`, `SetEmptyValue`, `KeysEmpty`, `KeysPatterns`,
  `KeysExcludeExpired`, `KeysCopyOutput`, `BinaryKey`, `Del`, `DelMissing`,
  `DelMultiple`, `DelDuplicateKeys`, `DelNoKeys`,
  `ExpireThenGetAfterDeadline`, `ExpireMissing`,
  `ExpireNonPositiveDeletes`, `ExpireResetsTTL`, `ExpireBoundary`,
  `ExistsMissing`, `ExistsCountsLiveKeys`, `ExistsExcludesExpired`,
  `PersistMissing`, `PersistPersistent`, `PersistRemovesTTL`, `PersistExpired`,
  `TTLMissing`, `TTLPersistent`, `TTLExpiring`, `TTLExpiredRemovesKey`,
  `SetClearsTTL`, `Len`, `SetCopiesInput`, `SetCopiesKey`, `GetCopiesOutput`.
- `internal/storage/mapengine/map_engine_test.go`: `TestConcurrentAccess`,
  `TestConcurrentSameKey`, `TestDefaultConstructorUsesSystemClock`,
  `TestWithClockControlsExpiration`, `TestConstructorOptionEdgeCases`,
  `TestConcurrentFakeClockAndStorageOperations`.
- `internal/storage/clock_test.go`: `TestFakeClockNowAndAdvance`,
  `TestFakeClockConcurrentAccess`, `TestSystemClockUsesWallTime`.
- `internal/storage/mapengine/map_engine_fuzz_test.go`:
  `FuzzSetGetInvariant`, `FuzzSetCopiesInput`, `FuzzGetCopiesOutput`,
  `FuzzOperationsSequence`.
- `internal/storage/mapengine/map_engine_bench_test.go`: `BenchmarkSet`,
  `BenchmarkGet`, `BenchmarkGetMissing`, `BenchmarkDel`, `BenchmarkExpire`,
  `BenchmarkExists`, `BenchmarkPersist`, `BenchmarkTTL`, `BenchmarkKeys`,
  `BenchmarkLen`, `BenchmarkGetExpired`,
  `BenchmarkSetParallelDifferentKeys`, `BenchmarkSetParallelSameKey`,
  `BenchmarkGetParallel`, `BenchmarkMixedParallel`.
- Command-level integration through `internal/command` and `internal/server`
  tests (see individual command specs and `tcp-server.md`).

## Assumptions
- `ARCHITECTURE.md` is stale in several places: it lists only `GET`/`SET`/`DEL`/
  `EXPIRE` and says `TTL`, `PERSIST`, `EXISTS`, `KEYS` are not implemented, while
  the code implements all of them. It also states TTL is checked only in `Get`
  and `Expire`, but the implementation also checks/removes expired entries in
  `Exists`, `Persist`, `Ttl`, and `Keys`.
- `README.md` matches the implemented command set and storage approach; its
  statement that cleanup is lazy is accurate, including `Len`/`Del` visibility
  of physically present expired entries (the README does not spell out that
  nuance).
- Production storage uses the injected `storage.Clock` (default
  `storage.SystemClock`); deterministic tests use `storage.FakeClock` through
  `storagetest.RunContractTestsWithClock`. The legacy `RunContractTests` runner
  remains for implementations without an injectable clock and falls back to
  short real sleeps.
- `Del`/`Expire` on physically present expired entries returning `1` is accepted
  current behavior, not a hidden Redis-compatible claim.
