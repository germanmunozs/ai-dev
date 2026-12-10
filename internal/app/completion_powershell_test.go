package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// F020-FR-013, research R-14, contract "completion powershell": in each
// installed PowerShell, the script completes from the catalog.
func TestPowerShellCompletion(t *testing.T) {
	_, script, _, _, _ := runTopLevel(t, "completion", "powershell")
	if !strings.Contains(script, "Register-ArgumentCompleter -Native -CommandName ai-dev, ai-dev.exe -ScriptBlock {") {
		t.Fatalf("script:\n%s", script)
	}
	names := []string{"pwsh"}
	if runtime.GOOS == "windows" {
		names = append(names, "powershell")
	}
	file := filepath.Join(t.TempDir(), "completion.ps1")
	if err := os.WriteFile(file, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		line string
		want []string // all of these, and nothing outside the catalog
	}{
		{"ai-dev wor", []string{"workflow"}},
		{"ai-dev workflow g", []string{"guide"}},
		{"ai-dev workflow guide --sh", []string{"--shell"}},
		{"ai-dev workflow guide --shell ", []string{"posix", "powershell"}},
		{"ai-dev completion ", []string{"bash", "zsh", "powershell"}},
		{"ai-dev agent select ", []string{"specification", "planning", "implementation", "review", "remediation"}},
		{"ai-dev help work", []string{"workflow"}},
	}
	ran := false
	for _, name := range names {
		shell, err := exec.LookPath(name)
		if err != nil {
			if os.Getenv("AI_DEV_REQUIRE_PWSH") == "1" {
				t.Fatalf("%s is required: %v", name, err)
			}
			continue
		}
		ran = true
		for _, c := range cases {
			// TabExpansion2 completes the line as typed, cursor at its end.
			command := ". '" + file + "'; (TabExpansion2 -inputScript '" + c.line + "' -cursorColumn " +
				strconv.Itoa(len(c.line)) + ").CompletionMatches | ForEach-Object { $_.CompletionText }"
			out, err := exec.Command(shell, "-NoProfile", "-NonInteractive", "-Command", command).CombinedOutput()
			if err != nil {
				t.Fatalf("%s %q: %v\n%s", name, c.line, err, out)
			}
			got := strings.Fields(strings.ReplaceAll(string(out), "\r", ""))
			for _, want := range c.want {
				if !slices.Contains(got, want) {
					t.Errorf("%s %q: got %q, want %q among them", name, c.line, got, want)
				}
			}
		}
	}
	if !ran {
		t.Skip("tool-missing: no PowerShell is installed on this machine")
	}
}
