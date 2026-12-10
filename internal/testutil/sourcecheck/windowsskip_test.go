package sourcecheck

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// windowsSkipReason is the plan's "Windows skip list" (Feature 020,
// research R-19): a test may skip on Windows only for one of these reasons.
// not-yet names the task that brings the test to Windows, which must still
// be open in tasks.md; none may remain when the feature is complete.
// tool-missing is an optional tool absent outside CI, where the test fails
// instead.
var windowsSkipReason = regexp.MustCompile(`^(ntfs-name|posix-shell|posix-mechanism|terminal-bytes|no-race|tool-missing|not-yet: (T\d{3})):`)

// doneTasks are the tasks marked [X] in specs/020-windows-native/tasks.md.
func doneTasks(t *testing.T, root string) map[string]bool {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "specs", "020-windows-native", "tasks.md"))
	if err != nil {
		t.Fatal(err)
	}
	done := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^- \[X\] (T\d{3}) `).FindAllStringSubmatch(string(data), -1) {
		done[m[1]] = true
	}
	return done
}

// TestWindowsSkipsHaveAListedReason walks every test file and checks each
// skip that only Windows reaches: in a *_windows_test.go file, or under an
// if whose condition selects Windows.
func TestWindowsSkipsHaveAListedReason(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("module root not found: %v", err)
	}
	done := doneTasks(t, root)
	checked := 0
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "testdata" || d.Name() == "specs") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, src, 0)
		if err != nil {
			return err
		}
		checked++
		rel, _ := filepath.Rel(root, path)
		for _, skip := range windowsSkips(file, src, strings.HasSuffix(path, "_windows_test.go")) {
			m := windowsSkipReason.FindStringSubmatch(skip.reason)
			if m == nil {
				t.Errorf("%s:%d: Windows skip without a listed reason: %q", filepath.ToSlash(rel), fset.Position(skip.pos).Line, skip.reason)
			} else if task := m[2]; task != "" && done[task] {
				t.Errorf("%s:%d: Windows skip waits for %s, which tasks.md marks done: %q", filepath.ToSlash(rel), fset.Position(skip.pos).Line, task, skip.reason)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked < 100 {
		t.Fatalf("only %d test files checked", checked)
	}
}

type skipCall struct {
	pos    token.Pos
	reason string
}

// windowsSkips finds the t.Skip, t.Skipf and t.SkipNow calls reached only
// on Windows.
func windowsSkips(file *ast.File, src []byte, windowsFile bool) []skipCall {
	var found []skipCall
	var walk func(n ast.Node, windows bool)
	walk = func(n ast.Node, windows bool) {
		ast.Inspect(n, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.IfStmt:
				if n.Init != nil {
					walk(n.Init, windows)
				}
				walk(n.Body, windows || selectsWindows(string(src[n.Cond.Pos()-1:n.Cond.End()-1])))
				if n.Else != nil {
					walk(n.Else, windows)
				}
				return false
			case *ast.CallExpr:
				sel, ok := n.Fun.(*ast.SelectorExpr)
				if !ok || !windows || (sel.Sel.Name != "Skip" && sel.Sel.Name != "Skipf" && sel.Sel.Name != "SkipNow") {
					return true
				}
				reason := ""
				if len(n.Args) > 0 {
					if lit, ok := n.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						reason, _ = strconv.Unquote(lit.Value)
					}
				}
				found = append(found, skipCall{pos: n.Pos(), reason: reason})
			}
			return true
		})
	}
	walk(file, windowsFile)
	return found
}

// selectsWindows reports a condition true on Windows alone among the
// platforms ai-dev supports: GOOS equal to "windows", or neither "darwin"
// nor "linux".
func selectsWindows(cond string) bool {
	if !strings.Contains(cond, "GOOS") && !strings.Contains(cond, "goos") {
		return false
	}
	return strings.Contains(cond, `== "windows"`) || (strings.Contains(cond, `!= "darwin"`) && strings.Contains(cond, `!= "linux"`))
}
