package stack

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/testutil/sourcecheck"
)

const module = "github.com/germanmunozs/ai-dev/"

// The stack catalog and planner are pure: no process, no store, no Git
// code; their only project import is the advisor (research R-13, SC-006).
var forbiddenDeps = []string{
	"os/exec",
	module + "internal/system",
	module + "internal/gitmanager",
	module + "internal/gitprocess",
	module + "internal/gitstore",
	module + "internal/configstore",
	module + "internal/gatestore",
	module + "internal/workflow",
}

func listDeps(t *testing.T, goos, pkg string) map[string]bool {
	t.Helper()
	cmd := exec.Command("go", "list", "-deps", pkg)
	cmd.Dir = filepath.Join("..", "..")
	cmd.Env = append(os.Environ(), "GOOS="+goos)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("GOOS=%s go list %s: %v\n%s", goos, pkg, err, out)
	}
	deps := map[string]bool{}
	for _, line := range strings.Fields(string(out)) {
		deps[line] = true
	}
	return deps
}

func TestStackDependencies(t *testing.T) {
	for _, goos := range []string{"darwin", "linux", "windows"} {
		deps := listDeps(t, goos, "./internal/stack")
		allowed := listDeps(t, goos, "./internal/advise")
		allowed[module+"internal/stack"] = true
		for dep := range deps {
			if strings.HasPrefix(dep, module) && !allowed[dep] {
				t.Errorf("GOOS=%s: internal/stack depends on %s", goos, dep)
			}
		}
		for _, forbidden := range forbiddenDeps {
			if deps[forbidden] {
				t.Errorf("GOOS=%s: internal/stack depends on %s", goos, forbidden)
			}
		}
	}
}

func TestStackWritesNothingInSource(t *testing.T) {
	sourcecheck.CheckPackageWritesNothing(t, ".")
}
