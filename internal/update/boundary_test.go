package update

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// networkImports are the packages through which a program reaches the
// network directly.
var networkImports = []string{"net", "net/http", "net/url", "crypto/tls"}

// localSockets are the files allowed to import net for a local socket
// only: Neovim's Unix socket (Feature 014; on Windows a named pipe, which
// needs no net). TestEditorDialsUnixOnly keeps them local.
var localSockets = map[string]bool{"internal/editor/dial_unix.go": true}

// TestOnlyUpdateUsesTheNetwork proves the plan's boundary gate: outside
// internal/update, no production file imports a network package, and
// internal/update imports no internal package but internal/system and, on
// Windows, the leaf package internal/winfs (Feature 020, research R-02).
func TestOnlyUpdateUsesTheNetwork(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("module root not found: %v", err)
	}
	self := filepath.Join(root, "internal", "update")
	checked := 0
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "testdata" || d.Name() == "specs") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		checked++
		inUpdate := filepath.Dir(path) == self
		rel, _ := filepath.Rel(root, path)
		for _, spec := range file.Imports {
			imported, _ := strconv.Unquote(spec.Path.Value)
			if imported == "net" && localSockets[filepath.ToSlash(rel)] {
				continue
			}
			for _, n := range networkImports {
				if imported == n && !inUpdate {
					t.Errorf("%s imports %s", path, imported)
				}
			}
			if inUpdate && strings.Contains(imported, "/internal/") && !strings.HasSuffix(imported, "/internal/system") && !strings.HasSuffix(imported, "/internal/winfs") {
				t.Errorf("%s imports %s", path, imported)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked < 100 {
		t.Fatalf("only %d files checked", checked)
	}
}

// TestEditorDialsUnixOnly: the one file allowed to import net dials only
// Unix sockets.
func TestEditorDialsUnixOnly(t *testing.T) {
	for file := range localSockets {
		src, err := os.ReadFile(filepath.Join("..", "..", file))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(src), "\n") {
			if strings.Contains(line, "net.Dial") && !strings.Contains(line, `"unix"`) {
				t.Errorf("%s: %s", file, strings.TrimSpace(line))
			}
			if strings.Contains(line, "net.Listen") {
				t.Errorf("%s listens: %s", file, strings.TrimSpace(line))
			}
		}
	}
}
