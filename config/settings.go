package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// ProjectSettings 是 <workspace>/.zeepx/settings.json 的反序列化目标。
type ProjectSettings struct {
	DefaultMode     string         `json:"default_mode,omitempty"`     // "auto" | "plan" | "review"
	DefaultProvider string         `json:"default_provider,omitempty"` // provider name
	Tools           *ToolsSettings `json:"tools,omitempty"`
	Model           *ModelSettings `json:"model,omitempty"`
}

// ToolsSettings 控制工具的允许/禁止列表。
type ToolsSettings struct {
	Deny  []string `json:"deny,omitempty"`
	Allow []string `json:"allow,omitempty"`
}

// ModelSettings 覆盖 flash/pro 模型选择。
type ModelSettings struct {
	Flash string `json:"flash,omitempty"`
	Pro   string `json:"pro,omitempty"`
}

// LoadProjectSettings 从 workspace 根目录读取 .zeepx/settings.json。
// 文件不存在时返回 nil, nil。
func LoadProjectSettings(workspace string) (*ProjectSettings, error) {
	path := filepath.Join(workspace, ".zeepx", "settings.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var s ProjectSettings
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// MergeMode 将 project 的 default_mode 与现有 mode 合并。
// 项目设置优先于全局默认。
func (s *ProjectSettings) MergeMode(current string) string {
	if s != nil && s.DefaultMode != "" {
		return s.DefaultMode
	}
	return current
}

// MergeProvider 将 project 的 default_provider 与现有 provider 合并。
// 项目设置优先于全局。
func (s *ProjectSettings) MergeProvider(current string) string {
	if s != nil && s.DefaultProvider != "" {
		return s.DefaultProvider
	}
	return current
}

// IsToolDenied 检查工具是否被项目设置禁止。
// allow 列表优先于 deny(显式允许覆盖禁止)。
func (s *ProjectSettings) IsToolDenied(toolName string) bool {
	if s == nil || s.Tools == nil {
		return false
	}
	for _, d := range s.Tools.Deny {
		if d == toolName {
			// Check if explicitly allowed (allow takes precedence)
			for _, a := range s.Tools.Allow {
				if a == toolName {
					return false
				}
			}
			return true
		}
	}
	return false
}
