package tui

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"zeepx/agent/evolution"
	"zeepx/config"
)

type doctorCheck struct {
	Name   string
	Status string // "✅" / "⚠️" / "❌"
	Detail string
}

func (m *model) runDoctor() string {
	var checks []doctorCheck

	// 1. Config file
	cfgPath, cfgErr := config.Path()
	if cfgErr != nil {
		checks = append(checks, doctorCheck{"配置文件", "❌", cfgErr.Error()})
	} else {
		if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
			checks = append(checks, doctorCheck{"配置文件", "⚠️", "不存在: " + cfgPath})
		} else {
			checks = append(checks, doctorCheck{"配置文件", "✅", cfgPath})
		}
	}

	// 2. Config parsing
	cfg, err := config.Load()
	if err != nil {
		checks = append(checks, doctorCheck{"配置解析", "❌", err.Error()})
	} else {
		providerCount := len(cfg.Providers)
		if providerCount == 0 {
			checks = append(checks, doctorCheck{"Provider 数量", "⚠️", "无 provider 配置,使用默认 DeepSeek"})
		} else {
			checks = append(checks, doctorCheck{"Provider 数量", "✅", fmt.Sprintf("%d 个", providerCount)})
		}

		// 3. Per-provider API key + connectivity
		for name, entry := range cfg.Providers {
			hasKey := false
			if entry.Flash != nil && entry.Flash.APIKey != "" {
				hasKey = true
			}
			if entry.Pro != nil && entry.Pro.APIKey != "" {
				hasKey = true
			}

			baseURL := ""
			if entry.Flash != nil && entry.Flash.BaseURL != "" {
				baseURL = entry.Flash.BaseURL
			} else if entry.Pro != nil && entry.Pro.BaseURL != "" {
				baseURL = entry.Pro.BaseURL
			}

			if !hasKey {
				checks = append(checks, doctorCheck{name + " API Key", "⚠️", "未设置"})
			} else {
				checks = append(checks, doctorCheck{name + " API Key", "✅", "已设置"})
				// Quick connectivity check
				if baseURL != "" {
					reachable := checkReachable(baseURL)
					if reachable {
						checks = append(checks, doctorCheck{name + " 连通性", "✅", baseURL})
					} else {
						checks = append(checks, doctorCheck{name + " 连通性", "⚠️", "无法连接: " + baseURL})
					}
				}
			}
		}
	}

	// 4. Git
	if _, err := exec.LookPath("git"); err != nil {
		checks = append(checks, doctorCheck{"Git", "⚠️", "未安装,仪表盘 Git 功能不可用"})
	} else {
		ver, _ := exec.Command("git", "--version").Output()
		checks = append(checks, doctorCheck{"Git", "✅", strings.TrimSpace(string(ver))})
	}

	// 5. Session directory
	home, _ := os.UserHomeDir()
	sessionDir := home + "/.zeepx/sessions"
	if _, err := os.Stat(sessionDir); os.IsNotExist(err) {
		if err := os.MkdirAll(sessionDir, 0700); err != nil {
			checks = append(checks, doctorCheck{"会话目录", "❌", sessionDir + " 不可创建: " + err.Error()})
		} else {
			checks = append(checks, doctorCheck{"会话目录", "✅", sessionDir + " (已创建)"})
		}
	} else {
		// Check writable
		testFile := sessionDir + "/.doctor_test"
		if err := os.WriteFile(testFile, []byte("test"), 0600); err != nil {
			checks = append(checks, doctorCheck{"会话目录", "❌", sessionDir + " 不可写: " + err.Error()})
		} else {
			os.Remove(testFile)
			checks = append(checks, doctorCheck{"会话目录", "✅", sessionDir + " (可写)"})
		}
	}

	// 6. Current provider
	checks = append(checks, doctorCheck{"当前 Provider", "✅", m.activeProvider + " (" + m.activeModelRole + ")"})

	// 7. Evolved skills
	evolvedMetas := evolution.ListEvolved(home, m.workspace)
	checks = append(checks, doctorCheck{"进化技能", "✅", fmt.Sprintf("%d 个", len(evolvedMetas))})

	// 8. MCP servers
	mcpStatus := m.mcpMgr.Status()
	connectedCount := 0
	for _, s := range mcpStatus {
		if s.Connected {
			connectedCount++
		}
	}
	checks = append(checks, doctorCheck{"MCP Server", "✅", fmt.Sprintf("%d/%d 已连接", connectedCount, len(mcpStatus))})

	return formatDoctorReport(checks)
}

func checkReachable(baseURL string) bool {
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Head(baseURL + "/v1/models")
	if err != nil {
		// Try just the base
		resp, err = client.Head(baseURL)
		if err != nil {
			return false
		}
	}
	defer resp.Body.Close()
	return resp.StatusCode < 500
}

func formatDoctorReport(checks []doctorCheck) string {
	var sb strings.Builder
	sb.WriteString("## /doctor 诊断报告\n\n")
	sb.WriteString("| 检查项 | 状态 | 详情 |\n")
	sb.WriteString("|--------|------|------|\n")
	for _, c := range checks {
		sb.WriteString(fmt.Sprintf("| %s | %s | %s |\n", c.Name, c.Status, c.Detail))
	}
	return sb.String()
}
