---
name: systematic-debugging
description: Use when encountering any bug, test failure, or unexpected behavior, before proposing fixes
---

# Systematic Debugging

## The Rule

**Diagnose before you treat.** Never fix symptoms — find root causes.

## Process

1. **Reproduce**: Can you trigger the bug reliably? What's the minimal reproduction?
2. **Isolate**: Narrow the failure to the smallest possible scope. Binary search through code with logging/bisect.
3. **Understand**: Read the ACTUAL error message fully. What does it say, not what you assume?
4. **Hypothesize**: Form a specific theory about the root cause. "X happens because Y at line Z."
5. **Test hypothesis**: Add a targeted log/assertion to prove or disprove. ONE hypothesis at a time.
6. **Fix the root cause**: Not the symptom. If the fix is "add nil check," ask WHY it was nil.

## Anti-Patterns

- Guessing fixes without evidence
- Adding random nil checks / try-catch to silence errors
- Changing multiple things at once ("shotgun debugging")
- "It works now" without understanding why
- Googling the error message without reading it first

## Tools

- **git bisect**: Find which commit introduced the bug
- **printf/logging**: Strategic, focused logging (not "log everything")
- **binary search**: Comment out half the code, does it still fail?
- **read the code**: Actually read the failing code path, don't guess
