//go:build (darwin && !ios) || (linux && !android)

package app

import (
	"os"
	"os/exec"
	"syscall"
)

// The interrupts a terminal sends to its foreground job.
var (
	interruptSignals       = []string{"SIGINT", "SIGTERM", "SIGHUP"}
	secondInterruptSignals = []string{"SIGINTx2", "SIGTERMx2"}
)

// crashNow kills this process with SIGKILL.
func crashNow() {
	syscall.Kill(os.Getpid(), syscall.SIGKILL)
	select {}
}

// signalOwnGroup sends sig to this process's whole process group.
func signalOwnGroup(sig syscall.Signal) { syscall.Kill(-syscall.Getpgrp(), sig) }

// startInOwnGroup makes the child lead its own process group.
func startInOwnGroup(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

// killedByCrash reports a child that crashNow killed.
func killedByCrash(state *os.ProcessState) bool {
	status, ok := state.Sys().(syscall.WaitStatus)
	return ok && status.Signaled() && status.Signal() == syscall.SIGKILL
}
