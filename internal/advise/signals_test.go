package advise

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// F016-FR-005, research R-04 and R-06.
func TestSignalsFromFixedPaths(t *testing.T) {
	root := tree(map[string]string{
		"go.mod": "module x", "Cargo.toml": "", "package.json": "{}", "pyproject.toml": "",
		"ruff.toml": "", ".prettierrc": "", "Makefile": "all:", ".gitlab-ci.yml": "",
		".github/workflows/": "", ".specify/": "", ".git/": "",
	})
	got := Signals(root, nil)
	want := []string{"ci.github", "ci.gitlab", "config.prettier", "config.ruff", "git.repository",
		"manifest.go", "manifest.node", "manifest.python", "manifest.rust", "speckit"}
	if !slices.Equal(signalIDs(got), want) {
		t.Fatalf("signals %v", signalIDs(got))
	}
	for _, s := range got {
		if s.ID == "manifest.go" && s.File != "go.mod" {
			t.Errorf("manifest.go file %q", s.File)
		}
		if s.ID == "git.repository" && s.File != "" {
			t.Errorf("git.repository file %q", s.File)
		}
	}
	if len(Signals(tree(map[string]string{"Makefile": "all:"}), nil)) != 0 {
		t.Fatal("Makefile alone must give no signal")
	}
}

func TestGitRepositorySignal(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"directory":    {".git/": ""},
		"regular file": {".git": "gitdir: /elsewhere"},
	} {
		if !slices.Contains(signalIDs(Signals(tree(files), nil)), "git.repository") {
			t.Errorf("%s: no git.repository", name)
		}
	}
	for name, files := range map[string]map[string]string{
		"symbolic link": {".git": "->elsewhere"},
		"absent":        {},
	} {
		if slices.Contains(signalIDs(Signals(tree(files), nil)), "git.repository") {
			t.Errorf("%s: git.repository given", name)
		}
	}
}

func TestConstitutionMatch(t *testing.T) {
	const path = ".specify/memory/constitution.md"
	match := func(content string) (Signal, bool) {
		for _, s := range Signals(tree(map[string]string{path: content}), nil) {
			if s.ID == "constitution.cross_agent_review" {
				return s, true
			}
		}
		return Signal{}, false
	}
	if s, ok := match("one\ntwo\nWhen Cross-Agent Review is required\n"); !ok || s.Line != 3 || s.File != path {
		t.Fatalf("case-insensitive match %+v %v", s, ok)
	}
	if s, ok := match("café\nñ cross-agent review"); !ok || s.Line != 2 {
		t.Fatalf("non-ASCII before the match %+v %v", s, ok)
	}
	for _, miss := range []string{"cross-agent  review", "cross agent review", "cross-\nagent review", "nothing"} {
		if _, ok := match(miss); ok {
			t.Errorf("matched %q", miss)
		}
	}
	big := strings.Repeat("x", 1<<20) + "\ncross-agent review"
	if _, ok := match(big); ok {
		t.Fatal("matched past the 1 MiB limit")
	}
	if _, ok := match("->elsewhere"); ok {
		t.Fatal("followed a symbolic link")
	}
}

// This repository's own constitution matches at line 85 (research R-06).
func TestConstitutionMatchThisRepository(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range Signals(os.DirFS(root), nil) {
		if s.ID == "constitution.cross_agent_review" {
			if s.Line != 85 {
				t.Fatalf("line %d, want 85", s.Line)
			}
			return
		}
	}
	t.Fatal("no match in this repository")
}
