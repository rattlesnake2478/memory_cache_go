# Implementation Plan: Allocation-Free Integer Parsing

## Slice 1: ParseInt64 with exact errors
**Goal:** Parse signed base-10 int64 directly from `[]byte` with at most one
leading sign, safe overflow detection, exact `MinInt64`/`MaxInt64` support, and
sentinel errors (`ErrEmpty`, `ErrInvalidSyntax`, `ErrOverflow`).
**Files:** [CREATE] `internal/intparse/intparse.go` — constants, errors,
`ParseInt64`; [CREATE] `internal/intparse/intparse_test.go` —
`TestParseInt64` table.
**Test contract:** `TestParseInt64` covers zero, positives/negatives, `+`,
leading zeros, negative zero, min/max int64, empty, lone signs, whitespace,
letters, double sign, and overflow both directions.
**Status:** DONE (already implemented)

## Slice 2: ParseInt32 range wrapper
**Goal:** Parse int32 via `ParseInt64` and reject values outside
`[-2147483648, 2147483647]` with `ErrOverflow`.
**Files:** [MODIFY] `internal/intparse/intparse.go` — `ParseInt32`, int32
limits; [MODIFY] `internal/intparse/intparse_test.go` — `TestParseInt32` table
including int32 boundaries, int32 overflow, int64 overflow, invalid/empty.
**Test contract:** `TestParseInt32` passes with exact sentinel errors via
`errors.Is`.
**Status:** DONE (already implemented)

## Slice 3: Allocation, fuzz, and benchmark guarantees
**Goal:** Prove zero allocations for success paths and canonical round-trip
property under fuzzing; measure parse cost.
**Files:** [MODIFY] `internal/intparse/intparse_test.go` —
`TestParseIntNoAlloc`, `TestParseInt32NoAlloc`, `FuzzParseInt64`,
`BenchmarkParseInt64`.
**Test contract:** `TestParseIntNoAlloc`/`TestParseInt32NoAlloc` assert zero
allocs/op for `"3600"`/`"-3600"`; `FuzzParseInt64` verifies successful parse
round-trips through `strconv.FormatInt`; `BenchmarkParseInt64` runs with
`-benchmem`.
**Status:** DONE (already implemented)

## Slice 4: Integration into RESP2 and EXPIRE
**Goal:** Replace ad-hoc integer parsing in RESP2 reader and EXPIRE command
with `intparse` so both benefit from shared allocation-free parser.
**Files:** [MODIFY] `internal/protocol/resp2/reader.go` — `readInt` calls
`intparse.ParseInt64`; [MODIFY]
`internal/protocol/resp2/reader_test.go` — sign/header coverage;
[MODIFY] `internal/command/handlers.go` — `handleExpire` calls
`intparse.ParseInt32` and maps error; [MODIFY]
`internal/command/registry_test.go` — `TestExpireInvalidInteger`,
`TestExpireIntegerSyntaxAndRange`, `TestExpireOverflow`.
**Test contract:** RESP reader tests, `FuzzReadValue`, and EXPIRE validation
tests pass; no callers perform `strconv.Atoi` on byte args.
**Status:** DONE (already implemented)

## Dependencies
- Slice 2 depends on Slice 1.
- Slice 3 depends on Slices 1–2.
- Slice 4 depends on Slices 1–2 and is consumed by `resp2-protocol` and
  `command-expire` plans.

## Verification
- `go test -race ./...` passes.
- `go vet ./...` passes.
- `TestParseIntNoAlloc`, `TestParseInt32NoAlloc` report 0 allocs.
- `go test -run=^$ -bench=BenchmarkParseInt64 -benchmem ./internal/intparse`
  runs benchmark.
- Shared Redis probes revealed command-level EXPIRE differences caused by
  `ParseInt32` (rejects `+10`, rejects >int32 range) documented in
  `command-expire.md`.
