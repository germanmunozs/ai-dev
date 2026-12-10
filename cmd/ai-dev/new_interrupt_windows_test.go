package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"github.com/germanmunozs/ai-dev/internal/testutil/fakeagent"
)

// F020-FR-009, analysis M3: CTRL_BREAK to ai-dev while a generator runs
// cancels the apply and leaves no process of the generator's tree, even
// one that ignores the interrupt and has started a child.
func TestNewApplyInterruptLeavesNoGenerator(t *testing.T) {
	e := newEnvironment(t)
	parent, plans := newParent(t), newParent(t)
	target, planFile := filepath.Join(parent, "shop"), filepath.Join(plans, "plan.json")
	code, stdout, _ := e.run(t, plans, nil, "new", "plan", "--project-dir", target, "--lang", "go", "--version", "1.27",
		"--build", "go", "--output", planFile, "--format", "json")
	if code != 0 {
		t.Fatalf("plan: %d %s", code, stdout)
	}
	digest := *decodeNew(t, stdout).PlanDigest

	// go is fakeagent itself, first on PATH, without a script beside it.
	spawner := t.TempDir()
	fakeagent.Install(t, spawner, "go")
	pid := filepath.Join(t.TempDir(), "pid")
	env := slices.Clone(e.env)
	for i, v := range env {
		if p, ok := strings.CutPrefix(v, "PATH="); ok {
			env[i] = "PATH=" + spawner + string(os.PathListSeparator) + p
		}
	}
	env = append(env, "AI_DEV_FAKE_MODE=spawn", "AI_DEV_FAKE_RELEASE="+pid+".never", "AI_DEV_FAKE_PID="+pid,
		"AI_DEV_FAKE_IGNORE_INTERRUPT=1")

	cmd := exec.Command(e.bin, "new", "apply", "--plan", planFile, "--confirm-plan", digest, "--format", "json")
	cmd.Dir, cmd.Env = plans, env
	ownProcessGroup(cmd)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pids := []int{waitPID(t, pid), waitPID(t, pid+".child")}
	if err := stopSignal(cmd.Process, syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	err := cmd.Wait()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 2 || decodeNew(t, out.String()).Outcome != "cancelled" {
		t.Fatalf("%v %q", err, out.String())
	}
	for _, p := range pids {
		if running(p) {
			t.Errorf("generator process %d still runs", p)
		}
	}
	if leftover, _ := filepath.Glob(filepath.Join(parent, ".ai-dev-new-*")); len(leftover) != 0 {
		t.Errorf("staging left: %v", leftover)
	}
}

func waitPID(t *testing.T, path string) int {
	t.Helper()
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if data, err := os.ReadFile(path); err == nil {
			if n, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
				return n
			}
		}
	}
	t.Fatalf("no pid in %s", path)
	return 0
}

// running reports a process that has not ended within 5 s.
func running(pid int) bool {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return false // gone
	}
	defer windows.CloseHandle(h)
	event, _ := windows.WaitForSingleObject(h, 5000)
	return event != windows.WAIT_OBJECT_0
}
