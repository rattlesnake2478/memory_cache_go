# Spec: Consistent Expired-Key Semantics

## Goal
Make all storage operations treat logically expired keys consistently as
missing, especially `DEL`, `Len`, `KEYS`, and `EXISTS`, matching Redis command
behavior.

## Scope
- Define a single expiration predicate/helper and apply it consistently across
  `Get`, `Set` overwrite, `Del`, `Expire`, `Exists`, `Persist`, `Ttl`, `Keys`,
  `Len`, and upcoming absolute-expiry/multi-key/counter commands.
- `DEL` of an expired key must not count it as removed; returns `0` if no
  live keys removed.
- `Len` must count only live (non-expired) keys, or provide consistent live
  semantics; expired keys must not inflate logical size.
- `EXISTS` excludes and lazily removes expired keys (already current behavior,
  preserve).
- `KEYS` excludes and lazily removes expired keys (already current behavior,
  preserve).
- `EXPIRE`/`EXPIREAT`/`PEXPIREAT` on an expired key should return `0` (missing)
  rather than `1`; storage must not treat stale physical entry as live.
- `PERSIST` on expired key returns `0` and removes stale entry (already).
- Any stale physical entries are cleaned or ignored consistently; active reaper
  may remove them asynchronously but command results must not depend on timing.

## Non-goals
- Active reaper implementation (separate feature) or expiration index.
- New TTL commands introduced by `pttl-expireat-commands` beyond consistent
  semantics.
- Changing binary-safe key/value storage or defensive copies.
- Changing Redis compatibility for command return shapes other than expired-key
  behavior.
- Transactional multi-key isolation guarantees beyond each operation's locking.

## Affected layers
- `internal/storage/mapengine` — expiration helper used by all methods; `Del`
  and `Len` expiry-aware logic; `Expire` missing/expired handling; lazy cleanup.
- `internal/storage/storagetest` — contract cases for expired keys across all
  operations.
- `internal/command` — handler tests confirming `DEL`/`EXPIRE`/`TTL`/`EXISTS`/
  `KEYS`/`PERSIST` response changes for expired keys.
- `internal/server` — wire tests with fake clock/short TTL if feasible.

## Behavior contract
- Expiration predicate: `expired = !expiresAt.IsZero() && now.After(expiresAt)`
  evaluated with injected `Clock` current time.
- `DEL key...`:
  - Missing or expired keys are not counted/deleted as live.
  - Existing-keys count includes only live keys removed.
  - Duplicate live key still counted once; binary keys unchanged.
- `Len`: returns number of live entries; expired entries are excluded (and may
  be lazily removed during calculation or rely on reaper; result must be live
  count).
- `KEYS pattern`: only live matching keys returned; expired removed lazily.
- `EXISTS key...`: live occurrences counted per argument; expired skipped and
  removed.
- `EXPIRE`/`EXPIREAT`/`PEXPIREAT`:
  - Expired/missing key returns `0`; stale entry removed.
  - Live key sets/overwrites TTL and returns `1`.
  - Non-positive relative TTL on live key returns `1` and makes key expired.
- `PERSIST`: expired key returns `0` and removes entry; live expiring clears
  TTL returns `1`.
- `GET`/`TTL`/`PTTL`: expired returns missing response and removes entry.
- `SET` overwrite of expired key replaces value with no TTL, returns normal
  success (key is live after set).

## Redis compatibility
Shared Redis probes established expected behavior:
- `DEL` on key after `PEXPIRE 1` + 100ms sleep returns `0` (logical expiry).
- `EXPIRE` on logically expired key returns `0`.
- `KEYS`, `EXISTS`, `GET`, `TTL` ignore/remove expired keys.
- `Len`-equivalent Redis `DBSIZE` and memory reflect active/lazy cleanup.
Current implementation diverges (`Del` returns `1` for physically present
expired key; `Expire` returns `1` and deletes stale entry; `Len` counts
physical entries). This feature aligns with observed Redis responses.

## Acceptance criteria
- Contract tests for every storage method include expired-key precondition and
  match Redis-compatible expectations.
- `Del(expiredKey)` returns `0`; `Del(live, expired)` counts only live keys.
- `Len()` after advancing fake clock past all deadlines returns `0` without
  requiring a read of each key (or after reaper/lazy cleanup consistent with
  result).
- `Expire(expiredKey, ttl)` returns `false`/`0`; `Exists`/`Keys` exclude
  expired; `Persist`/`Ttl`/`Get` unchanged compatible.
- Race detector passes under concurrent operations and fake clock advancement.
- Shared Redis probe results mirrored by project probes/tests.

## Tests
- Existing baseline: contract suite TTL/Expire/Exists/Keys/Persist/Del cases;
  `internal/command/registry_test.go` (`TestDel*`, `TestExpire*`);
  `internal/storage/mapengine/map_engine_fuzz_test.go`.
- Planned new tests: expired-key cases for `Del`, `Len`, `Expire`, `Get`,
  `Ttl`, `Pttl`, `Exists`, `Persist`, `Keys` with fake clock; registry/server
  tests for changed responses; randomized fuzz invariant comparing operations
  after advancing clock; concurrency test.
- Redis compatibility probes with namespaced expired keys and cleanup.

## Assumptions
- `Len` semantics changed to live-only counts to satisfy “единое поведение”;
  if a caller needs physical map size, internal diagnostic can differ.
- Reaper may remove expired entries concurrently, so tests assert results not
  physical map contents; operations remain correct before/after reaper.
- `Del` of an expired key no longer deletes stale record immediately? It may
  still clean it up internally while returning `0`; external count is key
  requirement.
