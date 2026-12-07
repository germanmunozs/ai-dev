//go:build (darwin && !ios) || (linux && !android)

package app

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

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
	bin := filepath.Join(t.TempDir(), "ai-dev")
	build := exec.Command("go", "build", "-ldflags", "-X github.com/germanmunozs/ai-dev/internal/version.Version=v0.6.0", "-o", bin, "./cmd/ai-dev")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	home := t.TempDir()
	dir, ok := updateStateDir(UpdateDependencies{GOOS: runtime.GOOS, LookupEnv: func(k string) (string, bool) {
		return home, k == "HOME"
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
		t.Fatalf("terminal: no notice in %q", out)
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
	// No Setsid or Setctty: when a session leader with a controlling
	// terminal exits, Linux hangs the terminal up and may drop output not
	// yet read, which is where the notice is. The descriptors are still a
	// terminal for the command.
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	slave.Close()
	var out bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 4096)
		for {
			n, err := master.Read(buf)
			out.Write(buf[:n])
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
		t.Fatalf("%v did not end", args)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
	}
	return out.String()
}
