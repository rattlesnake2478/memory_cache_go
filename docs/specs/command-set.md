# Spec: SET Command

## Goal
Store a byte value under a single key, overwriting any previous value and
clearing any existing TTL, and reply with `+OK`.

## Scope
- Command name `SET`, case-insensitive dispatch.
- Exactly two arguments: key and value, both binary-safe `[]byte`.
- Overwrites existing values and resets existing TTL (entry becomes persistent).
- Empty values and binary keys/values are accepted.
- Defensive copies: mutating caller slices after `SET` does not affect storage.
- Wrong argument count returns the Redis-compatible arity error.

## Non-goals
- `SET` modifiers/options: `EX`, `PX`, `EXAT`, `PXAT`, `NX`, `XX`, `KEEPTTL`,
  `GET`, `IDLE`; any extra argument is rejected.
- Conditional set semantics, return of previous value, or expiration options.
- `MSET`/`MSETNX`.
- Rejecting or validating key/value content.

## Affected layers
- `internal/protocol/resp2` — `SimpleString("OK")` serializes `+OK\r\n`.
- `internal/command` — `registry.go` registers `SET`; `handlers.go` `handleSet`
  validates arity, calls `e.Set`, returns `+OK`.
- `internal/storage` — `Engine.Set(key, value []byte)` contract.
- `internal/storage/mapengine` — `MapEngine.Set` copies value, stores string
  copy of key, replaces entry with zero `expiresAt` (clears TTL).
- `internal/server` — dispatches `SET` over TCP and writes reply.

## Behavior contract
- Dispatch is case-insensitive.
- `len(args) != 2` → `resp2.Error("ERR wrong number of arguments for 'set' command")`;
  connection stays open and no storage mutation occurs.
- On valid `args = [key, value]`:
  - Calls `e.Set(args[0], args[1])`.
  - Returns `resp2.SimpleString("OK")` → `+OK\r\n`.
  - Overwriting an existing key replaces the value and clears TTL, so
    `TTL key` becomes `-1`.
  - Storing an empty value (`[]byte{}`) is valid; subsequent `GET` returns an
    empty bulk string, not nil.
  - Storing a key with embedded NUL/0xFF bytes works.
- Storage copies both key (via Go `string([]byte)` conversion) and value bytes;
  caller mutation after `SET` does not change stored data.

## Redis compatibility
Probed against shared Redis (`redis-cli -h redis`) with namespaced keys:

| Input | Shared Redis | This server |
| --- | --- | --- |
| `SET <k> v` | `OK` | `+OK\r\n` |
| `SET` with one argument / three args (modifier syntax) | one arg: arity error; third arg parsed as option (e.g. `EX`) | any count != 2: `ERR wrong number of arguments for 'set' command` |
| `SET <k> v` on key with TTL | `OK`; `TTL <k>` returns `-1` (TTL cleared) | same: `Set` stores zero `expiresAt` |
| `SET <k> ""` then `GET <k>` | empty bulk | empty bulk |
| `SET` wrong arg count (missing value) | `ERR wrong number of arguments for 'set' command` | identical |

Difference: Redis supports `SET` option modifiers, while this project
deliberately rejects any argument count other than 2 (README lists `SET`
modifiers as not implemented).

## Acceptance criteria
- `SET key value` returns `+OK` and a subsequent `GET` returns the value.
- Re-`SET` overwrites previous value.
- `SET` after a key had a TTL results in `TTL` returning `-1` (persistent).
- Empty value round-trips as empty bulk, not nil.
- Input value/key slice mutation after `SET` does not affect stored data.
- Wrong argument count returns exact `ERR wrong number of arguments for 'set'
  command` and leaves state unchanged.
- Works case-insensitively and over real TCP/pipelined connections.

## Tests
- `internal/command/registry_test.go`: `TestSetThenGet`, `TestSetWrongArgs`,
  `TestSetEmptyValue`, `TestCommandCaseInsensitive`,
  `TestSetGet`-equivalent storage behavior via dispatch.
- `internal/storage/storagetest/contract.go`: `SetGet`, `SetOverwrite`,
  `SetEmptyValue`, `SetClearsTTL`, `SetCopiesInput`, `SetCopiesKey`, `Len`.
- `internal/storage/mapengine/map_engine_fuzz_test.go`:
  `FuzzSetGetInvariant`, `FuzzSetCopiesInput`, `FuzzOperationsSequence`.
- `internal/server/server_test.go`: `TestSetGetRoundTrip`,
  `TestDel`, `TestDelMultipleOverWire`, `TestTTLOverWire`,
  `TestKeysOverWire`, `TestExistsAndPersistOverWire`,
  `TestPipelinedCommands`, `TestConcurrentClients`.
- `internal/command/bench_test.go`: `BenchmarkDispatchSet`.
- `internal/storage/mapengine/map_engine_bench_test.go`: `BenchmarkSet`,
  `BenchmarkSetParallelDifferentKeys`, `BenchmarkSetParallelSameKey`.

## Assumptions
- README says `SET key value` returns `OK` and clears any existing TTL; code
  implements exactly that.
- The lack of SET modifiers is an explicit README non-goal, not a bug.
- Time complexity/copy cost of `SET` is accepted for defensive-copy safety; the
  README notes the deliberate correctness/performance trade-off around copying.
