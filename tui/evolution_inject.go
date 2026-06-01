package tui

import (
	"zeepx/agent/evolution"
	"os"
	"sort"
	"strings"
)

// buildEvolvedCatalog builds L1 catalog string from all evolved skills.
func (m *model) buildEvolvedCatalog() string {
	home, _ := os.UserHomeDir()
	metas := evolution.ListEvolved(home, m.workspace)
	if len(metas) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("\n# 进化技能 (自动生成)\n")
	for _, meta := range metas {
		tags := strings.Join(meta.Tags, ", ")
		sb.WriteString("- ")
		sb.WriteString(meta.Name)
		sb.WriteString(" (")
		sb.WriteString(meta.Scope)
		sb.WriteString(")")
		if tags != "" {
			sb.WriteString(" [")
			sb.WriteString(tags)
			sb.WriteString("]")
		}
		sb.WriteString(": ")
		sb.WriteString(meta.Description)
		sb.WriteString("\n")
	}
	return sb.String()
}

// matchEvolvedSkills scores and selects up to 3 matching evolved skills for L2 injection.
func (m *model) matchEvolvedSkills(userInput string) []evolution.EvolvedSkillMatch {
	home, _ := os.UserHomeDir()
	metas := evolution.ListEvolved(home, m.workspace)
	if len(metas) == 0 {
		return nil
	}

	type scoredMeta struct {
		meta  evolution.DraftMeta
		score int
	}
	var scored []scoredMeta

	lower := strings.ToLower(userInput)
	for _, meta := range metas {
		s := 0
		for _, tag := range meta.Tags {
			if strings.Contains(lower, strings.ToLower(tag)) {
				s += 3
			}
		}
		for _, word := range strings.Fields(meta.Description) {
			if len(word) > 3 && strings.Contains(lower, strings.ToLower(word)) {
				s++
			}
		}
		if strings.Contains(lower, strings.ToLower(meta.Name)) {
			s += 2
		}
		if s > 0 {
			scored = append(scored, scoredMeta{meta, s})
		}
	}

	sort.Slice(scored, func(i, j int) bool { return scored[i].score > scored[j].score })

	var out []evolution.EvolvedSkillMatch
	for i := 0; i < len(scored) && i < 3; i++ {
		d, err := evolution.LoadDraft(scored[i].meta.Path)
		if err != nil {
			continue
		}
		out = append(out, evolution.EvolvedSkillMatch{
			Name:  d.Name,
			Body:  d.Body,
			Score: scored[i].score,
		})
	}
	return out
}

// injectMatchedSkills appends matched skill bodies to the system prompt.
func injectMatchedSkills(base string, matches []evolution.EvolvedSkillMatch) string {
	if len(matches) == 0 {
		return base
	}
	var sb strings.Builder
	sb.WriteString(base)
	sb.WriteString("\n\n# 相关技能 (自动匹配)\n")
	for _, m := range matches {
		sb.WriteString("## ")
		sb.WriteString(m.Name)
		sb.WriteString("\n")
		sb.WriteString(m.Body)
		sb.WriteString("\n\n")
	}
	return sb.String()
}
