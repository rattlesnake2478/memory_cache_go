# Spec: GET Command

## Goal
Return the value stored under a single key as a RESP2 bulk string, or a nil bulk
string when the key is missing or expired.

## Scope
- Command name `GET`, case-insensitive dispatch.
- Exactly one argument: the key (`[]byte`, binary-safe).
- Missing key, lazily expired key, and deleted key return nil bulk (`$-1`).
- Present empty value returns empty bulk (`$0\r\n\r\n`), not nil.
- Present non-empty value returns a copy of the stored bytes as a bulk string.
- Wrong argument count returns the Redis-compatible arity error.

## Non-goals
- Redis `GET` options or variants (`GETDEL`, `GETEX`, `MGET`).
- Type checking or `WRONGTYPE` errors; the storage has only byte-string values.
- Creating or modifying keys, TTL changes, or active expiration reaping.
- Returning a view into internal storage without copying.

## Affected layers
- `internal/protocol/resp2` — `BulkString` / `BulkStringValue` serializes the
  reply, including nil bulk.
- `internal/command` — `registry.go` registers `GET`; `handlers.go`
  `handleGet` validates arity and converts storage result to `resp2.Value`.
- `internal/storage` — `Engine.Get(key []byte) ([]byte, bool)` contract.
- `internal/storage/mapengine` — `MapEngine.Get` checks lazy expiry, deletes
  expired entry under write lock on slow path, and returns a defensive copy.
- `internal/server` — `toCommand` + `Registry.Dispatch` handle `GET` over TCP
  and write the RESP reply.

## Behavior contract
- Dispatch is case-insensitive (`GET`, `get`, `GeT` all map to handler).
- Handler sees arguments without the command name.
- `len(args) != 1` → `resp2.Error("ERR wrong number of arguments for 'get' command")`;
  connection remains open.
- `args = [key]`:
  - Calls `e.Get(key)`.
  - `ok == false` → `resp2.BulkString(nil)` → wire `$-1\r\n`.
  - `ok == true` → `resp2.BulkString(value)` → `$<len>\r\n<value>\r\n`;
    empty value yields `$0\r\n\r\n`.
- Key bytes are passed unchanged; binary keys including NUL/0xFF work.
- If a key has expired (TTL elapsed), `MapEngine.Get` removes it lazily and
  returns `ok == false`; a subsequent `GET` is also nil.
- No `GET` modifier arguments are accepted: any extra argument (for example
  `GET key extra`) fails arity validation.

## Redis compatibility
Probed against shared Redis (`redis-cli -h redis`) with isolated namespaced
keys:

| Input | Shared Redis | This server |
| --- | --- | --- |
| `SET <k> v` then `GET <k>` | `v` | bulk `v` |
| `GET` missing key | nil bulk (empty raw output) | `$-1\r\n` |
| `SET <k> ""` then `GET <k>` | empty bulk (empty raw output) | `$0\r\n\r\n` |
| `GET` wrong arg count | `ERR wrong number of arguments for 'get' command` | identical message |

The observed outputs match; raw `redis-cli --raw` prints both nil and empty bulk
as an empty line, but RESP framing distinguishes them (`$-1` vs `$0`).

## Acceptance criteria
- `GET` on a missing key returns a RESP nil bulk string.
- `GET` after `SET` returns the stored bytes.
- `GET` of an empty stored value returns an empty bulk string, not nil.
- `GET` on an expired key returns nil and lazily removes the entry; this is
  covered by storage contract tests and server TTL tests.
- `GET` with zero args or more than one arg returns the exact arity error.
- `GET` is case-insensitive and works over real TCP.
- Binary keys/values round-trip and mutating returned bytes cannot mutate
  storage (defensive copy in storage contract).

## Tests
- `internal/command/registry_test.go`: `TestSetThenGet`,
  `TestGetMissingReturnsNilBulk`, `TestGetWrongArgs`, `TestSetEmptyValue`,
  `TestExpireInvalidInteger` (verifies key remains readable after failed
  `EXPIRE`), `TestCommandCaseInsensitive`.
- `internal/command/exists_persist_test.go` / `ttl_test.go` / `keys_test.go`
  stubs implement `Engine.Get` as no-op; not direct GET behavior.
- `internal/storage/storagetest/contract.go`: `GetMissing`, `SetGet`,
  `SetOverwrite`, `SetEmptyValue`, `BinaryKey`, `GetCopiesOutput`,
  `ExpireThenGetAfterDeadline`, `ExpireNonPositiveDeletes`, `SetClearsTTL`,
  `Del` (Get after Del), `PersistRemovesTTL`/`Ttl` via state checks.
- `internal/server/server_test.go`: `TestSetGetRoundTrip`, `TestGetMissing`,
  `TestDel`, `TestDelMultipleOverWire`, `TestTTLOverWire`,
  `TestExpireNonPositiveDeletes`-equivalent assertions in `TestTTLOverWire`,
  `TestPipelinedCommands`, `TestConcurrentClients`.
- `internal/command/bench_test.go`: `BenchmarkDispatchGetHit`,
  `BenchmarkDispatchGetMiss`.
- `internal/storage/mapengine/map_engine_bench_test.go`: `BenchmarkGet`,
  `BenchmarkGetMissing`, `BenchmarkGetExpired`, `BenchmarkGetParallel`.

## Assumptions
- No `WRONGTYPE` handling exists because only byte-string values are stored.
- Expiry cleanup is lazy by design; the README states no active reaper.
- README command table entry `GET key | Bulk string value or nil` matches code.
