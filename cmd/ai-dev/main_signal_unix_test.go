//go:build unix

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/germanmunozs/ai-dev/internal/testutil/exe"
	"github.com/germanmunozs/ai-dev/internal/testutil/fakeagent"
)

func TestCommandHandledInterruptStopsChildBeforeExitAndReportsExecutionFailed(t *testing.T) {
	repoRoot, bin := buildCommand(t)
	// SIGINT from the terminal, SIGTERM from kill and SIGHUP from a closed
	// terminal are all handled interrupts (FR-025).
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP} {
		t.Run(sig.String(), func(t *testing.T) {
			assertInterruptStopsChild(t, repoRoot, bin, sig)
		})
	}
}

func assertInterruptStopsChild(t *testing.T, repoRoot, bin string, sig syscall.Signal) {
	temp := t.TempDir()
	pidFile := filepath.Join(temp, "child.pid")
	releaseFile := filepath.Join(temp, "never-release")
	pathDir := t.TempDir()
	fakeagent.Install(t, pathDir, "claude")

	cmd := exec.Command(bin, "agent", "run", "claude-code", "wait for cancellation")
	cmd.Dir = repoRoot
	cmd.Env = append(os.Environ(),
		"PATH="+pathDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"AI_DEV_FAKE_MODE=stream",
		"AI_DEV_FAKE_RELEASE="+releaseFile,
		"AI_DEV_FAKE_PID="+pidFile,
	)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start ai-dev: %v", err)
	}
	pid := waitForFixturePID(t, pidFile)
	if err := cmd.Process.Signal(sig); err != nil {
		t.Fatalf("signal ai-dev: %v", err)
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		exitErr, ok := err.(*exec.ExitError)
		if !ok || exitErr.ExitCode() != 1 {
			t.Fatalf("ai-dev wait error = %v, want exit 1", err)
		}
	case <-time.After(7 * time.Second):
		t.Fatal("ai-dev did not exit after handled interrupt")
	}
	if err := syscall.Kill(pid, 0); err == nil || !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("child pid %d still exists after ai-dev exit; signal check error = %v", pid, err)
	}
	if stdout.String() != "stdout-before-exit\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if got := stderr.String(); !strings.Contains(got, "stderr-before-exit\n") ||
		!strings.Contains(got, "outcome=execution_failed agent=claude-code") ||
		strings.Contains(got, "outcome=agent_succeeded") {
		t.Fatalf("stderr = %q", got)
	}
}

// A stdin pipe that is never closed must not make agent run deaf to
// interrupts, with or without an argument (FR-005, FR-025).
func TestCommandInterruptWhileStdinStaysOpenReportsExecutionFailed(t *testing.T) {
	repoRoot, bin := buildCommand(t)
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		for _, args := range [][]string{{"claude-code", "argument instruction"}, {"claude-code"}} {
			t.Run(fmt.Sprintf("%v/%d-args", sig, len(args)), func(t *testing.T) {
				reader, writer, err := os.Pipe()
				if err != nil {
					t.Fatal(err)
				}
				defer writer.Close()
				cmd := exec.Command(bin, append([]string{"agent", "run"}, args...)...)
				cmd.Dir = repoRoot
				cmd.Stdin = reader
				var stdout, stderr strings.Builder
				cmd.Stdout = &stdout
				cmd.Stderr = &stderr
				if err := cmd.Start(); err != nil {
					t.Fatalf("start ai-dev: %v", err)
				}
				reader.Close()
				// No marker says the read has begun; give the process time
				// to install its handlers and block on stdin.
				time.Sleep(500 * time.Millisecond)
				if err := cmd.Process.Signal(sig); err != nil {
					t.Fatalf("signal ai-dev: %v", err)
				}
				done := make(chan error, 1)
				go func() { done <- cmd.Wait() }()
				select {
				case err := <-done:
					exitErr, ok := err.(*exec.ExitError)
					if !ok || exitErr.ExitCode() != 1 {
						t.Fatalf("ai-dev wait error = %v, want exit 1; stderr = %q", err, stderr.String())
					}
				case <-time.After(5 * time.Second):
					_ = cmd.Process.Kill()
					t.Fatal("ai-dev still waiting on stdin after the interrupt")
				}
				if stdout.String() != "" {
					t.Fatalf("stdout = %q", stdout.String())
				}
				if got := stderr.String(); !strings.Contains(got, "outcome=execution_failed agent=claude-code") ||
					!strings.Contains(got, "instruction read interrupted") {
					t.Fatalf("stderr = %q", got)
				}
			})
		}
	}
}

// buildCommand builds ai-dev from this checkout into a temporary directory.
func buildCommand(t *testing.T) (repoRoot, bin string) {
	t.Helper()
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	bin = filepath.Join(t.TempDir(), exe.Name("ai-dev"))
	build := exec.Command("go", "build", "-o", bin, "./cmd/ai-dev")
	build.Dir = repoRoot
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build command: %v\n%s", err, output)
	}
	return repoRoot, bin
}

func waitForFixturePID(t *testing.T, path string) int {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		contents, err := os.ReadFile(path)
		if err == nil {
			pid, err := strconv.Atoi(strings.TrimSpace(string(contents)))
			if err != nil {
				t.Fatalf("parse fixture pid: %v", err)
			}
			return pid
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("fixture did not write pid file %s", path)
	return 0
}
