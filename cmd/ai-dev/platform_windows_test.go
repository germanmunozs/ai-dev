package main

import (
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// ownProcessGroup starts cmd in its own console process group, which can be
// sent CTRL_BREAK without reaching the test.
func ownProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
}

// stopSignal is how Windows asks a console program to stop, whatever the
// POSIX signal: CTRL_BREAK, which Go delivers as os.Interrupt.
func stopSignal(p *os.Process, _ syscall.Signal) error {
	return windows.GenerateConsoleCtrlEvent(windows.CTRL_BREAK_EVENT, uint32(p.Pid))
}

// onProductionFilesystem reports a local NTFS volume of a fixed disk, the
// only one plan outputs accept on Windows.
func onProductionFilesystem(dir string) bool { return winfs.CheckVolume(dir) == nil }
