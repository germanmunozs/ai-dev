//go:build !windows

package main

import (
	"os"
	"os/exec"
	"syscall"
)

func ownProcessGroup(*exec.Cmd) {}

// stopSignal sends sig.
func stopSignal(p *os.Process, sig syscall.Signal) error { return p.Signal(sig) }
