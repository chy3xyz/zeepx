package evolution

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// DraftFrontmatter is the YAML frontmatter of an evolved SKILL.md.
type DraftFrontmatter struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Scope       string   `yaml:"scope"` // "global" | "project"
	Tags        []string `yaml:"tags,omitempty"`
}

// Draft is a pending evolution candidate.
type Draft struct {
	DraftFrontmatter `yaml:",inline"`
	Body             string    `yaml:"body"`
	CreatedAt        time.Time `yaml:"created_at"`
}

// DraftMeta is lightweight info for listing.
type DraftMeta struct {
	Name        string
	Description string
	Scope       string
	Tags        []string
	CreatedAt   time.Time
	Path        string
}

// EvolvedSkillMatch is an L2 matching result.
type EvolvedSkillMatch struct {
	Name  string
	Body  string
	Score int
}

// dirs returns evolution-related directory paths.
func dirs(home, workspace string) (draftsDir, archiveDir, evolvedGlobal, evolvedProject string) {
	base := filepath.Join(home, ".deepx", "evolution")
	draftsDir = filepath.Join(base, "drafts")
	archiveDir = filepath.Join(base, "archive")
	evolvedGlobal = filepath.Join(home, ".deepx", "skills", "evolved")
	evolvedProject = filepath.Join(workspace, ".deepx", "skills", "evolved")
	return
}

func dir(which, home, workspace string) string {
	drafts, archive, _, _ := dirs(home, workspace)
	switch which {
	case "drafts":
		return drafts
	case "archive":
		return archive
	default:
		return ""
	}
}

// slugify converts a name to a filesystem-safe slug.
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

// contentHash produces a short content hash for dedup.
func contentHash(name, desc, body string) string {
	h := sha1.New()
	h.Write([]byte(name + "\x00" + desc + "\x00" + body))
	return hex.EncodeToString(h.Sum(nil))[:12]
}

// validateDraft checks required fields.
func validateDraft(d *Draft) error {
	if d.Name == "" {
		return fmt.Errorf("skill name cannot be empty")
	}
	if d.Description == "" {
		return fmt.Errorf("skill description cannot be empty")
	}
	if d.Body == "" {
		return fmt.Errorf("skill body cannot be empty")
	}
	if d.Scope != "global" && d.Scope != "project" {
		return fmt.Errorf("scope must be global or project: %s", d.Scope)
	}
	return nil
}

// SaveDraft writes a draft to the drafts directory. Overwrites if same name exists.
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

// ListDrafts returns all pending drafts, sorted by CreatedAt descending.
func ListDrafts(home, workspace string) ([]DraftMeta, error) {
	draftsDir := dir("drafts", home, workspace)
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
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

// LoadDraft fully loads a draft from its file path.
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

// PromoteDraft approves a draft: writes SKILL.md to evolved dir, moves draft to archive/approved/.
func PromoteDraft(home, workspace string, d *Draft) error {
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
	srcPath := filepath.Join(dir("drafts", home, workspace), slugify(d.Name)+".yaml")
	dstPath := filepath.Join(approvedDir, slugify(d.Name)+".yaml")
	return os.Rename(srcPath, dstPath)
}

// RejectDraft rejects a draft: moves to archive/rejected/.
func RejectDraft(home, workspace string, meta DraftMeta) error {
	_, archiveDir, _, _ := dirs(home, workspace)
	rejectedDir := filepath.Join(archiveDir, "rejected")
	if err := os.MkdirAll(rejectedDir, 0700); err != nil {
		return err
	}
	dstPath := filepath.Join(rejectedDir, slugify(meta.Name)+".yaml")
	return os.Rename(meta.Path, dstPath)
}

// ExpireDrafts moves drafts older than maxAge to archive/expired/.
func ExpireDrafts(home, workspace string, maxAge time.Duration) error {
	draftsDir := dir("drafts", home, workspace)
	_, archiveDir, _, _ := dirs(home, workspace)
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
		if err != nil {
			continue
		}
		if d.CreatedAt.Before(cutoff) {
			_ = os.Rename(path, filepath.Join(expiredDir, e.Name()))
		}
	}
	return nil
}

// splitEvolvedSkill parses a SKILL.md file content into frontmatter and body.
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

// ListEvolved returns metadata for all approved evolved skills (global + project).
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
			fm, _ := splitEvolvedSkill(string(data))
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
		}
	}
	return out
}
