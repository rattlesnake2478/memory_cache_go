# Spec: RESP Value Representation and Command Dispatch Optimization

## Goal
Optimize RESP value representation and command dispatch based on profiling so
common responses and command lookups allocate less and execute faster without
changing the protocol or handler contract.

## Scope
- Evaluate and improve RESP2 value representation:
  - reduce interface boxing/allocations for common values (bulk string,
    integer, simple string, error, arrays);
  - avoid per-response temporary allocations where lifetimes permit;
  - preserve `Value`/`WriteTo` behavior and public constructors/accessors or
    migrate callers safely with tests.
- Evaluate and improve command dispatch:
  - optimize case-insensitive lookup (precomputed table or ASCII folding without
    per-command uppercase allocation);
  - leverage command metadata/arity validation to reduce work on hot paths;
  - keep handler invocation synchronous and semantics identical.
- Use profiles/benchmarks to compare before/after for parsing, dispatch,
  encoding, and end-to-end server throughput; keep changes justified by data.
- Preserve wire bytes, error messages, binary safety, defensive copies, and
  concurrency behavior.

## Non-goals
- Changing RESP protocol, adding RESP3, or altering supported command set.
- Redesigning storage/sharding/persistence/eviction.
- Changing handler signature to unsafe shared mutable buffers that break
  lifetime safety.
- Reducing socket write syscalls (separate `reduce-response-writes`) or
  buffering policy (`buffered-writer`).
- Micro-optimizing paths without measurable impact or that hurt readability
  beyond project goals.

## Affected layers
- `internal/protocol/resp2` — `Value` representation, constructors/accessors,
  `WriteTo`/writer integration, benchmarks/tests.
- `internal/command` — registry dispatch lookup, metadata validation
  integration, benchmarks/tests.
- `internal/server` — call sites affected by value/handler representation;
  request dispatch loop.
- `internal/storage` unaffected semantically; defensive copies remain.

## Behavior contract
- All RESP2 types serialize byte-identically; nil bulk remains distinct from
  empty bulk; empty arrays remain distinct from nil arrays; error text exact.
- Constructors/accessors preserve type distinctions and existing callers'
  behavior (or are migrated with full test parity).
- Dispatch returns the same RESP responses/errors for all commands including
  mixed-case names and unknown commands; original command name retained in
  unknown error.
- Handler contract remains synchronous and per-connection ordering is unchanged.
- No aliasing bugs: values/args referenced asynchronously must not alias reusable
  parser/writer buffers; binary keys/values safe; defensive copies preserved.
- Memory allocation and CPU improvements are measured with benchstat; no
  benchmark regresses >10%; targeted paths show verified gains or documented
  neutral results where constraints prevent improvement.

## Redis compatibility
Wire protocol compatibility remains byte-for-byte with current server and shared
Redis probes for implemented commands. Standard clients see no behavioral
difference. Performance comparisons may use `redis-benchmark` with `-P 1` and
`-P 16` as documented in `benchmark-matrix`.

## Acceptance criteria
- Profile/benchmark baseline captured before changes; after changes, targeted
  RESP/dispatch benchmarks show measurable improvement or justified no-change.
- All existing protocol/command/server tests and fuzz tests pass byte-identical.
- Allocation benchmarks show reduced allocations on targeted response/dispatch
  paths; no >10% regression anywhere in the benchmark suite.
- Race detector and vet pass; no buffer-lifetime/aliasing failures under
  concurrent client tests.
- Shared Redis compatibility probes unchanged.

## Tests
- Existing baseline: `internal/protocol/resp2/writer_test.go`,
  `reader_test.go`, `reader_fuzz_test.go`, `bench_test.go`;
  `internal/command/registry_test.go`, `bench_test.go`;
  `internal/server/server_test.go`.
- Planned new tests: byte-exact value parity tests, allocation tests for common
  responses/dispatch, fuzz round-trip after representation changes, concurrency
  tests preserving handler/response ordering, benchmark comparisons.

## Assumptions
- Representation changes should stay within idiomatic Go and existing public
  internal package APIs where possible; interface churn is allowed if all
  callers/tests are updated and behavior remains clear.
- Whether to use concrete value structs versus compact tagged representation is
  an implementation decision driven by profiles.
- This feature is planned and not yet implemented.
