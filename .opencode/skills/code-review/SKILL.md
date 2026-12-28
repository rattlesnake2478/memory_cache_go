markdown
---
name: code-review
description: Review a completed slice against its spec and test contract. Use after implementation is green, before marking the slice done.
---

# Code Review

Review a completed slice independently. Return verified findings, not edits.
The reviewer does not modify production code.

## When to use

- A slice has been implemented and `go test -race ./...` passes
- The slice needs verification against its spec and test contract
- Before invoking the `reviewer` subagent for an independent check

## When not to use

- The slice is not yet green (tests failing)
- The user asks for debugging help (use troubleshooting workflow instead)
- The user asks for refactoring or optimization (separate request)

## Review dimensions

Evaluate the slice across these dimensions, in priority order:

### 1. Correctness

- Does the implementation satisfy the spec acceptance criteria?
- Do the tests actually verify the behavior, or do they pass trivially?
- Are edge cases handled: empty keys, binary data, expired TTL, repeated arguments?
- Are there race conditions, off-by-one errors, or state inconsistencies?
- Does `go test -race` pass without warnings?

### 2. Spec adherence

- Is every acceptance criterion from `docs/specs/<feature>.md` met?
- Is anything implemented that is explicitly out of scope (non-goals)?
- Are assumptions recorded in the spec still valid?

### 3. Go idioms and safety

- Error handling: wrapped with `%w`, checked with `errors.Is/As`?
- Nil safety: are pointer dereferences guarded?
- Map access: protected by the same mutex (read → RLock, write → Lock)?
- Lock discipline: no lock held during network I/O?
- Goroutine lifecycle: started, stopped, no leak on error paths?

### 4. Redis compatibility (if applicable)

- Does the command behavior match `redis-cli -h redis`?
- RESP2 wire format: bulk strings, integers, arrays, nil, errors?
- Special cases: TTL returns -1/-2, EXISTS counts repeated args, SET clears TTL?

### 5. Test quality

- Are tests table-driven where appropriate?
- Are edge cases covered, not just happy paths?
- Do tests use `t.Helper()` where needed?
- Is there a fuzz test for parser/matcher changes?

## Severity levels

| Level | Meaning | Action |
|---|---|---|
| **Critical** | Security vulnerability, data loss, broken functionality | Block merge |
| **Required** | Missing test, wrong abstraction, poor error handling | Fix before done |
| **Optional** | Simpler design, useful refactor | Consider |
| **Nit** | Formatting, naming preference | Author may ignore |

## Output format

```markdown
## Review: [slice name]

**Verdict:** APPROVE / REQUEST CHANGES

### Critical
- [file:line] Description and recommended fix

### Required
- [file:line] Description and recommended fix

### Optional
- [file:line] Description

### Nits
- [file:line] Description

### What's done well
- [Positive observation]

### Verification
- Tests reviewed: yes/no — observations
- Race detector: pass/fail
- Spec criteria met: yes/no — which ones
```

## Rules

 - Review the tests first — they reveal intent and coverage
 - Read the spec before reviewing code
 - Every Critical and Required finding includes a specific fix recommendation
 - Do not approve with Critical issues
 - If uncertain, say so and suggest investigation rather than guessing
 - Do not rewrite the user's code wholesale — point to the problem, explain why it matters

## Escalation

If the review finds issues that require deeper analysis:

 - Concurrency concerns → invoke concurrency-auditor subagent
 - Performance regression → invoke perf-profiler subagent
 - Protocol compatibility → invoke resp2-compat-checker subagent
 - Coverage gaps → invoke test-coverage-gap subagent
