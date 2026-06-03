package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"zeepx/agent"
)

// sessionStats 累积整场会话的统计数据。
type sessionStats struct {
	TotalTurns         int
	TotalToolCalls     int
	TotalPromptTokens  int64
	TotalCompletionTokens int64
	TotalCacheHitTokens  int64
	TotalCacheMissTokens int64
	FlashUses          int
	ProUses            int
	ProviderSwitches   int
	StartTime          time.Time

	// Per-tool call counts
	ToolCounts map[string]int
}

// statsMessage 构建 /stats 命令的输出:会话统计 markdown 表格。
func (m *model) statsMessage() string {
	s := m.stats
	if s.TotalTurns == 0 {
		return T("stats.empty")
	}

	var sb strings.Builder
	sb.WriteString("## " + T("stats.title") + "\n\n")

	// Session overview
	elapsed := time.Since(s.StartTime).Round(time.Second)
	sb.WriteString("| " + T("stats.metric") + " | " + T("stats.value") + " |\n")
	sb.WriteString("|------|------|\n")
	sb.WriteString(fmt.Sprintf("| %s | %s |\n", T("stats.duration"), elapsed))
	sb.WriteString(fmt.Sprintf("| %s | %d |\n", T("stats.turns"), s.TotalTurns))
	sb.WriteString(fmt.Sprintf("| %s | %d (%.1f/轮) |\n", T("stats.tool_calls"), s.TotalToolCalls,
		avgPerTurn(s.TotalToolCalls, s.TotalTurns)))
	sb.WriteString(fmt.Sprintf("| %s | %d |\n", T("stats.flash_uses"), s.FlashUses))
	sb.WriteString(fmt.Sprintf("| %s | %d |\n", T("stats.pro_uses"), s.ProUses))
	sb.WriteString(fmt.Sprintf("| %s | %d |\n", T("stats.provider_switches"), s.ProviderSwitches))
	sb.WriteString("\n")

	// Token usage
	totalTokens := s.TotalPromptTokens + s.TotalCompletionTokens
	sb.WriteString("| " + T("stats.token_type") + " | " + T("stats.count") + " |\n")
	sb.WriteString("|-----------|------|\n")
	sb.WriteString(fmt.Sprintf("| %s | %s |\n", T("stats.total_tokens"), formatNum(totalTokens)))
	sb.WriteString(fmt.Sprintf("| %s | %s |\n", T("stats.prompt_tokens"), formatNum(s.TotalPromptTokens)))
	sb.WriteString(fmt.Sprintf("| %s | %s |\n", T("stats.completion_tokens"), formatNum(s.TotalCompletionTokens)))
	sb.WriteString(fmt.Sprintf("| %s | %s |\n", T("stats.cache_hit"), formatNum(s.TotalCacheHitTokens)))
	sb.WriteString(fmt.Sprintf("| %s | %s |\n", T("stats.cache_miss"), formatNum(s.TotalCacheMissTokens)))

	// Cache hit rate
	if s.TotalCacheHitTokens+s.TotalCacheMissTokens > 0 {
		hitRate := float64(s.TotalCacheHitTokens) / float64(s.TotalCacheHitTokens+s.TotalCacheMissTokens) * 100
		sb.WriteString(fmt.Sprintf("| **%s** | **%.1f%%** |\n", T("stats.cache_hit_rate"), hitRate))
	}
	sb.WriteString("\n")

	// Tool frequency
	if len(s.ToolCounts) > 0 {
		sb.WriteString("| " + T("stats.tool") + " | " + T("stats.calls") + " |\n")
		sb.WriteString("|------|---------|\n")
		type tc struct {
			name  string
			count int
		}
		var sorted []tc
		for name, count := range s.ToolCounts {
			sorted = append(sorted, tc{name, count})
		}
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].count > sorted[j].count })
		for _, t := range sorted {
			sb.WriteString(fmt.Sprintf("| %s | %d |\n", t.name, t.count))
		}
	}

	return sb.String()
}

func avgPerTurn(total, turns int) float64 {
	if turns == 0 {
		return 0
	}
	return float64(total) / float64(turns)
}

// recordTurnStats 在 StreamDoneMsg 到达时累积当前轮次的统计数据。
func (m *model) recordTurnStats(toolCalls int, usage *agent.UsageInfo, role string) {
	m.stats.TotalTurns++
	m.stats.TotalToolCalls += toolCalls
	if usage != nil {
		m.stats.TotalPromptTokens += int64(usage.PromptTokens)
		m.stats.TotalCompletionTokens += int64(usage.CompletionTokens)
		m.stats.TotalCacheHitTokens += int64(usage.PromptCacheHitTokens)
		m.stats.TotalCacheMissTokens += int64(usage.PromptCacheMissTokens)
	}
	if role == "flash" {
		m.stats.FlashUses++
	} else if role == "pro" {
		m.stats.ProUses++
	}
}
