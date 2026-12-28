# Spec: KEYS Command + glob Matching

## Goal
Return all live keys matching a Redis-style byte pattern, using an
allocation-free glob matcher compatible with Redis `KEYS`.

## Scope
- Command name `KEYS`, case-insensitive dispatch.
- Exactly one argument: pattern bytes (binary-safe).
- Storage scans all entries in O(N) under write lock, lazily removes expired
  entries, matches live keys with `glob.Match`, and returns copied key bytes.
- RESP response is an array of bulk strings; no matches returns an empty array
  (`*0\r\n`).
- `internal/glob.Match(pattern, value string) bool`:
  - Byte-oriented, case-sensitive, binary-safe.
  - `*` matches any sequence of bytes (including `/` and empty), consecutive
    `*` are collapsed.
  - `?` matches exactly one byte.
  - `[abc]` matches one byte from a set; `[a-z]` matches one byte from a range;
    reversed ranges `[z-a]` are swapped to `[a-z]`; `[^...]` negates the class.
  - `\` escapes the following pattern byte; inside a class `\` escapes the next
    class byte; trailing backslash matches a literal backslash.
  - Empty class `[]` matches nothing; negated empty class `[^]` matches any one
    byte; unterminated class such as `[abc` extends to end of pattern.
  - Match performs no allocations.
- Wrong argument count returns the arity error.

## Non-goals
- `SCAN`/`HSCAN`/cursor pagination or incremental iteration.
- Deterministic key ordering; map iteration order is unspecified.
- `KEYS` type filters, `MATCH`/`COUNT` options, or pattern escaping beyond
  glob package syntax.
- Regex, path-segment semantics (`*` intentionally crosses `/`), case folding,
  Unicode normalization, or locale collation.
- Returning values; only key names are returned.

## Affected layers
- `internal/glob` — `glob.go`: `Match` and `matchClass` Redis-style matcher.
- `internal/protocol/resp2` — `Array` of `BulkString` serialization.
- `internal/command` — `registry.go` registers `KEYS`; `handlers.go`
  `handleKeys` validates arity, calls `e.Keys(pattern)`, wraps each key in
  `resp2.BulkString`, returns `resp2.Array`.
- `internal/storage` — `Engine.Keys(pattern []byte) [][]byte`.
- `internal/storage/mapengine` — `MapEngine.Keys` locks, iterates map with
  `maps.All`, deletes expired entries, calls `glob.Match`, appends `[]byte(key)`
  copies.
- `internal/server` — dispatches over TCP and writes array response.

## Behavior contract

### Command

- `len(args) != 1` → `resp2.Error("ERR wrong number of arguments for 'keys' command")`;
  storage is not called.
- Valid call: `result := e.Keys(args[0])`.
  - Each result element becomes `resp2.BulkString(val)` preserving bytes.
  - Returns `resp2.Array(vals)`; if `result` is empty, `vals` is a zero-length
    slice and wire is `*0\r\n`.
- Pattern is passed through unchanged; binary patterns allowed.

### Storage scanning

- Holds write `Lock` for entire scan.
- Captures `now`, converts pattern to `string(pattern)`, iterates all entries:
  - Expired entry (`!expiresAt.IsZero() && now.After(expiresAt)`) is deleted
    and skipped.
  - Key not matching pattern skipped.
  - Matching live key appended as newly allocated copy `[]byte(key)`.
- Result order is Go map iteration order (nondeterministic); tests compare as
  sets (`ElementsMatch`).
- Each call returns a fresh slice and fresh key byte slices; mutating returned
  bytes cannot change stored keys.

### Glob matching

`glob.Match(pattern, value string) bool` performs byte-wise matching with a
single saved star backtracking point:

- Empty pattern matches only empty value.
- Literal byte matches identical byte; mismatch fails unless a prior `*` can
  consume more bytes.
- `*` consumes any number of bytes including zero; trailing `*` matches rest;
  multiple consecutive `*` collapse; after backtracking, tries remaining
  pattern at successive value positions.
- `?` consumes exactly one byte; does not match zero bytes; matches any byte
  including `/` and binary bytes.
- `[...]` uses `matchClass`:
  - Optional leading `^` negates match result.
  - `]` immediately closes class (so `[]` is an empty class matching nothing,
    `[^]` matches every byte).
  - `\` plus next byte matches that literal byte; a trailing lone `\` inside
    class is handled as ordinary byte.
  - `a-z` range when there are at least three bytes left in class and second
    byte is `-`; bounds swapped if start > end; candidate matched inclusively.
  - Otherwise each class byte compared literally.
  - Unterminated class runs to end of pattern; `next` is end of pattern.
- Values may contain NUL/high bytes; strings are treated as byte sequences.
- Long values (100k+ bytes) handled by the iterative algorithm; no regex or
  dynamic allocation.

## Redis compatibility
Probed against shared Redis (`redis-cli -h redis`) with namespaced keys and
patterns:

| Input | Shared Redis | This server |
| --- | --- | --- |
| `KEYS <prefix>:*` | matching keys, arbitrary order | matching keys, arbitrary order |
| `KEYS <prefix>:?` | one-byte suffix keys only | matches |
| `KEYS <prefix>:[ab]*` | keys starting a/b | matches |
| `KEYS <prefix>:[^ab]*` | keys not starting a/b | matches |
| `KEYS <prefix>:literal\*` | literal `*` key only | matches |
| `KEYS <prefix>:[z-a]` | `a`, `m`, `z` keys matched (reversed range swapped) | matches |
| `KEYS <prefix>:[m` (unterminated class) | `m` key matched | matches |
| `KEYS <prefix>:[]` | no matches | matches |
| `KEYS <prefix>:[^]` | any single-byte suffix | matches |
| `KEYS` wrong arg count | `ERR wrong number of arguments for 'keys' command` | identical |

`KEYS` scans whole keyspace in O(N), matching README warning that it is for
local development/small datasets, not production discovery.

## Acceptance criteria
- `KEYS pattern` returns array of bulk strings containing exactly live keys
  matching pattern; expired keys are excluded and lazily removed.
- No matches returns empty RESP array (not nil).
- Pattern and keys are binary-safe; copies protect storage from caller mutation.
- Glob supports `*`, `?`, classes, ranges, negation, escaping, reversed ranges,
  empty/negated classes, unterminated classes, long inputs, and allocates zero
  times per match.
- Wrong argument counts return exact error and do not call storage.
- Case-insensitive dispatch; works over TCP.
- `go test -race ./...` and `go vet ./...` pass; fuzz tests pass.

## Tests
- `internal/glob/glob_test.go`: `TestMatch` (table includes empty, exact,
  case-sensitive, star/slash/binary, question, classes/ranges, negated,
  empty/negated/unterminated classes, escaped `*`/`?`/`\`, class delimiter,
  consecutive/backtracking stars, binary pattern), `TestMatchLongInputs`,
  `TestMatchNoAlloc`, `FuzzMatch` (determinism, `*`, empty pattern, `?`
  invariants), `BenchmarkMatch` (exact/star/class).
- `internal/command/keys_test.go`: `TestKeysResponse`,
  `TestKeysEmptyResponse`, `TestKeysWrongArgs`.
- `internal/storage/storagetest/contract.go`: `KeysEmpty`, `KeysPatterns`
  (all keys, prefix, single byte, class, negation, literal wildcard, namespace,
  binary pattern), `KeysExcludeExpired`, `KeysCopyOutput`.
- `internal/storage/mapengine/map_engine_fuzz_test.go`:
  `FuzzSetGetInvariant` (binary keys), `FuzzOperationsSequence` (binary keys).
- `internal/server/server_test.go`: `TestKeysOverWire`.
- `internal/command/bench_test.go`: `BenchmarkDispatchKeys`.
- `internal/storage/mapengine/map_engine_bench_test.go`: `BenchmarkKeys`.

## Assumptions
- Map iteration order is accepted as unspecified; Redis also does not guarantee
  a stable order.
- README describes `KEYS` as scanning entire map in O(N) and not suitable for
  production; code matches.
- README lists `KEYS` and pattern support (`*`, `?`, classes, ranges, negation,
  escaping); code matches. `ARCHITECTURE.md` is stale and says `KEYS` is not
  implemented.
- `glob.Match` accepting malformed classes without error follows Redis
  `stringmatchlen` behavior as documented in `glob.go` and verified by probes.
