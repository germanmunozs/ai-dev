package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/germanmunozs/ai-dev/internal/testutil/fakeagent"
)

// F020-FR-019, research R-17: ai-dev.exe started after an update removes
// the replaced binary beside it, and keeps one a process still runs.
func TestStartRemovesTheReplacedBinary(t *testing.T) {
	dir := t.TempDir()
	data, err := os.ReadFile(buildVersion(t, "v0.7.0"))
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "ai-dev.exe")
	if err := os.WriteFile(target, data, 0o755); err != nil {
		t.Fatal(err)
	}
	idle := filepath.Join(dir, ".ai-dev.old-0001.exe")
	if err := os.WriteFile(idle, data, 0o755); err != nil {
		t.Fatal(err)
	}
	// A replaced binary still running, as the ai-dev that ran the update.
	running := fakeagent.Install(t, dir, ".ai-dev.old-0002")
	release, pid := filepath.Join(t.TempDir(), "release"), filepath.Join(t.TempDir(), "pid")
	cmd := exec.Command(running, "stream", release, pid)
	cmd.Env = append(os.Environ(), "AI_DEV_FAKE_MODE=")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(pid); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the running copy did not start")
		}
	}

	if out, err := exec.Command(target, "--version").CombinedOutput(); err != nil {
		t.Fatalf("ai-dev --version: %v\n%s", err, out)
	}
	if _, err := os.Stat(idle); err == nil {
		t.Error("the replaced binary no process runs was kept")
	}
	if _, err := os.Stat(running); err != nil {
		t.Errorf("the running replaced binary was removed: %v", err)
	}
}
