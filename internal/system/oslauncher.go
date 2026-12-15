package system

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
)

// OSLauncher starts and supervises operating-system processes.
type OSLauncher struct{}

func (OSLauncher) Launch(ctx context.Context, spec Spec) (Handle, error) {
	name, args, err := resolveProgram(spec)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = spec.Dir
	cmd.Stdin = spec.Stdin
	cmd.Stdout = spec.Stdout
	cmd.Stderr = spec.Stderr
	if len(spec.Env) > 0 {
		cmd.Env = mergeEnv(os.Environ(), spec.Env)
	}
	handle := &osHandle{cmd: cmd, group: prepare(cmd, spec.ProcessGroup)}
	cmd.Cancel = func() error {
		err := interrupt(handle)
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
	if err := afterStart(handle); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if ctx.Err() != nil {
			return nil, ctx.Err() // cancelled before it ran (review Q2)
		}
		return nil, err
	}
	return handle, nil
}

type osHandle struct {
	cmd      *exec.Cmd
	canceled atomic.Bool
	group    bool
	//lint:ignore U1000 used on Windows only: the Job Object holding the process tree.
	job uintptr
}

func (h *osHandle) Wait() (ExitStatus, error) {
	err := h.cmd.Wait()
	// Whatever the process left running goes with it.
	release(h)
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
