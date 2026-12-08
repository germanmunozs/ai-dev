package system

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/germanmunozs/ai-dev/internal/testutil/fakeagent"
)

func TestOSLauncherPropagatesDirectoryArgumentsAndStreams(t *testing.T) {
	workdir := t.TempDir()
	var stdout, stderr bytes.Buffer
	handle, err := (OSLauncher{}).Launch(context.Background(), Spec{
		Name:   fakeagent.Build(t),
		Args:   []string{"exit", "0", "hello world", "$HOME", "line one\nline two"},
		Dir:    workdir,
		Stdout: &stdout,
		Stderr: &stderr,
	})
	if err != nil {
		t.Fatalf("Launch() error = %v", err)
	}
	status, err := handle.Wait()
	if err != nil {
		t.Fatalf("Wait() error = %v", err)
	}
	if !status.Exited || status.ExitCode != 0 {
		t.Fatalf("status = %#v, want normal exit 0", status)
	}
	wantLines := []string{
		"cwd=" + workdir,
		"arg=hello world",
		"arg=$HOME",
		"arg=line one\nline two",
	}
	for _, want := range wantLines {
		if !strings.Contains(stdout.String(), want+"\n") {
			t.Errorf("stdout %q missing %q", stdout.String(), want)
		}
	}
	if stderr.String() != "fixture-stderr\n" {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestOSLauncherReportsNormalNonZeroAndAbnormalTermination(t *testing.T) {
	t.Run("normal non-zero", func(t *testing.T) {
		handle, err := (OSLauncher{}).Launch(context.Background(), Spec{
			Name: fakeagent.Build(t),
			Args: []string{"exit", "7"},
		})
		if err != nil {
			t.Fatalf("Launch() error = %v", err)
		}
		status, err := handle.Wait()
		if err == nil {
			t.Fatal("Wait() error = nil, want exit error")
		}
		if !status.Exited || status.ExitCode != 7 {
			t.Fatalf("status = %#v, want normal exit 7", status)
		}
	})

	t.Run("terminated by signal", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("posix-mechanism: a process killing itself with SIGTERM; Windows has no signal termination")
		}
		handle, err := (OSLauncher{}).Launch(context.Background(), Spec{
			Name: "sh",
			Args: []string{"-c", "kill -TERM $$"},
		})
		if err != nil {
			t.Fatalf("Launch() error = %v", err)
		}
		status, err := handle.Wait()
		if err == nil {
			t.Fatal("Wait() error = nil, want signal error")
		}
		if status.Exited {
			t.Fatalf("status = %#v, want abnormal termination", status)
		}
	})
}

func TestOSLauncherStreamsMarkersBeforeProcessExit(t *testing.T) {
	temp := t.TempDir()
	releaseFile := filepath.Join(temp, "release")
	pidFile := filepath.Join(temp, "pid")
	stdout := newObservedWriter("stdout-before-exit\n")
	stderr := newObservedWriter("stderr-before-exit\n")
	handle, err := (OSLauncher{}).Launch(context.Background(), Spec{
		Name:   fakeagent.Build(t),
		Args:   []string{"stream", releaseFile, pidFile, "0"},
		Stdout: stdout,
		Stderr: stderr,
	})
	if err != nil {
		t.Fatalf("Launch() error = %v", err)
	}

	waitObserved(t, stdout.observed, "stdout marker")
	waitObserved(t, stderr.observed, "stderr marker")
	if err := os.WriteFile(releaseFile, []byte("release\n"), 0o600); err != nil {
		t.Fatalf("release fixture: %v", err)
	}
	status, err := handle.Wait()
	if err != nil || !status.Exited || status.ExitCode != 0 {
		t.Fatalf("Wait() = %#v, %v; want normal exit 0", status, err)
	}
}

type observedWriter struct {
	mu       sync.Mutex
	buffer   bytes.Buffer
	marker   string
	observed chan struct{}
	once     sync.Once
}

func newObservedWriter(marker string) *observedWriter {
	return &observedWriter{marker: marker, observed: make(chan struct{})}
}

func (w *observedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	n, err := w.buffer.Write(p)
	if strings.Contains(w.buffer.String(), w.marker) {
		w.once.Do(func() { close(w.observed) })
	}
	return n, err
}

func waitObserved(t *testing.T, observed <-chan struct{}, name string) {
	t.Helper()
	select {
	case <-observed:
	case <-time.After(2 * time.Second):
		t.Fatalf("%s was not observable before fixture release", name)
	}
}

func waitForPID(t *testing.T, path string) int {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		contents, err := os.ReadFile(path)
		if err == nil {
			pid, err := strconv.Atoi(strings.TrimSpace(string(contents)))
			if err != nil {
				t.Fatalf("parse fixture pid: %v", err)
			}
			return pid
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("fixture did not write pid file %s", path)
	return 0
}

// F017-FR-007: Env adds or replaces entries in the parent's environment;
// its zero value keeps the parent's environment exactly.
func TestOSLauncherEnv(t *testing.T) {
	t.Setenv("AI_DEV_T_INHERITED", "parent")
	t.Setenv("AI_DEV_T_REPLACED", "parent")

	run := func(env []string) []string {
		t.Helper()
		var stdout bytes.Buffer
		handle, err := (OSLauncher{}).Launch(context.Background(), Spec{Name: fakeagent.Build(t), Args: []string{"env"}, Env: env, Stdout: &stdout})
		if err != nil {
			t.Fatalf("Launch() error = %v", err)
		}
		if status, err := handle.Wait(); err != nil || status.ExitCode != 0 {
			t.Fatalf("Wait() = %#v, %v", status, err)
		}
		return strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
	}
	count := func(lines []string, prefix string) (n int, last string) {
		for _, line := range lines {
			if strings.HasPrefix(line, prefix) {
				n, last = n+1, line
			}
		}
		return n, last
	}

	got := run([]string{"AI_DEV_T=1", "AI_DEV_T_REPLACED=child"})
	if n, line := count(got, "AI_DEV_T="); n != 1 || line != "AI_DEV_T=1" {
		t.Errorf("added entry: %d, %q", n, line)
	}
	if n, line := count(got, "AI_DEV_T_REPLACED="); n != 1 || line != "AI_DEV_T_REPLACED=child" {
		t.Errorf("replaced entry: %d, %q", n, line)
	}
	if n, line := count(got, "AI_DEV_T_INHERITED="); n != 1 || line != "AI_DEV_T_INHERITED=parent" {
		t.Errorf("inherited entry: %d, %q", n, line)
	}

	got = run(nil)
	// Windows names the variable Path; its name is case-insensitive there.
	var paths []string
	for _, line := range got {
		if name, value, _ := strings.Cut(line, "="); strings.EqualFold(name, "PATH") && (name == "PATH" || runtime.GOOS == "windows") {
			paths = append(paths, value)
		}
	}
	if len(paths) != 1 || paths[0] != os.Getenv("PATH") {
		t.Errorf("zero Env PATH: %q", paths)
	}
	if n, _ := count(got, "AI_DEV_T="); n != 0 {
		t.Errorf("zero Env added AI_DEV_T")
	}
	if n, line := count(got, "AI_DEV_T_REPLACED="); n != 1 || line != "AI_DEV_T_REPLACED=parent" {
		t.Errorf("zero Env: %d, %q", n, line)
	}
}
