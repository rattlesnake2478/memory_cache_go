# Spec: CPU and Allocation Profiling Support

## Goal
Make it easy to capture and inspect CPU and heap/allocation profiles for the
server and hot-path benchmarks so optimization decisions are data-driven.

## Scope
- Document and support repeatable pprof capture for:
  - CPU profiles of running server and Go benchmarks;
  - heap/allocation profiles (`-benchmem`, `-memprofile`, pprof `alloc_objects`
    and `alloc_space`) of parser, command dispatch, storage, and server paths.
- Optional opt-in pprof HTTP endpoint/signal/file capture in
  `cmd/memory-cache` (disabled by default and safe for local development),
  with flags/config documented and validated; no exposure by default.
- Provide a documented workflow/scripts or Make targets to:
  - run benchmark profiles for key packages;
  - capture a server CPU/heap profile during a `redis-benchmark` run;
  - inspect hot paths with `go tool pprof`.
- Record baseline findings in docs (without changing production behavior in
  this feature) that guide later optimization features.

## Non-goals
- Continuous profiling, remote profiler agents, Pyroscope/OpenTelemetry.
- Production metrics endpoint or dashboard (observability features separate).
- Making profiling always enabled or adding runtime overhead on hot paths.
- Implementing the optimizations themselves (separate plan items).
- Block/mutex/trace profiling unless useful as optional documentation; required
  scope is CPU and allocation profiles.

## Affected layers
- `cmd/memory-cache` — optional opt-in profiling flags/config and pprof
  wiring (if enabled) plus validation/error handling.
- `internal/server` — only if exposing profiler lifecycle needs coordination;
  no command/protocol changes.
- Benchmarks/tests in `internal/protocol/resp2`, `internal/command`,
  `internal/storage/mapengine`, `internal/server` — profiling commands/docs and
  optional helper scripts.
- `README.md`/docs — profiling instructions and baseline observations.

## Behavior contract
- Default server startup does not open a pprof network endpoint or write profile
  files; existing flags/behavior unchanged.
- When profiling is explicitly enabled:
  - CPU profiling can be started/stopped and produces a non-empty valid pprof
    file readable by `go tool pprof`;
  - heap/allocation profiling produces valid profile files on demand or at
    shutdown;
  - invalid output paths or port conflicts fail clearly at startup/request
    without crashing the server if profiling is optional;
  - profiling resources close cleanly on shutdown.
- Benchmark profiling commands (`go test -cpuprofile`, `-memprofile`,
  `-benchmem -bench`) work for identified packages and produce usable files.
- Documented workflow covers CPU and allocation analysis including top,
  list, and alloc_space/alloc_objects views.
- Baseline findings identify current hot paths (for example RESP parsing ~30ns
  claim, storage copies, serialization `fmt.Fprintf`, dispatch allocations)
  without asserting unmeasured improvements.

## Redis compatibility
Profiling support is operational tooling and does not change RESP2 wire
behavior or command results. `redis-benchmark`/`redis-cli` interoperability is
unchanged; profiling during benchmark traffic must not alter responses. No
Redis command is added in this feature (`INFO` is owned by
`metrics-exposure`).

## Acceptance criteria
- Documented profiling commands produce valid CPU and allocation profiles for
  at least one server workload and core package benchmarks.
- Optional server profiling mode is off by default, opt-in, cleanly stoppable,
  and has a smoke test or documented manual verification.
- Captured profiles are analyzed and baseline notes list concrete hot spots
  with commands used to reproduce them.
- No production behavior/perf regression under default config; race tests pass.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: benchmark suites in
  `internal/protocol/resp2/bench_test.go`,
  `internal/command/bench_test.go`,
  `internal/storage/mapengine/map_engine_bench_test.go`;
  `internal/server/server_test.go`.

## Assumptions
- Profiling endpoint is local-only/opt-in (for example `net/http/pprof` on an
  explicit loopback address) or file-based flags; exact interface is an
  implementation choice documented in docs.
- CPU/allocation profiles are for development; no security hardening for
  public exposure beyond explicit opt-in/loopback default.
- This feature is planned and not yet implemented.
