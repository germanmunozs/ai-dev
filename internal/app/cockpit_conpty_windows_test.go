package app

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/testutil/fakeagent"
)

var decidedAtValue = regexp.MustCompile(`"decided_at": "[^"]*"`)

// conptyProject is a project with one feature, as cockpitProject without
// the hostile names, which NTFS cannot store.
func conptyProject(t *testing.T) string {
	t.Helper()
	project := t.TempDir()
	dir := filepath.Join(project, "specs", "001-alpha")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "spec.md"), []byte("# Spec\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return project
}

// conptyEnvironment puts a fake claude on a fresh PATH; it records its
// arguments in the returned file.
func conptyEnvironment(t *testing.T) (record string) {
	t.Helper()
	agents := t.TempDir()
	fakeagent.Install(t, agents, "claude")
	record = filepath.Join(t.TempDir(), "argv.json")
	t.Setenv("PATH", agents+string(os.PathListSeparator)+os.Getenv("SystemRoot")+`\System32`)
	t.Setenv("AI_DEV_FAKE_MODE", "record")
	t.Setenv("AI_DEV_FAKE_RECORD", record)
	t.Setenv("AI_DEV_NO_UPDATE_CHECK", "1")
	return record
}

func conptyRecord(t *testing.T, project string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(project, "specs", "001-alpha", "workflow-state.json"))
	if errors.Is(err, os.ErrNotExist) {
		return "absent"
	}
	if err != nil {
		t.Fatal(err)
	}
	return decidedAtValue.ReplaceAllString(string(data), `"decided_at": "T"`)
}

// F020-FR-011, User Story 3: the cockpit draws its panels at the sizes of
// F012 and F018, and q and Ctrl-C quit with 0.
func TestCockpitInConPTY(t *testing.T) {
	bin := buildSetupBinary(t)
	conptyEnvironment(t)
	for _, size := range [][2]int{{120, 36}, {80, 24}} {
		for name, quit := range map[string]string{"q": "q", "Ctrl-C": "\x03"} {
			c := startConPTY(t, size[0], size[1], conptyProject(t), bin, "tui")
			c.waitFor(">[2] Features")
			c.waitFor("001-alpha")
			if size[0] >= 100 && size[1] >= 30 {
				c.waitFor("[1] Status") // every panel at once from 100x30 (F018)
			} else {
				c.waitFor(">2") // one panel and its tab bar
			}
			c.send(quit)
			if code := c.wait(); code != 0 {
				t.Errorf("%dx%d %s: exit %d", size[0], size[1], name, code)
			}
		}
	}
}

// A resize to 80×24 keeps every panel reachable.
func TestCockpitResizeInConPTY(t *testing.T) {
	bin := buildSetupBinary(t)
	conptyEnvironment(t)
	c := startConPTY(t, 120, 36, conptyProject(t), bin, "tui")
	c.waitFor(">[2] Features")
	c.resize(80, 24)
	c.send("1")
	c.waitFor(">[1] Status")
	c.send("q")
	if code := c.wait(); code != 0 {
		t.Fatalf("exit %d", code)
	}
}

// SC-003 of 012 on Windows: the fake agent receives the instruction as one
// argument, the exit code is shown, and Enter returns to the feature.
func TestCockpitRunsTheAgentInConPTY(t *testing.T) {
	bin := buildSetupBinary(t)
	record := conptyEnvironment(t)
	c := startConPTY(t, 120, 36, conptyProject(t), bin, "tui")
	c.waitFor(">[2] Features")
	c.waitFor("001-alpha")
	c.send("\r")
	c.waitFor("Run the agent of the next step (available)")
	c.send("\r")
	c.waitFor("instruction (required)")
	instruction := `-x "a b" & calc %PATH%`
	c.send(instruction)
	c.send("\r")
	c.waitFor("[ Confirm ]")
	c.send("\t")
	c.send("\r")
	c.waitFor("the command exited with code 0. Press Enter to return.")
	var argv []string
	data, err := os.ReadFile(record)
	if err != nil || json.Unmarshal(data, &argv) != nil || len(argv) == 0 || argv[len(argv)-1] != instruction {
		t.Fatalf("the agent received %q (%v)", argv, err)
	}
	c.send("\r")
	c.waitFor("Run the agent of the next step (available)")
	c.send("\x03")
	if code := c.wait(); code != 0 {
		t.Fatalf("exit %d", code)
	}
}

// SC-003 of US4 on Windows: an approval from the cockpit leaves the record
// the typed command leaves.
func TestCockpitRecordsDecisionsInConPTY(t *testing.T) {
	bin := buildSetupBinary(t)
	conptyEnvironment(t)
	project, twin := conptyProject(t), conptyProject(t)
	c := startConPTY(t, 120, 36, project, bin, "tui")
	c.waitFor(">[2] Features")
	c.waitFor("001-alpha")
	c.send("\r")
	c.waitFor("Approve the feature")
	c.send("j")
	c.send("\r")
	c.waitFor("approver (required)")
	for _, value := range []string{"Germán", "specified", ""} {
		c.send(value)
		c.send("\r")
	}
	c.waitFor("[ Confirm ]")
	c.send("\t")
	c.send("\r")
	c.waitFor("Press Enter to return.")
	typed := exec.Command(bin, "workflow", "approve", "--approver=Germán", "--", "001-alpha", "specified")
	typed.Dir = twin
	if out, err := typed.CombinedOutput(); err != nil {
		t.Fatalf("typed: %v\n%s", err, out)
	}
	if got, want := conptyRecord(t, project), conptyRecord(t, twin); got != want {
		t.Fatalf("record from the cockpit:\n%s\nwant\n%s", got, want)
	}
	c.send("\r")
	c.send("\x03")
	c.wait()
}

// 011 on Windows: the wizard writes the configuration, and closing the
// console in the middle of it leaves no file (review M2 of the analysis).
func TestSetupWizardInConPTY(t *testing.T) {
	bin := buildSetupBinary(t)
	conptyEnvironment(t)
	project := t.TempDir()
	c := startConPTY(t, 120, 36, project, bin, "setup")
	c.waitFor("Which agents does this project work with?")
	for _, line := range []string{"1", "1", "1", "1", "1", "1", "yes"} {
		c.send(line + "\r")
	}
	c.waitFor("outcome=configuration_written source=project")
	if code := c.wait(); code != 0 {
		t.Fatalf("exit %d", code)
	}
	data, err := os.ReadFile(filepath.Join(project, ".ai-dev", "agents.json"))
	if err != nil || !strings.Contains(string(data), `"claude-code"`) {
		t.Fatalf("configuration %q, %v", data, err)
	}

	closed := t.TempDir()
	c = startConPTY(t, 120, 36, closed, bin, "setup")
	c.waitFor("Which agents does this project work with?")
	c.send("1\r")
	c.close()
	c.wait()
	entries, _ := os.ReadDir(closed)
	if names := entryNames(entries); len(names) != 0 {
		t.Fatalf("closing the console left %v", names)
	}
}

// User Story 3 scenario 2: commands that need a terminal refuse without
// one, as on macOS and Linux.
func TestTerminalCommandsRefuseWithoutAConsole(t *testing.T) {
	bin := buildSetupBinary(t)
	conptyEnvironment(t)
	for _, args := range [][]string{{"tui"}, {"setup"}} {
		cmd := exec.Command(bin, args...)
		cmd.Dir = conptyProject(t)
		out, err := cmd.CombinedOutput()
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() == 0 {
			t.Errorf("%v without a console: %v\n%s", args, err, out)
		}
		if !strings.Contains(strings.ToLower(string(out)), "terminal") {
			t.Errorf("%v: no explanation: %s", args, out)
		}
	}
}

func entryNames(entries []os.DirEntry) []string {
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	slices.Sort(names)
	return names
}
