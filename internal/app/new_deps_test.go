package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// SC-006, F017-FR-019, research R-11: `ai-dev new` creates no repository,
// writes no agent configuration and records no Workflow or Human Gate
// state. Its source imports none of the packages that do, and uses only
// gitmanager's read-only plan-output checks, as `advise plan` does.
func TestNewImportsNoWriter(t *testing.T) {
	forbidden := []string{"gitprocess", "gitstore", "configstore", "gatestore", "workflow", "gate", "projectconfig"}
	allowedGitManager := []string{"CheckPathBytes", "ProductionParentCheck"}
	files, err := filepath.Glob("new*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no files: %v", err)
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		gitmanagerName := ""
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			last := path[strings.LastIndex(path, "/")+1:]
			if strings.HasPrefix(path, "github.com/germanmunozs/ai-dev/internal/") && slices.Contains(forbidden, last) {
				t.Errorf("%s imports %s", name, path)
			}
			if last == "gitmanager" {
				gitmanagerName = "gitmanager"
				if imp.Name != nil {
					gitmanagerName = imp.Name.Name
				}
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok && gitmanagerName != "" && id.Name == gitmanagerName && !slices.Contains(allowedGitManager, sel.Sel.Name) {
					t.Errorf("%s uses gitmanager.%s", name, sel.Sel.Name)
				}
			}
			return true
		})
	}
}
