package system

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/testutil/fakeagent"
)

func TestOSExecutorLookPath(t *testing.T) {
	executor := OSExecutor{}
	path, err := executor.LookPath("go")
	if err != nil {
		t.Fatalf("LookPath(go): %v", err)
	}
	if path == "" {
		t.Fatal("LookPath(go) returned empty path")
	}
}

func TestOSExecutorRunPropagatesStdoutAndErrors(t *testing.T) {
	script := fakeagent.Build(t)
	t.Setenv("AI_DEV_FAKE_MODE", "print")

	executor := OSExecutor{}
	out, err := executor.Run(context.Background(), script, "fixed output", "ok")
	if err != nil || out != "fixed output" {
		t.Fatalf("Run success = (%q, %v), want (%q, nil)", out, err, "fixed output")
	}
	out, err = executor.Run(context.Background(), script, "preserved", "fail")
	if out != "preserved" || err == nil {
		t.Fatalf("Run failure = (%q, %v), want preserved stdout and error", out, err)
	}
	var exitErr interface{ ExitCode() int }
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 7 {
		t.Fatalf("error = %v, want exit code 7", err)
	}
}

func TestOSExecutorRunDoesNotInvokeShell(t *testing.T) {
	executor := OSExecutor{}
	_, err := executor.Run(context.Background(), "command-that-does-not-exist-"+strings.Repeat("x", 8), "$(echo unsafe)")
	if err == nil {
		t.Fatal("Run unexpectedly succeeded")
	}
}
