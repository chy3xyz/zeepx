package tui

import (
	"zeepx/agent"
	"zeepx/config"
	"fmt"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
)

var providerNames = []string{"deepseek", "anthropic", "xiaomi-mimo", "kimi", "minimax"}

func (m *model) openProviderModal() {
	m.showProviderModal = true
	m.providerStep = 0
	m.providerSelectIdx = 0
	m.providerApiKeyErr = ""
	m.providerApiKeyInput.SetValue("")
	m.providerApiKeyInput.Focus()
	m.input.Blur()
}

func (m *model) closeProviderModal() {
	m.showProviderModal = false
	m.providerApiKeyInput.Blur()
	m.input.Focus()
}

func (m *model) handleProviderKey(msg string) bool {
	if !m.showProviderModal {
		return false
	}
	switch m.providerStep {
	case 0:
		switch msg {
		case "up", "k":
			if m.providerSelectIdx > 0 {
				m.providerSelectIdx--
			}
		case "down", "j":
			if m.providerSelectIdx < len(providerNames)-1 {
				m.providerSelectIdx++
			}
		case "enter":
			m.providerStep = 1
			m.providerApiKeyErr = ""
			m.providerApiKeyInput.SetValue("")
		case "esc", "ctrl+c":
			m.closeProviderModal()
		}
	case 1:
		switch msg {
		case "enter":
			m.submitProviderApiKey()
		case "esc":
			m.providerStep = 0
			m.providerApiKeyErr = ""
		case "ctrl+c":
			m.closeProviderModal()
		}
	}
	return true
}

func (m *model) submitProviderApiKey() {
	key := strings.TrimSpace(m.providerApiKeyInput.Value())
	if key == "" {
		m.providerApiKeyErr = "API key 不能为空"
		return
	}
	name := providerNames[m.providerSelectIdx]

	cfg, err := config.Load()
	if err != nil {
		cfg = &config.Config{Providers: make(map[string]*config.ProviderEntry)}
	}
	// Load 可能成功但 Providers map 为 nil(旧格式 config 只有 flash/pro)
	if cfg.Providers == nil {
		cfg.Providers = make(map[string]*config.ProviderEntry)
	}

	// 总是用 defaults 覆盖 model/baseURL,防止旧错误 model 名残留。
	// 已存在的 entry 只保留 quota / pricing / cache_ttl 等用户可能改过的字段。
	defaults := providerDefaults(name)
	if existing, ok := cfg.Providers[name]; ok {
		// 保留已有的非模型字段(如用户改过的 quota)
		defaults.Quota = existing.Quota
		defaults.Pricing = existing.Pricing
		if existing.CacheTTL != "" {
			defaults.CacheTTL = existing.CacheTTL
		}
	}
	cfg.Providers[name] = defaults
	// 填 api key 到 flash 和 pro
	if defaults.Flash != nil {
		defaults.Flash.APIKey = key
	}
	if defaults.Pro != nil {
		defaults.Pro.APIKey = key
	}

	if err := config.Save(cfg); err != nil {
		m.providerApiKeyErr = "保存失败: " + err.Error()
		return
	}

	// 重新加载并更新 ProviderManager,并切到刚配置的 provider
	loaded, err := config.Load()
	if err == nil {
		m.pm = agent.NewProviderManager(loaded)
		m.pm.SwitchTo(name)
		m.activeProvider = name
		_, currentEntry := m.pm.Resolve("flash")
		m.activeModelRole = "flash"
		m.activeModelID = currentEntry.Model
	}

	path, _ := config.Path()
	m.appendChat("System", fmt.Sprintf("%s API key 已保存到 %s (%s)", name, path, m.activeProvider))
	m.closeProviderModal()
}

func providerDefaults(name string) *config.ProviderEntry {
	home, _ := os.UserHomeDir()
	_ = home
	switch name {
	case "deepseek":
		return &config.ProviderEntry{
			Priority: 1,
			Flash:    &config.ModelEntry{BaseURL: "https://api.deepseek.com", Model: "deepseek-v4-flash"},
			Pro:      &config.ModelEntry{BaseURL: "https://api.deepseek.com", Model: "deepseek-v4-pro"},
			CacheTTL: "1h",
		}
	case "anthropic":
		return &config.ProviderEntry{
			Priority: 2,
			Protocol: "anthropic",
			Flash:    &config.ModelEntry{Protocol: "anthropic", BaseURL: "https://api.anthropic.com", Model: "claude-sonnet-4-6"},
			Pro:      &config.ModelEntry{Protocol: "anthropic", BaseURL: "https://api.anthropic.com", Model: "claude-opus-4-7"},
			CacheTTL: "5m",
		}
	case "xiaomi-mimo":
		return &config.ProviderEntry{
			Priority: 2,
			Flash:    &config.ModelEntry{BaseURL: "https://token-plan-cn.xiaomimimo.com/v1", Model: "mimo-v2.5"},
			Pro:      &config.ModelEntry{BaseURL: "https://token-plan-cn.xiaomimimo.com/v1", Model: "mimo-v2.5-pro"},
			CacheTTL: "30m",
		}
	case "kimi":
		return &config.ProviderEntry{
			Priority: 3,
			Flash:    &config.ModelEntry{BaseURL: "https://api.kimi.com/coding/v1", Model: "kimi-for-coding"},
			Pro:      &config.ModelEntry{BaseURL: "https://api.kimi.com/coding/v1", Model: "kimi-k2.6"},
		}
	case "minimax":
		return &config.ProviderEntry{
			Priority: 4,
			Flash:    &config.ModelEntry{BaseURL: "https://api.minimaxi.com/v1", Model: "MiniMax-M2.7-highspeed"},
			Pro:      &config.ModelEntry{BaseURL: "https://api.minimaxi.com/v1", Model: "MiniMax-M2.7"},
		}
	}
	return &config.ProviderEntry{Priority: 99}
}

func (m model) providerModalBlock() string {
	title := lipgloss.NewStyle().Bold(true).Foreground(highlightColor).Render("配置 Provider")
	hint := lipgloss.NewStyle().Foreground(subtleColor).Render("选择 provider 并填入 API key")
	dim := lipgloss.NewStyle().Foreground(dimColor)

	parts := []string{title, "", hint, ""}

	if m.providerStep == 0 {
		parts = append(parts, dim.Render("Provider:"))
		for i, name := range providerNames {
			cursor := "  "
			if i == m.providerSelectIdx {
				cursor = "> "
			}
			parts = append(parts, cursor+name)
		}
	} else {
		name := providerNames[m.providerSelectIdx]
		parts = append(parts, dim.Render("Provider: "+name))
		parts = append(parts, dim.Render("API Key:"))
		parts = append(parts, "  "+m.providerApiKeyInput.View())
		if m.providerApiKeyErr != "" {
			parts = append(parts, lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render("✗ "+m.providerApiKeyErr))
		}
	}

	parts = append(parts, "", dim.Render("Enter 确认 · Esc 返回 · Ctrl+C 关闭"))

	content := lipgloss.JoinVertical(lipgloss.Left, parts...)
	modalWidth := 56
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
