---
name: safe-refactoring
description: Use when restructuring, renaming, extracting, or improving code without changing external behavior
---

# Safe Refactoring

## The Rule

**Refactoring changes structure, not behavior.** If tests fail after refactoring, you changed behavior.

## Process

1. **Ensure tests exist** for the code you're touching. If not, write characterization tests first.
2. **Make one change at a time.** Extract method, THEN rename, THEN reorder params. Small commits.
3. **Run tests after each change.** If anything breaks, the last change is the culprit.
4. **Commit working state.** Each successful step is a checkpoint.

## Patterns

### Extract Method
- Find a coherent block of code with a single purpose
- Move to new method, replace original with call
- Name the method after WHAT it does, not HOW

### Rename
- Use IDE/editor refactoring tools when available
- Search for ALL references before renaming (grep, LSP)
- Update comments/docs that reference the old name

### Remove Dead Code
- Check git blame first: is this REALLY unused?
- Search codebase for references
- Delete confidently — git history preserves it

## Anti-Patterns

- "While I'm here" — scope creep during refactoring
- Refactoring + adding features in the same commit
- Not running tests between changes
- "The tests were already failing" — fix tests first or the refactoring is unverifiable

## Commit Messages

Format: `refactor: <what changed> — <why>`

Example: `refactor: extract AuthMiddleware from router.go — reduces file from 800 to 400 lines`
