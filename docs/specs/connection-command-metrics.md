# Spec: Connection and Processed Command Metrics

## Goal
Track server connection counts and total processed commands so operators can
observe workload activity through the future metrics exposure feature.

## Scope
- Thread-safe counters/gauges:
  - active client connections (current gauge, increments when connection
    handler/admission starts, decrements exactly once on every close path);
  - total accepted/closed connections (optional monotonic totals useful for
    diagnostics; at minimum active count required by Plan);
  - total commands processed (monotonic count of dispatched commands; define
    whether unknown/wrong-arity commands count as processed commands and test
    consistently).
- Storage of metrics in a lightweight collector independent of transport so
  tests can snapshot values; server updates collector during accept/close and
  after command dispatch handling.
- No per-command label cardinality requirement in this feature (total processed
  commands is enough); design collector extensible for other metrics features.
- Minimal overhead on hot path (atomic increments or equivalent, no locks on
  every command if avoidable).
- Values reset per process start (not persisted); concurrency-safe reads for
  snapshot/exposure.
- Metrics remain accurate across protocol errors, write errors, idle/timeout
  closes, rejection (if counted/documented), and shutdown draining all handlers.

## Non-goals
- `INFO` command/HTTP endpoint formatting or exposure (`metrics-exposure`
  separate; this feature only collects values).
- Hit/miss, expiration/eviction, memory/cache size, or latency histograms
  (separate features).
- Per-client identities, IP tracking, Prometheus labels, or persistent metrics
  across restarts.
- Counting bytes transferred, per-command breakdown, or QPS windows not listed
  in Plan.

## Affected layers
- New shared metrics package or types (for example `internal/metrics`) —
  atomic collectors and snapshot structs.
- `internal/server` — increment active/decrement connection counts around
  accepted handlers; increment processed command count at dispatch point;
  ensure cleanup paths decrement exactly once.
- `internal/command` — only if dispatch instrumentation belongs there; keep
  server responsible for command count/lifecycle.
- Tests in metrics/server/command.

## Behavior contract
- Active connections gauge starts at 0; each admitted connection increments
  once and decrements once when its handler returns (EOF, read/write error,
  protocol error, timeout, shutdown, rejection cleanup if admitted).
- Under concurrent connect/disconnect, active count never goes negative and
  returns to 0 after all handlers finish/shutdown; race detector clean.
- Processed commands counter increments once per command that reaches dispatch
  (definition: after valid RESP array-to-command conversion; unknown and
  wrong-arity commands count as processed because they are dispatched; malformed
  protocol/framing errors that never form a command do not). This definition is
  tested and documented.
- Snapshot read returns a consistent-enough point-in-time copy of counters
  (active, totals) safely under concurrency; monotonic totals never decrease.
- Disabled/unwired metrics do not alter server behavior; collector can be nil/
  no-op or injected in tests.
- Metrics counters for connections/commands are available for `INFO`/endpoint
  exposure later via a snapshot/read API.

## Redis compatibility
Corresponds conceptually to Redis `INFO clients`/`INFO stats` fields such as
connected clients and total commands processed; exact INFO field names/format
belong to `metrics-exposure`. No RESP command behavior or wire response changes.
Shared Redis probes remain identical; metrics are internal until exposure.

## Acceptance criteria
- Unit tests verify concurrent increments/decrements and snapshots with race
  detector; unrelated server operations unaffected.
- Server integration tests: multiple clients connect/execute commands/close and
  metrics reflect active peak/zero and processed command count including errors
  per documented definition.
- Protocol error/shutdown paths decrement active count exactly once.
- Collector snapshot API safe under concurrent reads/writes.
- No >10% dispatch/server performance regression from instrumentation.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: `internal/server/server_test.go`
  (`TestSetGetRoundTrip`, `TestUnknownCommandOverWire`,
  `TestWrongArgCountOverWire`, `TestProtocolErrorClosesConnection`,
  `TestConcurrentClients`, `TestGracefulShutdown`), `internal/command` tests.
- Planned new tests: collector concurrency unit tests, server metrics
  integration matrix (connect/close/error/dispatch/unknown/arity/protocol),
  shutdown returns active to zero, snapshot immutability/race tests, benchmark
  dispatch overhead.

## Assumptions
- A shared lightweight metrics collector type will be passed to server (and
  later command/storage components) via config/constructor; nil disables/no-ops.
- Counting all dispatched commands including unknown/arity errors is the chosen
  definition, documented and tested.
- Whether rejected over-limit connections count as accepted/active is
  documented consistently with `connection-limits`; default active only for
  admitted handlers.
- This feature is planned and not yet implemented.
