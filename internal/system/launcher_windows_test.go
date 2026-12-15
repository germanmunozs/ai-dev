package system

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/testutil/fakeagent"
)

// hostileInstructions holds every cmd.exe metacharacter, variable and
// escape, quotes, line breaks and a long value (SC-002).
var hostileInstructions = []string{
	`plain words`, `a & calc & b`, `"&calc&"`, `a | calc`, `a < b > c`, `^&calc`, `%PATH%`, `!PATH!`, `(calc)`,
	`"quoted" and ""doubled""`, `trailing backslash\`, `\"`, "line one\nline two", "carriage\rreturn",
	`%COMSPEC% /c calc`, `a %% b`, strings.Repeat("long & ", 4000),
}

// shimEnvironment installs, in a fresh directory on a fresh PATH, a cmd-shim
// launcher named agent.cmd for node_modules\fake\cli.js, a fake node.exe
// that records its arguments, and a calc.exe sentinel.
func shimEnvironment(t *testing.T) (dir, record, sentinel string) {
	t.Helper()
	dir = t.TempDir()
	rel := `node_modules\fake\cli.js`
	if err := os.MkdirAll(filepath.Join(dir, `node_modules\fake`), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, rel), []byte("#!/usr/bin/env node\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "agent.cmd"), shim(rel), 0o644); err != nil {
		t.Fatal(err)
	}
	fakeagent.Install(t, dir, "node")
	fakeagent.Install(t, dir, "calc")
	record = filepath.Join(t.TempDir(), "argv.json")
	sentinel = filepath.Join(t.TempDir(), "calc-ran")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("SystemRoot")+`\System32`)
	t.Setenv("AI_DEV_FAKE_MODE", "record")
	t.Setenv("AI_DEV_FAKE_RECORD", record)
	t.Setenv("AI_DEV_FAKE_SENTINEL", sentinel)
	return dir, record, sentinel
}

func launchAndWait(t *testing.T, spec Spec) error {
	t.Helper()
	handle, err := (OSLauncher{}).Launch(context.Background(), spec)
	if err != nil {
		return err
	}
	if status, err := handle.Wait(); err != nil || status.ExitCode != 0 {
		t.Fatalf("Wait = %+v, %v", status, err)
	}
	return nil
}

// F020-FR-008, SC-002: through a recognized npm launcher every instruction
// reaches the agent byte for byte, and no command other than it runs.
func TestNpmShimBypassesCmd(t *testing.T) {
	dir, record, sentinel := shimEnvironment(t)
	for _, name := range []string{"agent", filepath.Join(dir, "agent.cmd")} {
		for _, instruction := range hostileInstructions {
			os.Remove(record)
			if err := launchAndWait(t, Spec{Name: name, Args: []string{"-p", instruction}}); err != nil {
				t.Fatalf("%q: %v", instruction, err)
			}
			var argv []string
			data, err := os.ReadFile(record)
			if err != nil || json.Unmarshal(data, &argv) != nil {
				t.Fatalf("%q: no record: %v", instruction, err)
			}
			want := []string{filepath.Join(dir, `node_modules\fake\cli.js`), "-p", instruction}
			if !slices.Equal(argv, want) {
				t.Errorf("%q: node received %q", instruction, argv)
			}
		}
	}
	if _, err := os.Stat(sentinel); err == nil {
		t.Fatal("calc ran: an instruction reached cmd.exe")
	}
}

func TestUnrecognizedBatchFilesAreRefused(t *testing.T) {
	dir, record, sentinel := shimEnvironment(t)
	for name, content := range map[string][]byte{
		"plain.cmd":   []byte("@echo off\r\nnode \"%~dp0\\node_modules\\fake\\cli.js\" %*\r\n"),
		"escape.cmd":  shim(`..\outside.js`),
		"missing.cmd": shim(`node_modules\fake\missing.js`),
		"large.bat":   append(shim(`node_modules\fake\cli.js`), bytes.Repeat([]byte("rem\r\n"), shimLimit)...),
	} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, content, 0o644); err != nil {
			t.Fatal(err)
		}
		err := launchAndWait(t, Spec{Name: path, Args: []string{"a & calc"}})
		var unsafe *UnsafeLauncherError
		if !errors.As(err, &unsafe) || !strings.HasPrefix(err.Error(), "unsafe_launcher: ") {
			t.Errorf("%s: %v, want unsafe_launcher", name, err)
		}
	}
	// The catalog policy runs a batch file only with inert arguments.
	gen := filepath.Join(dir, "gen.cmd")
	if err := os.WriteFile(gen, []byte("@echo off\r\n\"%~dp0node.exe\" %*\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := launchAndWait(t, Spec{Name: gen, Args: []string{"init", "--type=java-application", "-DgroupId=com.example"}, Batch: BatchCatalogArgs}); err != nil {
		t.Fatalf("inert catalog arguments: %v", err)
	}
	for _, arg := range []string{"a & calc", "%PATH%", "x y"} {
		err := launchAndWait(t, Spec{Name: gen, Args: []string{"init", arg}, Batch: BatchCatalogArgs})
		var unsafe *UnsafeLauncherError
		if !errors.As(err, &unsafe) {
			t.Errorf("catalog argument %q: %v, want unsafe_launcher", arg, err)
		}
	}
	if _, err := os.Stat(sentinel); err == nil {
		t.Fatal("calc ran")
	}
	_ = record
}

// The launcher npm itself writes, installed from a packed package with no
// network, is recognized, and real node receives every instruction.
func TestRealNpmShim(t *testing.T) {
	npm, err := exec.LookPath("npm")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("npm is required on the Windows runners: %v", err)
		}
		t.Skip("tool-missing: npm is not installed on this machine")
	}
	pkg, prefix := t.TempDir(), t.TempDir()
	record := filepath.Join(t.TempDir(), "argv.json")
	files := map[string]string{
		"package.json": `{"name":"ai-dev-fake-agent","version":"1.0.0","bin":{"ai-dev-fake-agent":"cli.js"}}`,
		"cli.js":       "#!/usr/bin/env node\nrequire('fs').writeFileSync(process.env.AI_DEV_FAKE_RECORD, JSON.stringify(process.argv.slice(2)))\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(pkg, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(dir string, args ...string) string {
		cmd := exec.Command(npm, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("npm %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	tarball := run(pkg, "pack", "--silent")
	run(pkg, "install", "--global", "--offline", "--no-audit", "--no-fund", "--prefix", prefix, filepath.Join(pkg, tarball))
	launcher := filepath.Join(prefix, "ai-dev-fake-agent.cmd")
	content, err := os.ReadFile(launcher)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := parseCmdShim(content); !ok {
		t.Fatalf("npm's launcher is not recognized:\n%q", content)
	}
	t.Setenv("AI_DEV_FAKE_RECORD", record)
	for _, instruction := range hostileInstructions {
		os.Remove(record)
		if err := launchAndWait(t, Spec{Name: launcher, Args: []string{instruction}}); err != nil {
			t.Fatalf("%q: %v", instruction, err)
		}
		var argv []string
		data, err := os.ReadFile(record)
		if err != nil || json.Unmarshal(data, &argv) != nil || !slices.Equal(argv, []string{instruction}) {
			t.Errorf("%q: node received %q (%v)", instruction, argv, err)
		}
	}
}

// Review R1, R6: the file checked is the file started, whatever spelling
// names it, and a batch file's own path must be inert too.
func TestBatchFileSpellings(t *testing.T) {
	dir, _, sentinel := shimEnvironment(t)
	plain := filepath.Join(dir, "plain.cmd")
	if err := os.WriteFile(plain, []byte("@echo off\r\nnode \"%~dp0\\node_modules\\fake\\cli.js\" %*\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, spec := range []Spec{
		{Name: filepath.Join(dir, "plain")},     // PATHEXT finds plain.cmd
		{Name: plain + "."},                     // Win32 drops the dot
		{Name: plain + " "},                     // and the space
		{Name: "plain", Dir: dir},               // found on the PATH
		{Name: `.\plain`, Dir: dir},             // relative to Dir
		{Name: filepath.Join(dir, "PLAIN.CMD")}, // case
	} {
		spec.Args = []string{"a & calc"}
		err := launchAndWait(t, spec)
		var unsafe *UnsafeLauncherError
		if !errors.As(err, &unsafe) {
			t.Errorf("%+v: %v, want unsafe_launcher", spec, err)
		}
	}
	odd := filepath.Join(t.TempDir(), "Tom&Jerry")
	if err := os.Mkdir(odd, 0o755); err != nil {
		t.Fatal(err)
	}
	gen := filepath.Join(odd, "gen.cmd")
	if err := os.WriteFile(gen, []byte("@echo off\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := launchAndWait(t, Spec{Name: gen, Args: []string{"init"}, Batch: BatchCatalogArgs})
	var unsafe *UnsafeLauncherError
	if !errors.As(err, &unsafe) || !strings.Contains(err.Error(), "path holds") {
		t.Errorf("batch path with &: %v, want unsafe_launcher", err)
	}
	if _, err := os.Stat(sentinel); err == nil {
		t.Fatal("calc ran")
	}
}

// Review R2: OSExecutor.Run applies the catalog policy.
func TestExecutorRunRefusesHostileBatchArguments(t *testing.T) {
	dir, _, sentinel := shimEnvironment(t)
	gen := filepath.Join(dir, "tool.cmd")
	if err := os.WriteFile(gen, []byte("@echo off\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := OSExecutor{}.Run(context.Background(), gen, "-C", `C:\w\a&calc`)
	var unsafe *UnsafeLauncherError
	if !errors.As(err, &unsafe) {
		t.Errorf("Run: %v, want unsafe_launcher", err)
	}
	if _, err := os.Stat(sentinel); err == nil {
		t.Fatal("calc ran")
	}
}
