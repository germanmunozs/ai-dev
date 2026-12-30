package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows/registry"

	"github.com/germanmunozs/ai-dev/internal/testutil/fakeagent"
)

// psRelease is a release stand-in for scripts/install.ps1: the layout
// release.yml publishes, served over HTTP from a local server, with the
// /latest redirect GitHub answers.
type psRelease struct {
	server  *httptest.Server
	version string
	files   map[string][]byte // name → content under /download/<version>/
	// onAsset, when set, runs before the archive is served: the script's
	// temporary directory exists by then.
	onAsset func()
}

func (r *psRelease) url() string { return r.server.URL + "/releases" }

func (r *psRelease) asset() string {
	return fmt.Sprintf("ai-dev_%s_windows_%s.zip", r.version, runtime.GOARCH)
}

// zipWith packs entries, name → content, in order.
func zipWith(t *testing.T, entries ...[2]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		w, err := zw.Create(e[0])
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(e[1]))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// newPSRelease serves version with an archive holding binary (the bytes
// of an ai-dev.exe) and a SHA256SUMS listing it.
func newPSRelease(t *testing.T, version string, binary []byte) *psRelease {
	t.Helper()
	r := &psRelease{version: version, files: map[string][]byte{}}
	archive := zipWith(t, [2]string{"LICENSE", "license\n"}, [2]string{"ai-dev.exe", string(binary)})
	r.files[r.asset()] = archive
	r.files["SHA256SUMS"] = []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(archive), r.asset()))
	mux := http.NewServeMux()
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, "/releases/tag/"+r.version, http.StatusFound)
	})
	mux.HandleFunc("/releases/tag/", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "release page") })
	mux.HandleFunc("/releases/download/"+version+"/", func(w http.ResponseWriter, req *http.Request) {
		data, ok := r.files[strings.TrimPrefix(req.URL.Path, "/releases/download/"+version+"/")]
		if !ok {
			http.NotFound(w, req)
			return
		}
		if r.onAsset != nil && strings.HasSuffix(req.URL.Path, "/"+r.asset()) {
			r.onAsset()
		}
		w.Write(data)
	})
	r.server = httptest.NewServer(mux)
	t.Cleanup(r.server.Close)
	return r
}

// powerShells are the PowerShells to run install.ps1 with: Windows
// PowerShell 5.1 always, PowerShell 7 when installed (required in CI).
func powerShells(t *testing.T) []string {
	t.Helper()
	shells := []string{filepath.Join(os.Getenv("SystemRoot"), `System32\WindowsPowerShell\v1.0\powershell.exe`)}
	if pwsh, err := exec.LookPath("pwsh"); err == nil {
		shells = append(shells, pwsh)
	} else if os.Getenv("AI_DEV_REQUIRE_PWSH") == "1" {
		t.Fatal("pwsh is not installed")
	}
	return shells
}

// psProfile is a person's profile for one run: LOCALAPPDATA and TEMP
// inside it, nothing else.
type psProfile struct {
	root, local, temp string
}

func newPSProfile(t *testing.T) psProfile {
	t.Helper()
	root := t.TempDir()
	p := psProfile{root: root, local: filepath.Join(root, "AppData", "Local"), temp: filepath.Join(root, "AppData", "Local", "Temp")}
	for _, dir := range []string{p.temp, filepath.Join(root, "AppData", "Roaming")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func (p psProfile) defaultPrefix() string { return filepath.Join(p.local, "Programs", "ai-dev") }

// runPS runs scripts/install.ps1 with shell, the release stand-in and a
// minimal environment: the system's programs and extraPath on PATH, no gh,
// Go or Git.
func runPS(t *testing.T, shell string, r *psRelease, p psProfile, extraPath string, args ...string) (string, int) {
	t.Helper()
	return runPSEnv(t, shell, r, p, extraPath, nil, args...)
}

// runPSEnv is runPS with extra environment entries.
func runPSEnv(t *testing.T, shell string, r *psRelease, p psProfile, extraPath string, extraEnv []string, args ...string) (string, int) {
	t.Helper()
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", "install.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	path := os.Getenv("SystemRoot") + `\System32;` + os.Getenv("SystemRoot") + `\System32\WindowsPowerShell\v1.0`
	if extraPath != "" {
		path = extraPath + ";" + path
	}
	cmd := exec.Command(shell, append([]string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", script}, args...)...)
	cmd.Env = []string{
		"SystemRoot=" + os.Getenv("SystemRoot"), "SystemDrive=" + os.Getenv("SystemDrive"), "ComSpec=" + os.Getenv("ComSpec"),
		"PATHEXT=" + os.Getenv("PATHEXT"), "PROCESSOR_ARCHITECTURE=" + os.Getenv("PROCESSOR_ARCHITECTURE"),
		"USERPROFILE=" + p.root, "LOCALAPPDATA=" + p.local, "APPDATA=" + filepath.Join(p.root, "AppData", "Roaming"),
		"TEMP=" + p.temp, "TMP=" + p.temp, "PATH=" + path, "AI_DEV_RELEASES_URL=" + r.url(),
	}
	cmd.Env = append(cmd.Env, extraEnv...)
	out, err := cmd.CombinedOutput()
	if exit, ok := err.(*exec.ExitError); ok {
		return string(out), exit.ExitCode()
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(out), 0
}

// profileDigest lists every entry under root but those under skip, with
// its size and, for files, a digest of the content. What PowerShell itself
// writes on start, its caches and its scratch files in TEMP, is left out:
// the script's own temporary directory is checked apart.
func profileDigest(t *testing.T, root string, skip ...string) []string {
	t.Helper()
	var entries []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		for _, s := range skip {
			if p == s || strings.HasPrefix(p, s+`\`) {
				return fs.SkipDir
			}
		}
		line := p
		if d.Type().IsRegular() {
			data, _ := os.ReadFile(p)
			line += fmt.Sprintf(" %x", sha256.Sum256(data))
		}
		entries = append(entries, line)
		return nil
	})
	return entries
}

// holdWorkDir makes r create a file in the script's temporary directory when
// the archive is downloaded, and keep it open without sharing deletion until
// the returned function, or the end of the test, closes it.
func holdWorkDir(t *testing.T, r *psRelease, p psProfile) (release func()) {
	t.Helper()
	var mu sync.Mutex
	handle := syscall.InvalidHandle
	r.onAsset = func() {
		dirs, _ := filepath.Glob(filepath.Join(p.temp, "ai-dev-install-*"))
		if len(dirs) != 1 {
			t.Errorf("temporary directories during the download: %v", dirs)
			return
		}
		name, err := syscall.UTF16PtrFromString(filepath.Join(dirs[0], "held"))
		if err != nil {
			t.Error(err)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		handle, err = syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE,
			syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.CREATE_NEW, syscall.FILE_ATTRIBUTE_NORMAL, 0)
		if err != nil {
			t.Error(err)
		}
	}
	release = func() {
		mu.Lock()
		defer mu.Unlock()
		if handle != syscall.InvalidHandle {
			syscall.CloseHandle(handle)
			handle = syscall.InvalidHandle
		}
	}
	t.Cleanup(release)
	return release
}

func userPath(t *testing.T) string {
	t.Helper()
	k, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, _ := k.GetStringValue("Path")
	return v
}

// F020-FR-018, SC-005, contract "install.ps1": install.ps1 in Windows
// PowerShell 5.1 and PowerShell 7, against a local release stand-in.
func TestInstallPS1(t *testing.T) {
	good, err := os.ReadFile(buildVersion(t, "v9.9.9"))
	if err != nil {
		t.Fatal(err)
	}
	other, err := os.ReadFile(buildVersion(t, "v9.9.8"))
	if err != nil {
		t.Fatal(err)
	}
	for _, shell := range powerShells(t) {
		t.Run(filepath.Base(shell), func(t *testing.T) {
			r := newPSRelease(t, "v9.9.9", good)

			t.Run("default install", func(t *testing.T) {
				p := newPSProfile(t)
				pathBefore := userPath(t)
				// The prefix's parent is created with it; PowerShell's own
				// files are not the script's.
				ignored := []string{filepath.Dir(p.defaultPrefix()), p.temp,
					filepath.Join(p.local, "Microsoft", "Windows", "PowerShell"), filepath.Join(p.local, "Microsoft", "PowerShell")}
				before := profileDigest(t, p.root, ignored...)
				out, code := runPS(t, shell, r, p, "")
				target := filepath.Join(p.defaultPrefix(), "ai-dev.exe")
				want := []string{
					"Platform: windows/" + runtime.GOARCH, "Version: v9.9.9", "Downloading " + r.asset(), "checksum verified",
					"attestation not verified: gh is not installed; only the checksum was verified",
					"installed " + target + " (v9.9.9)", p.defaultPrefix() + " is not on your PATH",
				}
				at := 0
				for _, w := range want {
					i := strings.Index(out[at:], w)
					if i < 0 {
						t.Fatalf("exit %d; output lacks %q in order:\n%s", code, w, out)
					}
					at += i + len(w)
				}
				if code != 0 {
					t.Fatalf("exit %d\n%s", code, out)
				}
				version, err := exec.Command(target, "--version").Output()
				if err != nil || !strings.HasPrefix(string(version), "ai-dev v9.9.9 ") {
					t.Fatalf("installed: %q %v", version, err)
				}
				after := profileDigest(t, p.root, ignored...)
				// Directories PowerShell creates for its caches appear;
				// nothing else may.
				for _, e := range after {
					if !slices.Contains(before, e) && !strings.HasPrefix(e, filepath.Join(p.local, "Microsoft")) &&
						!strings.HasPrefix(e, filepath.Join(p.root, "AppData", "Roaming", "Microsoft")) {
						t.Errorf("appeared outside the prefix: %s", e)
					}
				}
				for _, e := range before {
					if !slices.Contains(after, e) {
						t.Errorf("changed or removed outside the prefix: %s", e)
					}
				}
				if left, _ := filepath.Glob(filepath.Join(p.temp, "ai-dev-install-*")); len(left) != 0 {
					t.Errorf("left in TEMP: %v", left)
				}
				if got := userPath(t); got != pathBefore {
					t.Errorf("the user PATH changed: %q -> %q", pathBefore, got)
				}
			})

			// A file of the temporary directory in use, as a virus scanner
			// leaves it: the script waits for it, and says what it could
			// not remove without failing the installation.
			t.Run("temporary directory in use for a moment", func(t *testing.T) {
				p := newPSProfile(t)
				held := newPSRelease(t, "v9.9.9", good)
				release := holdWorkDir(t, held, p)
				go func() {
					target := filepath.Join(p.defaultPrefix(), "ai-dev.exe")
					for deadline := time.Now().Add(time.Minute); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
						if _, err := os.Stat(target); err == nil {
							break
						}
					}
					time.Sleep(time.Second)
					release()
				}()
				out, code := runPS(t, shell, held, p, "")
				if code != 0 || strings.Contains(out, "cannot remove") {
					t.Fatalf("exit %d\n%s", code, out)
				}
				if left, _ := filepath.Glob(filepath.Join(p.temp, "ai-dev-install-*")); len(left) != 0 {
					t.Errorf("left in TEMP: %v", left)
				}
			})

			t.Run("temporary directory in use", func(t *testing.T) {
				p := newPSProfile(t)
				held := newPSRelease(t, "v9.9.9", good)
				release := holdWorkDir(t, held, p)
				out, code := runPS(t, shell, held, p, "")
				release()
				left, _ := filepath.Glob(filepath.Join(p.temp, "ai-dev-install-*"))
				if code != 0 || len(left) != 1 || !strings.Contains(out, "cannot remove "+left[0]) {
					t.Fatalf("exit %d, left %v\n%s", code, left, out)
				}
			})

			t.Run("usage", func(t *testing.T) {
				for _, args := range [][]string{{"-Version", "v0.6.1-rc1"}, {"-Version", "1.0"}, {"-Bogus"}} {
					out, code := runPS(t, shell, r, newPSProfile(t), "", args...)
					if code != 2 {
						t.Errorf("%v: exit %d, want 2\n%s", args, code, out)
					}
				}
			})

			failures := map[string]func(r *psRelease){
				"checksum mismatch": func(r *psRelease) { r.files[r.asset()] = append(slices.Clone(r.files[r.asset()]), 'x') },
				"missing entry":     func(r *psRelease) { r.files["SHA256SUMS"] = []byte("00  other.zip\n") },
				"wrong version": func(r *psRelease) {
					archive := zipWith(t, [2]string{"ai-dev.exe", string(other)})
					r.files[r.asset()] = archive
					r.files["SHA256SUMS"] = []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(archive), r.asset()))
				},
				"no ai-dev.exe": func(r *psRelease) {
					archive := zipWith(t, [2]string{"LICENSE", "x"})
					r.files[r.asset()] = archive
					r.files["SHA256SUMS"] = []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(archive), r.asset()))
				},
				// Review R4: the script extracts only ai-dev.exe, as ai-dev
				// update does.
				"entry outside the archive": func(r *psRelease) {
					archive := zipWith(t, [2]string{`..\escaped.txt`, "x"}, [2]string{"ai-dev.exe", string(good)})
					r.files[r.asset()] = archive
					r.files["SHA256SUMS"] = []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(archive), r.asset()))
				},
				"ai-dev.exe twice": func(r *psRelease) {
					archive := zipWith(t, [2]string{"ai-dev.exe", string(good)}, [2]string{"ai-dev.exe", string(other)})
					r.files[r.asset()] = archive
					r.files["SHA256SUMS"] = []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(archive), r.asset()))
				},
			}
			for name, spoil := range failures {
				t.Run(name, func(t *testing.T) {
					bad := newPSRelease(t, "v9.9.9", good)
					spoil(bad)
					p := newPSProfile(t)
					out, code := runPS(t, shell, bad, p, "")
					if code != 1 {
						t.Fatalf("exit %d, want 1\n%s", code, out)
					}
					if entries, _ := os.ReadDir(p.defaultPrefix()); len(entries) != 0 {
						t.Errorf("installed %v", entries)
					}
					if entries, _ := os.ReadDir(p.temp); len(entries) != 0 {
						t.Errorf("left in TEMP: %v", entries)
					}
				})
			}

			t.Run("gh verifies the attestation", func(t *testing.T) {
				ghDir := t.TempDir()
				fakeagent.Install(t, ghDir, "gh")
				record := filepath.Join(t.TempDir(), "argv.json")
				// The fake gh records its arguments; the script passes its
				// environment on to it.
				p := newPSProfile(t)
				out, code := runPSEnv(t, shell, r, p, ghDir, []string{"AI_DEV_FAKE_MODE=record", "AI_DEV_FAKE_RECORD=" + record})
				if code != 0 || !strings.Contains(out, "attestation verified") {
					t.Fatalf("exit %d\n%s", code, out)
				}
				data, err := os.ReadFile(record)
				var argv []string
				if err != nil || json.Unmarshal(data, &argv) != nil || len(argv) != 5 || argv[0] != "attestation" || argv[1] != "verify" ||
					!strings.HasSuffix(argv[2], r.asset()) || argv[3] != "--repo" || argv[4] != "germanmunozs/ai-dev" {
					t.Fatalf("gh argv %q, %v", data, err)
				}
			})

			// Review R4: a batch gh would run through cmd.exe; it is not run.
			t.Run("batch gh is not run", func(t *testing.T) {
				ghDir := t.TempDir()
				marker := filepath.Join(ghDir, "ran.txt")
				if err := os.WriteFile(filepath.Join(ghDir, "gh.cmd"), []byte("@echo off\r\necho ran> \"%~dp0ran.txt\"\r\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				out, code := runPS(t, shell, r, newPSProfile(t), ghDir)
				if code != 0 || !strings.Contains(out, "attestation not verified: gh is not an .exe") {
					t.Fatalf("exit %d\n%s", code, out)
				}
				if _, err := os.Stat(marker); !os.IsNotExist(err) {
					t.Fatalf("gh.cmd ran: %v", err)
				}
			})

			t.Run("uninstall", func(t *testing.T) {
				p := newPSProfile(t)
				if out, code := runPS(t, shell, r, p, ""); code != 0 {
					t.Fatalf("install: exit %d\n%s", code, out)
				}
				out, code := runPS(t, shell, r, p, "", "-Uninstall")
				if code != 0 || !strings.Contains(out, "Removed") {
					t.Fatalf("uninstall: exit %d\n%s", code, out)
				}
				if _, err := os.Stat(filepath.Join(p.defaultPrefix(), "ai-dev.exe")); !os.IsNotExist(err) {
					t.Fatalf("still there: %v", err)
				}
				// Something else named ai-dev.exe is not removed.
				impostor := fakeagent.Install(t, p.defaultPrefix(), "ai-dev")
				out, code = runPS(t, shell, r, p, "", "-Uninstall")
				if code != 1 {
					t.Fatalf("impostor: exit %d\n%s", code, out)
				}
				if _, err := os.Stat(impostor); err != nil {
					t.Fatalf("the impostor was removed: %v", err)
				}
			})

			t.Run("over a running ai-dev.exe", func(t *testing.T) {
				p := newPSProfile(t)
				if err := os.MkdirAll(p.defaultPrefix(), 0o755); err != nil {
					t.Fatal(err)
				}
				running := fakeagent.Install(t, p.defaultPrefix(), "ai-dev")
				release, pid := filepath.Join(t.TempDir(), "release"), filepath.Join(t.TempDir(), "pid")
				cmd := exec.Command(running, "stream", release, pid)
				cmd.Env = append(os.Environ(), "AI_DEV_FAKE_MODE=")
				if err := cmd.Start(); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { os.WriteFile(release, nil, 0o600); cmd.Wait() })
				for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
					if _, err := os.Stat(pid); err == nil {
						break
					}
					if time.Now().After(deadline) {
						t.Fatal("the running copy did not start")
					}
				}
				out, code := runPS(t, shell, r, p, "")
				if code != 0 {
					t.Fatalf("exit %d\n%s", code, out)
				}
				version, err := exec.Command(filepath.Join(p.defaultPrefix(), "ai-dev.exe"), "--version").Output()
				if err != nil || !strings.HasPrefix(string(version), "ai-dev v9.9.9 ") {
					t.Fatalf("installed: %q %v", version, err)
				}
			})
		})
	}
}

// TestInstallPS1ReleaseArchive installs the archive scripts/release-archives.sh
// built for this commit (as v0.0.0), served with its SHA256SUMS, in both
// PowerShells: the release's own Windows binary installs and reports its
// version (T073, T078). The windows-evidence workflow sets
// AI_DEV_EVIDENCE_DIST to the archives' directory.
func TestInstallPS1ReleaseArchive(t *testing.T) {
	dist := os.Getenv("AI_DEV_EVIDENCE_DIST")
	if dist == "" {
		t.Skip("tool-missing: AI_DEV_EVIDENCE_DIST, the release archives the windows-evidence workflow builds")
	}
	r := newPSRelease(t, "v0.0.0", nil)
	for _, name := range []string{r.asset(), "SHA256SUMS"} {
		data, err := os.ReadFile(filepath.Join(dist, name))
		if err != nil {
			t.Fatal(err)
		}
		r.files[name] = data
	}
	for _, shell := range powerShells(t) {
		t.Run(filepath.Base(shell), func(t *testing.T) {
			p := newPSProfile(t)
			out, code := runPS(t, shell, r, p, "", "-Version", "v0.0.0")
			t.Logf("install.ps1 output:\n%s", out)
			if code != 0 || !strings.Contains(out, "checksum verified") {
				t.Fatalf("exit %d", code)
			}
			report, err := exec.Command(filepath.Join(p.defaultPrefix(), "ai-dev.exe"), "version", "--format", "json").Output()
			t.Logf("ai-dev.exe version --format json: %s", report)
			if err != nil || !strings.Contains(string(report), `"version":"v0.0.0"`) {
				t.Fatalf("installed binary: %v", err)
			}
			if out, code := runPS(t, shell, r, p, "", "-Uninstall"); code != 0 || !strings.Contains(out, "Removed") {
				t.Fatalf("uninstall: exit %d\n%s", code, out)
			}
		})
	}
}
