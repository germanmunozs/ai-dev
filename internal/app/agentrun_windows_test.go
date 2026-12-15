package app

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// Contract "agent run — batch launchers" (F020-FR-008): an agent found as
// an unrecognized batch file is refused before anything starts, and doctor,
// agents and setup show why.
func TestAgentRunRefusesAnUnsafeLauncher(t *testing.T) {
	batch := filepath.Join(t.TempDir(), "claude.cmd")
	if err := os.WriteFile(batch, []byte("@echo off\r\nnode cli.js %*\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	executor := &fakeExecutor{paths: map[string]string{"claude": batch}}
	launcher := &appRunLauncher{}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"agent", "run", "claude-code", "a & calc"}, executor, launcher, fstest.MapFS{}, strings.NewReader(""), &stdout, &stderr)
	want := fmt.Sprintf("ai-dev: outcome=execution_failed agent=claude-code reason=%q", "unsafe_launcher: "+batch+
		" is a batch file ai-dev does not recognize; ai-dev never passes an instruction through cmd.exe; install the agent's native executable")
	if code != 1 || launcher.launches != 0 || !strings.Contains(stdout.String()+stderr.String(), want) {
		t.Fatalf("code=%d launches=%d stdout=%q stderr=%q\nwant %q", code, launcher.launches, stdout.String(), stderr.String(), want)
	}

	for _, args := range [][]string{{"agents"}, {"setup", "show"}, {"doctor"}} {
		stdout.Reset()
		stderr.Reset()
		Run(context.Background(), args, executor, launcher, fstest.MapFS{}, strings.NewReader(""), &stdout, &stderr)
		if out := stdout.String(); !strings.Contains(out, "unsafe_launcher") {
			t.Errorf("%v does not show unsafe_launcher: %q", args, out)
		}
	}
}
