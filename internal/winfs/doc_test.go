package winfs

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestEmptyOutsideWindows proves research R-02: on macOS and Linux the
// package declares nothing and imports no Windows code, so nothing outside
// Windows can come to depend on it.
func TestEmptyOutsideWindows(t *testing.T) {
	for _, goos := range []string{"darwin", "linux"} {
		ctx := build.Default
		ctx.GOOS, ctx.GOARCH = goos, "amd64"
		pkg, err := ctx.ImportDir(".", 0)
		if err != nil {
			t.Fatalf("%s: %v", goos, err)
		}
		if len(pkg.GoFiles) == 0 {
			t.Fatalf("%s: no files", goos)
		}
		for _, name := range pkg.GoFiles {
			file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(pkg.Dir, name), nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, spec := range file.Imports {
				if path, _ := strconv.Unquote(spec.Path.Value); strings.HasPrefix(path, "golang.org/x/sys") {
					t.Errorf("%s: %s imports %s", goos, name, path)
				}
			}
			for _, decl := range file.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					t.Errorf("%s: %s declares func %s", goos, name, d.Name.Name)
				case *ast.GenDecl:
					if d.Tok != token.IMPORT {
						t.Errorf("%s: %s declares a %s", goos, name, d.Tok)
					}
				}
			}
		}
	}
}
