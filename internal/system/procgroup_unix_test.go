//go:build unix

package system

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// waitGone reports whether the process pid has ended within the deadline.
func waitGone(pid int, within time.Duration) bool {
	deadline := time.Now().Add(within)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(pid, 0); err == syscall.ESRCH {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

func readPID(t *testing.T, path string) int {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if data, err := os.ReadFile(path); err == nil && strings.TrimSpace(string(data)) != "" {
			pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
			if err != nil {
				t.Fatal(err)
			}
			return pid
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("no pid file")
	return 0
}

// Feature 017 review M1: a process started in its own group leaves no
// descendant behind, whether it is cancelled or exits on its own.
func TestOSLauncherProcessGroup(t *testing.T) {
	for _, c := range []struct {
		name   string
		script string
		cancel bool
	}{
		{"cancelled", "sleep 30 & echo $! > pid; exec sleep 30", true},
		{"exited", "sleep 30 & echo $! > pid; exit 0", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			handle, err := (OSLauncher{}).Launch(ctx, Spec{Name: "/bin/sh", Args: []string{"-c", c.script}, Dir: dir, ProcessGroup: true})
			if err != nil {
				t.Fatal(err)
			}
			grandchild := readPID(t, filepath.Join(dir, "pid"))
			if c.cancel {
				cancel()
			}
			if _, err := handle.Wait(); err != nil && !c.cancel {
				t.Fatalf("Wait: %v", err)
			}
			if !waitGone(grandchild, 3*time.Second) {
				syscall.Kill(grandchild, syscall.SIGKILL)
				t.Fatalf("the grandchild %d survived", grandchild)
			}
		})
	}
}
