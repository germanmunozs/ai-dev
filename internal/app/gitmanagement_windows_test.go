package app

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/gitstore"
)

// T116: the app's Git Management fixtures run on Windows instead of
// skipping, and init inspect runs there through the real engine: the
// project is inspected, and the state root is under LOCALAPPDATA.
func TestGitManagementFixturesRunOnWindows(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if obs, err := gitstore.ObserveFilesystem(base); err != nil || !obs.Local || obs.FilesystemType != "ntfs" {
		t.Fatalf("the runner's temporary directory is not local NTFS: %+v %v", obs, err)
	}
	f := realEngine(t, newGitAppFixtureAt(t, base))
	if err := os.WriteFile(filepath.Join(f.project, "README.md"), []byte("# harness\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var output struct {
		Inspection struct {
			ProjectIdentity struct {
				PhysicalPath string `json:"physical_path_utf8"`
			} `json:"project_identity"`
		} `json:"inspection"`
	}
	code, stdout, stderr := f.run("inspect", "--project-dir", f.project, "--format", "json")
	if code != 0 {
		t.Fatalf("init inspect: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if err := json.Unmarshal([]byte(stdout), &output); err != nil {
		t.Fatalf("inspection %q: %v", stdout, err)
	}
	if !strings.EqualFold(output.Inspection.ProjectIdentity.PhysicalPath, filepath.ToSlash(f.project)) {
		t.Fatalf("project %q, want %q", output.Inspection.ProjectIdentity.PhysicalPath, filepath.ToSlash(f.project))
	}
	if !strings.HasPrefix(filepath.ToSlash(f.stateRoot), filepath.ToSlash(filepath.Join(base, "localappdata"))) {
		t.Fatalf("state root %s is not under the fixture's LOCALAPPDATA", f.stateRoot)
	}
}

// T106/T116 (research-git.md G-03.2): with core.longpaths=false, a
// directory beyond 260 characters makes status an observation error that
// names core.longpaths; with true, the same project inspects without it
// and plans.
func TestLongPathsInspectAndPlanWindows(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatalf("the runner has no Git: %v", err)
	}
	for _, longPaths := range []string{"false", "true"} {
		t.Run("core.longpaths="+longPaths, func(t *testing.T) {
			base, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			f := realEngine(t, newGitAppFixtureAt(t, base))
			cmd := exec.Command(git, "init", "-q", "--initial-branch=main", f.project)
			cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "HOME="+f.home)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git init: %v: %s", err, out)
			}
			deep := f.project
			for len(deep) <= 261 {
				deep = filepath.Join(deep, strings.Repeat("d", 40))
			}
			if err := os.MkdirAll(deep, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(deep, "deep-file.txt"), []byte("x\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(f.home, ".gitconfig"), []byte("[core]\n\tlongpaths = "+longPaths+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			_, stdout, stderr := f.run("inspect", "--project-dir", f.project, "--format", "json")
			var inspected struct {
				Incompatibilities []struct {
					Subject string `json:"subject"`
				} `json:"incompatibilities"`
			}
			if err := json.Unmarshal([]byte(stdout), &inspected); err != nil {
				t.Fatalf("inspection %q: %v", stdout, err)
			}
			refused := false
			for _, incompatibility := range inspected.Incompatibilities {
				refused = refused || strings.Contains(incompatibility.Subject, "core.longpaths")
			}
			if refused != (longPaths == "false") {
				t.Fatalf("core.longpaths=%s: the long path refused %v; stdout %q stderr %q", longPaths, refused, stdout, stderr)
			}
			if longPaths == "true" {
				output := filepath.Join(base, "plan.json")
				if code, stdout, stderr := f.run("plan", "--project-dir", f.project, "--strategy", "basic", "--output", output, "--format", "json"); code != 0 {
					t.Fatalf("plan: exit %d, stdout %q, stderr %q", code, stdout, stderr)
				}
			}
		})
	}
}

// T117 review R2: Windows' environment names are case-insensitive, so a
// lower-case GIT_CONFIG* variable is an override there too.
func TestLowerCaseConfigOverrideWindows(t *testing.T) {
	f := newGitAppFixture(t)
	f.deps.Environ = func() []string { return []string{"git_config_count=1"} }
	_, stdout, _ := f.run("inspect", "--project-dir", f.project, "--format", "json")
	if !strings.Contains(stdout, "GIT_CONFIG environment overrides are present") {
		t.Fatalf("a lower-case override was not seen: %s", stdout)
	}
}
