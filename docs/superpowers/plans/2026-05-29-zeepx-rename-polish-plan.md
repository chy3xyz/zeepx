# Zeepx Rename + Evolution Polish Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rename project to zeepx-code with `zeepx` binary, then harden evolution system based on code review findings.

**Architecture:** Two independent phases. Phase 1 is a mechanical sed-based rename (module path, import paths, config dirs, binary name, docs). Phase 2 fixes error handling, edge cases, and test coverage in `agent/evolution/`.

**Tech Stack:** Go, sed, .goreleaser.yaml, install scripts

**Specs:**
- `docs/superpowers/specs/2026-05-29-zeepx-rename-design.md`
- Code review findings from `agent/evolution/` quality review

---

## File Structure

### Phase 1 — Rename
```
Modified:
  go.mod                         — module deepx → zeepx
  40+ .go files                  — "deepx/" → "zeepx/" in imports
  config/config.go               — dirName ".deepx" → ".zeepx"
  session/session.go             — ".deepx" → ".zeepx" in path
  skill/builtin.go               — ".deepx" → ".zeepx"
  tools/img_ocr.go               — ".deepx" → ".zeepx" (2 refs)
  tui/version.go                 — repo name, upgrade cmd, user-agent
  main.go                        — version string
  .goreleaser.yaml               — project name, binary, ldflags
  tools/tools.go                 — 4 inline "deepx" refs
  README.en.md, README.md        — full update
  scripts/install.sh             — install path + repo
  scripts/install.ps1            — install path + repo
  agent/subagent.go:78           — inline "deepx" in system prompt
  tools/tools.go                 — inline "deepx" in tool descriptions
  skill/builtin.go               — inline "deepx" in comment

Created:
  ─

New branch:
  release/deepx                  — freeze legacy before rename
```

### Phase 2 — Evolution Polish
```
Modified:
  agent/evolution/draft.go              — fix ExpireDrafts, PromoteDraft, ListEvolved error handling
  agent/evolution/draft_test.go         — add tests for RejectDraft, error paths, edge cases
  agent/evolution/crystallizer.go       — fix empty-string handling in ParseExtractionResult, dedup zero-word edge case
  agent/evolution/crystallizer_test.go  — add ShouldMerge test, empty input test
```

---

### Phase 1, Task 1: Freeze legacy + mechanical rename

- [ ] **Step 1: Freeze legacy branch**

```bash
git checkout -b release/deepx
git push origin release/deepx
git checkout main
```

- [ ] **Step 2: Update go.mod module name**

```bash
sed -i '' 's/module deepx/module zeepx/' go.mod
go mod tidy
```

- [ ] **Step 3: Update all import paths**

```bash
find . -name '*.go' -not -path './.git/*' -exec sed -i '' 's|"deepx/|"zeepx/|g' {} +
```

- [ ] **Step 4: Update config directory constant**

File `config/config.go`:
```go
// Change line 201:
dirName  = ".zeepx"
```

- [ ] **Step 5: Update session path**

File `session/session.go` line 123:
```go
// Change:
root := filepath.Join(home, ".zeepx", "sessions", sid)
```

- [ ] **Step 6: Update skill builtin path**

File `skill/builtin.go` line 24:
```go
// Change:
dest := filepath.Join(home, ".zeepx", "skills")
```

- [ ] **Step 7: Update OCR cache paths**

File `tools/img_ocr.go` lines 58-59:
```go
// Change these literal paths:
cacheDir := filepath.Join(home, ".zeepx", "ocr", "cache")
// comment line 59: "~/.zeepx/ocr/cache_evil/x.png"
```

- [ ] **Step 8: Update goreleaser config**

File `.goreleaser.yaml`:
```yaml
# Line 7: project_name: zeepx
# Line 14: id: zeepx
# Line 16: binary: zeepx
# Line 40: -X zeepx/skill.builtinVersion={{.Version}}
# Line 92: name: zeepx-code
# Line 97: zeepx {{ .Tag }}
# Line 101: curl -fsSL https://raw.githubusercontent.com/n0x/zeepx-code/main/scripts/install.sh | bash
```

- [ ] **Step 9: Update version metadata**

File `tui/version.go`:
```go
// Line 21: githubRepoName  = "zeepx-code"
// Line 67: req.Header.Set("User-Agent", "zeepx-upgrade-check")
// Line 103: const UpgradeHint = "zeepx upgrade"
```

- [ ] **Step 10: Update main.go version string**

```go
// Line 19: fmt.Printf("zeepx %s (commit %s, built %s)\n", version, commit, date)
```

- [ ] **Step 11: Update inline tool string references**

File `tools/tools.go`: grep and replace 4 occurrences.

File `agent/subagent.go` line 78: `"你是 deepx 的子 agent"` → `"你是 zeepx 的子 agent"`

- [ ] **Step 12: Update README files**

Rename `README.en.md` → update all references
Rename `README.md` → update all references
Repo URL: `chy3xyz/deepx-code` → `n0x/zeepx-code`
Binary name: `deepx` → `zeepx`
Config path: `~/.deepx/` → `~/.zeepx/`

- [ ] **Step 13: Build and verify**

```bash
go build ./...
go test ./...
```

- [ ] **Step 14: Commit**

```bash
git add -A
git commit -m "re: rename deepx to zeepx, binary zeepx, config ~/.zeepx/"
```

---

### Phase 2, Task 1: Fix evolution error handling

- [ ] **Step 1: Fix ExpireDrafts to propagate ReadDir errors**

File `agent/evolution/draft.go`:
```go
func ExpireDrafts(home, workspace string, maxAge time.Duration) error {
	draftsDir := dir("drafts", home, workspace)
	_, archiveDir, _, _ := dirs(home, workspace)
	expiredDir := filepath.Join(archiveDir, "expired")
	if err := os.MkdirAll(expiredDir, 0700); err != nil {
		return err
	}
	entries, err := os.ReadDir(draftsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // no drafts dir = nothing to expire
		}
		return err
	}
	cutoff := time.Now().Add(-maxAge)
	var firstErr error
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		path := filepath.Join(draftsDir, e.Name())
		d, err := LoadDraft(path)
		if err != nil {
			continue // can't parse → skip (don't delete data)
		}
		if d.CreatedAt.Before(cutoff) {
			if err := os.Rename(path, filepath.Join(expiredDir, e.Name())); err != nil {
				if firstErr == nil {
					firstErr = err
				}
			}
		}
	}
	return firstErr
}
```

- [ ] **Step 2: Fix PromoteDraft to use provided DraftMeta.Path**

Currently `PromoteDraft` reconstructs the source path from `dir("drafts")` + slug, but should accept a source path directly:

```go
// PromoteDraft approves a draft: writes SKILL.md to evolved dir, moves draft to archive/approved/.
// metaPath is the source draft file path (from DraftMeta.Path).
func PromoteDraft(home, workspace string, d *Draft, metaPath string) error {
	_, archiveDir, evolvedGlobal, evolvedProject := dirs(home, workspace)

	targetDir := evolvedGlobal
	if d.Scope == "project" {
		targetDir = evolvedProject
	}
	if err := os.MkdirAll(targetDir, 0700); err != nil {
		return err
	}

	skillDir := filepath.Join(targetDir, slugify(d.Name))
	if err := os.MkdirAll(skillDir, 0700); err != nil {
		return err
	}

	fmData, err := yaml.Marshal(d.DraftFrontmatter)
	if err != nil {
		return err
	}
	skillContent := "---\n" + string(fmData) + "---\n\n" + d.Body
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(skillContent), 0600); err != nil {
		return err
	}

	approvedDir := filepath.Join(archiveDir, "approved")
	if err := os.MkdirAll(approvedDir, 0700); err != nil {
		return err
	}
	dstPath := filepath.Join(approvedDir, slugify(d.Name)+".yaml")
	return os.Rename(metaPath, dstPath)
}
```

Update `draft_test.go` calls to pass empty string for metaPath (backward compat), and update `evolution_review.go` call site:
```go
// In evolution_review.go approveEvolveDraft:
if err := evolution.PromoteDraft(home, m.workspace, d, meta.Path); err != nil {
```

- [ ] **Step 3: Fix ParseExtractionResult empty-string handling**

File `agent/evolution/crystallizer.go`:
```go
func ParseExtractionResult(raw string) (*Draft, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil // empty LLM response → no pattern (not an error)
	}
	if raw == "NO_PATTERN" {
		return nil, nil
	}
	// ... rest unchanged
}
```

- [ ] **Step 4: Fix dedupSimilarity zero-word edge case**

```go
func dedupSimilarity(d1, d2 *Draft) float64 {
	words1 := strings.Fields(strings.ToLower(d1.Name + " " + strings.Join(d1.Tags, " ")))
	words2 := strings.Fields(strings.ToLower(d2.Name + " " + strings.Join(d2.Tags, " ")))
	if len(words1) == 0 || len(words2) == 0 {
		return 0.0 // one or both are empty → no match
	}
	// ... rest unchanged
}
```

- [ ] **Step 5: Remove unused contentHash function**

Delete `contentHash` from `agent/evolution/draft.go`.

- [ ] **Step 6: Build and run tests**

```bash
go build ./...
go test ./agent/evolution/ -v
```

Fix any compilation errors.

- [ ] **Step 7: Commit**

```bash
git add agent/evolution/
git commit -m "fix(evolution): harden error handling, empty-string, dedup edge cases"
```

---

### Phase 2, Task 2: Add missing evolution test coverage

- [ ] **Step 1: Add RejectDraft test**

In `agent/evolution/draft_test.go`:
```go
func TestRejectDraft(t *testing.T) {
	home := t.TempDir()
	ws := t.TempDir()

	d := &Draft{
		DraftFrontmatter: DraftFrontmatter{Name: "test-reject", Description: "x", Scope: "global"},
		Body:             "body",
	}
	if err := SaveDraft(home, ws, d); err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}

	metas, _ := ListDrafts(home, ws)
	if len(metas) != 1 {
		t.Fatal("expected 1 draft")
	}

	if err := RejectDraft(home, ws, metas[0]); err != nil {
		t.Fatalf("RejectDraft: %v", err)
	}

	metas, _ = ListDrafts(home, ws)
	if len(metas) != 0 {
		t.Fatal("expected 0 drafts after reject")
	}
}

func TestListDraftsNoDir(t *testing.T) {
	home := t.TempDir()
	ws := t.TempDir()
	metas, err := ListDrafts(home, ws)
	if err != nil {
		t.Fatalf("ListDrafts on non-existent dir: %v", err)
	}
	if len(metas) != 0 {
		t.Fatal("expected empty list")
	}
}

func TestExpireDraftsNoDir(t *testing.T) {
	home := t.TempDir()
	ws := t.TempDir()
	err := ExpireDrafts(home, ws, time.Hour)
	if err != nil {
		t.Fatalf("ExpireDrafts on non-existent dir: %v", err)
	}
}
```

- [ ] **Step 2: Add ShouldMerge test**

In `agent/evolution/crystallizer_test.go`:
```go
func TestShouldMerge(t *testing.T) {
	// Similar
	newDraft := &Draft{
		DraftFrontmatter: DraftFrontmatter{Name: "zig-module", Tags: []string{"zig", "module"}},
	}
	existing := []DraftMeta{
		{Name: "zig-module-init", Tags: []string{"zig", "module"}},
		{Name: "python-flask", Tags: []string{"python"}},
	}
	if _, merged := ShouldMerge(newDraft, existing); !merged {
		t.Error("should merge with similar zig-module-init")
	}

	// Dissimilar
	newDraft2 := &Draft{
		DraftFrontmatter: DraftFrontmatter{Name: "react-component", Tags: []string{"react", "jsx"}},
	}
	if _, merged := ShouldMerge(newDraft2, existing); merged {
		t.Error("should not merge with dissimlar skills")
	}
}

func TestDedupSimilarityEmpty(t *testing.T) {
	d1 := &Draft{DraftFrontmatter: DraftFrontmatter{Name: "", Tags: []string{}}}
	d2 := &Draft{DraftFrontmatter: DraftFrontmatter{Name: "", Tags: []string{}}}
	if dedupSimilarity(d1, d2) != 0.0 {
		t.Error("empty drafts should have 0 similarity")
	}
}
```

- [ ] **Step 3: Run tests**

```bash
go test ./agent/evolution/ -v
```

Expected: all 22+ tests PASS.

- [ ] **Step 4: Commit**

```bash
git add agent/evolution/
git commit -m "fix(evolution): add tests for RejectDraft, ShouldMerge, empty-dedup, no-dir"
```

---

### Phase 2, Task 3: Build final binary + full test suite

- [ ] **Step 1: Full build and test**

```bash
go build -o zeepx .
go test ./...
```

- [ ] **Step 2: Verify binary works**

```bash
./zeepx --help
```

Expected: shows "zeepx" not "deepx".

- [ ] **Step 3: Final commit**

```bash
git add -A
git commit -m "chore: final build verification, binary zeepx"
```
