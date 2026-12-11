// Package fakeagent builds the fakeagent program (see program/main.go) for
// tests that need a real executable on every platform. It is imported only
// from test files (Feature 020, research R-20).
package fakeagent

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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

// InstallScript installs the POSIX shell script as the program name in dir
// and returns its path. Elsewhere than on Windows it is the script itself.
// On Windows it is name.exe, a copy of the program, beside the script as
// name.sh: with $AI_DEV_FAKE_SH set (ScriptEnv), the program runs the
// script with Git for Windows' sh, so shell fakes run there unchanged.
func InstallScript(t testing.TB, dir, name string, script []byte) string {
	t.Helper()
	if runtime.GOOS != "windows" {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, script, 0o755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	if err := os.WriteFile(filepath.Join(dir, name+".sh"), script, 0o644); err != nil {
		t.Fatal(err)
	}
	return Install(t, dir, name)
}

// ScriptEnv is the environment InstallScript's programs need: on Windows,
// $AI_DEV_FAKE_SH naming Git for Windows' sh; elsewhere nothing. The sh is
// found once per test binary, from the PATH it started with: tests
// replace PATH with their fakes.
func ScriptEnv(t testing.TB) []string {
	t.Helper()
	if runtime.GOOS != "windows" {
		return nil
	}
	shOnce.Do(func() { sh, shErr = findSh() })
	if shErr != nil {
		t.Fatal(shErr)
	}
	return []string{"AI_DEV_FAKE_SH=" + sh}
}

var (
	shOnce sync.Once
	sh     string
	shErr  error
	// startPath is PATH as the test binary started, before any test
	// replaces it.
	startPath = os.Getenv("PATH")
)

// findSh finds Git for Windows' sh, in <root>\usr\bin, above git, found
// as <root>\cmd\git.exe or, on the runners, <root>\<toolchain>\bin\git.exe.
func findSh() (string, error) {
	for _, dir := range filepath.SplitList(startPath) {
		git := filepath.Join(dir, "git.exe")
		if _, err := os.Stat(git); err != nil {
			continue
		}
		for d := dir; d != filepath.Dir(d); d = filepath.Dir(d) {
			candidate := filepath.Join(d, "usr", "bin", "sh.exe")
			if _, err := os.Stat(candidate); err == nil {
				return candidate, nil
			}
		}
		return "", fmt.Errorf("Git for Windows' sh not found above %s", git)
	}
	return "", errors.New("git.exe is not on PATH")
}
