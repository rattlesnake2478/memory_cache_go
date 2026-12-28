# Spec: Command Latency Histogram

## Goal
Collect a low-overhead histogram of command execution latencies so operators
can inspect distribution and tail latency, not just averages.

## Scope
- Fixed-bucket histogram (or configurable bucket boundaries) measuring command
  execution time per dispatched command:
  - buckets with documented boundaries spanning sub-microsecond to multi-second
    ranges plus overflow bucket;
  - track total observations/count and sum (and derive min/max/percentiles or
    expose bucket counts);
  - record latency around dispatch/handler execution (and RESP response
    preparation if included; definition fixed and documented) without counting
    idle time waiting for client input.
- Thread-safe recording under concurrent connections/commands with minimal
  overhead (atomic/sharded counters or mutex with low contention); no
  per-command allocations.
- Snapshot API returns cumulative bucket counts, total count, sum, and
  computed percentiles (e.g., p50/p95/p99 via bucket interpolation);
  histogram resets only on process restart.
- Commands returning RESP errors (wrong arity/unknown) are recorded as processed
  commands with their execution latency; protocol/framing errors that never
  reach dispatch are not recorded.
- Integration through shared metrics collector; nil/no-op collector supported.
- Observability exposure via `metrics-exposure`.

## Non-goals
- High-cardinality per-command/per-client labeled histograms or OpenTelemetry
  metrics/tracing.
- Sliding time windows, rate calculations, or persisted historical series.
- Exact nanosecond HDR histograms or externally compatible Prometheus format.
- Measuring network RTT/client-side latency, queue wait, or storage-internal
  sub-operation histograms.
- Changing command execution or timeouts.

## Affected layers
- Shared metrics package — histogram type, buckets, atomic recording, snapshot,
  percentile calculation.
- `internal/server` (or command dispatch wrapper) — start timer before dispatch
  and record duration after response value produced/handler returns; ensure
  protocol errors excluded.
- Tests/benchmarks in metrics/server/command.
- `metrics-exposure` formats/returns histogram snapshot values.

## Behavior contract
- Histogram buckets are sorted ascending, include a finite upper bound and an
  overflow (+Inf) bucket; observations exactly on a boundary go into the
  documented bucket (>= lower/< upper or <= upper; fixed and tested).
- Every dispatched command increments total count exactly once and adds
  duration to sum; recording is race-free and no lost updates under concurrent
  commands.
- Snapshot returns a consistent copy; bucket counts sum to total observations;
  sum non-negative; computed percentile values lie within bucket bounds and are
  monotonic across percentiles (p50 ≤ p95 ≤ p99); empty histogram returns zero
  count and documented zero/undefined percentiles without panic.
- Errors at protocol conversion (toCommand/protocol errors) and malformed input
  do not record command latency; wrong arity/unknown commands that reach
  dispatch do record.
- Measurement clock injectable or uses monotonic `time.Now`/`time.Since` so tests
  can inject deterministic durations; production monotonic timing.
- Overhead per command negligible relative to dispatch (benchmark verified);
  no allocations per record.

## Redis compatibility
Conceptually similar to Redis command latency tracking (`INFO latencystats`/
`LATENCY`), but exact Redis bucket semantics/field names are not required; this
project exposes a simpler histogram via its metrics endpoint/INFO bulk text.
No RESP command responses or wire behavior change; shared Redis probes remain
unaffected.

## Acceptance criteria
- Unit tests verify bucket boundary assignment, overflow, empty snapshot, sum/
  count, percentile monotonicity, and injected-duration recording.
- Concurrent recording/read snapshot tests pass `-race` with exact total counts
  and bucket sums.
- Server integration test confirms only dispatched commands recorded (protocol
  errors excluded, command errors included).
- Recording is allocation-free and benchmark overhead acceptable/no >10%
  regression.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: `internal/server/server_test.go` protocol/error/concurrent
  tests, `internal/command/bench_test.go` dispatch benchmarks, metrics
  collector tests from related plans.
- Planned new tests: histogram bucket boundary/overflow/empty/percentile unit
  tests; concurrent recording race/stress test; server integration count/error
  classification; injected clock/duration test; benchmark record overhead and
  allocation check.

## Assumptions
- Histogram measures command dispatch/execution time (including handler and
  RESP result construction), excluding client idle wait; exact start/end points
  implemented in server loop with defer.
- A fixed built-in bucket set plus optional configuration is sufficient;
  percentiles computed from bucket counts with documented interpolation/upper-
  bound convention.
- Shared metrics collector provides thread-safe registration/access; nil/no-op
  path avoids overhead.
- This feature is planned and not yet implemented.
