package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"zeepx/agent"
)

var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "target": true,
	".codegraph": true, "dist": true, "build": true, "__pycache__": true,
}

const initPrompt = `You are analyzing a codebase to write a CLAUDE.md project context file.

Below is a snapshot of the project structure, key configuration, and important files.

Write a concise CLAUDE.md covering:
1. **Build/Test/Run commands** — exact commands to build, test, lint, run
2. **Architecture overview** — key packages/directories and their roles
3. **Code patterns** — conventions, naming, error handling, common libraries
4. **Key constraints** — gotchas, security rules, compatibility requirements

Format: use markdown with ## headers. Keep it under 500 lines. Write ONLY the CLAUDE.md content, no preamble.

Project snapshot:
%s`

type initResultMsg struct {
	ok   bool
	text string
}

func (m *model) runInitAsync() tea.Cmd {
	workspace := m.workspace
	m.appendChat("System", T("init.analyzing"))

	_, entry := m.pm.Resolve("flash")
	if entry.APIKey == "" || entry.Model == "" {
		m.appendChat("System", T("init.no_api_key"))
		return nil
	}

	snapshot := buildProjectSnapshot(workspace)
	prompt := fmt.Sprintf(initPrompt, snapshot)
	apiKey := entry.APIKey
	baseURL := entry.BaseURL
	model := entry.Model

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		result, err := agent.CallOnce(ctx, apiKey, baseURL, model,
			[]agent.ChatMessage{{Role: "user", Content: prompt}}, 8192)
		if err != nil {
			return initResultMsg{ok: false, text: fmt.Sprintf(T("init.failed"), err.Error())}
		}

		path := filepath.Join(workspace, "CLAUDE.md")
		if werr := os.WriteFile(path, []byte(result), 0600); werr != nil {
			return initResultMsg{ok: false, text: fmt.Sprintf(T("init.write_failed"), werr.Error())}
		}

		return initResultMsg{ok: true, text: fmt.Sprintf(T("init.done"), path, len(result))}
	}
}

func buildProjectSnapshot(workspace string) string {
	var sb strings.Builder

	// Directory tree (2 levels)
	sb.WriteString("## Directory Structure\n```\n")
	filepath.Walk(workspace, func(path string, info os.FileInfo, err error) error {
		if err != nil || !info.IsDir() {
			return nil
		}
		base := filepath.Base(path)
		skipDirs := map[string]bool{
			".git": true, "node_modules": true, "vendor": true, "target": true,
			".codegraph": true, "dist": true, "build": true, "__pycache__": true,
		}
		if skipDirs[base] {
			return filepath.SkipDir
		}
		// Skip hidden dirs except .github, .deepx, .vscode
		if strings.HasPrefix(base, ".") && base != ".github" && base != ".deepx" && base != ".vscode" {
			return filepath.SkipDir
		}
		rel, _ := filepath.Rel(workspace, path)
		if rel == "." {
			return nil
		}
		depth := strings.Count(rel, string(os.PathSeparator))
		if depth > 1 { // 0-indexed so >1 means deeper than 2 levels
			return nil
		}
		prefix := strings.Repeat("  ", depth)
		sb.WriteString(prefix + filepath.Base(path) + "/\n")
		return nil
	})
	// Files (2 levels)
	filepath.Walk(workspace, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip files/dirs we can't read
		}
		if info.IsDir() {
			base := filepath.Base(path)
			if skipDirs[base] {
				return filepath.SkipDir
			}
			if strings.HasPrefix(base, ".") && base != ".github" && base != ".deepx" && base != ".vscode" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(workspace, path)
		depth := strings.Count(rel, string(os.PathSeparator))
		if depth > 2 {
			return nil
		}
		prefix := strings.Repeat("  ", depth)
		sb.WriteString(prefix + filepath.Base(path))
		if info.Size() > 0 {
			sb.WriteString(fmt.Sprintf("  (%d bytes)", info.Size()))
		}
		sb.WriteString("\n")
		return nil
	})
	sb.WriteString("```\n\n")

	// Config files content (trim to 2KB each)
	configFiles := findConfigFiles(workspace)
	for _, cf := range configFiles {
		data, err := os.ReadFile(cf)
		if err != nil {
			continue
		}
		content := string(data)
		if len(content) > 2048 {
			content = content[:2048] + "\n... (truncated)"
		}
		rel, _ := filepath.Rel(workspace, cf)
		sb.WriteString(fmt.Sprintf("## %s\n```\n%s\n```\n\n", rel, content))
	}

	// Existing CLAUDE.md / AGENTS.md etc. if present
	for _, name := range []string{"CLAUDE.md", "AGENTS.md", "GEMINI.md", ".cursorrules", "COPILOT.md"} {
		path := filepath.Join(workspace, name)
		data, err := os.ReadFile(path)
		if err == nil {
			content := string(data)
			if len([]rune(content)) > 2048 {
				runes := []rune(content)
				content = string(runes[:2048]) + "\n... (truncated)"
			}
			sb.WriteString(fmt.Sprintf("## Existing %s\n```\n%s\n```\n\n", name, content))
		}
	}

	return sb.String()
}

func findConfigFiles(root string) []string {
	patterns := []string{
		"go.mod", "go.sum",
		"package.json", "tsconfig.json", "vite.config.*", "next.config.*",
		"Cargo.toml", "Cargo.lock",
		"CMakeLists.txt", "Makefile", "Makefile.*",
		"pyproject.toml", "requirements.txt", "setup.py",
		"Gemfile", "Rakefile",
		"build.gradle*", "pom.xml",
		"Dockerfile", "docker-compose*.yml",
		".github/workflows/*.yml",
		"*.sln", "*.csproj",
		"build.zig", "build.zig.zon",
	}
	var found []string
	for _, pat := range patterns {
		matches, _ := filepath.Glob(filepath.Join(root, pat))
		found = append(found, matches...)
	}
	sort.Strings(found)
	return found
}
