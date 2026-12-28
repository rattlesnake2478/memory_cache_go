# Spec: Remove Intermediate Conversions on Hot Paths

## Goal
Eliminate unnecessary temporary allocations and byte/string/number conversions
in RESP parsing, command dispatch, storage keys, and response serialization
while preserving binary safety, defensive-copy semantics, and all wire
behavior.

## Scope
- Audit hot-path conversions and remove avoidable intermediates:
  - command dispatch: avoid allocating uppercase command strings for lookup;
    compare/uppercase ASCII without allocation while preserving case-insensitive
    matching and original command name in unknown-command errors;
  - RESP value encoding: replace `fmt.Fprintf`/temporary formatting conversions
    with `strconv.AppendInt`/direct byte writes into reusable/stack buffers;
  - storage lookups: use zero-allocation `map[string(...)]` lookup patterns
    where Go permits, while still copying keys when storing (`Set`) and values
    returned to callers (`Get`/`Keys`) to preserve defensive-copy contracts;
  - request conversion: avoid unnecessary `[]byte`→`string` copies for command
    names/args that are only used transiently, while ensuring buffers retained
    past the read loop are copied;
  - avoid intermediate slices in `toCommand` and handlers where a direct view or
    preallocated result preserves semantics.
- Preserve all public interfaces, RESP bytes, error strings, binary keys/values,
  TTL behavior, and concurrency safety.
- Validate improvements with allocation benchmarks/profiles and ensure no
  operation regresses beyond project performance gate (>10%).

## Non-goals
- Unsafe zero-copy APIs that expose mutable internal buffers to callers.
- Changing storage data model (map key type), sharding, eviction, or persistence.
- Rewriting RESP value interface/dispatch design wholesale (covered by
  `resp-dispatch-optimization`) or syscall coalescing (`reduce-response-writes`).
- Protocol semantics or command functionality changes.
- Premature optimization without profile evidence.

## Affected layers
- `internal/protocol/resp2` — value/writer serialization and reader header/
  command parsing conversions.
- `internal/command` — dispatch lookup/case handling, argument handling where
  transient copies are avoided.
- `internal/server` — `toCommand` conversion and argument slice construction.
- `internal/storage/mapengine` — map lookup/store conversion audit while keeping
  copies at API boundaries.
- Benchmarks/tests proving allocation reductions and unchanged semantics.

## Behavior contract
- All existing RESP2 values encode to byte-identical output; reader accepts the
  same inputs and rejects same malformed inputs with same error categories.
- Case-insensitive dispatch produces identical results for mixed-case commands;
  unknown-command error preserves the exact original command string and format.
- Binary keys/values including NUL/high bytes remain exact; stored data and
  returned data remain isolated from caller mutation (defensive copies), and
  parser buffers are copied before retention.
- Error strings for arity, integer parsing, protocol errors, and unknown
  commands remain unchanged.
- Removed allocations are verified via `testing.AllocsPerRun`/benchmark
  `-benchmem`; no semantic change relies on Go implementation details that
  break tests/fuzzers.
- Resource lifetimes are safe: no argument byte slice references parser scratch
  memory after the next read where it could be retained by storage/handlers.

## Redis compatibility
This is an internal optimization; wire compatibility with shared Redis probes
for all implemented commands and RESP framing remains exact. Byte-for-byte
response tests and fuzz round-trip tests guard against accidental protocol
changes. No new Redis behavior or command is introduced.

## Acceptance criteria
- Baseline allocation/CPU benchmarks captured; targeted paths show reduced
  allocations or no regression, with overall benchmark gate satisfied.
- New no-allocation tests assert zero allocations for identified pure functions
  (for example writer encoding of common values, dispatch lookup, integer
  formatting).
- All existing tests, fuzz tests, race tests, and Redis compatibility probes
  pass byte-identically.
- Defensive-copy and binary-safety contract tests continue passing.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: `internal/protocol/resp2/writer_test.go`
  (`TestWriteToNoAllocs`, round-trip tests), `reader_fuzz_test.go`
  (`FuzzReadValue`), `internal/command/registry_test.go`,
  `internal/command/bench_test.go`, `internal/storage/mapengine` fuzz and
  benchmark suites, `internal/server/server_test.go`.
- Planned new tests: allocation-count tests for dispatch/generation/writer
  paths; parity tests for mixed-case/binary/error cases; benchmark comparisons
  with `-benchmem`; fuzz/race regression runs.

## Assumptions
- Optimization targets are selected using profiles from
  `cpu-allocation-profiling`, not guesses; this spec defines the conversion
  audit scope.
- Defensive copies at storage boundaries remain required even if map lookup can
  avoid a conversion; only temporary copies are removed.
- `fmt.Fprintf` in serialization is identified as an intermediate conversion/
  formatting cost candidate; replacing it must keep exact RESP bytes.
- This feature is planned and not yet implemented.
