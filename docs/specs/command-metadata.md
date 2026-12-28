# Spec: Command Metadata

## Goal
Centralize per-command metadata (arity, read/write flags, allowed options) in
the command registry so handlers do not duplicate validation and future server,
persistence, and metrics features can inspect command capabilities.

## Scope
- Command descriptor metadata for every registered command:
  - canonical command name;
  - arity constraints (exact count or minimum count) expressed over arguments
    excluding the command name, with a standard way to produce the existing
    command-specific arity error;
  - read/write classification (read-only, write, or admin/internal as needed);
  - allowed option/token set for commands with options (for example SET and
    GETEX), exposed as metadata without changing handler semantics.
- Registry stores metadata alongside handlers and exposes lookup/introspection
  for registered commands, case-insensitively.
- Dispatch may use metadata to perform arity validation before invoking a
  handler, while preserving each command's exact existing error message and
  behavior (including variable-arity commands such as DEL/EXISTS and MSET's
  even-argument rule, which may need a custom validator).
- Unknown commands still return `ERR unknown command '<original>'`.
- All existing and newly planned commands can be registered with metadata
  without changing wire responses.

## Non-goals
- ACL/authentication, per-user command permissions, or Redis `COMMAND`
  introspection command.
- Transactions, locking strategies per command flag, or cluster routing.
- Moving option parsing out of handlers beyond declaring option metadata.
- Changing existing command error wording or arity semantics.
- Dynamic plugin command registration.

## Affected layers
- `internal/command` — metadata types, registry table/registration API,
  arity validation helpers, dispatch integration.
- `internal/command` handlers — handlers remain responsible for domain logic;
  arity checks may be replaced by metadata-driven validation where exact errors
  are preserved.
- `internal/server` — no protocol change; dispatch behavior unchanged.
- Future features (`set-options`, `getdel-getex-commands`, observability,
  persistence) consume read/write and option metadata.

## Behavior contract
- Every handler registered by `command.New` has a metadata entry containing at
  least name, arity rule, flags, and option names (empty when none).
- Arity metadata distinguishes:
  - exact argument count (for example GET, SET, TTL);
  - minimum argument count (for example DEL, EXISTS);
  - custom validation where a simple count is insufficient (for example MSET
    requires at least two args and an even count).
- When metadata validation rejects a call, the returned RESP error is exactly
  `ERR wrong number of arguments for '<lowercase-command>' command` as today.
- Metadata lookup is case-insensitive; command names stored canonically
  uppercase; dispatch unknown-command behavior/message is preserved.
- Read/write flags are descriptive metadata: existing commands are classified
  consistently (`GET`/`EXISTS`/`TTL`/`KEYS` read-only; mutating commands write).
- Option metadata lists accepted option names in canonical form and is
  available for validation/documentation without executing handlers.
- Adding a command without metadata is prevented or fails tests, ensuring the
  registry table stays complete.
- Dispatch overhead remains within the project's no-regression benchmark gate.

## Redis compatibility
No wire-visible change is intended. Arity errors and unknown-command errors
remain identical to current server behavior and shared Redis probes for
implemented commands (`GET`, `SET`, `DEL`, `EXISTS`, `EXPIRE`, `PERSIST`,
`TTL`, `KEYS`). Future command metadata must mirror Redis command names and
arity rules; `COMMAND`/`COMMAND INFO` output itself is out of scope and is not
required to match Redis.

## Acceptance criteria
- Registry exposes metadata for every registered command; tests fail if a
  handler lacks metadata.
- Metadata-driven arity validation produces byte-identical RESP errors to
  current handlers for all existing wrong-arity tests.
- Read/write and option metadata accurately reflects commands, including
  variable-arity and custom-validation commands.
- Unknown command behavior and case-insensitive dispatch remain unchanged.
- All existing command/server tests and benchmarks pass; no >10% dispatch
  regression.
- `go test -race ./...` and `go vet ./...` pass.

## Tests
- Existing baseline: `internal/command/registry_test.go`
  (`TestUnknownCommand`, `TestCommandCaseInsensitive`, command arity tests),
  `internal/command/exists_persist_test.go`, `ttl_test.go`, `keys_test.go`,
  `internal/command/bench_test.go` dispatch benchmarks, and
  `internal/server/server_test.go` error wire tests.
- Planned new tests: metadata table completeness/classification test; arity
  validator unit tests for exact/minimum/custom rules; parity tests comparing
  metadata errors with existing handlers; case-insensitive metadata lookup;
  dispatch allocation/benchmark comparison.

## Assumptions
- Metadata can be introduced incrementally: existing handlers may keep local
  validation until migrated, but the registry metadata table must be complete
  and validated in tests.
- Arity constraints are expressed on `args` (excluding command name), matching
  the current `Handler` contract.
- Option metadata is declarative; parsing/validation remains in handlers unless
  later extracted without changing behavior.
- This feature is planned and not yet implemented.
