---
name: Spec Driven Development
description: Generate a feature spec before any code is written. Use when starting a new feature or when requirements are ambiguous.
---

# Spec-Driven Development

Write a structured specification before writing any code.

## When to use
- Starting a new feature in memory_cache_go
- Requirements are ambiguous or touch multiple layers

## Spec structure

Write to `docs/specs/<feature-name>.md`:

### Goal
One sentence: what we're building and why.

### Scope
Specific behaviors that are IN.

### Non-goals
What is explicitly OUT. This prevents scope creep.

### Affected layers
List which layers are touched:
- `internal/protocol/resp2` — RESP parsing/serialization
- `internal/command` — command registry/handlers
- `internal/storage` — Engine interface
- `internal/storage/mapengine` — mapengine implementation
- `internal/server` — TCP dispatch

### Acceptance criteria
Verifiable checks, not vibes. Each criterion should be testable.

### Redis compatibility
For each command/behavior, note what `redis-cli -h redis` returns.

### Open questions
Anything blocking that needs a human decision.
