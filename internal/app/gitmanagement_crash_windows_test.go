package app

import (
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// The interrupt a console sends a process group on Windows is CTRL_BREAK,
// which Go delivers as os.Interrupt (SIGINT). SIGTERM is what Go delivers
// when the console is closed, which a test cannot generate; SIGHUP does not
// exist there (research-git.md G-05.2).
var (
	interruptSignals       = []string{"SIGINT"}
	secondInterruptSignals = []string{"SIGINTx2"}
)

// crashExitCode marks a child that crashNow terminated.
const crashExitCode = 137

// crashNow terminates this process at once, as TerminateProcess does to a
// killed ai-dev: no deferred function, no flush, no cleanup.
func crashNow() {
	windows.TerminateProcess(windows.CurrentProcess(), crashExitCode)
	select {}
}

// signalOwnGroup sends CTRL_BREAK to this process's console process group,
// which it leads (startInOwnGroup).
func signalOwnGroup(syscall.Signal) {
	windows.GenerateConsoleCtrlEvent(windows.CTRL_BREAK_EVENT, uint32(os.Getpid()))
}

// startInOwnGroup makes the child lead its own console process group.
func startInOwnGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
}

// killedByCrash reports a child that crashNow terminated.
func killedByCrash(state *os.ProcessState) bool { return state.ExitCode() == crashExitCode }
