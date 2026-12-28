# Spec: Metrics Exposure via INFO Command

## Goal
Expose collected server/storage metrics to clients through an `INFO` command
that returns a Redis-inspired text bulk string containing the metric values.

## Scope
- Add `INFO` command (case-insensitive dispatch) returning a RESP bulk string
  with newline-separated, sectioned metric text:
  - sections for connections/commands (`connected_clients`,
    `total_commands_processed` and related collected totals), stats
    (`keyspace_hits`, `keyspace_misses`, `expired_keys`, `evicted_keys`),
    memory (`used_memory` from accounting), keyspace (`db0:keys=<live count>`),
    and latency histogram summary (count/sum/percentile or bucket lines);
  - fields with zero/unavailable values are included with zero or omitted
    consistently and documented (prefer include numeric zeros for stable
    format).
- Choose `INFO` command approach (rather than separate HTTP endpoint) as the
  `Plan.md` "INFO or endpoint" option; exact arity: `INFO` with no arguments
  returns all sections; optional section argument may be supported or rejected
  as documented—if not implemented, wrong arity returns
  `ERR wrong number of arguments for 'info' command`.
- Handler reads a consistent snapshot from metrics collector/engine provider,
  formats into deterministic bulk string ending with `\r\n` line convention
  (section headers `# Section`, `key:value` lines) and returns `resp2.BulkString`.
- No mutation of metrics or storage; read-only metadata command classification
  via command metadata.
- Ensure response works over TCP, `redis-cli`, and with metrics disabled
  (returns documented zero/default fields without panic).
- Field names align with Redis `INFO` conventions where analogous
  (`connected_clients`, `total_commands_processed`, `keyspace_hits`,
  `keyspace_misses`, `expired_keys`, `evicted_keys`, `used_memory`,
  `db0:keys=...`), with custom fields for latency histogram clearly named.

## Non-goals
- Full Redis `INFO` compatibility: all Redis sections/fields, versions,
  replication, CPU, commandstats, cluster, persistence status, config values.
- Separate HTTP metrics endpoint, Prometheus text format, JSON API, or
  authentication/authorization.
- `CONFIG`/`CONFIG SET`, runtime metric reset, or changing metric collection
  features (other plans provide values).
- Altering command stats or adding per-command breakdown beyond collected
  histogram.
- Metrics persistence across restart.

## Affected layers
- `internal/command` — `handleInfo` handler, registry registration, argument
  validation, formatting; read access to metrics snapshot and/or storage size
  provider.
- `internal/metrics` — no new collectors required beyond exposing snapshot
  structs/formatters if helpful.
- `internal/storage` — read-only live count/memory usage access via existing/
  planned methods; safe concurrent snapshot.
- `internal/server` — dispatch/wire tests only; maybe metrics provider wiring in
  command registry construction.
- `cmd/memory-cache` — wire metrics collector/engine provider into command
  registry.

## Behavior contract
- `INFO` with no args returns RESP bulk string (non-nil) containing deterministic
  section order, `#` headers, `key:value` lines, trailing newline; exact field
  layout pinned by tests.
- Response includes values matching snapshots of:
  - active connections and total processed commands;
  - keyspace hit/miss counters;
  - expired/evicted key counters;
  - cache size key count and used memory bytes;
  - latency histogram count/sum and computed percentiles (or bucket counts)
    formatted with stable numeric units documented (e.g., nanoseconds or
    microseconds).
- When metrics are nil/disabled, INFO still succeeds with zeros/empty values
  documented; never panics.
- Formatting reads a snapshot safely under concurrent traffic; INFO itself is
  counted as a processed command (per metrics definition), though the command's
  own count may appear before/after increment consistently documented and
  tested.
- Wrong arity returns exact arity error without touching metrics; command
  dispatch is case-insensitive; response serialized as RESP bulk string.
- Read-only behavior: querying INFO repeated with idle server (aside from
  command counter) does not change storage data or other metrics.

## Redis compatibility
Probed/known Redis `INFO` returns a bulk string of `# Section` headers and
`key:value` lines; this implementation follows that shape for analogous fields
and operates through standard `redis-cli`. It intentionally does not implement
full Redis INFO sections/fields, and `redis-benchmark`'s `CONFIG` warning
remains expected. Shared Redis probes for existing commands remain unchanged;
command arity error style matches other commands.

## Acceptance criteria
- Handler unit tests with stub metrics/storage assert exact formatted output for
  representative values, zero/disabled metrics, all collected metric fields, and
  wrong arity error.
- Integration/wire test runs commands (GET hit/miss, SET/DEL, TTL expiry,
  connections) then `INFO` over TCP and verifies returned bulk string contains
  expected updated values.
- Concurrent traffic + INFO snapshot is race-free and does not corrupt output.
- INFO dispatch is case-insensitive; command metadata marks it read-only.
- Existing tests/benchmarks pass; no >10% regression; `go test -race ./...` and
  `go vet ./...` pass.

## Tests
- Existing baseline: command stub patterns (`internal/command/*_test.go`),
  server wire helpers/tests, metrics collector tests from other plans.
- Planned new tests: exact INFO formatting unit tests (sections/fields/order/
  zero values/nil metrics/latency formatting), wrong arity, case-insensitivity,
  stub metrics snapshot forwarding; server wire test after command sequences
  asserting updated counters; concurrent INFO stress/race; metadata read-only
  classification test; Redis comparison notes for format shape.

## Assumptions
- `INFO` command (no separate HTTP endpoint) is chosen as permitted by Plan.md.
- No-argument form is the initial contract; optional Redis `INFO section`
  support is deferred unless needed, and documented in non-goals/behavior.
- Exact latency histogram line format/unit and pseudo-fields are design choices
  pinned by tests; field names for standard metrics mirror Redis where possible.
- Metrics are process-local and reset on restart; command registry receives a
  metrics snapshot provider / storage size provider during wiring.
- This feature is planned and not yet implemented.
