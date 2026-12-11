//go:build !windows

package main

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"

	"github.com/germanmunozs/ai-dev/internal/gitstore"
)

func ownProcessGroup(*exec.Cmd) {}

// stopSignal sends sig.
func stopSignal(p *os.Process, sig syscall.Signal) error { return p.Signal(sig) }

// onProductionFilesystem reports APFS on macOS and ext4 on Linux, local.
func onProductionFilesystem(dir string) bool {
	obs, err := gitstore.ObserveFilesystem(dir)
	return err == nil && obs.Local && obs.FilesystemType == map[string]string{"darwin": "apfs", "linux": "ext4"}[runtime.GOOS]
}

// residentKiB is the process's resident set size in KiB, from ps.
func residentKiB(pid int) (int, error) {
	out, err := exec.Command("ps", "-o", "rss=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(out)))
}
