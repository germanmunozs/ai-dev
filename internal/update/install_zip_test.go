package update

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type zipEntry struct {
	name string
	body string
	dir  bool
	size uint64 // a declared uncompressed size, when not 0
}

func zipOf(t *testing.T, entries ...zipEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name, Method: zip.Store}
		if e.dir {
			h.SetMode(os.ModeDir | 0o755)
		} else {
			h.SetMode(0o755)
		}
		if e.size != 0 {
			h.CRC32 = 0
			h.CompressedSize64, h.UncompressedSize64 = uint64(len(e.body)), e.size
			w, err := zw.CreateRaw(h)
			if err != nil {
				t.Fatal(err)
			}
			w.Write([]byte(e.body))
			continue
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(e.body))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// F020-FR-019, research R-17: the Windows archive's ai-dev.exe is
// extracted, and an archive that names it otherwise is archive_invalid.
func TestExtractZipBinary(t *testing.T) {
	extract := func(archive []byte) (string, error) {
		path := filepath.Join(t.TempDir(), "a.zip")
		if err := os.WriteFile(path, archive, 0o600); err != nil {
			t.Fatal(err)
		}
		dst, err := os.CreateTemp(t.TempDir(), "staged")
		if err != nil {
			t.Fatal(err)
		}
		defer dst.Close()
		err = extractZipBinary(path, dst)
		data, _ := os.ReadFile(dst.Name())
		return string(data), err
	}
	got, err := extract(zipOf(t, zipEntry{name: "CHANGELOG.md", body: "c"}, zipEntry{name: "LICENSE", body: "l"}, zipEntry{name: "ai-dev.exe", body: newBinary}))
	if err != nil || got != newBinary {
		t.Fatalf("good archive: %q, %v", got, err)
	}
	for name, archive := range map[string][]byte{
		"not a zip":           []byte("not a zip"),
		"no ai-dev.exe":       zipOf(t, zipEntry{name: "LICENSE", body: "l"}),
		"ai-dev.exe a dir":    zipOf(t, zipEntry{name: "ai-dev.exe/", dir: true}),
		"twice":               zipOf(t, zipEntry{name: "ai-dev.exe", body: "a"}, zipEntry{name: "ai-dev.exe", body: "b"}),
		"dot dot backslash":   zipOf(t, zipEntry{name: `..\evil.exe`, body: "x"}, zipEntry{name: "ai-dev.exe", body: "a"}),
		"dot dot slash":       zipOf(t, zipEntry{name: "sub/../../evil", body: "x"}, zipEntry{name: "ai-dev.exe", body: "a"}),
		"absolute":            zipOf(t, zipEntry{name: "/evil", body: "x"}, zipEntry{name: "ai-dev.exe", body: "a"}),
		"drive":               zipOf(t, zipEntry{name: `C:\evil`, body: "x"}, zipEntry{name: "ai-dev.exe", body: "a"}),
		"declared oversized":  zipOf(t, zipEntry{name: "ai-dev.exe", body: "a", size: archiveLimit + 1}),
		"declared truncation": zipOf(t, zipEntry{name: "ai-dev.exe", body: "abc", size: 10}),
	} {
		_, err := extract(archive)
		var e *Error
		if !errors.As(err, &e) || e.Reason != ArchiveInvalid {
			t.Errorf("%s: %v, want archive_invalid", name, err)
		}
	}
}

// The Windows asset is chosen by its .zip name, and checked against
// SHA256SUMS like the others.
func TestInstallChoosesTheWindowsZip(t *testing.T) {
	if got := AssetName(Version{0, 8, 0}, "windows", "arm64"); got != "ai-dev_v0.8.0_windows_arm64.zip" {
		t.Errorf("asset %s", got)
	}
	if got := AssetName(Version{0, 8, 0}, "linux", "amd64"); got != "ai-dev_v0.8.0_linux_amd64.tar.gz" {
		t.Errorf("asset %s", got)
	}
	r := &release{tag: "v0.7.0", archive: zipOf(t, zipEntry{name: "ai-dev.exe", body: newBinary})}
	r.sums = sumLine(r.archive, AssetName(Version{0, 7, 0}, "windows", "amd64"))
	src, requested := serveAsset(t, r, AssetName(Version{0, 7, 0}, "windows", "amd64"))
	target, _ := installed(t)
	exec := &fakeExec{reports: versionJSON("v0.7.0")}
	if _, err := Install(context.Background(), src, exec, target, Version{0, 7, 0}, "windows", "amd64", func(string) {}); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(target); string(data) != newBinary || requested.Load() != 1 {
		t.Fatalf("installed %q after %d requests", data, requested.Load())
	}
	// The staged binary was run for its version as an .exe.
	if len(exec.calls) != 1 || filepath.Ext(exec.calls[0][0]) != ".exe" {
		t.Errorf("version check %v", exec.calls)
	}
}

// On Windows gh runs only as an .exe: a batch gh would run through cmd.exe
// (F020-FR-008, review R7), so it is skipped with its own note.
func TestInstallRunsOnlyAnExeGHOnWindows(t *testing.T) {
	asset := AssetName(Version{0, 7, 0}, "windows", "amd64")
	for gh, run := range map[string]bool{`C:\tools\gh.exe`: true, `C:\tools\gh.EXE`: true, `C:\tools\gh.cmd`: false, `C:\tools\gh.bat`: false} {
		r := &release{tag: "v0.7.0", archive: zipOf(t, zipEntry{name: "ai-dev.exe", body: newBinary})}
		r.sums = sumLine(r.archive, asset)
		src, _ := serveAsset(t, r, asset)
		target, _ := installed(t)
		exec := &fakeExec{reports: versionJSON("v0.7.0"), ghPath: gh}
		var lines []string
		res, err := Install(context.Background(), src, exec, target, Version{0, 7, 0}, "windows", "amd64", func(s string) { lines = append(lines, s) })
		if err != nil {
			t.Fatalf("%s: %v", gh, err)
		}
		ran := false
		for _, call := range exec.calls {
			ran = ran || call[0] == gh
		}
		want := map[bool]string{true: "verified", false: "skipped_no_gh"}[run]
		if ran != run || res.Attestation != want {
			t.Errorf("%s: ran %v, attestation %s, lines %q", gh, ran, res.Attestation, lines)
		}
		if !run && !slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, "not an .exe") }) {
			t.Errorf("%s: no note in %q", gh, lines)
		}
	}
}
