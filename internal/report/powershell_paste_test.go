package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/guide"
	"github.com/germanmunozs/ai-dev/internal/selection"
	"github.com/germanmunozs/ai-dev/internal/testutil/fakeagent"
)

// powershells returns the PowerShells to paste into: Windows PowerShell 5.1
// on Windows, PowerShell 7 wherever it is installed. AI_DEV_REQUIRE_PWSH=1
// makes a missing one a failure (CI).
func powershells(t *testing.T) map[string]string {
	t.Helper()
	names := []string{"pwsh"}
	if runtime.GOOS == "windows" {
		names = append(names, "powershell")
	}
	shells := map[string]string{}
	for _, name := range names {
		path, err := exec.LookPath(name)
		if err != nil {
			if os.Getenv("AI_DEV_REQUIRE_PWSH") == "1" {
				t.Fatalf("%s is required for SC-004: %v", name, err)
			}
			t.Logf("%s not installed; skipping it", name)
			continue
		}
		shells[name] = path
	}
	if len(shells) == 0 {
		t.Skip("tool-missing: no PowerShell is installed on this machine")
	}
	return shells
}

// powershellSentinels is a PATH directory where every program a pasted
// line could start logs its name and arguments.
func powershellSentinels(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	// As in the POSIX corpus, a program literally named "ai-dev:" is not a
	// sentinel: the status line would run it in any shell; what matters is
	// that no value it carries is expanded or executed.
	for _, name := range []string{"ai-dev", "claude", "codex", "select", "run", "after", "then", "report", "replace", "not"} {
		fakeagent.Install(t, dir, name)
	}
	return dir
}

// pastePowerShell runs input in shell as if typed, one line after another,
// and returns every logged invocation and whether the work directory
// changed.
func pastePowerShell(t *testing.T, shell, sentinels, input string) (invocations [][]string, changed bool) {
	t.Helper()
	work := t.TempDir()
	for _, name := range []string{guide.SlotInstruction, guide.SlotApprover, guide.SlotTargetState, "reason"} {
		if err := os.WriteFile(filepath.Join(work, name), []byte("keep"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	log := filepath.Join(t.TempDir(), "log")
	before := dirListing(t, work)
	cmd := exec.Command(shell, "-NoProfile", "-NonInteractive", "-NoLogo", "-Command", "-")
	cmd.Dir = work
	for _, entry := range os.Environ() {
		if name, _, _ := strings.Cut(entry, "="); !strings.EqualFold(name, "PATH") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "PATH="+sentinels+string(os.PathListSeparator)+filepath.Dir(shell),
		"AI_DEV_FAKE_MODE=log", "AI_DEV_FAKE_LOG="+log)
	cmd.Stdin = strings.NewReader(input + "\n")
	_ = cmd.Run()
	data, err := os.ReadFile(log)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		var argv []string
		if err := json.Unmarshal([]byte(line), &argv); err != nil {
			t.Fatal(err)
		}
		invocations = append(invocations, argv)
	}
	return invocations, !reflect.DeepEqual(before, dirListing(t, work))
}

// fillPowerShell replaces each )slot( but keep with a quoted hostile value.
func fillPowerShell(command string, slots []string, keep string) string {
	for _, slot := range slots {
		if slot != keep {
			command = strings.Replace(command, ")"+slot+"(", powershellQuote(filledValue(slot)), 1)
		}
	}
	return command
}

// SC-004, F020-FR-012: every template pastes as exactly the stated
// arguments, an unfilled slot runs nothing, and an identifier PowerShell
// cannot take literally withholds the template.
func TestGuideTemplatesPastePowerShell(t *testing.T) {
	shells := powershells(t)
	sentinels := powershellSentinels(t)
	ids := []string{"a;b", "$(x)", "-f", "it's", "a b", "ñandú", "`x`", "‘q’", "@(calc)", "%PATH%", "*", "a\"b"}
	for _, id := range ids {
		for _, state := range []string{"specified", "approved"} {
			report := guideReport(t, id, state, selection.RoleSelected, false)
			for _, template := range report.Templates {
				command, ok := RenderGuideCommandPowerShell(id, template)
				if !ok {
					if powershellLiteral(id) {
						t.Fatalf("%q withheld", id)
					}
					continue
				}
				for name, shell := range shells {
					for _, slot := range template.HumanSlots {
						invocations, changed := pastePowerShell(t, shell, sentinels, fillPowerShell(command, template.HumanSlots, slot))
						if len(invocations) != 0 || changed {
							t.Fatalf("%s %q %s with )%s( unfilled ran %q (changed %v)\n%s", name, id, template.Kind, slot, invocations, changed, command)
						}
					}
					invocations, changed := pastePowerShell(t, shell, sentinels, fillPowerShell(command, template.HumanSlots, ""))
					if want := [][]string{expectedArgv(id, template)}; !reflect.DeepEqual(invocations, want) || changed {
						t.Fatalf("%s %q %s filled ran %q (changed %v), want %q\n%s", name, id, template.Kind, invocations, changed, want, command)
					}
				}
			}
		}
	}
}

// The whole PowerShell report, pasted as is, runs only templates without
// slots, as they read.
func TestGuideWholeReportPastesPowerShell(t *testing.T) {
	shells := powershells(t)
	sentinels := powershellSentinels(t)
	for _, report := range []guide.Report{
		guideReport(t, "a;b", "specified", selection.RoleSelected, false),
		guideReport(t, "it's", "tasked", selection.AgentUnavailable, false),
		guideReport(t, "-f", "", selection.SelectionInconsistent, false),
		guideReport(t, "$(x)", "approved", selection.RoleSelected, false),
		guideReport(t, "x\x1b]52;c;aGk=\x07", "specified", selection.RoleSelected, false),
	} {
		var text bytes.Buffer
		if err := WriteGuideTextShell(&text, report, ShellPowerShell); err != nil {
			t.Fatal(err)
		}
		var allowed [][]string
		for _, template := range report.Templates {
			if _, ok := RenderGuideCommandPowerShell(report.FeatureID, template); ok && len(template.HumanSlots) == 0 {
				allowed = append(allowed, expectedArgv(report.FeatureID, template))
			}
		}
		for name, shell := range shells {
			invocations, changed := pastePowerShell(t, shell, sentinels, text.String())
			for _, invocation := range invocations {
				ok := false
				for _, want := range allowed {
					ok = ok || reflect.DeepEqual(invocation, want)
				}
				if !ok || changed {
					t.Fatalf("%s %q: the whole report ran %q (changed %v); only %q may run\n%s", name, report.FeatureID, invocation, changed, allowed, text.String())
				}
			}
		}
	}
}
