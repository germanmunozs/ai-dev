package system

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"
)

const processStopGracePeriod = 5 * time.Second

// OSLauncher starts and supervises operating-system processes.
type OSLauncher struct{}

func (OSLauncher) Launch(ctx context.Context, spec Spec) (Handle, error) {
	cmd := exec.CommandContext(ctx, spec.Name, spec.Args...)
	cmd.Dir = spec.Dir
	cmd.Stdin = spec.Stdin
	cmd.Stdout = spec.Stdout
	cmd.Stderr = spec.Stderr
	if len(spec.Env) > 0 {
		cmd.Env = mergeEnv(os.Environ(), spec.Env)
	}
	handle := &osHandle{cmd: cmd, group: spec.ProcessGroup && setProcessGroup(cmd)}
	cmd.Cancel = func() error {
		var err error
		if handle.group {
			err = signalGroup(cmd.Process.Pid, os.Interrupt)
		} else {
			err = cmd.Process.Signal(os.Interrupt)
		}
		if err == nil {
			handle.canceled.Store(true)
		}
		if err != nil && cmd.ProcessState != nil && cmd.ProcessState.Exited() {
			return os.ErrProcessDone
		}
		return err
	}
	cmd.WaitDelay = processStopGracePeriod
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return handle, nil
}

type osHandle struct {
	cmd      *exec.Cmd
	canceled atomic.Bool
	group    bool
}

func (h *osHandle) Wait() (ExitStatus, error) {
	err := h.cmd.Wait()
	if h.group {
		// Whatever the process left running in its group goes with it.
		killGroup(h.cmd.Process.Pid)
	}
	if h.cmd.ProcessState == nil {
		return ExitStatus{}, err
	}
	return ExitStatus{
		Exited:   h.cmd.ProcessState.Exited(),
		ExitCode: h.cmd.ProcessState.ExitCode(),
		Canceled: h.canceled.Load(),
	}, err
}

// mergeEnv returns base with each NAME=value entry of extra added, or
// replacing every base entry of the same name.
func mergeEnv(base, extra []string) []string {
	replaced := map[string]bool{}
	for _, entry := range extra {
		name, _, _ := strings.Cut(entry, "=")
		replaced[name] = true
	}
	merged := make([]string, 0, len(base)+len(extra))
	for _, entry := range base {
		name, _, _ := strings.Cut(entry, "=")
		if !replaced[name] {
			merged = append(merged, entry)
		}
	}
	return append(merged, extra...)
}
