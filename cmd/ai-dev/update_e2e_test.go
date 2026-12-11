//go:build darwin || linux || windows

package main

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/germanmunozs/ai-dev/internal/app"
	"github.com/germanmunozs/ai-dev/internal/system"
	"github.com/germanmunozs/ai-dev/internal/testutil/exe"
	"github.com/germanmunozs/ai-dev/internal/update"
)

// updateHelperEnv selects the test binary's helper mode of
// TestUpdateInterruptedBySIGTERM. It exists only in this test binary; the
// release source of ai-dev itself cannot be changed (research R-03).
const updateHelperEnv = "AI_DEV_TEST_UPDATE_HELPER"

func TestMain(m *testing.M) {
	if target := os.Getenv(updateHelperEnv); target != "" {
		os.Exit(updateHelper(target))
	}
	os.Exit(m.Run())
}

// noGH runs real processes but never finds gh, so the end-to-end tests
// never contact GitHub through it.
type noGH struct{ system.OSExecutor }

func (noGH) LookPath(file string) (string, error) {
	if file == "gh" {
		return "", errors.New("not found")
	}
	return exec.LookPath(file)
}

func buildVersion(t *testing.T, version string) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), exe.Name("ai-dev"))
	build := exec.Command("go", "build", "-ldflags", "-X github.com/germanmunozs/ai-dev/internal/version.Version="+version, "-o", bin, "./cmd/ai-dev")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build %s: %v\n%s", version, err, out)
	}
	return bin
}

// standIn serves tag's archive for this platform, holding binary (a zip
// with ai-dev.exe on Windows), and its SHA256SUMS. With stall, the archive
// request blocks and is announced on the channel.
func standIn(binary []byte, tag string, stall chan<- struct{}) (*httptest.Server, *update.Source, error) {
	var buf bytes.Buffer
	if runtime.GOOS == "windows" {
		zw := zip.NewWriter(&buf)
		w, err := zw.Create("ai-dev.exe")
		if err != nil {
			return nil, nil, err
		}
		w.Write(binary)
		zw.Close()
	} else {
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		if err := tw.WriteHeader(&tar.Header{Name: "ai-dev", Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(binary))}); err != nil {
			return nil, nil, err
		}
		tw.Write(binary)
		tw.Close()
		gz.Close()
	}
	archive := buf.Bytes()
	v, ok := update.Parse(tag)
	if !ok {
		return nil, nil, fmt.Errorf("tag %q", tag)
	}
	asset := update.AssetName(v, runtime.GOOS, runtime.GOARCH)
	sum := sha256.Sum256(archive)
	mux := http.NewServeMux()
	server := httptest.NewTLSServer(mux)
	mux.HandleFunc("/owner/repo/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, server.URL+"/owner/repo/releases/tag/"+tag, http.StatusFound)
	})
	base := "/owner/repo/releases/download/" + tag + "/"
	mux.HandleFunc(base+asset, func(w http.ResponseWriter, r *http.Request) {
		if stall != nil {
			stall <- struct{}{}
			<-r.Context().Done()
			return
		}
		w.Write(archive)
	})
	mux.HandleFunc(base+"SHA256SUMS", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%s  %s\n", hex.EncodeToString(sum[:]), asset)
	})
	u, _ := url.Parse(server.URL)
	return server, update.NewSource(server.URL+"/owner/repo", []string{u.Host}, server.Client()), nil
}

func updateDeps(src *update.Source, target, home string) app.UpdateDependencies {
	return app.UpdateDependencies{
		Source: src,
		LookupEnv: func(k string) (string, bool) {
			v, ok := map[string]string{"HOME": home, "LOCALAPPDATA": home}[k]
			return v, ok
		},
		Now:        time.Now,
		Executable: func() (string, error) { return target, nil },
		Version:    func() string { return "v0.6.0" },
		GOOS:       runtime.GOOS,
		GOARCH:     runtime.GOARCH,
		Executor:   noGH{},
	}
}

// TestUpdateEndToEnd proves SC-001: a real v0.6.0 build, updated from a
// local stand-in, is replaced by a real v0.7.0 build that the update ran.
func TestUpdateEndToEnd(t *testing.T) {
	oldBin := buildVersion(t, "v0.6.0")
	newBin, err := os.ReadFile(buildVersion(t, "v0.7.0"))
	if err != nil {
		t.Fatal(err)
	}
	server, src, err := standIn(newBin, "v0.7.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	target := filepath.Join(t.TempDir(), exe.Name("ai-dev"))
	data, _ := os.ReadFile(oldBin)
	if err := os.WriteFile(target, data, 0o755); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := app.RunWithDependencies(context.Background(), []string{"update"}, app.Dependencies{
		Update: updateDeps(src, target, t.TempDir()), Stdout: &stdout, Stderr: &stderr,
	})
	if code != 0 || stderr.Len() != 0 || !strings.Contains(stdout.String(), "to v0.7.0.") {
		t.Fatalf("update: exit %d\n%s\n%s", code, stdout.String(), stderr.String())
	}
	out, err := exec.Command(target, "--version").Output()
	if err != nil || !strings.HasPrefix(string(out), "ai-dev v0.7.0 ") {
		t.Fatalf("after update: %q, %v", out, err)
	}
	if entries, _ := os.ReadDir(filepath.Dir(target)); len(entries) != 1 {
		t.Errorf("leftovers: %v", entries)
	}
}

// TestUpdateInterruptedBySIGTERM proves SC-002 and User Story 1 scenario 5
// with a real signal, CTRL_BREAK on Windows: the old build stays, and no
// staged file or temporary directory remains.
func TestUpdateInterruptedBySIGTERM(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, exe.Name("ai-dev"))
	if err := os.WriteFile(target, []byte("old build\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	helper := exec.Command(os.Args[0], "-test.run=^$")
	helper.Env = append(os.Environ(), updateHelperEnv+"="+target, "TMPDIR="+tmp, "TMP="+tmp, "TEMP="+tmp)
	ownProcessGroup(helper)
	stdout, err := helper.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	helper.Stderr = &stderr
	if err := helper.Start(); err != nil {
		t.Fatal(err)
	}
	ready := make(chan bool, 1)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			if scanner.Text() == "STALLED" {
				ready <- true
			}
		}
		ready <- false
	}()
	select {
	case ok := <-ready:
		if !ok {
			helper.Wait()
			t.Fatalf("helper ended before the download: %s", stderr.String())
		}
	case <-time.After(30 * time.Second):
		helper.Process.Kill()
		t.Fatal("helper never reached the download")
	}
	if err := stopSignal(helper.Process, syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	err = helper.Wait()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || !strings.Contains(stderr.String(), "ai-dev: update: failed: interrupted: ") {
		t.Fatalf("helper: %v\n%s", err, stderr.String())
	}
	if data, _ := os.ReadFile(target); string(data) != "old build\n" {
		t.Errorf("installed file changed: %q", data)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("leftovers next to the installed file: %v", entries)
	}
	if entries, _ := os.ReadDir(tmp); len(entries) != 0 {
		t.Errorf("leftovers in the temporary directory: %v", entries)
	}
}

// updateHelper runs "update" in this process against a stand-in that
// stalls the archive, prints STALLED when the download starts, and returns
// the command's exit code.
func updateHelper(target string) int {
	stall := make(chan struct{})
	_, src, err := standIn([]byte("never sent"), "v0.7.0", stall)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	go func() {
		<-stall
		fmt.Println("STALLED")
	}()
	home, err := os.MkdirTemp("", "home-")
	if err != nil {
		return 3
	}
	defer os.RemoveAll(home)
	return app.RunWithDependencies(context.Background(), []string{"update"}, app.Dependencies{
		Update: updateDeps(src, target, home), Stdout: os.Stdout, Stderr: os.Stderr,
	})
}
