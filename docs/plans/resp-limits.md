# Implementation Plan: RESP2 Size and Depth Limits

## Slice 1: Configurable reader limits and depth tracking
**Goal:** Add a `Limits`/options mechanism to `resp2.Reader` and enforce max
array nesting depth plus line/string length limits during parsing.
**Files:** [MODIFY] `internal/protocol/resp2/reader.go` — limit config/defaults,
depth parameter in `ReadValue`/`readArray`, line length checks in `readLine`,
bulk/array limit checks before allocation; [CREATE]
`internal/protocol/resp2/limits_test.go` — boundary and configuration tests.
**Test contract:** Tests assert exact-limit success, one-over-limit errors,
depth boundary, negative sentinels, no large allocation before rejection, and
invalid limit configuration behavior.
**Status:** PLANNED (not yet implemented)

## Slice 2: Server and binary wiring
**Goal:** Pass configured/default limits to per-connection readers and preserve
protocol-error connection behavior; optionally expose flags/config.
**Files:** [MODIFY] `internal/server/server.go` — config fields/defaults passed
to `resp2.NewReader`; [MODIFY] `internal/server/server_test.go` — tests that
over-limit frames close only that connection and log path works; [MODIFY]
`cmd/memory-cache/main.go` and flags if exposed.
**Test contract:** TCP tests send nested/oversized frames and observe parser
rejection/connection close; a second connection still serves commands.
**Status:** PLANNED (not yet implemented)

## Slice 3: Fuzz and benchmark validation
**Goal:** Ensure fuzz harness respects/allows limits and add benchmarks proving
limit checks do not regress normal parsing.
**Files:** [MODIFY] `internal/protocol/resp2/reader_fuzz_test.go` — fuzz with
bounded/default limits and no panic; [MODIFY]
`internal/protocol/resp2/bench_test.go` — benchmark normal frames with checks.
**Test contract:** `FuzzReadValue` passes; benchmarks show no >10% regression
for normal RESP2 frames; allocation counts unchanged for fast paths.
**Status:** PLANNED (not yet implemented)

## Dependencies
- Existing RESP2 parser/server plans.
- `server-timeouts`/`connection-limits` are separate protections but share
  server config conventions.

## Verification
- `go test -race ./...` and `go vet ./...`.
- `go test -fuzz=FuzzReadValue -fuzztime=30s ./internal/protocol/resp2`.
- Server wire test proves connection isolation after limit errors.
- Benchmarks compared with benchstat against baseline; no >10% regression.
- Shared Redis probes for normal RESP2 commands remain compatible.
