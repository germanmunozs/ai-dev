package app

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
)

// TestGitManagementRefusesOnWindows proves F020-FR-020: until v0.9.0, Git
// Management on native Windows keeps the platform_unsupported refusal of
// any unsupported platform, text, exit code and output stream alike, and
// only its detail differs, naming the release and WSL2. With GOOS set the
// test runs on every host; on Windows the composition is the real one.
func TestGitManagementRefusesOnWindows(t *testing.T) {
	dir := t.TempDir()
	plan, output := filepath.Join(dir, "plan.json"), filepath.Join(dir, "out.json")
	if err := os.WriteFile(plan, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	commands := map[string][]string{
		"inspect":      {"inspect"},
		"inspect json": {"inspect", "--format", "json"},
		"plan":         {"plan", "--project-dir", dir, "--strategy", "basic", "--initialize-repository", "--output", output},
		"plan json":    {"plan", "--project-dir", dir, "--strategy", "basic", "--initialize-repository", "--output", output, "--format", "json"},
		"apply":        {"apply", "--plan", plan, "--confirm-plan", "x", "--authorization-id", "y"},
		"reconcile":    {"reconcile", "--plan", plan, "--authorization-id", "y"},
	}
	run := func(goos string, args []string) (int, string, string) {
		deps := DefaultGitManagementDependencies()
		deps.GOOS = goos
		var stdout, stderr bytes.Buffer
		code := RunGitInit(context.Background(), args, deps, bytes.NewReader(nil), false, &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}
	const elsewhere = "unsupported operating system freebsd"
	for name, args := range commands {
		t.Run(name, func(t *testing.T) {
			code, stdout, stderr := run("windows", args)
			if code != 1 || stdout != "" || !strings.Contains(stderr, "platform_unsupported") || !strings.Contains(stderr, gitmanager.WindowsDeferral) {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
			}
			otherCode, otherOut, otherErr := run("freebsd", args)
			if otherCode != code || otherOut != stdout || strings.Replace(stderr, gitmanager.WindowsDeferral, elsewhere, 1) != otherErr {
				t.Fatalf("Windows: exit %d %q; elsewhere: exit %d %q", code, stderr, otherCode, otherErr)
			}
		})
	}

	// The cockpit's Repository area shows the same refusal.
	deps := DefaultGitManagementDependencies()
	deps.GOOS = "windows"
	if _, err := (cockpitSource{git: deps}).LoadRepository(context.Background()); err == nil ||
		!strings.Contains(err.Error(), "platform_unsupported") || !strings.Contains(err.Error(), gitmanager.WindowsDeferral) {
		t.Fatalf("repository area: %v", err)
	}

	// git commit validate runs no Git and keeps no state: it is not Git
	// Management's refusal and works on Windows as elsewhere.
	var stdout bytes.Buffer
	if code := RunGitCommitValidate([]string{"--message", "feat: add windows support", "--format", "json"}, &stdout, &bytes.Buffer{}); code != 0 || !strings.Contains(stdout.String(), `"valid":true`) {
		t.Fatalf("git commit validate on %s: exit %d, %q", runtime.GOOS, code, stdout.String())
	}
}
