// Package sourcecheck refuses file-system write calls in a package's source.
// It is imported only from test files: by Feature 015's watch packages and
// Feature 016's advisor (016 research R-12).
package sourcecheck

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// writeCalls are the calls that change the file system.
var writeCalls = map[string]map[string]bool{
	"os": {"Create": true, "OpenFile": true, "WriteFile": true, "Remove": true, "RemoveAll": true, "Rename": true,
		"Mkdir": true, "MkdirAll": true, "MkdirTemp": true, "CreateTemp": true, "Chmod": true, "Chtimes": true,
		"Chown": true, "Lchown": true, "Link": true, "Symlink": true, "Truncate": true},
	"syscall": {"Flock": true, "Unlink": true, "Rmdir": true, "Rename": true, "Mkdir": true, "Creat": true,
		"Truncate": true, "Ftruncate": true, "Write": true, "Pwrite": true, "Link": true, "Symlink": true,
		"Chmod": true, "Fchmod": true, "Chown": true, "Fchown": true, "Lchown": true,
		// Raw system calls could do any of the above (015 review F11).
		"Syscall": true, "Syscall6": true, "Syscall9": true, "RawSyscall": true, "RawSyscall6": true},
}

// writeMethods are method names that change a file, whatever the receiver
// (015 review F11).
var writeMethods = map[string]bool{"Chmod": true, "Chown": true, "Truncate": true, "WriteAt": true, "Chtimes": true}

// openFlags are the only flags a syscall.Open may use.
var openFlags = map[string]bool{"O_EVTONLY": true, "O_SYMLINK": true, "O_CLOEXEC": true, "O_RDONLY": true, "O_NONBLOCK": true}

// CheckWriteCalls parses one file, from src or from filename when src is
// nil, and returns one error per write call it finds.
func CheckWriteCalls(filename string, src any) []error {
	file, err := parser.ParseFile(token.NewFileSet(), filename, src, 0)
	if err != nil {
		return []error{err}
	}
	aliases := map[string]string{}
	for _, spec := range file.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		name := filepath.Base(path)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		aliases[name] = path
	}
	var findings []error
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok {
			return true
		}
		pkg := aliases[id.Name]
		if writeCalls[pkg][sel.Sel.Name] {
			findings = append(findings, fmt.Errorf("%s: write call %s.%s", filename, pkg, sel.Sel.Name))
		}
		if pkg == "" && writeMethods[sel.Sel.Name] {
			findings = append(findings, fmt.Errorf("%s: write method %s.%s", filename, id.Name, sel.Sel.Name))
		}
		if pkg == "syscall" && sel.Sel.Name == "Open" && len(call.Args) >= 2 {
			findings = append(findings, checkOpenFlags(filename, call.Args[1], aliases)...)
		}
		return true
	})
	return findings
}

// checkOpenFlags accepts only an expression built with | from allowed
// syscall flag selectors; a variable, constant or literal is refused, since
// its value cannot be checked here (015 review F11).
func checkOpenFlags(filename string, expr ast.Expr, aliases map[string]string) []error {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return checkOpenFlags(filename, e.X, aliases)
	case *ast.BinaryExpr:
		if e.Op != token.OR {
			return []error{fmt.Errorf("%s: syscall.Open flags combined with %s", filename, e.Op)}
		}
		return append(checkOpenFlags(filename, e.X, aliases), checkOpenFlags(filename, e.Y, aliases)...)
	case *ast.SelectorExpr:
		if x, ok := e.X.(*ast.Ident); ok && aliases[x.Name] == "syscall" && openFlags[e.Sel.Name] {
			return nil
		}
		return []error{fmt.Errorf("%s: syscall.Open flag %s", filename, e.Sel.Name)}
	}
	return []error{fmt.Errorf("%s: syscall.Open flags not built from allowed selectors", filename)}
}

// TB is the part of testing.TB that CheckPackageWritesNothing uses.
type TB interface {
	Helper()
	Error(args ...any)
	Fatal(args ...any)
}

// CheckPackageWritesNothing reports every write call in the non-test Go
// files of dir.
func CheckPackageWritesNothing(t TB, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		for _, finding := range CheckWriteCalls(filepath.Join(dir, name), nil) {
			t.Error(finding)
		}
	}
}
