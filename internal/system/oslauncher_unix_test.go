//go:build unix

package system

import (
	"context"
	"errors"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/germanmunozs/ai-dev/internal/testutil/fakeagent"
)

func TestOSLauncherCancellationStopsChildBeforeWaitReturns(t *testing.T) {
	temp := t.TempDir()
	releaseFile := filepath.Join(temp, "never-release")
	pidFile := filepath.Join(temp, "pid")
	stdout := newObservedWriter("stdout-before-exit\n")
	ctx, cancel := context.WithCancel(context.Background())
	handle, err := (OSLauncher{}).Launch(ctx, Spec{
		Name:   fakeagent.Build(t),
		Args:   []string{"stream", releaseFile, pidFile, "0"},
		Stdout: stdout,
	})
	if err != nil {
		t.Fatalf("Launch() error = %v", err)
	}
	waitObserved(t, stdout.observed, "stdout marker")
	pid := waitForPID(t, pidFile)

	cancel()
	done := make(chan struct{})
	var status ExitStatus
	var waitErr error
	go func() {
		status, waitErr = handle.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(7 * time.Second):
		t.Fatal("Wait() did not return after cancellation")
	}
	if waitErr == nil {
		t.Fatal("Wait() error = nil after cancellation")
	}
	if !status.Canceled {
		t.Fatalf("status = %#v, want cancellation recorded", status)
	}
	if status.Exited && status.ExitCode == 0 {
		t.Fatalf("status = %#v after cancellation", status)
	}
	if err := syscall.Kill(pid, 0); err == nil || !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("child pid %d still exists after Wait; signal check error = %v", pid, err)
	}
}
