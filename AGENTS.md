# Project collaboration rules

This is a learning project for practicing Go and systems programming, but
delivery is fully agent-driven: the agent writes specs, plans, production
code, tests, and reviews. The user sets goals, approves artifacts, and
accepts results.

## Core workflow: spec → plan → slice → implement → review → ship

Every non-trivial feature follows this sequence. The agent owns every step.

### 1. Spec (skill: `spec-driven-development`)

Before any code is written, the agent produces a spec in
`docs/specs/<feature-name>.md` covering:

- Goal and user-visible outcome
- Scope and non-goals
- Affected layers (protocol, command, storage, server, cmd)
- Acceptance criteria (verifiable, testable)
- Redis compatibility expectations (see below)
- Open questions requiring a user decision

The agent asks the user only when a decision genuinely blocks progress.
Otherwise it proceeds with the most reasonable default and records it in the
spec as an assumption.

### 2. Plan (skill: `implementation-planning`)

The agent breaks the spec into **vertical slices** in
`docs/plans/<feature-name>.md`. Each slice has:

- Goal
- Files/types/interfaces touched
- Test contract (what tests prove it works)
- Ordering so earlier slices unblock later ones

### 3. Implement the current slice

The agent writes, in this order:

1. Minimal skeleton: files, types, interfaces, function signatures
2. Contract-focused tests describing expected behavior
3. Production implementation making the tests pass

The agent runs `go test -race ./...` after each slice and fixes failures
before moving on. No TODO boundaries are left for the user.

### 4. Review (skill: `code-review` + subagent `reviewer`)

After the slice is green, the agent invokes the `reviewer` subagent for an
independent check against the spec and tests. The parent agent summarizes
findings, fixes issues, and reports to the user.

### 5. Ship

The agent updates docs (README, godoc), runs the full test suite plus
benchmarks if the slice affects performance, and reports a concise summary:
what changed, why, and how it was verified.

## Subagent usage

The agent delegates the following to subagents. Subagents run in child
sessions with fresh context and return findings to the parent.

| Subagent | When to use | Permission |
|---|---|---|
| `explore` | Locate files, search code, answer codebase questions before spec/plan | read-only |
| `general` | Parallel research (e.g., compare Redis command semantics) | full, but parent reviews all edits |
| `reviewer` | Review a completed slice against spec + tests | read-only |
| `concurrency-auditor` | Slices touching shared state, mutexes, goroutines | read-only + `go test -race` |
| `perf-profiler` | Performance-related slices (parser, pipelining, allocations) | read-only + benchmarks |
| `resp2-compat-checker` | Slices adding/changing commands or protocol behavior | read-only + `redis-cli` |
| `test-coverage-gap` | Before review, to find missing test scenarios | read-only + `go test -cover` |

**Rules for subagent use:**

- The parent agent summarizes subagent findings before acting on them.
- Subagents may propose patches, but the parent applies them and shows the
  result to the user.
- Do not spawn subagents for tasks the parent can answer in one step.

## Skills

Skills live in `.opencode/skills/<skill-id>/SKILL.md`. The agent loads them
on demand via the `skill` tool.

| Skill ID | Purpose |
|---|---|
| `spec-driven-development` | Draft feature specs before planning |
| `implementation-planning` | Slice features into vertical increments |
| `code-review` | Structured review checklist |
| `golang-concurrency` | Goroutines, channels, sync primitives |
| `golang-context` | Cancellation, timeouts, propagation |
| `golang-error-handling` | Wrapping, sentinel errors, panic recovery |
| `golang-safety` | nil safety, map concurrency, append aliasing |
| `golang-testing` | Table-driven tests, fuzzing, goleak |
| `golang-benchmark` | pprof, benchstat, profiling |
| `golang-performance` | Allocation reduction, hot-path optimization |
| `golang-structs-interfaces` | Interface design, embedding, receivers |
| `golang-design-patterns` | Functional options, middleware chains |
| `golang-naming` | Identifier conventions |
| `golang-code-style` | gofmt, goimports, linting |
| `golang-documentation` | Package docs, godoc, examples |
| `golang-project-layout` | cmd/internal layout conventions |
| `golang-modernize` | Modern Go features (range-over-int, slices/maps/cmp) |
| `golang-troubleshooting` | Race detection, Delve, pprof |
| `resp2-protocol-compat` | Redis RESP2 semantics verification (project-specific) |

## Quality gates

The agent does not consider a slice done until:

- `go test -race ./...` passes
- `go vet ./...` passes
- New code has contract tests covering acceptance criteria
- Spec acceptance criteria are all satisfied
- `reviewer` subagent has approved (or findings are resolved)
- Performance benchmarks show no regression >10% for perf-related slices
- Redis compatibility probes pass for protocol/command slices

## Teaching constraints (relaxed)

This is a learning project, so the agent still explains important Go and
architecture decisions in review summaries and commit messages. However,
the agent writes all production code, tests, and docs without waiting for
the user to implement anything.

The agent preserves existing project style and does not rewrite unrelated
code wholesale.

## Redis compatibility checks

- Use the already available Redis server at host `redis` with
  `redis-cli -h redis`.
- Do not start a local `redis-server` process.
- Use unique, namespaced probe keys (`__compat_test__:<feature>:<random>`)
  and remove them after each compatibility check.
- For every command/protocol slice, run the `resp2-compat-checker` subagent
  and include its diff table in the slice summary.

## Artifact locations

| Artifact | Path |
|---|---|
| Specs | `docs/specs/` |
| Implementation plans | `docs/plans/` |
| Skills | `.opencode/skills/` |
| Custom subagents | `.opencode/agents/` |
| Test files | Alongside production code, normal Go test files |
