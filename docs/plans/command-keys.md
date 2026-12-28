# Implementation Plan: KEYS Command + glob Matching

## Slice 1: Redis-style byte glob matcher
**Goal:** Implement allocation-free byte-pattern matcher supporting `*`, `?`,
classes, ranges, negation, escaping, malformed classes, binary bytes, and fuzz
properties.
**Files:** [CREATE] `internal/glob/glob.go` — `Match` and `matchClass`;
[CREATE] `internal/glob/glob_test.go` — table tests, long inputs, no-alloc
check, `FuzzMatch`, `BenchmarkMatch`.
**Test contract:** `TestMatch` (35 table cases including malformed classes,
reversed ranges, escaped wildcards, binary), `TestMatchLongInputs`,
`TestMatchNoAlloc` (zero allocs), `FuzzMatch` (determinism and core wildcard
invariants), `BenchmarkMatch` (exact/star/class).
**Status:** DONE (already implemented)

## Slice 2: Storage Keys scan with lazy expiry and copying
**Goal:** Add `Engine.Keys(pattern []byte) [][]byte`; scan entire map under lock,
delete expired entries, filter with `glob.Match`, return copied key bytes;
return non-nil empty slice if none match.
**Files:** [MODIFY] `internal/storage/engine.go` — `Keys` method;
[MODIFY] `internal/storage/mapengine/map_engine.go` — `Keys` using `maps.All`,
expiry check, `glob.Match`, `append(result, []byte(key))`; [MODIFY]
`internal/storage/storagetest/contract.go` — `KeysEmpty`, `KeysPatterns`,
`KeysExcludeExpired`, `KeysCopyOutput`.
**Test contract:** Contract cases pass: all pattern variants, binary pattern,
expired excluded, mutating returned key doesn't affect storage.
**Status:** DONE (already implemented)

## Slice 3: KEYS handler, wire coverage, benchmarks
**Goal:** Register `KEYS`, validate exactly one pattern argument, convert
storage result to RESP array of bulk strings, and cover over TCP plus
performance benchmarks.
**Files:** [MODIFY] `internal/command/registry.go` — register `KEYS`;
[MODIFY] `internal/command/handlers.go` — `handleKeys`;
[CREATE] `internal/command/keys_test.go` — `TestKeysResponse`,
`TestKeysEmptyResponse`, `TestKeysWrongArgs`; [MODIFY]
`internal/server/server_test.go` — `TestKeysOverWire`; [MODIFY]
`internal/command/bench_test.go` — `BenchmarkDispatchKeys`; [MODIFY]
`internal/storage/mapengine/map_engine_bench_test.go` — `BenchmarkKeys`.
**Test contract:** Handler tests pass (array response, bytes forwarding, empty
array, exact arity error with no call); `TestKeysOverWire` passes (prefix match
and empty array); benchmarks run including key counts 100/1000/10000.
**Status:** DONE (already implemented)

## Dependencies
- Slice 2 depends on Slice 1 and `storage-engine` map/expiry/locking.
- Slice 3 depends on Slice 2, `resp2-protocol` (`Array`, `BulkString`), and
  `tcp-server` dispatch for wire test.
- README documents O(N) KEYS cost and pattern syntax; no independent slice.

## Verification
- `go test -race ./...` passes.
- `go vet ./...` passes.
- `go test -fuzz=FuzzMatch -fuzztime=30s ./internal/glob` documented in README.
- `TestMatchNoAlloc` verifies zero allocations.
- Shared Redis probes with namespaced keys confirmed `*`, `?`, `[ab]*`,
  `[^ab]*`, escaped `\*`, reversed `[z-a]`, unterminated `[m`, empty `[]`,
  negated empty `[^]`, and wrong arity all match; probe keys deleted.
- Benchmarks: `BenchmarkMatch`, `BenchmarkKeys`, `BenchmarkDispatchKeys`.
