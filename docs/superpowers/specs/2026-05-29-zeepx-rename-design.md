# Zeepx Rename Design

**Status:** draft
**Date:** 2026-05-29

## Goal

Rename project from `deepx-code` to `zeepx-code`, CLI binary from `deepx` to `zeepx`, Go module from `deepx` to `zeepx`, config directory from `~/.deepx/` to `~/.zeepx/`.

## Scope

| Category | Files | Method |
|----------|-------|--------|
| Go module name | `go.mod` | `s/deepx/zeepx/` |
| All import paths | 40+ `.go` files | `sed s|"deepx/|"zeepx/|g` |
| Config dir constant | `config/config.go:201` | `s/".deepx"/".zeepx"/` |
| Session path | `session/session.go:123` | same |
| Builtin path | `skill/builtin.go:24` | same |
| OCR cache path | `tools/img_ocr.go:58-59` | same |
| Goreleaser project/binary | `.goreleaser.yaml` | manual edit |
| Repo name in version | `tui/version.go:21` | `deepx-code` → `zeepx-code` |
| Version string | `main.go:19` | `deepx` → `zeepx` |
| User agent | `tui/version.go:67` | `deepx-upgrade` → `zeepx-upgrade` |
| Tool string literals | `tools/tools.go` (4 refs) | `s/deepx/zeepx/g` |
| README files | `README.en.md`, `README.md` | full rewrite |
| Install scripts | `scripts/install.sh`, `scripts/install.ps1` | paths + repo |

## Unchanged

- `skill/skill.go` comments — doc existing ecosystem paths (~/.claude/skills etc.)
- `.github/workflows/release.yml` — repo name handled by GitHub UI
- `release/deepx` branch will keep original state for legacy

## Execution

1. `git checkout -b release/deepx && git push` — freeze legacy
2. `git checkout main` — apply all renames
3. `git commit -m "re: rename deepx → zeepx"`
4. Update `.goreleaser.yaml` for new binary name
5. Update install scripts for new repo
6. Rebuild verify
