# Skill Self-Evolution System

**Status:** draft
**Date:** 2026-05-29
**Reference:** GenericAgent (github.com/lsdefine/GenericAgent) core ideas

## Overview

Agent learns from each session. Successful execution paths crystallize into reusable Skills, automatically injected into future conversations. Scope: full capability evolution (A+B+C), hybrid trigger (auto-capture + manual review), layered storage (global + project).

## Architecture

Three new packages, modifications to two existing:

```
new:
  agent/evolution/observer.go     — session observer, captures completion signal
  agent/evolution/crystallizer.go — LLM-driven pattern extractor
  agent/evolution/draft.go        — draft skill lifecycle (validate, save, promote, archive)

modified:
  agent/llm.go   — inject observer hook after StreamDoneMsg
  tui/model.go   — /evolve-review command + modal, /evolve manual trigger
```

Data flow:

```
StreamDoneMsg → Observer captures → (auto) Crystallizer analyzes →
writes to draft/ → user /evolve-review → approve → skills/evolved/ →
next session auto-injects into system prompt
```

## Storage Layout

```
~/.deepx/evolution/drafts/       ← pending review
~/.deepx/evolution/archive/       ← processed (approved/ rejected/ expired)
~/.deepx/skills/evolved/          ← global approved skills
<ws>/.deepx/skills/evolved/       ← project approved skills
```

Each skill is a SKILL.md file with YAML frontmatter (compatible with existing `skill.Loader`).

## Crystallizer

### Trigger

- Auto: `StreamDoneMsg` arrives AND current turn had ≥2 tool calls. Rate-limited to once per hour.
- Manual: `/evolve` command, no rate limit.

### Extraction Prompt

Uses flash model (low cost). Input:

- Current turn user message + final assistant output
- Tool call summary (name + result status, not full args — prevents token explosion)

Output: YAML frontmatter + markdown body (valid SKILL.md format):

```yaml
---
name: zig-module-init
description: Initialize new ZigShop module with model/persistence/service/api/routes
scope: project
tags: [zig, module, scaffold]
---

# ZigShop Module Init SOP
1. Create directory structure under src/modules/<name>/
2. Implement module.zig lifecycle...
...

## Gotchas
- sqlx queries must use parameterized form, never string concatenation
```

### Dedup

Before writing draft, keyword-match candidate title + tags against existing skills. Similarity >80% → merge (update body, keep existing name). Write to `drafts/<skill-name>.md`.

## Draft Lifecycle

```
draft created → user reviews → approved → skills/evolved/, archive/approved/
                              → rejected → archive/rejected/
                              → 7 days no action → archive/expired/
```

Rejected drafts kept in archive to prevent duplicate generation of already-rejected patterns.

## /evolve-review Modal

Command opens modal listing all drafts:

```
┌─── Evolution Review (3 pending) ──────────────────────┐
│                                                        │
│  > zig-module-init            project  2 hours ago      │
│    go-goroutine-pattern        global   5 hours ago      │
│    xiaomi-api-constraints       global   1 day ago        │
│                                                        │
│  ────────────────────────────────────────────────────── │
│  Enter view  a approve  d reject  q quit               │
└────────────────────────────────────────────────────────┘
```

- `↑/↓/j/k` navigate, `Enter` expand full draft body (markdown rendered)
- `a` approves: writes to `skills/evolved/`, moves draft to `archive/approved/`
- `d` rejects: moves to `archive/rejected/`
- `q/Esc` exits
- Auto-expire: drafts >7 days old → `archive/expired/`

## Recall & Injection

### Two-Level Injection

| Level | Content | Timing | Cost |
|-------|---------|--------|------|
| L1 catalog | All evolved skill names + descriptions + tags | Every turn system prompt | ~50 tokens/skill |
| L2 full body | Matched skill bodies | Per user message keyword hit | ~200-2000 tokens/skill |

### L2 Matching (Composite Score)

1. Word overlap: user message ↔ skill description (zero token)
2. Tag exact match: user message ↔ skill tags (zero token)
3. Tool pattern: recent tool calls match skill's historical tool usage (zero token)
4. Total score ≥ threshold → inject. Multi-match: top 3 by score, prevents prompt bloat.

### Injection Position

System prompt tail, after session summary, before tool list:

```
# 会话摘要
...

# 相关技能 (自动匹配)
## zig-module-init
<full body>

## xiaomi-api-constraints
<full body>

# 可用工具
...
```

### Cache Compatibility

Skill injection changes → `PrefixSnapshotMsg` differs → prompt cache naturally invalidates and rebuilds. Keyword matching is deterministic: same input → same skills chosen → no cache thrashing from injection jitter.

## Implementation Phases

### Phase 1: Foundation
- `agent/evolution/` package scaffolding
- Draft file I/O (validate, save, list, promote, archive)
- Observer hook in `agent/llm.go` after `StreamDoneMsg`

### Phase 2: Crystallization
- LLM extraction prompt + flash model call
- Dedup logic (keyword overlap check)
- Rate limiting (1/hr auto)

### Phase 3: Review UI
- `/evolve` manual trigger command
- `/evolve-review` modal in TUI
- Approve/reject/expand flows

### Phase 4: Recall Injection
- L1 catalog injection into `BuildSystemPrompt`
- L2 keyword matching engine
- Score-based selection + injection

## Risks & Mitigations

| Risk | Mitigation |
|------|-----------|
| LLM generates bad/misleading skill | Human review gate (`/evolve-review`); rejected drafts stay archived |
| Token cost of extraction | Flash model (cheap), rate-limited to 1/hr, only on 2+ tool rounds |
| Skill accumulation causes prompt bloat | L2 cap at 3 skills; L1 cap at 20 skills (oldest by last-used evicted) |
| Draft spam from trivial sessions | 2+ tool call threshold; hour cooldown |
| Cross-project skill pollution | Scope field (`global` vs `project`); L2 matching respects scope |
