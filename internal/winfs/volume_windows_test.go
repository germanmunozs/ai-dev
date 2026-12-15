package winfs

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// F020-FR-003, research R-07, data-model "Volume Facts".
func TestCheckVolumeAcceptsLocalNTFS(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{dir, `\\?\` + dir, filepath.ToSlash(dir)} {
		if err := CheckVolume(p); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
}

func TestCheckVolumeRefusesNetworkPaths(t *testing.T) {
	for _, p := range []string{
		`\\localhost\C$\Windows`, `//localhost/C$/Windows`, `\\?\UNC\localhost\C$\Windows`,
		`\\wsl$\Ubuntu\home`, `\\wsl.localhost\Ubuntu\home`, `\\server\share`,
	} {
		if err := CheckVolume(p); reasonOf(err) != "filesystem_unsupported" {
			t.Errorf("%s: %v, want filesystem_unsupported", p, err)
		}
	}
}

// A drive letter mapped to a share is a network volume, whatever its
// spelling looks like.
func TestCheckVolumeRefusesMappedNetworkDrive(t *testing.T) {
	const drive = "Q:"
	if out, err := exec.Command("net", "use", drive, `\\localhost\C$`).CombinedOutput(); err != nil {
		t.Fatalf("net use: %v: %s", err, out)
	}
	t.Cleanup(func() { _ = exec.Command("net", "use", drive, "/delete", "/y").Run() })
	if err := CheckVolume(drive + `\Windows`); reasonOf(err) != "filesystem_unsupported" {
		t.Errorf("mapped drive: %v, want filesystem_unsupported", err)
	}
}

// A subst drive of a local directory is that local volume.
func TestCheckVolumeAcceptsSubstOfLocalDirectory(t *testing.T) {
	const drive = "S:"
	if out, err := exec.Command("subst", drive, t.TempDir()).CombinedOutput(); err != nil {
		t.Fatalf("subst: %v: %s", err, out)
	}
	t.Cleanup(func() { _ = exec.Command("subst", drive, "/d").Run() })
	if err := CheckVolume(drive + `\`); err != nil {
		t.Errorf("subst of a local directory: %v", err)
	}
}
