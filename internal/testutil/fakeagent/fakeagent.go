// Package fakeagent builds the fakeagent program (see program/main.go) for
// tests that need a real executable on every platform. It is imported only
// from test files (Feature 020, research R-20).
package fakeagent

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/testutil/exe"
)

var (
	once  sync.Once
	built string
	err   error
)

// Build builds the program once per test binary and returns its path. The
// directory holding it is left in the system temporary directory, since no
// single test owns it.
func Build(t testing.TB) string {
	t.Helper()
	once.Do(func() {
		var dir string
		if dir, err = os.MkdirTemp("", "ai-dev-fakeagent-"); err != nil {
			return
		}
		built = filepath.Join(dir, exe.Name("fakeagent"))
		var out []byte
		if out, err = exec.Command("go", "build", "-o", built, "github.com/germanmunozs/ai-dev/internal/testutil/fakeagent/program").CombinedOutput(); err != nil {
			err = &buildError{err: err, out: string(out)}
		}
	})
	if err != nil {
		t.Fatalf("build fakeagent: %v", err)
	}
	return built
}

// Install copies the program into dir as name (with ".exe" on Windows) and
// returns its path, for tests that need it found by name on a PATH.
func Install(t testing.TB, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(Build(t))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, exe.Name(name))
	if err := os.WriteFile(path, data, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

type buildError struct {
	err error
	out string
}

func (e *buildError) Error() string { return e.err.Error() + "\n" + e.out }
