package tui

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// tabComplete attempts to complete a file path at the cursor position.
// Returns the completed text and true if a completion was found.
func tabComplete(value string, cursor int) (string, bool) {
	if cursor <= 0 || cursor > len(value) {
		return value, false
	}

	// Extract the "word" before cursor
	textBefore := value[:cursor]
	textAfter := value[cursor:]

	// Find start of the path-like word (back to last whitespace or string start)
	wordStart := cursor - 1
	for wordStart >= 0 {
		ch := textBefore[wordStart]
		if ch == ' ' || ch == '\t' || ch == '\n' {
			break
		}
		wordStart--
	}
	wordStart++ // first char of the word
	prefix := textBefore[wordStart:cursor]

	// Only trigger for path-like prefixes
	if !strings.HasPrefix(prefix, "/") && !strings.HasPrefix(prefix, "./") && !strings.HasPrefix(prefix, "../") && !strings.HasPrefix(prefix, "~/") {
		return value, false
	}

	// Expand ~ to home dir
	expanded := prefix
	if strings.HasPrefix(expanded, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return value, false
		}
		expanded = filepath.Join(home, expanded[2:])
	}

	// Determine base directory and partial name
	dir := filepath.Dir(expanded)
	partial := filepath.Base(expanded)

	if dir == "" {
		dir = "."
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return value, false
	}

	var matches []string
	for _, e := range entries {
		name := e.Name()
		// Skip hidden files unless partial starts with .
		if strings.HasPrefix(name, ".") && !strings.HasPrefix(partial, ".") {
			continue
		}
		if strings.HasPrefix(name, partial) {
			match := name
			if e.IsDir() {
				match += "/"
			}
			matches = append(matches, match)
		}
	}

	if len(matches) == 0 {
		return value, false
	}

	// Sort: directories first, then alphabetically
	sort.Slice(matches, func(i, j int) bool {
		iDir := strings.HasSuffix(matches[i], "/")
		jDir := strings.HasSuffix(matches[j], "/")
		if iDir != jDir {
			return iDir
		}
		return matches[i] < matches[j]
	})

	// Single match: complete it
	if len(matches) == 1 {
		completion := matches[0]
		isDir := strings.HasSuffix(completion, "/")
		// Reconstruct the path with original prefix format
		if strings.HasPrefix(prefix, "./") {
			rel, _ := filepath.Rel(dir, filepath.Join(dir, completion))
			if rel == "" {
				rel = completion
			}
			if isDir && !strings.HasSuffix(rel, "/") {
				rel += "/"
			}
			return textBefore[:wordStart] + "./" + rel + textAfter, true
		} else if strings.HasPrefix(prefix, "~/") {
			home, _ := os.UserHomeDir()
			absPath := filepath.Join(dir, completion)
			if isDir && !strings.HasSuffix(absPath, "/") {
				absPath += "/"
			}
			relToHome, err := filepath.Rel(home, absPath)
			if err == nil && !strings.HasPrefix(relToHome, "..") {
				return textBefore[:wordStart] + "~/" + strings.TrimSuffix(relToHome, "/") + suffixDir(relToHome) + textAfter, true
			}
			return textBefore[:wordStart] + absPath + textAfter, true
		} else {
			completed := filepath.Join(dir, completion)
			if isDir && !strings.HasSuffix(completed, "/") {
				completed += "/"
			}
			return textBefore[:wordStart] + completed + textAfter, true
		}
	}

	// Multiple matches: extend to the longest common prefix
	commonPrefix := matches[0]
	for _, m := range matches[1:] {
		commonPrefix = commonStringPrefix(commonPrefix, m)
	}
	if len(commonPrefix) > len(partial) {
		completed := filepath.Join(dir, commonPrefix)
		if strings.HasSuffix(commonPrefix, "/") && !strings.HasSuffix(completed, "/") {
			completed += "/"
		}
		return textBefore[:wordStart] + completed + textAfter, true
	}

	return value, false
}

// suffixDir returns "/" if path ends with "/", else "".
func suffixDir(path string) string {
	if strings.HasSuffix(path, "/") {
		return "/"
	}
	return ""
}

func commonStringPrefix(a, b string) string {
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}
	for i := 0; i < minLen; i++ {
		if a[i] != b[i] {
			return a[:i]
		}
	}
	return a[:minLen]
}
