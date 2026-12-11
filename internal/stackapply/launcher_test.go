//go:build darwin || linux || windows

package stackapply

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/stack"
	"github.com/germanmunozs/ai-dev/internal/system"
)

// F020-FR-008: a generator the launcher refuses as an unsafe batch file is
// unsafe_launcher, naming the program, and nothing reaches the target.
func TestApplyUnsafeLauncher(t *testing.T) {
	parent := physicalTempDir(t)
	target := filepath.Join(parent, "shop")
	plan, refusal := stack.BuildPlan(stack.Request{Target: target, Choice: choice("go", "1.27", "none", "", "go")})
	if refusal != nil {
		t.Fatal(*refusal)
	}
	l := &recordingLauncher{err: &system.UnsafeLauncherError{Path: `C:\tools\go.cmd`, Reason: "argument"}}
	result := Apply(context.Background(), plan, l, Options{LookPath: func(string) (string, error) { return "/bin/true", nil }})
	if result.Outcome != "unsafe_launcher" || result.Subject != "go" {
		t.Fatalf("%+v", result)
	}
	if _, err := os.Lstat(target); err == nil {
		t.Error("the target was created")
	}
	if leftover, _ := filepath.Glob(filepath.Join(parent, ".ai-dev-new-*")); len(leftover) != 0 {
		t.Errorf("staging left: %v", leftover)
	}
}
