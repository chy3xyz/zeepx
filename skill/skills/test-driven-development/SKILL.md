---
name: test-driven-development
description: Use when implementing any feature or bugfix, before writing implementation code — write failing test first, then minimal code to pass
---

# Test-Driven Development

## The Rule

**RED → GREEN → REFACTOR.** Write a failing test before ANY implementation code.

## Process

1. **RED**: Write the smallest test that proves the feature is missing or bug exists. Run it — it MUST fail.
2. **GREEN**: Write the MINIMAL code to make the test pass. No more, no less. Run it — it MUST pass.
3. **REFACTOR**: Clean up the code while tests stay green. Extract helpers, improve names, remove duplication.

## Anti-Patterns

- "This is too simple to need a test" — Every bug was once "too simple to need a test"
- Writing implementation first then tests — Tests that pass immediately prove nothing
- Testing implementation details — Test behavior, not internals
- Mocking everything — Prefer real dependencies unless they're slow/external

## For Go

- Use `go test ./package/ -v -run TestName` for targeted runs
- Table-driven tests for multiple cases
- Use `t.TempDir()` for filesystem tests, `t.Setenv()` for env vars
- Race detector: `go test -race ./...`

## Red Flags

- Test passes on first run → you're testing existing behavior, not new feature
- Test depends on order → tests must be independent
- Test touches network/filesystem without cleanup → use TempDir
