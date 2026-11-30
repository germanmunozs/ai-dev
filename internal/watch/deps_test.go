package watch

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/testutil/sourcecheck"
)

// The watch command cannot write state: neither this package nor the
// watcher adapter depends on a store, the Git manager, agent execution, the
// reports (which depend on both) or the executor (F015-FR-019, F015-FR-020,
// research R-03, owner decision 1).
var forbiddenDeps = []string{
	"github.com/germanmunozs/ai-dev/internal/gatestore",
	"github.com/germanmunozs/ai-dev/internal/configstore",
	"github.com/germanmunozs/ai-dev/internal/gitstore",
	"github.com/germanmunozs/ai-dev/internal/gitmanager",
	"github.com/germanmunozs/ai-dev/internal/gitprocess",
	"github.com/germanmunozs/ai-dev/internal/execution",
	"github.com/germanmunozs/ai-dev/internal/report",
	"github.com/germanmunozs/ai-dev/internal/system",
	"os/exec",
}

func TestWatchDependencies(t *testing.T) {
	for _, goos := range []string{"darwin", "linux", "windows"} {
		cmd := exec.Command("go", "list", "-deps", "./internal/watch", "./internal/fswatch")
		cmd.Dir = filepath.Join("..", "..")
		cmd.Env = append(os.Environ(), "GOOS="+goos)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("GOOS=%s go list: %v\n%s", goos, err, out)
		}
		deps := map[string]bool{}
		for _, line := range strings.Fields(string(out)) {
			deps[line] = true
		}
		for _, forbidden := range forbiddenDeps {
			if deps[forbidden] {
				t.Errorf("GOOS=%s: internal/watch or internal/fswatch depends on %s", goos, forbidden)
			}
		}
	}
}

func TestWatchWritesNothingInSource(t *testing.T) {
	// The write-call checker moved to sourcecheck, unchanged (016 R-12).
	for _, dir := range []string{".", filepath.Join("..", "fswatch")} {
		sourcecheck.CheckPackageWritesNothing(t, dir)
	}
}
