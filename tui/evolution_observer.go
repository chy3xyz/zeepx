package tui

import (
	"time"
	"context"
	"zeepx/agent"
	"zeepx/agent/evolution"
	"os"
	"strings"
)

// observeAndEvolve is called after StreamDoneMsg to decide whether to auto-crystallize.
func (m *model) observeAndEvolve() {
	if m.evolveTurnSnap.UserTask == "" {
		return
	}
	if !m.crystallizer.ShouldAutoCrystallize(m.turnToolCalls) {
		return
	}
	go m.runCrystallization()
}

// runCrystallization runs LLM extraction + dedup + draft save asynchronously.
func (m *model) runCrystallization() {
	_, entry := m.pm.Resolve("flash")
	if entry.APIKey == "" || entry.Model == "" {
		return
	}

	prompt := evolution.BuildExtractionPrompt(m.evolveTurnSnap)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	result, err := agent.CallOnce(ctx,
		entry.APIKey, entry.BaseURL, entry.Model,
		[]agent.ChatMessage{{Role: "user", Content: prompt}},
		4096,
	)
	if err != nil {
		return // silent failure — evolution is best-effort
	}

	d, err := evolution.ParseExtractionResult(result)
	if err != nil || d == nil {
		return
	}

	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return
	}
	workspace := m.workspace

	existingDrafts, _ := evolution.ListDrafts(home, workspace)
	if _, merged := evolution.ShouldMerge(d, existingDrafts); merged {
		return
	}

	existing := evolution.ListEvolved(home, workspace)
	if _, merged := evolution.ShouldMerge(d, existing); merged {
		return
	}

	_ = evolution.SaveDraft(home, workspace, d)
}

// lastUserTask returns the last user message content from history.
func (m *model) lastUserTask() string {
	for i := len(m.history) - 1; i >= 0; i-- {
		if m.history[i].Role == "user" {
			return m.history[i].Content
		}
	}
	return ""
}

// collectToolCallSummaries extracts tool call name + status from this turn's history.
func (m *model) collectToolCallSummaries() []string {
	var summaries []string
	start := len(m.history) - 1
	for start >= 0 && m.history[start].Role != "user" {
		start--
	}
	for i := start + 1; i < len(m.history); i++ {
		msg := m.history[i]
		if msg.Role == "assistant" && len(msg.ToolCalls) > 0 {
			for _, tc := range msg.ToolCalls {
				summaries = append(summaries, tc.Function.Name+" (pending)")
			}
		}
		if msg.Role == "tool" {
			for j := len(summaries) - 1; j >= 0; j-- {
				if strings.HasSuffix(summaries[j], " (pending)") {
					summaries[j] = strings.TrimSuffix(summaries[j], " (pending)") + " ✓"
					break
				}
			}
		}
	}
	return summaries
}
