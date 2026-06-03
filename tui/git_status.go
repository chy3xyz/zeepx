package tui

import (
	"os/exec"
	"strings"
)

type gitStatus struct {
	Branch   string
	Ahead    int
	Behind   int
	Added    int
	Modified int
	Deleted  int
	Clean    bool
}

// readGitStatus queries git CLI for branch, ahead/behind, and dirty state
// of the given workspace. Returns nil, error if workspace is not a git repo.
func readGitStatus(workspace string) (*gitStatus, error) {
	// Bail early if not a git repo
	if err := exec.Command("git", "-C", workspace, "rev-parse", "--git-dir").Run(); err != nil {
		return nil, err
	}

	gs := &gitStatus{}

	// Branch name
	if out, err := exec.Command("git", "-C", workspace, "rev-parse", "--abbrev-ref", "HEAD").Output(); err == nil {
		gs.Branch = strings.TrimSpace(string(out))
	}

	// Ahead/behind
	if out, err := exec.Command("git", "-C", workspace, "rev-list", "--count", "--left-right", "@{upstream}...HEAD").Output(); err == nil {
		parts := strings.Split(strings.TrimSpace(string(out)), "\t")
		if len(parts) == 2 {
			gs.Behind = atoi(parts[0])
			gs.Ahead = atoi(parts[1])
		}
	}

	// Dirty state
	if out, err := exec.Command("git", "-C", workspace, "status", "--porcelain").Output(); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			if len(line) < 2 {
				continue
			}
			switch line[0] {
			case '?', 'A':
				gs.Added++
			case 'M', 'R':
				gs.Modified++
			case 'D':
				gs.Deleted++
			}
			// 检查 worktree(未暂存)变更 — git porcelain XY 第二列
			switch line[1] {
			case 'M', 'R':
				gs.Modified++
			case 'D':
				gs.Deleted++
			}
		}
		gs.Clean = len(strings.TrimSpace(string(out))) == 0
	}

	return gs, nil
}

// atoi converts a trimmed decimal string to int without strconv.
func atoi(s string) int {
	var n int
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	return n
}
