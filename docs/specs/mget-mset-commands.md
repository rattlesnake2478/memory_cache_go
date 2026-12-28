# Spec: MGET and MSET Commands

## Goal
Support multi-key bulk retrieval and atomic multi-key assignment with
Redis-compatible responses and TTL behavior.

## Scope
- `MGET key [key ...]`:
  - Returns RESP array with one entry per requested key in argument order.
  - Present key → bulk string value (including binary/empty value).
  - Missing or expired key → nil bulk (`$-1`); no error for missing keys.
  - At least one key required; zero args → arity error.
- `MSET key value [key value ...]`:
  - Requires even number of arguments (at least 2); otherwise arity error.
  - Sets all key/value pairs atomically under storage lock.
  - Returns simple string `OK`.
  - Overwrites existing values and clears existing TTL (probe: TTL `-1` after
    overwrite).
  - Duplicate keys in one MSET: last value wins per Redis/order semantics.
  - Binary-safe keys/values; defensive copies.
- Case-insensitive dispatch; RESP encoding only, no TCP knowledge in handlers.

## Non-goals
- `MSETNX`, `MGET`/`MSET` options, transactions/pipelining semantics changes.
- Partial error responses or rollback semantics on invalid args (validate
  entire command before mutating).
- Type-specific array/object handling; only byte-string values.
- Changing `GET`/`SET` single-key behavior.

## Affected layers
- `internal/command` — handlers/registry for `MGET`, `MSET`; arg validation;
  RESP array/simple/error construction.
- `internal/storage` — batch/get-many/set-many methods in `Engine` (or
  equivalent atomic multi-key API to avoid per-key lock churn).
- `internal/storage/mapengine` — atomic batch set/get under lock, expiration
  check/lazy cleanup, TTL clear, copies.
- `internal/protocol/resp2` — existing Array/BulkString/SimpleString/Error.
- `internal/server` — dispatch/wire coverage.

## Behavior contract
- `MGET`:
  - `len(args) < 1` → `ERR wrong number of arguments for 'mget' command`.
  - For each key in order: call storage lookup; expired keys treated missing
    and lazily removed; build `resp2.BulkString(nil)` for missing, else copied
    value.
  - Response is `resp2.Array` of length equal args count; empty result never
    (arity requires ≥1).
  - Binary keys and values preserved exactly.
- `MSET`:
  - `len(args) < 2 || len(args)%2 != 0` →
    `ERR wrong number of arguments for 'mset' command`.
  - Validate all pairs before mutating; on valid call storage batch set in one
    write lock.
  - Each `Set`-like assignment replaces value and sets `expiresAt` zero
    (clears TTL); copies key/value inputs.
  - Returns `resp2.SimpleString("OK")`.
  - Duplicate keys: final pair wins (sets each pair in order under lock).
- Case-insensitive command names.

## Redis compatibility
Probed against shared Redis (`redis-cli -h redis`) with namespaced keys:

| Input | Shared Redis result |
| --- | --- |
| `MSET k1 1 k2 2` | `OK` |
| `MGET k1 missing k2` | array `1`, nil, `2` |
| `MSET k1 1 k2` (odd args) | `ERR wrong number of arguments for 'mset' command` |
| `MGET` no args | `ERR wrong number of arguments for 'mget' command` |
| `MSET` overwriting key with TTL 100 | `OK`; `TTL` becomes `-1` (TTL cleared) |
| `MGET` missing-only keys | array of nil bulks (verified by RESP client/tests) |

Implementation must match these semantics; tests should assert nil bulk
elements via RESP framing, not raw CLI empty output.

## Acceptance criteria
- MGET returns values/nil bulks in exact argument order; missing/expired keys
  yield nil bulk; binary values preserved.
- MGET with no keys returns exact arity error and no storage call.
- MSET sets all pairs atomically, returns `+OK`, clears TTL, handles duplicates
  deterministically (last wins), and rejects odd/empty args before mutation.
- Storage contract tests verify batch semantics, defensive copies, expiration
  handling.
- Race-free under concurrent clients; wire tests pass; Redis probes cleaned.

## Tests
- Existing baseline: no MGET/MSET support or tests; existing command stub
  patterns in `internal/command/*_test.go`, storage contract suite, server wire
  helpers.
- Planned new tests: handler tests with stub Engine for MGET ordering/nil/arity
  and MSET validation/atomic forwarding; contract tests for batch set/get TTL
  clearing/copies/expiry; server wire tests with multiple keys; Redis
  compatibility probes with namespaced key cleanup; benchmarks for batch
  dispatch.

## Assumptions
- Atomic MSET and consistent MGET snapshot under one lock are assumed; if
  implementation uses per-key operations, tests still require race-free
  behavior and accept non-transactional concurrent interleaving only if
  documented; plan prefers Engine batch methods.
- Duplicate keys in one MSET apply in argument order (last wins), matching
  sequential Redis processing.
- `Plan.md` names MGET/MSET together; one feature spec/plan covers both.
