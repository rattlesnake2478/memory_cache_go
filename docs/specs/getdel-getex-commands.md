# Spec: GETDEL and GETEX Commands

## Goal
Add Redis-compatible read-and-mutate commands: `GETDEL` atomically returns and
deletes a key, and `GETEX` returns a value while optionally changing or clearing
its expiration.

## Scope
- `GETDEL key`:
  - Exactly one key argument; binary-safe.
  - Existing/live key: atomically return its bulk value and delete it.
  - Missing or logically expired key: return nil bulk; expired entry is cleaned
    up lazily.
  - Wrong argument count returns
    `ERR wrong number of arguments for 'getdel' command`.
- `GETEX key [EX seconds | PX milliseconds | EXAT unix-seconds |
  PXAT unix-milliseconds | PERSIST]`:
  - Exactly one key plus zero or one supported option.
  - With no option: return the value unchanged and leave TTL unchanged.
  - With `EX`/`PX`: set relative expiration using the storage clock; with
    `EXAT`/`PXAT`: set absolute expiration; with `PERSIST`: remove TTL.
  - Existing/live key returns its bulk value; missing/expired key returns nil
    bulk and is not created.
  - Options are case-insensitive; unknown/conflicting/extra options return
    `ERR syntax error`.
  - Expiration values must be positive integers; non-integer/overflow returns
    `ERR value is not an integer or out of range`; zero/negative returns
    `ERR invalid expire time in 'getex' command`.
  - Missing/expired key with a valid TTL option still returns nil bulk and
    creates no key.
  - Wrong argument count (including zero keys) returns
    `ERR wrong number of arguments for 'getex' command`.
- Atomicity: lookup and delete/expiration update happen under one storage lock.
- Commands are case-insensitive in registry dispatch and work over RESP2.

## Non-goals
- `GETSET`, `SET GET`, `GETRANGE`, or arbitrary string subcommands.
- Conditional `GETEX` options (for example NX/XX) not supported by Redis.
- Creating a new key for a missing key on `GETEX`.
- Persistence/AOF special cases beyond normal write/expiration events.
- Changing plain `GET` semantics or returning copies differently.

## Affected layers
- `internal/command` — registry registration for `GETDEL`/`GETEX`; handlers
  validate arity/options, parse integers with `internal/intparse`, map storage
  results to bulk/nil/error RESP values.
- `internal/storage` — atomic `GetDel` and `GetEx`-style operations with expiry
  option/result semantics on `Engine`.
- `internal/storage/mapengine` — one write-lock implementation handling live,
  missing, and expired entries, TTL assignment/clear using the injectable
  clock, lazy cleanup, and defensive copies.
- `internal/protocol/resp2` — bulk strings/nil bulk and RESP errors (no format
  change).
- `internal/server` — dispatch and wire tests.

## Behavior contract
- `GETDEL` deletes only a live key; returned bytes are a copy independent of
  stored state; delete count is not part of the response.
- `GETDEL` on an expired entry removes the stale entry and returns nil bulk.
- `GETEX` with no TTL option is a read-only lookup (still lazily removes an
  expired entry) and must not alter a live key's TTL.
- `GETEX` with TTL options replaces any existing TTL on a live key; `PERSIST`
  clears it. `SET`-style persistence/overwrite rules are not changed.
- Invalid `GETEX` options or TTL values fail before any storage mutation.
- Missing key + valid `GETEX` TTL option returns nil bulk and does not create a
  key or TTL.
- Option parsing accepts any order for the single option only; two TTL/PERSIST
  options or an option with an extra token is a syntax error.
- Case-insensitive dispatch applies to command names and option names.

## Redis compatibility
Probed against shared Redis (`redis-cli -h redis`) with namespaced keys and
cleaned up afterwards:

| Input | Shared Redis result |
| --- | --- |
| `GETDEL existing` | value; subsequent `EXISTS` is `0` |
| `GETDEL missing` | nil bulk |
| `GETDEL` / `GETDEL a b` | `ERR wrong number of arguments for 'getdel' command` |
| `GETEX key` | value; `TTL` unchanged (`-1` for persistent key) |
| `GETEX key EX 200` | value; `TTL` ≈ 200 |
| `GETEX key PX 500` | value; `PTTL` ≈ 482 (remaining ms) |
| `GETEX key PERSIST` after TTL | value; `TTL` becomes `-1` |
| `GETEX key EXAT <future>` | value; `TTL` reflects absolute deadline |
| `GETEX key PXAT <future>` | value; `PTTL` reflects absolute deadline |
| `GETEX missing` / `GETEX missing EX 10` | nil bulk, no key created |
| `GETEX key EX 0` / `PX 0` / `EX -5` | `ERR invalid expire time in 'getex' command` |
| `GETEX key EX abc` | `ERR value is not an integer or out of range` |
| `GETEX key FOO` / `GETEX key NX` / `GETEX a EX 10 PERSIST` | `ERR syntax error` |
| `GETEX` no args | `ERR wrong number of arguments for 'getex' command` |

Implementation must reproduce these responses and errors, including case-
insensitive option parsing and binary-safe values.

## Acceptance criteria
- `GETDEL` returns the value and removes a live key atomically; missing and
  expired keys return nil bulk.
- `GETEX` returns value/nil bulk and correctly applies/clears TTL options; no
  option leaves TTL unchanged.
- Invalid arity, syntax, integer, and non-positive expiration errors match the
  table above without mutating state.
- Expired keys are treated as missing and lazily removed.
- Both commands work over TCP with RESP2 framing and race detector enabled.
- Shared Redis probes match and all probe keys are removed.

## Tests
- Existing baseline: `internal/command/registry_test.go` (`TestGetMissingReturnsNilBulk`,
  GET/SET tests), `internal/command/exists_persist_test.go` (stub Engine
  patterns), `internal/command/ttl_test.go`,
  `internal/storage/storagetest/contract.go` expiry/overwrite cases,
  `internal/server/server_test.go` wire helpers and `TestSetGetRoundTrip`.
- Planned new tests: command stub tests for GETDEL mutation/forwarding and
  GETEX option matrix/errors; storage contract tests for atomic get-delete,
  TTL set/clear/preserve, missing/expired behavior, binary keys, defensive
  copies; fake-clock boundary tests; server wire tests; Redis probes with
  namespaced cleanup; dispatch benchmarks.

## Assumptions
- `GETEX` supports the standard Redis option set (`EX`, `PX`, `EXAT`, `PXAT`,
  `PERSIST`) because `Plan.md` names the command without narrowing options;
  option parsing matches probed Redis behavior.
- TTL timestamps use the injectable `Clock`; relative options are computed from
  `Clock.Now()` and absolute options represent Unix epoch units.
- Atomic operations are added to `storage.Engine` rather than composing
  handler-level `Get`/`Set`/`Expire` calls, which would be racy.
- This feature is planned and not yet present in the current codebase.
