package app

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/testutil/exe"
)

// buildSetupBinary builds ai-dev for the tests that run it as a
// subprocess: in a pseudo-terminal, a pseudo-console or beside Neovim.
func buildSetupBinary(t *testing.T) string {
	t.Helper()
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), exe.Name("ai-dev"))
	build := exec.Command("go", "build", "-o", bin, "./cmd/ai-dev")
	build.Dir = repoRoot
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build ai-dev: %v\n%s", err, output)
	}
	return bin
}
