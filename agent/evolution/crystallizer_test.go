package evolution

import (
	"testing"
)

func TestParseExtractionResult(t *testing.T) {
	raw := "---\nname: test-skill\ndescription: A test extraction\nscope: global\ntags: [test, extract]\n---\n# Test Skill\nDo this, then that.\n\n## Notes\n- Watch out for X."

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
	if dedupSimilarity(d1, d2) < 0.8 {
		t.Errorf("similarity = %f, want >= 0.8", dedupSimilarity(d1, d2))
	}

	d3 := &Draft{DraftFrontmatter: DraftFrontmatter{Name: "python-flask", Tags: []string{"python", "flask"}}}
	if dedupSimilarity(d1, d3) >= 0.3 {
		t.Errorf("similarity = %f, want < 0.3", dedupSimilarity(d1, d3))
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

func TestForceCrystallize(t *testing.T) {
	c := NewCrystallizer()
	c.ShouldAutoCrystallize(3) // consumes the hour window
	if c.ShouldAutoCrystallize(3) {
		t.Error("rate limited")
	}
	c.ForceCrystallize()
	if !c.ShouldAutoCrystallize(3) {
		t.Error("should trigger after ForceCrystallize reset")
	}
}

func TestCrystallizerBuildPrompt(t *testing.T) {
	snap := SessionSnapshot{
		UserTask:       "Create a new Zig module",
		AssistantReply: "I created the module successfully.",
		ToolCalls:      []string{"Write OK", "Bash OK", "Read OK"},
	}
	prompt := BuildExtractionPrompt(snap)
	if !contains(prompt, "Zig module") {
		t.Error("prompt should contain user task")
	}
	if !contains(prompt, "Write OK") {
		t.Error("prompt should contain tool calls")
	}
	if !contains(prompt, "NO_PATTERN") {
		t.Error("prompt should mention NO_PATTERN")
	}
}

func TestTruncateMultiByte(t *testing.T) {
	s := "你好世界hello世界"
	// 6 runes each for CJK, more than 4 bytes
	result := truncate(s, 4)
	if len([]rune(result)) > 4+3 { // 4 runes + "..."
		t.Errorf("truncated string too long: %q (%d runes)", result, len([]rune(result)))
	}
}

func TestTruncateShort(t *testing.T) {
	s := "hello"
	result := truncate(s, 10)
	if result != s {
		t.Errorf("short string should not be truncated: %q", result)
	}
}

func contains(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestShouldMerge(t *testing.T) {
	// Similar: dedupSimilarity splits on whitespace, so use multi-word names
	// to ensure tokens overlap enough to hit the 0.8 threshold.
	newDraft := &Draft{
		DraftFrontmatter: DraftFrontmatter{Name: "zig module pattern", Tags: []string{"zig", "evolved"}},
	}
	existing := []DraftMeta{
		{Name: "zig module", Tags: []string{"zig", "pattern", "evolved"}},
		{Name: "python flask", Tags: []string{"python"}},
	}
	if _, merged := ShouldMerge(newDraft, existing); !merged {
		t.Error("should merge with similar zig module")
	}

	// Dissimilar
	newDraft2 := &Draft{
		DraftFrontmatter: DraftFrontmatter{Name: "react component", Tags: []string{"react", "jsx"}},
	}
	if _, merged := ShouldMerge(newDraft2, existing); merged {
		t.Error("should not merge with dissimilar skills")
	}
}

func TestDedupSimilarityEmpty(t *testing.T) {
	d1 := &Draft{DraftFrontmatter: DraftFrontmatter{Name: "", Tags: []string{}}}
	d2 := &Draft{DraftFrontmatter: DraftFrontmatter{Name: "", Tags: []string{}}}
	if dedupSimilarity(d1, d2) != 0.0 {
		t.Error("empty drafts should have 0 similarity")
	}
}
