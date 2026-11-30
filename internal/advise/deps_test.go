package advise

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/testutil/sourcecheck"
)

// The advisor reads only: it depends on no store, no Git or agent process
// code, no report package and no executor (F016-FR-015, F016-FR-028,
// research R-12). internal/agent and internal/projectconfig reach os/exec
// through internal/system, so the caller passes the targets in.
var forbiddenDeps = []string{
	"github.com/germanmunozs/ai-dev/internal/gatestore",
	"github.com/germanmunozs/ai-dev/internal/configstore",
	"github.com/germanmunozs/ai-dev/internal/gitstore",
	"github.com/germanmunozs/ai-dev/internal/gitmanager",
	"github.com/germanmunozs/ai-dev/internal/gitprocess",
	"github.com/germanmunozs/ai-dev/internal/execution",
	"github.com/germanmunozs/ai-dev/internal/workflow",
	"github.com/germanmunozs/ai-dev/internal/gate",
	"github.com/germanmunozs/ai-dev/internal/system",
	"github.com/germanmunozs/ai-dev/internal/report",
	"github.com/germanmunozs/ai-dev/internal/agent",
	"github.com/germanmunozs/ai-dev/internal/projectconfig",
	"os/exec",
}

func TestAdviseDependencies(t *testing.T) {
	for _, goos := range []string{"darwin", "linux", "windows"} {
		cmd := exec.Command("go", "list", "-deps", "./internal/advise")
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
				t.Errorf("GOOS=%s: internal/advise depends on %s", goos, forbidden)
			}
		}
	}
}

func TestAdviseWritesNothingInSource(t *testing.T) {
	sourcecheck.CheckPackageWritesNothing(t, ".")
}
