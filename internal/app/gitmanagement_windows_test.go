package app

import (
	"encoding/json"
	"os"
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
