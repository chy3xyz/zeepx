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

	metas, err := ListDrafts(home, ws)
	if err != nil {
		t.Fatalf("ListDrafts: %v", err)
	}
	if len(metas) != 1 {
		t.Fatalf("expected 1 draft, got %d", len(metas))
	}
	if metas[0].Name != "test-skill" {
		t.Fatalf("name = %q, want test-skill", metas[0].Name)
	}

	loaded, err := LoadDraft(metas[0].Path)
	if err != nil {
		t.Fatalf("LoadDraft: %v", err)
	}
	if loaded.Body != d.Body {
		t.Fatal("body mismatch")
	}

	if err := PromoteDraft(home, ws, loaded, metas[0].Path); err != nil {
		t.Fatalf("PromoteDraft: %v", err)
	}

	skillPath := filepath.Join(home, ".zeepx", "skills", "evolved", "test-skill", "SKILL.md")
	if _, err := os.Stat(skillPath); os.IsNotExist(err) {
		t.Fatalf("SKILL.md not created at %s", skillPath)
	}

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

	if err := ExpireDrafts(home, ws, 0); err != nil {
		t.Fatalf("ExpireDrafts: %v", err)
	}

	metas, _ := ListDrafts(home, ws)
	if len(metas) != 0 {
		t.Fatalf("expected 0 drafts after immediate expiry, got %d", len(metas))
	}
}

func TestListEvolved(t *testing.T) {
	home := t.TempDir()
	ws := t.TempDir()

	// Nothing yet
	metas := ListEvolved(home, ws)
	if len(metas) != 0 {
		t.Fatalf("expected 0 evolved, got %d", len(metas))
	}

	// Promote a draft
	d := &Draft{
		DraftFrontmatter: DraftFrontmatter{Name: "my-skill", Description: "My skill", Scope: "global", Tags: []string{"go"}},
		Body:             "# My Skill\nDo stuff.",
	}
	if err := SaveDraft(home, ws, d); err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	metas, _ = ListDrafts(home, ws)
	loaded, _ := LoadDraft(metas[0].Path)
	if err := PromoteDraft(home, ws, loaded, metas[0].Path); err != nil {
		t.Fatalf("PromoteDraft: %v", err)
	}

	evolved := ListEvolved(home, ws)
	if len(evolved) != 1 {
		t.Fatalf("expected 1 evolved, got %d", len(evolved))
	}
	if evolved[0].Name != "my-skill" {
		t.Errorf("name = %q", evolved[0].Name)
	}
}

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
		t.Fatal("expected empty list for non-existent dir")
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
