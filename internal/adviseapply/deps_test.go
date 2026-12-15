package adviseapply

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/testutil/sourcecheck"
)

// The only writer of Feature 016 depends on the advisor and the standard
// library only: no store, Git, agent or process code (F016-FR-028, R-12).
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

func TestAdviseApplyDependencies(t *testing.T) {
	for _, goos := range []string{"darwin", "linux", "windows"} {
		cmd := exec.Command("go", "list", "-deps", "./internal/adviseapply")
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
		if !deps["github.com/germanmunozs/ai-dev/internal/advise"] {
			t.Errorf("GOOS=%s: internal/adviseapply does not use internal/advise", goos)
		}
		for _, forbidden := range forbiddenDeps {
			if deps[forbidden] {
				t.Errorf("GOOS=%s: internal/adviseapply depends on %s", goos, forbidden)
			}
		}
		for dep := range deps {
			// winfs gives the Windows name and spelling rules (Feature
			// 020, T097); it holds no store and starts no process.
			if goos == "windows" && dep == "github.com/germanmunozs/ai-dev/internal/winfs" {
				continue
			}
			if strings.HasPrefix(dep, "github.com/germanmunozs/ai-dev/") && dep != "github.com/germanmunozs/ai-dev/internal/advise" &&
				dep != "github.com/germanmunozs/ai-dev/internal/adviseapply" {
				t.Errorf("GOOS=%s: internal/adviseapply depends on %s", goos, dep)
			}
		}
	}
}

// Writes happen only in the apply files.
func TestAdviseApplyWritesOnlyInApply(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") || strings.HasPrefix(file, "apply") {
			continue
		}
		checked++
		for _, err := range sourcecheck.CheckWriteCalls(file, nil) {
			t.Error(err)
		}
	}
	t.Logf("%d files outside apply*.go checked", checked)
}
