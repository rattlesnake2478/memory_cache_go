---
name: implementation-planning
description: Break an approved spec into vertical, independently verifiable implementation slices. Use after a spec is confirmed and before any code is written.
---

# Implementation Planning

Turn an approved spec into an executable, dependency-aware slice plan.
Planning produces a plan, not code. Implementation follows separate authorization.

## When to use

- A spec has been written and confirmed in `docs/specs/<feature>.md`
- The feature spans multiple files, layers, or concerns
- Work needs to be ordered so earlier slices unblock later ones

## When not to use

- The spec is still under discussion or not confirmed
- The change is a single-file, single-function fix with no cross-layer impact
- A plan already exists and is current

## Workflow

### 1. Read the approved spec

Read `docs/specs/<feature>.md`. Extract:
- Goal and acceptance criteria
- Affected layers (protocol, command, storage, server, cmd)
- Constraints and non-goals
- Redis compatibility expectations

Do not re-open decisions already made in the spec unless new evidence contradicts them.

### 2. Inventory the full set of changes

List every file or component that needs to be:

- **Created** — new files
- **Modified** — existing files with changes
- **Deleted** — files to remove (flag for explicit approval)

Format: `[CREATE/MODIFY/DELETE] path/to/file — reason`

For `memory_cache_go`, typical layers:
- `internal/protocol/resp2` — RESP parsing/serialization
- `internal/command` — command registry/handlers
- `internal/storage` — Engine interface
- `internal/storage/mapengine` — mapengine implementation
- `internal/server` — TCP dispatch
- `cmd/memory-cache` — flags, wiring

### 3. Identify dependencies between changes

For each change, ask:
- Does this depend on another change being done first?
- Does this break anything that must be fixed in the same slice?
- Can this slice be verified independently?

Record hard dependencies (blockers) vs soft dependencies (preferences).

### 4. Order slices to minimize risk

Principles:
- **Interfaces before implementations** — define `Engine` interface changes before implementing them
- **Tests alongside implementation** — each slice includes its test contract
- **Lower-risk changes first** — build confidence before touching shared state
- **Vertical slices over horizontal layers** — each slice delivers an end-to-end capability

Anti-patterns to avoid:
- Giant refactors in a single slice
- Changing public interfaces while callers are also being changed
- Deleting things before replacement is confirmed working

### 5. Define each slice

For each slice, write:

```markdown
## Slice N: [Descriptive name]

**Goal:** One sentence — what this slice delivers.

**Files:** [list of files affected, with CREATE/MODIFY/DELETE]

**Dependencies:** [which earlier slices must be done first]

**Test contract:** [what tests prove this slice works]

**Acceptance criteria:** [verifiable checks from the spec]

**Reversibility:** Low / Medium / High risk

**Approval required:** Yes / No — flag destructive or breaking changes
```

### 6. Verify coverage against the spec

Trace every acceptance criterion from the spec to at least one slice.
Confirm nothing is missed and nothing extra is included.

### 7. Deliver the plan

Write the plan to docs/plans/<feature>.md.

Report:

 - The first executable slice
 - Any unresolved decisions or risks
 - Any slice that requires explicit approval (deletion, breaking change)

Stop. Do not begin implementation until separately authorized.

Outputs


| Artifact | Path |
|---|---|
| Implementation plan |	docs/plans/<feature>.md
| Change inventory |	Embedded in the plan
| Dependency graph | Embedded in the plan (ordered list suffices)

## Quality gates

Before delivering the plan:

 - Every spec acceptance criterion maps to a slice
 - Every slice has a test contract
 - Dependencies are ordered correctly
 - Destructive/breaking slices are flagged
 - First executable slice is identified
