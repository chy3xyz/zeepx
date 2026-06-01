package evolution

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// SessionSnapshot is the input to crystallization.
type SessionSnapshot struct {
	UserTask       string   // recent user message (truncated to 500 chars)
	AssistantReply string   // final assistant reply (truncated to 1000 chars)
	ToolCalls      []string // tool call name + status summaries
}

// Crystallizer extracts reusable skills from session snapshots.
type Crystallizer struct {
	mu         sync.Mutex
	lastAutoAt time.Time
}

// NewCrystallizer creates a crystallizer.
func NewCrystallizer() *Crystallizer {
	return &Crystallizer{}
}

// ShouldAutoCrystallize checks if auto-trigger conditions are met.
func (c *Crystallizer) ShouldAutoCrystallize(toolCallCount int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if toolCallCount < 2 {
		return false
	}
	if time.Since(c.lastAutoAt) < time.Hour {
		return false
	}
	c.lastAutoAt = time.Now()
	return true
}

// ForceCrystallize forces crystallization regardless of rate limit (for /evolve).
func (c *Crystallizer) ForceCrystallize() {
	c.mu.Lock()
	c.lastAutoAt = time.Time{} // reset
	c.mu.Unlock()
}

// BuildExtractionPrompt builds the flash model prompt for pattern extraction.
func BuildExtractionPrompt(snap SessionSnapshot) string {
	toolLines := strings.Join(snap.ToolCalls, "\n")
	return fmt.Sprintf(`Analyze the following agent execution record and extract reusable patterns. If no valuable pattern is found, reply with exactly "NO_PATTERN".

User task: %s

Tool call sequence:
%s

Final output summary:
%s

If a reusable pattern exists, output in this format (must be valid YAML frontmatter + markdown body):

---
name: <kebab-case-short-name>
description: <one-line description>
scope: global|project
tags: [tag1, tag2]
---

# <Title>
<Complete SOP steps>

## Notes / Gotchas
<pitfalls, constraints, lessons learned>
`,
		truncate(snap.UserTask, 500),
		toolLines,
		truncate(snap.AssistantReply, 1000))
}

// ParseExtractionResult parses LLM output into a Draft.
// Returns nil, nil for NO_PATTERN.
func ParseExtractionResult(raw string) (*Draft, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "NO_PATTERN" {
		return nil, nil
	}
	if !strings.HasPrefix(raw, "---") {
		return nil, fmt.Errorf("extraction result missing frontmatter")
	}
	// Split: "---\n<fm>\n---\n<body>"
	parts := strings.SplitN(raw, "---\n", 3)
	if len(parts) < 3 {
		return nil, fmt.Errorf("invalid SKILL.md format")
	}
	fm := parts[1]
	body := strings.TrimSpace(parts[2])

	var fmParsed DraftFrontmatter
	if err := yaml.Unmarshal([]byte(fm), &fmParsed); err != nil {
		return nil, fmt.Errorf("parse frontmatter: %w", err)
	}
	return &Draft{
		DraftFrontmatter: fmParsed,
		Body:             body,
	}, nil
}

// dedupSimilarity computes word-bag overlap ratio for dedup.
func dedupSimilarity(d1, d2 *Draft) float64 {
	words1 := strings.Fields(strings.ToLower(d1.Name + " " + strings.Join(d1.Tags, " ")))
	words2 := strings.Fields(strings.ToLower(d2.Name + " " + strings.Join(d2.Tags, " ")))
	if len(words1) == 0 || len(words2) == 0 {
		return 0.0
	}
	set := make(map[string]int)
	for _, w := range words1 {
		set[w]++
	}
	overlap := 0
	for _, w := range words2 {
		if set[w] > 0 {
			overlap++
			set[w]--
		}
	}
	total := len(words1) + len(words2) - overlap
	if total == 0 {
		return 0
	}
	return float64(overlap) / float64(total)
}

// ShouldMerge checks if new draft is highly similar to any existing one.
func ShouldMerge(newDraft *Draft, existing []DraftMeta) (*DraftMeta, bool) {
	for i := range existing {
		existingDraft := &Draft{
			DraftFrontmatter: DraftFrontmatter{
				Name: existing[i].Name,
				Tags: existing[i].Tags,
			},
		}
		if dedupSimilarity(newDraft, existingDraft) >= 0.8 {
			return &existing[i], true
		}
	}
	return nil, false
}

func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
