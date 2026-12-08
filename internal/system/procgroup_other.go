//go:build !unix && !windows

package system

import (
	"os"
	"os/exec"
	"time"
)

const processStopGracePeriod = 5 * time.Second

// Process groups are a Unix facility; elsewhere the process is signalled
// alone, as without ProcessGroup.
func prepare(*exec.Cmd, bool) bool { return false }

func afterStart(*osHandle) error { return nil }

func interrupt(h *osHandle) error { return h.cmd.Process.Signal(os.Interrupt) }

func release(*osHandle) {}
