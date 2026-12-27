package gitprocess

import (
	"context"
	"errors"
	"os/exec"
	"testing"
	"time"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
	"golang.org/x/sys/windows"
)

// T100 (Feature 020, research R-11): Git runs in its own console process
// group, so the person's Ctrl-C reaches ai-dev, which defers it, and never
// Git in the middle of an operation, as Setpgid does on POSIX.
func TestIsolateProcessGroupWindows(t *testing.T) {
	cmd := exec.Command("git")
	isolateProcessGroup(cmd)
	if cmd.SysProcAttr == nil || cmd.SysProcAttr.CreationFlags&windows.CREATE_NEW_PROCESS_GROUP == 0 {
		t.Fatalf("Git is not in its own process group: %+v", cmd.SysProcAttr)
	}
}

func TestRunnerHonorsCancellationWindows(t *testing.T) {
	environment, directory := windowsEnvironment(t)
	system, err := windows.GetSystemDirectory()
	if err != nil {
		t.Fatal(err)
	}
	ping := gitForm(t, system) + "/PING.EXE"
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	invocation := gitmanager.GitInvocation{Executable: ping, Args: []string{"-n", "30", "127.0.0.1"}, Directory: string(directory),
		Environment: environment.GitEnvironmentEntries(), StdoutLimit: 1 << 16, StderrLimit: 1 << 16}
	started := time.Now()
	if _, err := (Runner{}).Run(ctx, invocation); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("cancellation not reported: %v", err)
	}
	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Fatalf("cancellation took %s", elapsed)
	}
}
