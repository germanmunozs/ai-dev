//go:build (darwin && !ios) || (linux && !android)

package app

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/germanmunozs/ai-dev/internal/testutil/exe"
	"github.com/germanmunozs/ai-dev/internal/update"
)

// TestNoticePTY proves User Story 3 scenarios 1–2 on the real binary: the
// notice follows a command in a terminal, and never reaches a pipe, JSON
// output, or a run with the opt-out or CI set. The cache is fresh, so the
// binary, whose release source is the real one, makes no request.
func TestNoticePTY(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), exe.Name("ai-dev"))
	build := exec.Command("go", "build", "-ldflags", "-X github.com/germanmunozs/ai-dev/internal/version.Version=v0.6.0", "-o", bin, "./cmd/ai-dev")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	home := t.TempDir()
	// The binary's environment holds HOME only, so XDG_STATE_HOME is unset.
	dir, ok := updateStateDir(UpdateDependencies{GOOS: runtime.GOOS, LookupEnv: func(k string) (string, bool) {
		if k == "HOME" {
			return home, true
		}
		return "", false
	}})
	if !ok {
		t.Fatal("no state directory")
	}
	latest := update.Version{Minor: 7}
	if err := update.Save(dir, update.Check{CheckedAt: time.Now(), Latest: &latest}); err != nil {
		t.Fatal(err)
	}
	if c, ok := update.Load(dir, time.Now()); !ok || update.Due(c, ok, time.Now()) {
		t.Fatal("the cache is not fresh; the binary would contact GitHub")
	}
	env := []string{"HOME=" + home, "TERM=xterm", "PATH=/usr/bin:/bin"}
	args := []string{"git", "commit", "validate", "--message", "feat: add x"}
	const notice = "ai-dev: v0.7.0 is available (this is v0.6.0); run: ai-dev update"

	if out := runInPTY(t, bin, env, args...); !strings.Contains(out, notice) {
		c, ok := update.Load(dir, time.Now())
		entries, _ := os.ReadDir(dir)
		version, _ := exec.Command(bin, "version", "--format", "json").Output()
		t.Fatalf("terminal: no notice in %q (cache %+v %v, dir %s holds %v, version %s)", out, c, ok, dir, entries, version)
	}
	for name, extra := range map[string][]string{"opt-out": {noUpdateCheck}, "CI": {"CI=1"}} {
		if out := runInPTY(t, bin, append(append([]string{}, env...), extra...), args...); strings.Contains(out, "is available") {
			t.Errorf("%s: notice in %q", name, out)
		}
	}
	if out := runInPTY(t, bin, env, append(args, "--format", "json")...); strings.Contains(out, "is available") {
		t.Errorf("JSON: notice in %q", out)
	}
	pipe := exec.Command(bin, args...)
	pipe.Env = env
	var stderr bytes.Buffer
	pipe.Stderr = &stderr
	if out, err := pipe.Output(); err != nil || strings.Contains(string(out)+stderr.String(), "is available") {
		t.Errorf("pipe: %v, %q, %q", err, out, stderr.String())
	}
}

// runInPTY runs bin with stdin, stdout and stderr on a pseudo-terminal and
// returns everything it wrote.
func runInPTY(t *testing.T, bin string, env []string, args ...string) string {
	t.Helper()
	master, slave := openPTY(t)
	defer master.Close()
	cmd := exec.Command(bin, args...)
	cmd.Env = env
	// This process keeps the slave open until the reader has drained the
	// command's output, so the reader ends only after the last line, the
	// notice. The descriptors are a terminal for the command.
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	if err := cmd.Start(); err != nil {
		slave.Close()
		t.Fatal(err)
	}
	var mu sync.Mutex
	var out bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 4096)
		for {
			n, err := master.Read(buf)
			mu.Lock()
			out.Write(buf[:n])
			mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	waited := make(chan error, 1)
	go func() { waited <- cmd.Wait() }()
	select {
	case <-waited:
	case <-time.After(20 * time.Second):
		cmd.Process.Kill()
		slave.Close()
		t.Fatalf("%v did not end", args)
	}
	// Let the reader drain what the command wrote, then close the slave so
	// the reader ends.
	time.Sleep(300 * time.Millisecond)
	slave.Close()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
	}
	mu.Lock()
	defer mu.Unlock()
	return out.String()
}
