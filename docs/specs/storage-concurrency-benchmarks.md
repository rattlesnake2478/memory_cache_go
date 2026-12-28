# Spec: Storage Concurrency Benchmarks and Hot-Key Contention Tests

## Goal
Provide benchmarks and tests that measure storage scalability under concurrent
workloads and explicitly quantify hot-key contention, supporting sharding and
lock-discipline decisions.

## Scope
- Add Go benchmarks under `internal/storage/mapengine` covering:
  - parallel independent keys distributed across shards (read, write, mixed
    read/write);
  - hot-key contention: all goroutines read or mutate the same key, including
    mixed operations and counter-like read-modify-write when present;
  - varying concurrency (`b.RunParallel`, `-cpu=1,2,4,8`) and key distributions
    (single key, small hot set, many unique keys);
  - expiry-enabled workloads (lazy expiration, reaper if available) and large
    values representative of payload costs;
  - baseline comparison between single-shard/single-map and sharded
    configurations.
- Add concurrency tests (not just benchmarks) asserting:
  - no data races under `-race`;
  - linearizable/expected final state for concurrent Set/Get/Del/Exists/TTL/
    Expire/Persist plus counters/batches where applicable;
  - hot-key contention correctness (all increments accounted, no lost writes
    for atomic operations);
  - no deadlocks under conflicting multi-key lock acquisition.
- Document how to run benchmarks (`go test -bench`, `-cpu`, `-benchtime`,
  `-benchmem`), how to compare with benchstat, and include sample hot-key vs
  distinct-key observations as machine-specific results.

## Non-goals
- Network/`redis-benchmark` throughput matrix (separate `benchmark-matrix`).
- Production load generator, profiling UI, or CI absolute performance gates.
- Implementing sharding/optimizations themselves (other features); benchmarks
  measure their effect.
- Other storage implementations beyond MapEngine unless contract suite allows.

## Affected layers
- `internal/storage/mapengine/map_engine_bench_test.go` — new benchmark matrix
  and helpers.
- `internal/storage/mapengine/map_engine_test.go` — hot-key concurrency
  correctness/stress tests with bounded timeouts.
- `internal/storage/mapengine` perhaps `map_engine_fuzz_test.go` for parallel
  invariant; docs/README benchmark instructions/results.
- No production behavior changes required except any test-only hooks.

## Behavior contract
- Benchmarks are deterministic in setup/teardown and clean up data; no
  goroutine leaks across `b.RunParallel`.
- Distinct-key benchmarks use pre-generated binary keys distributed across
  shards; hot-key benchmarks operate on one shared key and measure serialization
  contention without incorrectness.
- Correctness tests assert final values/counts/lengths after concurrent
  operations match expected semantics for the engine interface (for example
  concurrent atomic increments equal total operations; concurrent unique Sets
  all present; concurrent deletes produce consistent count).
- Tests avoid flaky wall-clock assertions; they assert correctness and use
  `-race`/timeouts for deadlock detection. Benchmarks report ns/op and allocs.
- Documented run commands work for both single-shard and multi-shard configs
  and show comparable metrics; results note hardware/Go version.

## Redis compatibility
Benchmarks/tests are internal and do not change RESP or command behavior.
Workloads model Redis-style single-key hot spots and multi-key concurrency;
shared Redis probes remain unaffected. Results may be compared qualitatively to
`redis-benchmark` but no wire compatibility change is introduced.

## Acceptance criteria
- Benchmark suite covers distinct-key vs hot-key read/write/mixed workloads and
  runs cleanly with `-benchmem` and `-cpu=1,2,4,8`.
- Concurrency correctness tests pass under `go test -race` and include bounded
  deadlock guards.
- Hot-key contention is demonstrably visible in benchmark results (documented
  sample without brittle thresholds).
- Sharded vs single-shard benchmark commands documented and runnable.
- No production regressions; `go vet ./...` passes.

## Tests
- Existing baseline: `internal/storage/mapengine/map_engine_test.go`
  (`TestConcurrentAccess`, `TestConcurrentSameKey`),
  `internal/storage/mapengine/map_engine_bench_test.go`
  (`BenchmarkGetParallel`, `BenchmarkSetParallel*`, `BenchmarkMixedParallel`),
  contract/fuzz suites.
- Planned new tests: parallel distinct/hot-key/mixed correctness tests with
  expected final-state assertions, multi-key deadlock stress, race stress;
  benchmarks for single-key/small-hot-set/many-key distributions, varying
  values, expiry overhead, shard-count comparisons; documentation with sample
  results.

## Assumptions
- Benchmarks live as Go benchmarks and rely on existing `b.RunParallel`;
  external load generation stays in `benchmark-matrix`.
- Sharding plan provides configurable shard counts for comparison; if sharding
  lands later, benchmarks start with single-shard baseline and add comparative
  sub-benchmarks when available.
- Documentation includes machine-specific sample output without asserting
  thresholds in tests.
- This feature is planned and not yet implemented.
