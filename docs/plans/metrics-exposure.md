# Implementation Plan: Metrics Exposure via INFO Command

## Slice 1: Metrics snapshot formatting layer
**Goal:** Build deterministic formatter from metrics/storage snapshot values to
sectioned INFO text with stable field order and numeric formats, handling nil/
zero metrics.
**Files:** [CREATE] `internal/command/info_format.go` or
`internal/metrics/format.go` — section/field rendering; [CREATE]
`internal/command/info_format_test.go` or metrics formatter tests — exact
layout/zero/disabled/latency formatting tests.
**Test contract:** Representative snapshots render exact expected multi-line
bulk text ending newline; nil/zero inputs produce documented zeros; percentiles/
counts formatting stable.
**Status:** PLANNED (not yet implemented)

## Slice 2: INFO command handler and registry wiring
**Goal:** Implement `INFO` arity check/case-insensitive dispatch returning RESP
bulk string from snapshot providers; register command metadata as read-only.
**Files:** [MODIFY] `internal/command/registry.go` — register INFO; [MODIFY]
`internal/command/handlers.go` — handler; [MODIFY] `internal/command` tests —
stub provider forwarding/arity/case tests; [MODIFY]
`cmd/memory-cache/main.go` — wire metrics collector/engine providers into
registry construction.
**Test contract:** Handler returns exact bulk string; wrong arity exact error;
case-insensitive; nil metrics safe; metadata marks read-only; no mutation.
**Status:** PLANNED (not yet implemented)

## Slice 3: Wire/integration tests and concurrency verification
**Goal:** Verify INFO over TCP reflects command/connection/cache/expiry/histogram
metrics after activity and is race-free under concurrent traffic.
**Files:** [MODIFY] `internal/server/server_test.go` — wire INFO test asserting
updated counters/fields; [CREATE/MODIFY] concurrent INFO stress test; optional
benchmark of INFO formatting/snapshot.
**Test contract:** TCP bulk response contains expected values after scripted
commands; concurrent clients + INFO passes `-race`; no >10% dispatch regression;
vet clean.
**Status:** PLANNED (not yet implemented)

## Dependencies
- `connection-command-metrics`, `hit-miss-metrics`,
  `expiration-eviction-metrics`, `cache-size-metrics`, `latency-histogram`.
- `command-metadata` read-only flag (optional but desired).
- `memory-accounting`/live count storage providers.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Formatter/handler unit tests and TCP integration test.
- Concurrent INFO/metrics activity race stress.
- `redis-cli -h redis` probes reference INFO bulk-string shape; project server
  verified with `redis-cli` against `INFO`.
- Shared Redis existing command behavior unchanged.
