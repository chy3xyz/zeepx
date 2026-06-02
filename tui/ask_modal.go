package tui

import (
	"zeepx/agent"
	"fmt"

	"charm.land/lipgloss/v2"
)

// renderAskModal 渲染 AskUserQuestion 工具的交互模态框。
func (m model) renderAskModal(msg agent.AskUserMsg) string {
	title := lipgloss.NewStyle().Bold(true).Foreground(highlightColor).Render("Questions")
	dim := lipgloss.NewStyle().Foreground(dimColor)
	selStyle := lipgloss.NewStyle().Foreground(highlightColor).Bold(true)

	var parts []string
	parts = append(parts, title, "")

	for qi, q := range msg.Questions {
		parts = append(parts, selStyle.Render(fmt.Sprintf("Q%d: %s", qi+1, q.Question)))
		parts = append(parts, dim.Render(fmt.Sprintf("  [%s]", q.Header)))

		if q.MultiSelect {
			parts = append(parts, dim.Render("  (multi-select, Space to toggle, Enter to confirm)"))
		}

		for oi, opt := range q.Options {
			cursor := "  "
			if m.askSelected[qi] != nil && m.askSelected[qi][oi] {
				cursor = "  " + checkMark + " "
			} else {
				cursor = "  " + radioEmpty + " "
			}
			if qi == m.askQuestionIdx && oi == m.askOptionIdx {
				if m.askSelected[qi] != nil && m.askSelected[qi][oi] {
					cursor = "> " + checkMark + " "
				} else {
					cursor = "> " + radioEmpty + " "
				}
			}
			label := opt.Label
			if opt.Description != "" {
				label += " — " + dim.Render(opt.Description)
			}
			parts = append(parts, cursor+label)
		}
		parts = append(parts, "")
	}

	parts = append(parts, dim.Render("arrows  Space  Enter submit  Esc cancel"))

	content := lipgloss.JoinVertical(lipgloss.Left, parts...)
	modalWidth := 60
	if maxW := m.width - 4; modalWidth > maxW {
		modalWidth = maxW
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(highlightColor).
		Padding(1, 2).
		Width(modalWidth).
		Render(content)
}

const (
	checkMark  = "✓" // ✓
	radioEmpty = "○" // ○
)
