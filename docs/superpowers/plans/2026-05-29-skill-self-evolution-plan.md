# Skill Self-Evolution Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Agent learns from sessions — successful execution paths crystallize into reusable SKILL.md files, automatically injected into future conversations.

**Architecture:** New `agent/evolution/` package for draft lifecycle + crystallization logic. TUI gets observer hook at StreamDoneMsg, `/evolve-review` modal, and L1/L2 injection into system prompt. Existing skill.Loader auto-discovers evolved skills from `skills/evolved/` directories.

**Tech Stack:** Go stdlib (os, filepath, time, strings, sync), yaml.v3, existing flash LLM for extraction

**Spec:** `docs/superpowers/specs/2026-05-29-skill-self-evolution-design.md`

---

## File Structure

```
New:
  agent/evolution/draft.go           — Draft struct, file I/O, lifecycle (save/list/promote/archive)
  agent/evolution/draft_test.go      — Unit tests for draft lifecycle
  agent/evolution/crystallizer.go    — LLM extraction prompt + dedup + rate limiting
  agent/evolution/crystallizer_test.go — Unit tests for crystallizer logic
  tui/evolution_review.go            — /evolve-review modal (view + key handling)
  tui/evolution_inject.go            — L1/L2 injection into system prompt

Modified:
  tui/model.go      — Add evolve fields to model struct, StreamDoneMsg observer hook,
                       /evolve + /evolve-review slash commands, modal routing
  tui/i18n.go       — Translations for /evolve, /evolve-review, modal strings
  tui/palette.go    — Add /evolve and /evolve-review to slashCommands()
  agent/llm.go      — BuildSystemPrompt: accept optional evolvedSkills parameter
```

---

### Task 1: Draft lifecycle package

**Files:**
- Create: `agent/evolution/draft.go`
- Create: `agent/evolution/draft_test.go`

- [ ] **Step 1: Create `agent/evolution/draft.go` with types and paths**

```go
package evolution

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// DraftFrontmatter 是 SKILL.md 的 YAML frontmatter。
type DraftFrontmatter struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Scope       string   `yaml:"scope"` // "global" | "project"
	Tags        []string `yaml:"tags,omitempty"`
}

// Draft 一条待审核的进化候选。
type Draft struct {
	DraftFrontmatter `yaml:",inline"`
	Body             string    `yaml:"body"`
	CreatedAt        time.Time `yaml:"created_at"`
	TurnInputChars   int       `yaml:"-"` // 不持久化,仅用于去重
}

// DraftMeta 列表用的轻量信息。
type DraftMeta struct {
	Name        string
	Description string
	Scope       string
	Tags        []string
	CreatedAt   time.Time
	Path        string
}

// dirs 返回进化相关目录路径。
func dirs(home, workspace string) (draftsDir, archiveDir, evolvedGlobal, evolvedProject string) {
	base := filepath.Join(home, ".deepx", "evolution")
	draftsDir = filepath.Join(base, "drafts")
	archiveDir = filepath.Join(base, "archive")
	evolvedGlobal = filepath.Join(home, ".deepx", "skills", "evolved")
	evolvedProject = filepath.Join(workspace, ".deepx", "skills", "evolved")
	return
}

// slugify 从 name 生成文件名安全形式。
func slugify(name string) string {
	s := strings.ToLower(name)
	s = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		if r == ' ' || r == '_' {
			return '-'
		}
		return -1
	}, s)
	if len(s) > 64 {
		s = s[:64]
	}
	return s
}

// contentHash 计算内容 hash,用于去重。
func contentHash(name, desc, body string) string {
	h := sha1.New()
	h.Write([]byte(name + "\x00" + desc + "\x00" + body))
	return hex.EncodeToString(h.Sum(nil))[:12]
}

// validateDraft 校验 draft 必填字段。
func validateDraft(d *Draft) error {
	if d.Name == "" {
		return fmt.Errorf("skill name 不能为空")
	}
	if d.Description == "" {
		return fmt.Errorf("skill description 不能为空")
	}
	if d.Body == "" {
		return fmt.Errorf("skill body 不能为空")
	}
	if d.Scope != "global" && d.Scope != "project" {
		return fmt.Errorf("scope 必须是 global 或 project: %s", d.Scope)
	}
	return nil
}
```

- [ ] **Step 2: Add Draft save/list/load/promote/archive functions**

```go
// SaveDraft 写入 draft 文件。同名已存在则覆盖。
func SaveDraft(home, workspace string, d *Draft) error {
	if err := validateDraft(d); err != nil {
		return err
	}
	draftsDir, _, _, _ := dirs(home, workspace)
	if err := os.MkdirAll(draftsDir, 0700); err != nil {
		return err
	}
	d.CreatedAt = time.Now()
	path := filepath.Join(draftsDir, slugify(d.Name)+".yaml")
	data, err := yaml.Marshal(d)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// ListDrafts 列出所有待审核 draft。
func ListDrafts(home, workspace string) ([]DraftMeta, error) {
	draftsDir, _, _, _ := dirs(home, workspace)
	entries, err := os.ReadDir(draftsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []DraftMeta
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		path := filepath.Join(draftsDir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var d Draft
		if err := yaml.Unmarshal(data, &d); err != nil {
			continue
		}
		out = append(out, DraftMeta{
			Name:        d.Name,
			Description: d.Description,
			Scope:       d.Scope,
			Tags:        d.Tags,
			CreatedAt:   d.CreatedAt,
			Path:        path,
		})
	}
	return out, nil
}

// LoadDraft 从文件完整载入一条 draft。
func LoadDraft(path string) (*Draft, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var d Draft
	if err := yaml.Unmarshal(data, &d); err != nil {
		return nil, err
	}
	return &d, nil
}

// PromoteDraft 批准 draft:写入对应 evolved 目录,移到 archive/approved/。
func PromoteDraft(home, workspace string, d *Draft) error {
	_, archiveDir, evolvedGlobal, evolvedProject := dirs(home, workspace)

	targetDir := evolvedGlobal
	if d.Scope == "project" {
		targetDir = evolvedProject
	}
	if err := os.MkdirAll(targetDir, 0700); err != nil {
		return err
	}

	// 写 SKILL.md 到 evolved 目录
	skillDir := filepath.Join(targetDir, slugify(d.Name))
	if err := os.MkdirAll(skillDir, 0700); err != nil {
		return err
	}

	fmData, _ := yaml.Marshal(d.DraftFrontmatter)
	skillContent := "---\n" + string(fmData) + "---\n\n" + d.Body
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(skillContent), 0600); err != nil {
		return err
	}

	// 移到 archive
	approvedDir := filepath.Join(archiveDir, "approved")
	if err := os.MkdirAll(approvedDir, 0700); err != nil {
		return err
	}
	srcPath := filepath.Join(dir("drafts", home, workspace), slugify(d.Name)+".yaml")
	dstPath := filepath.Join(approvedDir, slugify(d.Name)+".yaml")
	return os.Rename(srcPath, dstPath)
}
```

Here, `dir` is a helper that needs to be defined:

```go
func dir(which, home, workspace string) string {
	draftsDir, archiveDir, _, _ := dirs(home, workspace)
	switch which {
	case "drafts":
		return draftsDir
	case "archive":
		return archiveDir
	default:
		return ""
	}
}
```

- [ ] **Step 3: Add RejectDraft and expireDrafts**

```go
// RejectDraft 拒绝 draft:移到 archive/rejected/。
func RejectDraft(home, workspace string, meta DraftMeta) error {
	_, archiveDir, _, _ := dirs(home, workspace)
	rejectedDir := filepath.Join(archiveDir, "rejected")
	if err := os.MkdirAll(rejectedDir, 0700); err != nil {
		return err
	}
	dstPath := filepath.Join(rejectedDir, slugify(meta.Name)+".yaml")
	return os.Rename(meta.Path, dstPath)
}

// ExpireDrafts 将超过 maxAge 的 draft 移到 archive/expired/。
func ExpireDrafts(home, workspace string, maxAge time.Duration) error {
	draftsDir, archiveDir, _, _ := dirs(home, workspace)
	expiredDir := filepath.Join(archiveDir, "expired")
	if err := os.MkdirAll(expiredDir, 0700); err != nil {
		return err
	}
	entries, err := os.ReadDir(draftsDir)
	if err != nil {
		return nil
	}
	cutoff := time.Now().Add(-maxAge)
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		path := filepath.Join(draftsDir, e.Name())
		d, err := LoadDraft(path)
		if err != nil || d.CreatedAt.Before(cutoff) {
			_ = os.Rename(path, filepath.Join(expiredDir, e.Name()))
		}
	}
	return nil
}
```

- [ ] **Step 4: Write unit tests for Draft lifecycle**

Create `agent/evolution/draft_test.go`:

```go
package evolution

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDraftCRUD(t *testing.T) {
	home := t.TempDir()
	ws := t.TempDir()

	// Save
	d := &Draft{
		DraftFrontmatter: DraftFrontmatter{
			Name:        "test-skill",
			Description: "A test skill",
			Scope:       "global",
			Tags:        []string{"test", "demo"},
		},
		Body: "# Test\nThis is a test.",
	}
	if err := SaveDraft(home, ws, d); err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}

	// List
	metas, err := ListDrafts(home, ws)
	if err != nil {
		t.Fatalf("ListDrafts: %v", err)
	}
	if len(metas) != 1 {
		t.Fatalf("expected 1 draft, got %d", len(metas))
	}
	if metas[0].Name != "test-skill" {
		t.Fatalf("expected name test-skill, got %s", metas[0].Name)
	}

	// Load
	loaded, err := LoadDraft(metas[0].Path)
	if err != nil {
		t.Fatalf("LoadDraft: %v", err)
	}
	if loaded.Body != d.Body {
		t.Fatalf("body mismatch")
	}

	// Promote
	if err := PromoteDraft(home, ws, loaded); err != nil {
		t.Fatalf("PromoteDraft: %v", err)
	}

	// Verify SKILL.md written
	skillPath := filepath.Join(home, ".deepx", "skills", "evolved", "test-skill", "SKILL.md")
	if _, err := os.Stat(skillPath); os.IsNotExist(err) {
		t.Fatalf("SKILL.md not created at %s", skillPath)
	}

	// Verify draft moved
	metas2, _ := ListDrafts(home, ws)
	if len(metas2) != 0 {
		t.Fatalf("expected 0 drafts after promote, got %d", len(metas2))
	}
}

func TestDraftValidation(t *testing.T) {
	home := t.TempDir()
	ws := t.TempDir()

	tests := []struct {
		name string
		d    Draft
		err  bool
	}{
		{"empty name", Draft{DraftFrontmatter: DraftFrontmatter{Description: "x", Scope: "global"}, Body: "x"}, true},
		{"empty desc", Draft{DraftFrontmatter: DraftFrontmatter{Name: "x", Scope: "global"}, Body: "x"}, true},
		{"empty body", Draft{DraftFrontmatter: DraftFrontmatter{Name: "x", Description: "x", Scope: "global"}}, true},
		{"bad scope", Draft{DraftFrontmatter: DraftFrontmatter{Name: "x", Description: "x", Scope: "bad"}, Body: "x"}, true},
		{"valid", Draft{DraftFrontmatter: DraftFrontmatter{Name: "x", Description: "x", Scope: "global"}, Body: "x"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := SaveDraft(home, ws, &tt.d)
			if (err != nil) != tt.err {
				t.Errorf("expected err=%v, got %v", tt.err, err)
			}
		})
	}
}

func TestExpireDrafts(t *testing.T) {
	home := t.TempDir()
	ws := t.TempDir()

	d := &Draft{
		DraftFrontmatter: DraftFrontmatter{Name: "old", Description: "x", Scope: "global"},
		Body:             "x",
	}
	if err := SaveDraft(home, ws, d); err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}

	// Expire with 0 maxAge → immediately expired
	if err := ExpireDrafts(home, ws, 0); err != nil {
		t.Fatalf("ExpireDrafts: %v", err)
	}

	metas, _ := ListDrafts(home, ws)
	if len(metas) != 0 {
		t.Fatalf("expected 0 drafts after immediate expiry")
	}
}
```

- [ ] **Step 5: Run tests**

```bash
go test ./agent/evolution/ -v -run TestDraft
```

Expected: all PASS.

- [ ] **Step 6: Commit**

```bash
git add agent/evolution/
git commit -m "feat(evolution): add Draft lifecycle package with CRUD, promote, reject, expire"
```

---

### Task 2: Crystallizer — LLM extraction

**Files:**
- Create: `agent/evolution/crystallizer.go`
- Create: `agent/evolution/crystallizer_test.go`

- [ ] **Step 1: Create crystallizer with extraction prompt**

`agent/evolution/crystallizer.go`:

```go
package evolution

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// SessionSnapshot 是 crystallization 的输入。
type SessionSnapshot struct {
	UserTask       string   // 最近的 user 消息(截断到 500 字符)
	AssistantReply string   // 最终 assistant 回复(截断到 1000 字符)
	ToolCalls      []string // 本轮工具调用 name + status 摘要
}

// Crystallizer 从 session snapshot 提取可复用 skill。
type Crystallizer struct {
	mu         sync.Mutex
	lastAutoAt time.Time
}

// NewCrystallizer 创建 crystallizer。
func NewCrystallizer() *Crystallizer {
	return &Crystallizer{}
}

// ShouldAutoCrystallize 检查是否应自动触发。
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

// BuildExtractionPrompt 构造发给 flash 模型的分析 prompt。
func BuildExtractionPrompt(snap SessionSnapshot) string {
	toolLines := strings.Join(snap.ToolCalls, "\n")
	return fmt.Sprintf(`分析以下 Agent 执行记录，提取可复用的操作模式。如果无法提取任何有价值模式，回复 "NO_PATTERN"。

用户任务: %s

工具调用序列:
%s

最终产出摘要:
%s

如果有可复用模式，请用以下格式输出（必须是合法 YAML frontmatter + markdown body）：

---
name: <kebab-case 短名>
description: <一句话说明>
scope: global|project
tags: [tag1, tag2]
---

# <Title>
<完整的 SOP 步骤>
## 注意事项
<踩坑记录 / 约束>
`,
		truncate(snap.UserTask, 500),
		toolLines,
		truncate(snap.AssistantReply, 1000))
}

// ParseExtractionResult 解析 LLM 输出为 Draft。
func ParseExtractionResult(raw string) (*Draft, error) {
	raw = strings.TrimSpace(raw)
	if raw == "NO_PATTERN" || raw == "" {
		return nil, nil // 无模式可提取
	}
	if !strings.HasPrefix(raw, "---") {
		return nil, fmt.Errorf("extraction result missing frontmatter")
	}
	parts := strings.SplitN(raw, "---\n", 3)
	if len(parts) < 3 {
		return nil, fmt.Errorf("invalid SKILL.md format")
	}
	fm := parts[1]
	body := strings.TrimSpace(parts[2])

	var fmParsed DraftFrontmatter
	if err := yamlUnmarshal([]byte(fm), &fmParsed); err != nil {
		return nil, fmt.Errorf("parse frontmatter: %w", err)
	}
	return &Draft{
		DraftFrontmatter: fmParsed,
		Body:             body,
	}, nil
}

// dedupSimilarity 简单词袋重叠率,用于去重。
func dedupSimilarity(d1, d2 *Draft) float64 {
	words1 := strings.Fields(strings.ToLower(d1.Name + " " + strings.Join(d1.Tags, " ")))
	words2 := strings.Fields(strings.ToLower(d2.Name + " " + strings.Join(d2.Tags, " ")))
	if len(words1) == 0 && len(words2) == 0 {
		return 1.0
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
	return float64(overlap) / float64(total)
}

// ShouldMerge 检查新 draft 是否与已存在 draft 高度相似。
func ShouldMerge(newDraft *Draft, existing []DraftMeta) (*DraftMeta, bool) {
	for i := range existing {
		// 比较时只用 tags 和 name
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
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// yamlUnmarshal shadows the import for ease of use in this context.
func yamlUnmarshal(data []byte, v interface{}) error {
	return (&yamlDecoder{}).unmarshal(data, v)
}

// yamlDecoder is a thin wrapper — in real implementation, import gopkg.in/yaml.v3 directly.
type yamlDecoder struct{}

func (d *yamlDecoder) unmarshal(data []byte, v interface{}) error {
	return yaml.Unmarshal(data, v)
}
```

- [ ] **Step 2: Fix yaml import in crystallizer.go**

Replace `yamlUnmarshal` with direct `yaml.Unmarshal` import:

```go
import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)
```

And update `ParseExtractionResult`:
```go
	if err := yaml.Unmarshal([]byte(fm), &fmParsed); err != nil {
```

Remove the `yamlDecoder` type and `yamlUnmarshal` function.

- [ ] **Step 3: Write crystallizer test**

`agent/evolution/crystallizer_test.go`:

```go
package evolution

import (
	"testing"
)

func TestParseExtractionResult(t *testing.T) {
	raw := `---
name: test-skill
description: A test extraction
scope: global
tags: [test, extract]
---

# Test Skill
Do this, then that.

## 注意事项
- Watch out for X.`

	d, err := ParseExtractionResult(raw)
	if err != nil {
		t.Fatalf("ParseExtractionResult: %v", err)
	}
	if d == nil {
		t.Fatal("expected non-nil draft")
	}
	if d.Name != "test-skill" {
		t.Errorf("name = %q, want test-skill", d.Name)
	}
	if d.Scope != "global" {
		t.Errorf("scope = %q, want global", d.Scope)
	}
	if len(d.Tags) != 2 {
		t.Errorf("tags = %v, want 2", d.Tags)
	}
	if d.Body == "" {
		t.Error("body is empty")
	}
}

func TestParseExtractionResultNoPattern(t *testing.T) {
	d, err := ParseExtractionResult("NO_PATTERN")
	if err != nil {
		t.Fatalf("ParseExtractionResult: %v", err)
	}
	if d != nil {
		t.Fatal("expected nil draft for NO_PATTERN")
	}
}

func TestDedupSimilarity(t *testing.T) {
	d1 := &Draft{DraftFrontmatter: DraftFrontmatter{Name: "zig-module-init", Tags: []string{"zig", "module"}}}
	d2 := &Draft{DraftFrontmatter: DraftFrontmatter{Name: "zig-module-init", Tags: []string{"zig", "module"}}}
	sim := dedupSimilarity(d1, d2)
	if sim < 0.8 {
		t.Errorf("similarity = %f, want >= 0.8", sim)
	}

	d3 := &Draft{DraftFrontmatter: DraftFrontmatter{Name: "python-flask", Tags: []string{"python", "flask"}}}
	sim = dedupSimilarity(d1, d3)
	if sim >= 0.3 {
		t.Errorf("similarity = %f, want < 0.3", sim)
	}
}

func TestShouldAutoCrystallize(t *testing.T) {
	c := NewCrystallizer()
	if c.ShouldAutoCrystallize(1) {
		t.Error("should not trigger with < 2 tool calls")
	}
	if !c.ShouldAutoCrystallize(3) {
		t.Error("should trigger with >= 2 tool calls")
	}
	if c.ShouldAutoCrystallize(3) {
		t.Error("should not trigger again within 1 hour")
	}
}
```

- [ ] **Step 4: Run tests**

```bash
go test ./agent/evolution/ -v
```

Expected: all PASS.

- [ ] **Step 5: Commit**

```bash
git add agent/evolution/crystallizer.go agent/evolution/crystallizer_test.go
git commit -m "feat(evolution): add Crystallizer with LLM extraction prompt, dedup, rate limiting"
```

---

### Task 3: Observer — Wire into StreamDoneMsg

**Files:**
- Modify: `tui/model.go` (add evolution fields, hook after StreamDoneMsg)
- Create: `tui/evolution_observer.go`

- [ ] **Step 1: Add evolution fields to model struct**

In `tui/model.go`, add after the provider modal fields (after line 191):

```go
	// /evolve-review modal:审核进化候选 skill
	showEvolveReview bool
	evolveDrafts     []evolution.DraftMeta
	evolveReviewIdx  int
	evolveViewDraft  *evolution.Draft // nil = 列表视图, non-nil = 详情视图
	evolveTurnSnap   evolution.SessionSnapshot // 本轮快照,StreamDoneMsg 后填充
```

- [ ] **Step 2: Create `tui/evolution_observer.go`**

```go
package tui

import (
	"deepx/agent/evolution"
	"os"
)

// observeAndEvolve 在 StreamDoneMsg 后调用,判断是否需要 crystallization。
// 自动触发受频率限制,手动触发 (/evolve) 由另一个路径调用。
func (m *model) observeAndEvolve() {
	if m.evolveTurnSnap.UserTask == "" {
		return
	}
	// 自动触发检查
	if !m.crystallizer.ShouldAutoCrystallize(m.turnToolCalls) {
		return
	}
	go m.runCrystallization()
}

// runCrystallization 异步执行 LLM 提取 + 去重 + 写入 draft。
func (m *model) runCrystallization() {
	// 用 flash 模型做提取 (便宜)
	_, entry := m.pm.Resolve("flash")
	if entry.APIKey == "" || entry.Model == "" {
		return
	}

	prompt := evolution.BuildExtractionPrompt(m.evolveTurnSnap)
	// CallOnce 是同步非流式调用,在 goroutine 里跑不影响 UI。
	result, err := agent.CallOnce(context.Background(),
		entry.APIKey, entry.BaseURL, entry.Model,
		[]agent.ChatMessage{{Role: "user", Content: prompt}},
		4096,
	)
	if err != nil {
		return // 静默失败
	}

	d, err := evolution.ParseExtractionResult(result)
	if err != nil || d == nil {
		return
	}

	home, _ := os.UserHomeDir()
	workspace := m.workspace

	// 去重:检查是否与已有 draft 高度相似
	existingDrafts, _ := evolution.ListDrafts(home, workspace)
	if _, merged := evolution.ShouldMerge(d, existingDrafts); merged {
		return // 相似 draft 已存在,跳过
	}

	// 去重:也检查已批准的 evolved skill
	existing, _, _ := evolution.ListEvolved(home, workspace)
	if _, merged := evolution.ShouldMerge(d, existing); merged {
		return
	}

	_ = evolution.SaveDraft(home, workspace, d)
}
```

The `ListEvolved` function needs to be added to draft.go:

```go
// ListEvolved 列出所有已批准的 evolved skill (global + project)。
func ListEvolved(home, workspace string) ([]DraftMeta, []skillMetadata, error) {
	_, _, evolvedGlobal, evolvedProject := dirs(home, workspace)
	var out []DraftMeta
	for _, dir := range []string{evolvedGlobal, evolvedProject} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			mp := filepath.Join(dir, e.Name(), "SKILL.md")
			data, err := os.ReadFile(mp)
			if err != nil {
				continue
			}
			content := string(data)
			if !strings.HasPrefix(content, "---") {
				continue
			}
			parts := strings.SplitN(content, "---\n", 3)
			if len(parts) < 3 {
				continue
			}
			var fm DraftFrontmatter
			if err := yaml.Unmarshal([]byte(parts[1]), &fm); err != nil {
				continue
			}
			if fm.Name == "" {
				fm.Name = e.Name()
			}
			out = append(out, DraftMeta{
				Name:        fm.Name,
				Description: fm.Description,
				Scope:       fm.Scope,
				Tags:        fm.Tags,
				Path:        mp,
			})
		}
	}
	return out, nil, nil
}
```

Actually simplify — just reuse DraftMeta:

```go
// ListEvolved 列出所有已批准 skill 的元数据。
func ListEvolved(home, workspace string) []DraftMeta {
	_, _, evolvedGlobal, evolvedProject := dirs(home, workspace)
	var out []DraftMeta
	for _, dir := range []string{evolvedGlobal, evolvedProject} {
		scope := "global"
		if dir == evolvedProject {
			scope = "project"
		}
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			mp := filepath.Join(dir, e.Name(), "SKILL.md")
			data, err := os.ReadFile(mp)
			if err != nil {
				continue
			}
			content := string(data)
			fm, body := splitEvolvedSkill(content)
			if fm.Name == "" {
				fm.Name = e.Name()
			}
			out = append(out, DraftMeta{
				Name:        fm.Name,
				Description: fm.Description,
				Scope:       scope,
				Tags:        fm.Tags,
				Path:        mp,
			})
			_ = body
		}
	}
	return out
}

func splitEvolvedSkill(content string) (DraftFrontmatter, string) {
	if !strings.HasPrefix(content, "---") {
		return DraftFrontmatter{}, content
	}
	rest := strings.TrimPrefix(content, "---\n")
	idx := strings.Index(rest, "\n---\n")
	if idx < 0 {
		return DraftFrontmatter{}, rest
	}
	fm := rest[:idx]
	body := rest[idx+5:]
	var f DraftFrontmatter
	yaml.Unmarshal([]byte(fm), &f)
	return f, body
}
```

- [ ] **Step 3: Hook observer into StreamDoneMsg handler**

In `tui/model.go`, in the StreamDoneMsg case, after the compaction check (after line 1450, before `return m, nil`), add:

```go
			// Capture session snapshot for evolution observer
			m.evolveTurnSnap = evolution.SessionSnapshot{
				UserTask:       m.pendingUserText,
				AssistantReply: m.currentReply.String(),
				ToolCalls:      m.collectToolCallSummaries(),
			}
			// Fire-and-forget: observer runs async, doesn't block UI
			m.observeAndEvolve()
```

- [ ] **Step 4: Add collectToolCallSummaries helper**

In `tui/model.go`:

```go
// collectToolCallSummaries 提取本轮 history 中的工具调用摘要。
func (m *model) collectToolCallSummaries() []string {
	var summaries []string
	// 从最近的 history 中提取 tool 消息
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
			// 标记最近一次 pending 为 done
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
```

- [ ] **Step 5: Add crystallizer field to model struct**

In the model struct field additions (Step 1), also add:

```go
	crystallizer *evolution.Crystallizer
```

And in `initialModel`, add initialization after the model struct literal:

```go
m.crystallizer = evolution.NewCrystallizer()
```

Actually, put this in the struct literal:

```go
crystallizer: evolution.NewCrystallizer(),
```

- [ ] **Step 6: Build and verify**

```bash
go build ./...
```

- [ ] **Step 7: Commit**

```bash
git add tui/evolution_observer.go tui/model.go
git commit -m "feat(evolution): wire observer into StreamDoneMsg, auto-crystallize sessions"
```

---

### Task 4: /evolve-review modal

**Files:**
- Create: `tui/evolution_review.go`
- Modify: `tui/model.go` (slash commands, modal routing)
- Modify: `tui/i18n.go` (translations)
- Modify: `tui/palette.go` (slash commands list)

- [ ] **Step 1: Add slash commands**

In `tui/palette.go`, add to `slashCommands()`:

```go
{"/evolve", T("cmd.evolve.desc")},
{"/evolve-review", T("cmd.evolve-review.desc")},
```

- [ ] **Step 2: Add i18n translations**

In `tui/i18n.go`, add translations:

```go
"cmd.evolve.desc": {
    LangZH: "手动触发进化(提取本轮模式为候选 skill)",
    LangEN: "Manually trigger evolution (extract patterns as candidate skill)",
},
"cmd.evolve-review.desc": {
    LangZH: "审核进化候选 skill（弹窗）",
    LangEN: "Review evolution skill drafts (popup)",
},
"evolve.review_title": {
    LangZH: "进化审核",
    LangEN: "Evolution Review",
},
"evolve.no_drafts": {
    LangZH: "暂无待审核的进化候选",
    LangEN: "No pending evolution drafts",
},
"evolve.view_hint": {
    LangZH: "Enter 查看  a 批准  d 拒绝  q 退出",
    LangEN: "Enter view  a approve  d reject  q quit",
},
```

- [ ] **Step 3: Add /evolve and /evolve-review to handleSlashCommand**

In `tui/model.go`, in `handleSlashCommand`:

```go
case "/evolve":
    // 手动触发 crystallization（无视频率限制）
    home, _ := os.UserHomeDir()
    _, entry := m.pm.Resolve("flash")
    if entry.APIKey == "" {
        m.appendChat("System", "请先配置 API key（/config 或 /provider）")
        return nil
    }
    prompt := evolution.BuildExtractionPrompt(m.evolveTurnSnap)
    return func() tea.Msg {
        result, err := agent.CallOnce(context.Background(),
            entry.APIKey, entry.BaseURL, entry.Model,
            []agent.ChatMessage{{Role: "user", Content: prompt}},
            4096,
        )
        if err != nil {
            return agent.StreamErrMsg{Err: fmt.Errorf("evolution: %w", err)}
        }
        d, err := evolution.ParseExtractionResult(result)
        if err != nil {
            return agent.StreamErrMsg{Err: fmt.Errorf("evolution parse: %w", err)}
        }
        if d == nil {
            return evolutionResultMsg{msg: "本轮未发现可复用模式"}
        }
        home, _ := os.UserHomeDir()
        if err := evolution.SaveDraft(home, m.workspace, d); err != nil {
            return agent.StreamErrMsg{Err: fmt.Errorf("evolution save: %w", err)}
        }
        return evolutionResultMsg{msg: fmt.Sprintf("已保存候选 skill: %s (%s)", d.Name, d.Scope)}
    }
case "/evolve-review":
    m.openEvolveReview()
```

Wait, the `/evolve` command is complex because it needs to run LLM call asynchronously. Let me simplify — the manual trigger can just force the observer to run immediately:

```go
case "/evolve":
    if m.evolveTurnSnap.UserTask == "" {
        m.appendChat("System", "当前轮次无可提取的快照,请先进行一次包含工具调用的对话")
        return nil
    }
    go m.runCrystallization()
    m.appendChat("System", "正在分析本轮对话提取模式…查看结果: /evolve-review")
case "/evolve-review":
    m.openEvolveReview()
```

- [ ] **Step 4: Create `tui/evolution_review.go`**

```go
package tui

import (
	"deepx/agent/evolution"
	"fmt"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
)

func (m *model) openEvolveReview() {
	home, _ := os.UserHomeDir()
	var err error
	m.evolveDrafts, err = evolution.ListDrafts(home, m.workspace)
	if err != nil {
		m.evolveDrafts = nil
	}
	// 后台清理过期 draft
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
	if err := evolution.PromoteDraft(home, m.workspace, d); err != nil {
		m.appendChat("System", "批准失败: "+err.Error())
	} else {
		m.appendChat("System", fmt.Sprintf("已批准: %s (%s)", d.Name, d.Scope))
	}
	// 刷新列表
	m.evolveDrafts, _ = evolution.ListDrafts(home, m.workspace)
	if m.evolveReviewIdx >= len(m.evolveDrafts) {
		m.evolveReviewIdx = max(0, len(m.evolveDrafts)-1)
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
		m.appendChat("System", fmt.Sprintf("已拒绝: %s", meta.Name))
	}
	m.evolveDrafts, _ = evolution.ListDrafts(home, m.workspace)
	if m.evolveReviewIdx >= len(m.evolveDrafts) {
		m.evolveReviewIdx = max(0, len(m.evolveDrafts)-1)
	}
}

func (m model) evolveReviewBlock() string {
	if !m.showEvolveReview {
		return ""
	}
	title := lipgloss.NewStyle().Bold(true).Foreground(highlightColor).Render(T("evolve.review_title"))
	dim := lipgloss.NewStyle().Foreground(dimColor)

	var parts []string
	count := len(m.evolveDrafts)
	parts = append(parts, title, "", dim.Render(fmt.Sprintf("(%d pending)", count)), "")

	if m.evolveViewDraft != nil {
		// 详情视图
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
		// 列表视图
		for i, d := range m.evolveDrafts {
			cursor := "  "
			if i == m.evolveReviewIdx {
				cursor = "> "
			}
			age := time.Since(d.CreatedAt).Round(time.Minute).String()
			parts = append(parts, fmt.Sprintf("%s%-30s %-7s %s", cursor, d.Name, d.Scope, age))
		}
		parts = append(parts, "", dim.Render(T("evolve.view_hint")))
	}

    content := lipgloss.JoinVertical(lipgloss.Left, parts...)
    modalWidth := 62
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
```

- [ ] **Step 5: Add modal routing in Update**

In `tui/model.go`, in the KeyMsg handler, add before the provider modal check:

```go
// /evolve-review modal
if m.showEvolveReview {
    if m.evolveViewDraft != nil {
        // 详情视图
        switch msg.String() {
        case "a", "A":
            m.approveEvolveDraft()
            m.evolveViewDraft = nil
        case "d", "D":
            m.rejectEvolveDraft()
            m.evolveViewDraft = nil
        case "esc":
            m.evolveViewDraft = nil
        case "ctrl+c", "q", "Q":
            m.closeEvolveReview()
        }
        return m, nil
    }
    switch msg.String() {
    case "up", "k":
        if m.evolveReviewIdx > 0 {
            m.evolveReviewIdx--
        }
    case "down", "j":
        if m.evolveReviewIdx < len(m.evolveDrafts)-1 {
            m.evolveReviewIdx++
        }
    case "enter":
        if len(m.evolveDrafts) > 0 {
            d, _ := evolution.LoadDraft(m.evolveDrafts[m.evolveReviewIdx].Path)
            m.evolveViewDraft = d
        }
    case "a", "A":
        m.approveEvolveDraft()
    case "d", "D":
        m.rejectEvolveDraft()
    case "esc", "ctrl+c", "q", "Q":
        m.closeEvolveReview()
    }
    return m, nil
}
```

- [ ] **Step 6: Add modal rendering to View**

In `tui/view.go`, find where other modals are rendered and add:

```go
if m.showEvolveReview {
    return overlayCentered(mainView, m.evolveReviewBlock())
}
```

(Follow the same pattern as `showProviderModal` or `showLangModal`).

- [ ] **Step 7: Build and verify**

```bash
go build ./...
```

- [ ] **Step 8: Commit**

```bash
git add tui/evolution_review.go tui/model.go tui/i18n.go tui/palette.go tui/view.go
git commit -m "feat(evolution): add /evolve and /evolve-review commands with review modal"
```

---

### Task 5: L1/L2 Recall Injection

**Files:**
- Create: `tui/evolution_inject.go`
- Modify: `tui/model.go` (BuildSystemPrompt integration)
- Modify: `agent/llm.go` (BuildSystemPrompt signature)

- [ ] **Step 1: Create `tui/evolution_inject.go`**

```go
package tui

import (
	"deepx/agent/evolution"
	"os"
	"strings"
)

// buildEvolvedCatalog 构造所有已进化 skill 的 L1 目录(description + tags)。
// 追加到现有 skillCatalog 尾部。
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

// matchEvolvedSkills 根据用户输入匹配相关进化 skill(L2)。
// 返回匹配 skill 的完整 body,最多 3 个,按相关性排序。
func (m *model) matchEvolvedSkills(userInput string) []evolution.EvolvedSkillMatch {
	home, _ := os.UserHomeDir()
	metas := evolution.ListEvolved(home, m.workspace)
	if len(metas) == 0 {
		return nil
	}

	type scored struct {
		meta  evolution.DraftMeta
		score int
	}
	var scored []scored

	lower := strings.ToLower(userInput)
	for _, meta := range metas {
		s := 0
		// Tag match (权重 3)
		for _, tag := range meta.Tags {
			if strings.Contains(lower, strings.ToLower(tag)) {
				s += 3
			}
		}
		// Description word overlap (权重 1 per word)
		for _, word := range strings.Fields(meta.Description) {
			if len(word) > 3 && strings.Contains(lower, strings.ToLower(word)) {
				s++
			}
		}
		// Name match (权重 2)
		if strings.Contains(lower, strings.ToLower(meta.Name)) {
			s += 2
		}
		if s > 0 {
			scored = append(scored, scored{meta, s})
		}
	}

	// Sort desc by score, pick top 3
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

// injectMatchedSkills 将匹配的 skill body 注入到系统提示词。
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
```

The `EvolvedSkillMatch` type needs to be added to `agent/evolution/draft.go`:

```go
// EvolvedSkillMatch 是 L2 匹配结果。
type EvolvedSkillMatch struct {
	Name  string
	Body  string
	Score int
}
```

And add `"sort"` import to `evolution_inject.go`.

- [ ] **Step 2: Integrate into system prompt building**

In `tui/model.go`, find where `BuildSystemPrompt` is called (in `StartStream` helper or the input submission flow):

In `StartStream` at `agent/llm.go` line ~404:
```go
sysBase := BuildSystemPrompt(workspace, skillCatalog, summary)
```

We need to modify this to include evolved skills. The cleanest approach: pass evolved skills through `StartStream` instead of modifying `BuildSystemPrompt` signature:

Actually, simpler approach: modify `buildSkillCatalog` in `tui/model.go` to also include evolved skills:

```go
func buildSkillCatalog(l *skill.Loader, evolvedCatalog string) string {
    base := ""
    if l != nil {
        metas := l.List()
        for _, m := range metas {
            desc := m.Description
            if desc == "" {
                desc = "(无 description)"
            }
            base += fmt.Sprintf("- %s (%s): %s\n", m.Name, m.Scope, desc)
        }
    }
    if evolvedCatalog != "" {
        base += evolvedCatalog
    }
    return base
}
```

And update the call site in `initialModel`:

```go
evolvedCatalog := m.buildEvolvedCatalog()
skillCatalog := buildSkillCatalog(loader, evolvedCatalog)
```

Also update the `submitUserInput` flow where `skillCatalog` is passed to `StartStream` — ensure it includes the latest evolved catalog each time.

Actually, the simplest approach: regenerate `skillCatalog` each time `submitUserInput` is called:

```go
// In submitUserInput, before StartStream:
m.skillCatalog = buildSkillCatalog(m.skillLoader, m.buildEvolvedCatalog())
```

And add L2 injection:
```go
// In the system prompt construction, after BuildSystemPrompt:
matches := m.matchEvolvedSkills(input)
sysPrompt := agent.BuildSystemPrompt(workspace, m.skillCatalog, m.summary)
sysPrompt = injectMatchedSkills(sysPrompt, matches)
```

Wait, but `BuildSystemPrompt` is called inside `StartStream`, not in the TUI. We need a different approach.

Simplest: modify `StartStream` to accept an `evolvedMatches` parameter. Or have the TUI inject the matched skills into the skillCatalog string before passing to StartStream.

Let me take the simplest approach: include L2-matched body text in the skill catalog string itself (just appended at the end):

In `submitUserInput`:
```go
evolvedCatalog := m.buildEvolvedCatalog()
matches := m.matchEvolvedSkills(input)
var matchBody string
for _, match := range matches {
    matchBody += fmt.Sprintf("\n## %s\n%s\n", match.Name, match.Body)
}
if matchBody != "" {
    evolvedCatalog += "\n# 已匹配技能全文\n" + matchBody
}
m.skillCatalog = buildSkillCatalog(m.skillLoader, evolvedCatalog)
```

This is the simplest, no signature changes needed. The body goes into skillCatalog which eventually goes into the system prompt.

- [ ] **Step 3: Build and verify**

```bash
go build ./...
go test ./agent/evolution/...
```

- [ ] **Step 4: Commit**

```bash
git add tui/evolution_inject.go tui/model.go agent/evolution/draft.go
git commit -m "feat(evolution): add L1 catalog + L2 keyword-matched skill injection"
```

---

### Task 6: Integration test & Polish

- [ ] **Step 1: Manual smoke test**

Run the TUI, do a task with 2+ tool calls, verify `/evolve-review` shows new draft.

- [ ] **Step 2: Test approve flow**

Approve a draft, verify SKILL.md appears in `skills/evolved/`, verify it shows in next session's catalog.

- [ ] **Step 3: Test L2 injection**

Send a message containing a tag keyword from an evolved skill, verify the full body is injected.

- [ ] **Step 4: Commit clean build**

```bash
go build -o deepx-code .
git add -A
git commit -m "feat(evolution): integration polish and smoke test passes"
```
