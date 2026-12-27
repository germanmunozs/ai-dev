package gitmanager

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// WritePlanOutput on Windows, through planoutput's Windows writer: a new
// file outside the project, never overwritten, never inside the project
// under another letter case, and removed after a failure once created.
func TestWritePlanOutputWindows(t *testing.T) {
	project := physicalTempDir(t)
	root, err := ResolveProjectRoot(project, `C:\`)
	if err != nil {
		t.Fatal(err)
	}
	// The parent check with a filesystem 008 classifies; NTFS comes with
	// gitstore's Windows observer (T113).
	supported := func(string) (FilesystemObservation, error) {
		return FilesystemObservation{GOOS: "darwin", FilesystemType: "apfs", MountIdentity: "/ fsid=1:2", DeviceDecimal: "1", InodeDecimal: "2", Local: true}, nil
	}
	req := PlanOutputRequest{WorkingDir: filepath.FromSlash(project), Inspection: GitInspection{ProjectIdentity: root.Identity}, ObserveFilesystem: supported}
	data := []byte(`{"plan":1}`)
	outside := physicalTempDir(t)
	req.Path = filepath.FromSlash(outside + "/plan.json")
	written, rejection := WritePlanOutput(req, data)
	if rejection != nil {
		t.Fatalf("write: %+v", rejection)
	}
	if got, _ := os.ReadFile(filepath.FromSlash(written)); string(got) != string(data) {
		t.Fatalf("output %q at %s", got, written)
	}
	if _, rejection := WritePlanOutput(req, []byte("other")); rejection == nil || rejection.Reason != ReasonOutputExists {
		t.Fatalf("second write: %+v", rejection)
	}
	for _, path := range []string{project + "/plan.json", strings.ToUpper(project) + "/plan.json"} {
		req.Path = filepath.FromSlash(path)
		if _, rejection := WritePlanOutput(req, data); rejection == nil || rejection.Reason != ReasonUnsafeOutputPath {
			t.Errorf("%s: %+v", path, rejection)
		}
	}
	for name, path := range map[string]string{"reserved name": outside + "/CON.json", "trailing dot": outside + "/plan.json."} {
		req.Path = filepath.FromSlash(path)
		if _, rejection := WritePlanOutput(req, data); rejection == nil || rejection.Reason != ReasonUnsafeOutputPath {
			t.Errorf("%s: %+v", name, rejection)
		}
	}
	req.ObserveFilesystem = func(string) (FilesystemObservation, error) {
		return FilesystemObservation{GOOS: "linux", FilesystemType: "tmpfs", MountIdentity: "tmp", DeviceDecimal: "1", InodeDecimal: "2", Local: true}, nil
	}
	req.Path = filepath.FromSlash(outside + "/unsupported.json")
	if _, rejection := WritePlanOutput(req, data); rejection == nil || rejection.Reason != ReasonUnsafeOutputPath {
		t.Errorf("unsupported filesystem: %+v", rejection)
	}
	req.ObserveFilesystem = supported
	original := planOutputWrite
	t.Cleanup(func() { planOutputWrite = original })
	planOutputWrite = func(file *os.File, data []byte) error {
		_, _ = file.Write(data[:len(data)/2])
		return errors.New("disk full")
	}
	req.Path = filepath.FromSlash(outside + "/partial.json")
	if _, rejection := WritePlanOutput(req, data); rejection == nil || rejection.Reason != ReasonOutputFailed {
		t.Fatalf("failed write: %+v", rejection)
	}
	if _, err := os.Lstat(req.Path); !os.IsNotExist(err) {
		t.Fatal("a partial plan file was left")
	}
}
