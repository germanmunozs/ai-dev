//go:build !unix

package system

import (
	"os"
	"os/exec"
)

// Process groups are a Unix facility; elsewhere the process is signalled
// alone, as without ProcessGroup.
func setProcessGroup(*exec.Cmd) bool { return false }

func signalGroup(int, os.Signal) error { return nil }

func killGroup(int) {}
