//go:build unix

package system

import (
	"os"
	"os/exec"
	"syscall"
	"time"
)

const processStopGracePeriod = 5 * time.Second

// prepare makes cmd the leader of a new process group when group is set.
func prepare(cmd *exec.Cmd, group bool) bool {
	if !group {
		return false
	}
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true
	return true
}

func afterStart(*osHandle) error { return nil }

// interrupt sends SIGINT to the process, or to its whole group.
func interrupt(h *osHandle) error {
	if h.group {
		return syscall.Kill(-h.cmd.Process.Pid, syscall.SIGINT)
	}
	return h.cmd.Process.Signal(os.Interrupt)
}

// release kills every process left in the group; a group with no process
// left is not an error.
func release(h *osHandle) {
	if h.group {
		_ = syscall.Kill(-h.cmd.Process.Pid, syscall.SIGKILL)
	}
}
