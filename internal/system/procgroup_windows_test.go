package system

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/germanmunozs/ai-dev/internal/testutil/fakeagent"
)

var isProcessInJob = windows.NewLazySystemDLL("kernel32.dll").NewProc("IsProcessInJob")

// alive reports whether pid is a running process.
func alive(pid int) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var code uint32
	return windows.GetExitCodeProcess(h, &code) == nil && code == 259 // STILL_ACTIVE
}

func inJob(t *testing.T, pid int, job uintptr) bool {
	t.Helper()
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		t.Fatalf("open %d: %v", pid, err)
	}
	defer windows.CloseHandle(h)
	var result int32
	if r, _, err := isProcessInJob.Call(uintptr(h), job, uintptr(unsafe.Pointer(&result))); r == 0 {
		t.Fatalf("IsProcessInJob: %v", err)
	}
	return result != 0
}

func readPID(t *testing.T, path string) int {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if data, err := os.ReadFile(path); err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
				return pid
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no pid in %s", path)
	return 0
}

// spawnTree launches fakeagent spawn: a process and a child of it, each
// publishing its pid.
func spawnTree(t *testing.T, ctx context.Context, group bool, env ...string) (h *osHandle, parent, child int) {
	t.Helper()
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "pid")
	handle, err := (OSLauncher{}).Launch(ctx, Spec{
		Name: fakeagent.Build(t), Args: []string{"spawn", filepath.Join(dir, "never-release"), pidFile},
		Env: env, ProcessGroup: group,
	})
	if err != nil {
		t.Fatalf("Launch: %v", err)
	}
	h = handle.(*osHandle)
	return h, readPID(t, pidFile), readPID(t, pidFile+".child")
}

// F020-FR-009, research R-11, data-model "Process Tree".
func TestLaunchPutsTheTreeInAJob(t *testing.T) {
	for _, group := range []bool{true, false} {
		ctx, cancel := context.WithCancel(context.Background())
		h, parent, child := spawnTree(t, ctx, group)
		if h.job == 0 || !inJob(t, parent, h.job) || !inJob(t, child, h.job) {
			t.Errorf("group=%t: job %#x, parent in job %t, child in job %t", group, h.job, inJob(t, parent, h.job), inJob(t, child, h.job))
		}
		cancel()
		h.Wait()
		if alive(parent) || alive(child) {
			t.Errorf("group=%t: a process outlived Wait: parent %t, child %t", group, alive(parent), alive(child))
		}
	}
}

func TestCancelSendsCtrlBreakToTheGroup(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	h, parent, child := spawnTree(t, ctx, true)
	cancel()
	start := time.Now()
	status, err := h.Wait()
	if err == nil || !status.Canceled || !status.Exited || status.ExitCode != 130 {
		t.Errorf("Wait = %+v, %v; want the interrupted exit 130", status, err)
	}
	if elapsed := time.Since(start); elapsed > processStopGracePeriod {
		t.Errorf("stopped after %v: CTRL_BREAK was not received", elapsed)
	}
	if alive(parent) || alive(child) {
		t.Errorf("parent %t, child %t alive after Wait", alive(parent), alive(child))
	}
}

func TestCancelTerminatesATreeThatIgnoresInterrupts(t *testing.T) {
	for _, group := range []bool{true, false} {
		ctx, cancel := context.WithCancel(context.Background())
		h, parent, child := spawnTree(t, ctx, group, "AI_DEV_FAKE_IGNORE_INTERRUPT=1")
		cancel()
		start := time.Now()
		status, err := h.Wait()
		elapsed := time.Since(start)
		if err == nil || !status.Canceled {
			t.Errorf("group=%t: Wait = %+v, %v", group, status, err)
		}
		if elapsed < processStopGracePeriod-200*time.Millisecond || elapsed > processStopGracePeriod+5*time.Second {
			t.Errorf("group=%t: stopped after %v, want about %v", group, elapsed, processStopGracePeriod)
		}
		if alive(parent) || alive(child) {
			t.Errorf("group=%t: parent %t, child %t alive after Wait", group, alive(parent), alive(child))
		}
	}
}

func TestANormalExitReleasesTheJob(t *testing.T) {
	handle, err := (OSLauncher{}).Launch(context.Background(), Spec{Name: fakeagent.Build(t), Args: []string{"exit", "3"}})
	if err != nil {
		t.Fatal(err)
	}
	status, _ := handle.Wait()
	if !status.Exited || status.ExitCode != 3 || handle.(*osHandle).job != 0 {
		t.Errorf("status %+v, job %#x", status, handle.(*osHandle).job)
	}
}

// Review Q1: a process the child leaves running when it exits on its own
// keeps running without ProcessGroup, as on POSIX, and is ended with it.
func TestBackgroundProcessesAfterANormalExit(t *testing.T) {
	for _, group := range []bool{false, true} {
		pidFile := filepath.Join(t.TempDir(), "pid")
		handle, err := (OSLauncher{}).Launch(context.Background(), Spec{Name: fakeagent.Build(t), Args: []string{"detach", pidFile}, ProcessGroup: group})
		if err != nil {
			t.Fatal(err)
		}
		if status, err := handle.Wait(); err != nil || status.ExitCode != 0 {
			t.Fatalf("group=%t: %+v, %v", group, status, err)
		}
		child := readPID(t, pidFile+".child")
		if alive(child) == group {
			t.Errorf("group=%t: background child alive=%t", group, alive(child))
		}
		if p, err := os.FindProcess(child); err == nil {
			_ = p.Kill()
		}
	}
}
