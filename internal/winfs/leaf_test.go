package winfs

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestLeaf: winfs imports no internal package and no network package, so
// the boundaries that allow it (internal/update's) stay what they were.
func TestLeaf(t *testing.T) {
	names, err := filepath.Glob("*.go")
	if err != nil || len(names) == 0 {
		t.Fatalf("%v %v", names, err)
	}
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range file.Imports {
			imported, _ := strconv.Unquote(spec.Path.Value)
			if strings.Contains(imported, "/internal/") || imported == "net" || strings.HasPrefix(imported, "net/") || imported == "crypto/tls" {
				t.Errorf("%s imports %s", name, imported)
			}
		}
	}
}
