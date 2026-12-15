package update

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/germanmunozs/ai-dev/internal/testutil/fakeagent"
)

// windowsRelease serves a zip holding ai-dev.exe for windows/amd64.
func windowsRelease(t *testing.T) *Source {
	t.Helper()
	r := &release{tag: "v0.7.0", archive: zipOf(t, zipEntry{name: "LICENSE", body: "l"}, zipEntry{name: "ai-dev.exe", body: newBinary})}
	asset := AssetName(Version{0, 7, 0}, "windows", "amd64")
	r.sums = sumLine(r.archive, asset)
	src, _ := serveAsset(t, r, asset)
	return src
}

func installWindows(t *testing.T, src *Source, target string) error {
	t.Helper()
	_, err := Install(context.Background(), src, &fakeExec{reports: versionJSON("v0.7.0")}, target, Version{0, 7, 0}, "windows", "amd64", func(string) {})
	return err
}

// leftovers lists the staged and replaced files in dir.
func leftovers(t *testing.T, dir string) []string {
	t.Helper()
	var names []string
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), stagedPrefix) || strings.HasPrefix(e.Name(), oldPrefix) {
			names = append(names, e.Name())
		}
	}
	return names
}

// F020-FR-019, SC-003, research R-17: a running ai-dev.exe is replaced; it
// keeps running from the renamed old file, which CleanupOld removes once
// the process has ended.
func TestInstallReplacesARunningExecutable(t *testing.T) {
	dir := t.TempDir()
	target := fakeagent.Install(t, dir, "ai-dev")
	release, pid := filepath.Join(t.TempDir(), "release"), filepath.Join(t.TempDir(), "pid")
	cmd := exec.Command(target, "stream", release, pid)
	cmd.Env = append(os.Environ(), "AI_DEV_FAKE_MODE=")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(pid); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the running copy did not start")
		}
	}

	if err := installWindows(t, windowsRelease(t), target); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(target); string(data) != newBinary {
		t.Fatalf("installed %q", data)
	}
	if cmd.ProcessState != nil {
		t.Fatal("the running copy ended")
	}
	olds, _ := filepath.Glob(filepath.Join(dir, oldPrefix+"*.exe"))
	if len(olds) != 1 {
		t.Fatalf("old files %v, want the running one", olds)
	}
	CleanupOld(dir) // still running: kept
	if _, err := os.Stat(olds[0]); err != nil {
		t.Fatalf("removed while running: %v", err)
	}

	if err := os.WriteFile(release, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd.Wait()
	CleanupOld(dir)
	if left := leftovers(t, dir); len(left) != 0 {
		t.Errorf("left %v", left)
	}
}

// A failure at either rename leaves the installed file byte-identical and
// nothing beside it (data-model "Executable Replacement (Windows)").
func TestInstallSwapFailures(t *testing.T) {
	for _, step := range []string{"first", "second", "second and the restore"} {
		t.Run(step, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "ai-dev.exe")
			if err := os.WriteFile(target, []byte(installedOK), 0o755); err != nil {
				t.Fatal(err)
			}
			real := rename
			t.Cleanup(func() { rename = real })
			calls := 0
			rename = func(from, to string) error {
				calls++
				switch {
				case step == "first" && calls == 1,
					strings.HasPrefix(step, "second") && calls == 2,
					step == "second and the restore" && calls == 3:
					return errors.New("injected")
				}
				return real(from, to)
			}
			err := installWindows(t, windowsRelease(t), target)
			var e *Error
			if !errors.As(err, &e) || e.Reason != ReplaceFailed {
				t.Fatalf("%v, want replace_failed", err)
			}
			if step == "second and the restore" {
				// The old binary is still beside, under its old- name: the
				// next start's CleanupOld must not remove the only copy.
				olds, _ := filepath.Glob(filepath.Join(dir, oldPrefix+"*.exe"))
				if len(olds) != 1 || !strings.Contains(e.Detail, olds[0]) {
					t.Fatalf("old files %v, detail %q", olds, e.Detail)
				}
				CleanupOld(dir)
				if data, _ := os.ReadFile(olds[0]); string(data) != installedOK {
					t.Fatal("CleanupOld removed the only build")
				}
				return
			}
			if data, _ := os.ReadFile(target); string(data) != installedOK {
				t.Fatalf("installed %q, want the old build", data)
			}
			if left := leftovers(t, dir); len(left) != 0 {
				t.Errorf("left %v", left)
			}
		})
	}
}
