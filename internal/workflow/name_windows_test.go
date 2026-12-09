package workflow

import (
	"os"
	"path/filepath"
	"testing"
)

// F020-FR-005, T096: on Windows a feature answers to its exact name only.
func TestFeatureNamesOnWindows(t *testing.T) {
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, "specs", "001-feature"), 0o755); err != nil {
		t.Fatal(err)
	}
	root := os.DirFS(repo)
	if !FeatureExists(root, "001-feature") {
		t.Fatal("the feature is not found by its own name")
	}
	for _, id := range []string{"001-FEATURE", "001-Feature", "001-feature.", "001-feature ", "CON", "nul.md", "001-feature:x"} {
		if FeatureExists(root, id) {
			t.Errorf("FeatureExists(%q) = true", id)
		}
	}
	for _, id := range []string{"CON", "x.", "x ", "a:b"} {
		if _, ok := FeatureDir(id); ok {
			t.Errorf("FeatureDir(%q) accepted", id)
		}
	}
}
