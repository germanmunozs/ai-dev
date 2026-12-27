package gitprocess

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// isolateProcessGroup starts Git in its own console process group, so the
// person's Ctrl-C reaches ai-dev, which defers it (INT-01), but never Git
// in the middle of an operation, as Setpgid does on POSIX.
func isolateProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
}
