# Implementation Plan: Operation Log (Append-Only File)

## Slice 1: Framed mutation record format and codec
**Goal:** Define versioned append-only record format for canonical Put/Delete/
TTL mutations with length+checksum framing and robust decode errors.
**Files:** [CREATE] `internal/persistence/aof.go` — record types, encode/decode,
framing/checksum, partial-tail detection; [CREATE]
`internal/persistence/aof_test.go` — round-trip all record types/binary/TTL,
truncation/corruption/fuzz tests.
**Test contract:** All record variants round-trip exactly; malformed/truncated/
huge-length/checksum failures return errors without panic/OOM; binary keys/
values preserved.
**Status:** PLANNED (not yet implemented)

## Slice 2: Storage mutation hook and append writer
**Goal:** Produce canonical mutation records from storage/command mutations and
append them safely with serialized concurrent writers and flush hook.
**Files:** [MODIFY] `internal/storage`/`mapengine` — canonical mutation event/
hook or logger callback integrated with mutations and expiration absolute
deadlines; [CREATE] `internal/persistence/aof_writer.go` — append/flush/sync
hook, mutex, failure handling; [CREATE] tests for writer append failure,
concurrent appends and ordering.
**Test contract:** Mutations produce expected canonical records; concurrent
append/mutation stress yields parseable log whose replay matches final state;
append failure follows documented policy without corrupting existing records;
race detector clean.
**Status:** PLANNED (not yet implemented)

## Slice 3: Replay application and snapshot+tail integration
**Goal:** Replay log records into empty or snapshot-loaded storage with
injected clock and correct expiry; integrate with snapshot loader in recovery
flow.
**Files:** [CREATE] `internal/persistence/aof_reader.go` — record iteration/
replay application; [MODIFY] `internal/storage`/mapengine — apply canonical
record API preserving values/TTL/binary; [CREATE] tests with fake clock for
state equivalence and expired keys; integration test snapshot+tail replay.
**Test contract:** Replay sequence matches direct operation results and TTLs;
truncated tail policy tested; snapshot+log reconstruction works; race clean.
**Status:** PLANNED (not yet implemented)

## Dependencies
- `snapshot-persistence` format/replay conventions and storage import API.
- `injectable-clock` for absolute TTL logging/replay.
- `fsync-strategies` for flush policy and `startup-recovery` for boot flow.
- `sharded-storage`/batch-write features need mutation hook coverage.

## Verification
- `go test -race ./...` and `go vet ./...`.
- Codec fuzz test and corrupt-input tests.
- Replay equivalence tests with fake clock and binary data.
- Concurrent writer stress and append failure tests.
- Benchmarks append and replay throughput.
- Shared Redis command probes unchanged when persistence off; failure policy
  tests documented.
