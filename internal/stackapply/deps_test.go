package stackapply

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const module = "github.com/germanmunozs/ai-dev/"

// The only writer imports only the catalog, the process boundary and what
// they import: no store, Git or Workflow code (research R-13, SC-006).
var forbiddenDeps = []string{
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

func TestStackApplyDependencies(t *testing.T) {
	for _, goos := range []string{"darwin", "linux", "windows"} {
		deps := listDeps(t, goos, "./internal/stackapply")
		allowed := listDeps(t, goos, "./internal/stack")
		for dep := range listDeps(t, goos, "./internal/system") {
			allowed[dep] = true
		}
		allowed[module+"internal/stackapply"] = true
		// The Windows rename onto the target retries a sharing conflict
		// (Feature 020); winfs holds no store.
		allowed[module+"internal/winfs"] = true
		for dep := range deps {
			if strings.HasPrefix(dep, module) && !allowed[dep] {
				t.Errorf("GOOS=%s: internal/stackapply depends on %s", goos, dep)
			}
		}
		for _, forbidden := range forbiddenDeps {
			if deps[forbidden] {
				t.Errorf("GOOS=%s: internal/stackapply depends on %s", goos, forbidden)
			}
		}
	}
}
