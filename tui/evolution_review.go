package tui

import (
	"zeepx/agent/evolution"
	"fmt"
	"os"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
)

func (m *model) openEvolveReview() {
	home, _ := os.UserHomeDir()
	var err error
	m.evolveDrafts, err = evolution.ListDrafts(home, m.workspace)
	if err != nil {
		m.evolveDrafts = nil
	}
	_ = evolution.ExpireDrafts(home, m.workspace, 7*24*time.Hour)
	m.evolveReviewIdx = 0
	m.evolveViewDraft = nil
	m.showEvolveReview = true
	m.input.Blur()
}

func (m *model) closeEvolveReview() {
	m.showEvolveReview = false
	m.evolveViewDraft = nil
	m.input.Focus()
}

func (m *model) approveEvolveDraft() {
	if len(m.evolveDrafts) == 0 {
		return
	}
	meta := m.evolveDrafts[m.evolveReviewIdx]
	d, err := evolution.LoadDraft(meta.Path)
	if err != nil {
		return
	}
	home, _ := os.UserHomeDir()
	if err := evolution.PromoteDraft(home, m.workspace, d, meta.Path); err != nil {
		m.appendChat("System", "批准失败: "+err.Error())
	} else {
		m.appendChat("System", fmt.Sprintf(T("evolve.approved"), d.Name, d.Scope))
	}
	m.evolveDrafts, _ = evolution.ListDrafts(home, m.workspace)
	if m.evolveReviewIdx >= len(m.evolveDrafts) && len(m.evolveDrafts) > 0 {
		m.evolveReviewIdx = len(m.evolveDrafts) - 1
	}
	if len(m.evolveDrafts) == 0 {
		m.evolveReviewIdx = 0
	}
}

func (m *model) rejectEvolveDraft() {
	if len(m.evolveDrafts) == 0 {
		return
	}
	home, _ := os.UserHomeDir()
	meta := m.evolveDrafts[m.evolveReviewIdx]
	if err := evolution.RejectDraft(home, m.workspace, meta); err != nil {
		m.appendChat("System", "拒绝失败: "+err.Error())
	} else {
		m.appendChat("System", fmt.Sprintf(T("evolve.rejected"), meta.Name))
	}
	m.evolveDrafts, _ = evolution.ListDrafts(home, m.workspace)
	if m.evolveReviewIdx >= len(m.evolveDrafts) && len(m.evolveDrafts) > 0 {
		m.evolveReviewIdx = len(m.evolveDrafts) - 1
	}
	if len(m.evolveDrafts) == 0 {
		m.evolveReviewIdx = 0
	}
}

func (m model) evolveReviewBlock() string {
	if !m.showEvolveReview {
		return ""
	}
	title := lipgloss.NewStyle().Bold(true).Foreground(highlightColor).Render("进化审核 / Evolution Review")
	dim := lipgloss.NewStyle().Foreground(dimColor)
	count := len(m.evolveDrafts)

	var parts []string
	parts = append(parts, title, "", dim.Render(fmt.Sprintf("(%d pending)", count)), "")

	if m.evolveViewDraft != nil {
		d := m.evolveViewDraft
		parts = append(parts, lipgloss.NewStyle().Bold(true).Render(d.Name))
		parts = append(parts, dim.Render(fmt.Sprintf("scope: %s  tags: %s", d.Scope, strings.Join(d.Tags, ", "))))
		parts = append(parts, "")
		parts = append(parts, d.Body)
		parts = append(parts, "", dim.Render("Esc 返回列表  a 批准  d 拒绝"))
	} else if count == 0 {
		parts = append(parts, T("evolve.no_drafts"))
		parts = append(parts, "", dim.Render("q 退出"))
	} else {
		for i, d := range m.evolveDrafts {
			cursor := "  "
			if i == m.evolveReviewIdx {
				cursor = "> "
			}
			age := time.Since(d.CreatedAt).Round(time.Minute).String()
			parts = append(parts, fmt.Sprintf("%s%-32s %-7s %s", cursor, d.Name, d.Scope, age))
		}
		parts = append(parts, "", dim.Render(T("evolve.view_hint")))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, parts...)
	modalWidth := 62
	if maxW := m.width - 4; modalWidth > maxW {
		modalWidth = maxW
	}
	if modalWidth < 20 {
		modalWidth = 20
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(highlightColor).
		Padding(1, 2).
		Width(modalWidth).
		Render(content)
}
