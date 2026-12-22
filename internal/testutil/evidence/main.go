// Command evidence runs the scenarios of
// specs/020-windows-native/quickstart.md on the machine it runs on and
// writes the Windows Evidence Report of data-model.md as report.json and
// report.md (Feature 020, T078). The windows-evidence workflow runs it on
// each runner:
//
//	go run ./internal/testutil/evidence -out <dir> [-scenarios 1,2,...]
//
// Each scenario runs, verbosely, the tests that assert it, so the report
// shows what was run and what it printed. A scenario passes only when
// every one of its tests ran and passed: a test skipped on the runner is a
// failure of the scenario. It exits 1 when any scenario fails.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// suite is one go test invocation of a scenario.
type suite struct {
	pkg   string
	tests []string
	env   []string
}

type scenario struct {
	id     int
	title  string
	suites []suite
}

// scenarios are quickstart.md's, each with the tests that assert it on
// Windows. Scenario 11 (v0.9.0) runs the 008 quickstart's checks against
// the runner's Git for Windows: the real-engine flows, crash and interrupt
// recovery, the hostile-Git sentinels and Git for Windows' own sources.
// Until T092 lifts the v0.8.0 refusal, these tests lift it for themselves
// (gitmanager.EnableWindowsGitForTest), and scenario 10 still asserts it.
var scenarios = []scenario{
	{1, "Install", []suite{
		{pkg: "./cmd/ai-dev", tests: []string{"TestInstallPS1", "TestInstallPS1ReleaseArchive"}, env: []string{"AI_DEV_REQUIRE_PWSH=1"}},
	}},
	{2, "Doctor and agents", []suite{
		{pkg: "./internal/agent", tests: []string{"TestRegistryNotesUnsafeLaunchers"}},
		{pkg: "./internal/report", tests: []string{"TestWriteAgentListNote", "TestSetupReportNote"}},
		{pkg: "./internal/app", tests: []string{"TestRunDoctorReadyIsDeterministicAndOrdered", "TestRunAgentsListTextIsCompleteOrderedAndDeterministic"}},
	}},
	{3, "Agent run", []suite{
		{pkg: "./internal/system", tests: []string{"TestNpmShimBypassesCmd", "TestRealNpmShim", "TestUnrecognizedBatchFilesAreRefused", "TestExecutorRunRefusesHostileBatchArguments"}},
		{pkg: "./internal/app", tests: []string{"TestAgentRunRefusesAnUnsafeLauncher"}},
		{pkg: "./cmd/ai-dev", tests: []string{"TestAgentRunStartsEachCatalogAgentsExactInvocation"}},
	}},
	{4, "Interrupt", []suite{
		{pkg: "./internal/system", tests: []string{"TestCancelSendsCtrlBreakToTheGroup", "TestCancelTerminatesATreeThatIgnoresInterrupts", "TestLaunchPutsTheTreeInAJob"}},
		{pkg: "./cmd/ai-dev", tests: []string{"TestNewApplyInterruptLeavesNoGenerator"}},
	}},
	{5, "Workflow", []suite{
		{pkg: "./cmd/ai-dev", tests: []string{"TestWorkflowNextBinaryContract", "TestWorkflowGuideBinaryContract", "TestWorkflowGuideBinaryDefaultShell", "TestWorkflowGateContractWalk", "TestWorkflowGateConcurrentProcesses"}},
		{pkg: "./internal/report", tests: []string{"TestGuideTemplatesPastePowerShell", "TestGuideWholeReportPastesPowerShell"}, env: []string{"AI_DEV_REQUIRE_PWSH=1"}},
		{pkg: "./internal/app", tests: []string{"TestWorkflowGateAbandonEveryNonTerminalState", "TestWorkflowGuideShell"}},
	}},
	{6, "Cockpit", []suite{
		{pkg: "./internal/app", tests: []string{"TestCockpitInConPTY", "TestCockpitResizeInConPTY", "TestCockpitRecordsDecisionsInConPTY", "TestSetupWizardInConPTY"}},
	}},
	{7, "Watch and open", []suite{
		{pkg: "./cmd/ai-dev", tests: []string{"TestWatchHumanGates", "TestWatchSignals"}},
		{pkg: "./internal/app", tests: []string{"TestNvimOpen"}, env: []string{"AI_DEV_REQUIRE_NVIM=1"}},
	}},
	{8, "New project and advisor", []suite{
		{pkg: "./cmd/ai-dev", tests: []string{"TestNewEndToEnd", "TestAdvisePlanAndApplyCreateOnlyTheSubagent"}},
	}},
	{9, "Update", []suite{
		{pkg: "./cmd/ai-dev", tests: []string{"TestUpdateEndToEnd", "TestUpdateInterruptedBySIGTERM", "TestStartRemovesTheReplacedBinary"}},
	}},
	{10, "Refusals", []suite{
		{pkg: "./internal/winfs", tests: []string{"TestCheckVolumeRefusesNetworkPaths", "TestCheckVolumeRefusesMappedNetworkDrive"}},
		{pkg: "./internal/app", tests: []string{"TestGitManagementRefusesOnWindows"}},
	}},
	{11, "Git Management", []suite{
		{pkg: "./internal/app", tests: []string{
			"TestRealEngineNonInteractiveFlow", "TestRealEngineAssistant", "TestRealEngineCrashRecovery",
			"TestRealEngineInterrupts", "TestRealEngineSecondInterruptExits",
			"TestGitManagementFixturesRunOnWindows", "TestLongPathsInspectAndPlanWindows",
		}},
		{pkg: "./internal/gitmanager", tests: []string{
			"TestHostileGitSentinelsRecordRealGitInvocations", "TestWindowsConfigSourcesRealGit",
			"TestWindowsInitConfigRealGit", "TestLongPathStatusRealGit", "TestOwnershipWindows",
		}},
	}},
}

// Report is data-model.md's Windows Evidence Report.
type Report struct {
	Runner    map[string]string `json:"runner"`
	Commit    string            `json:"commit"`
	Toolchain map[string]string `json:"toolchain"`
	Scenarios []Result          `json:"scenarios"`
}

// Result is one scenario's run.
type Result struct {
	ID       int      `json:"id"`
	Title    string   `json:"title"`
	Commands []string `json:"commands"`
	ExitCode int      `json:"exit_code"`
	Outcome  string   `json:"outcome"` // pass or fail
	Reasons  []string `json:"reasons,omitempty"`
	Output   string   `json:"output"`
}

// outputLimit bounds each scenario's captured output, keeping its end.
const outputLimit = 256 << 10

func main() {
	out := flag.String("out", "evidence", "directory for report.json and report.md")
	only := flag.String("scenarios", "", "comma-separated scenario ids (default: all)")
	flag.Parse()
	selected := map[int]bool{}
	for _, field := range strings.FieldsFunc(*only, func(r rune) bool { return r == ',' }) {
		id, err := strconv.Atoi(strings.TrimSpace(field))
		if err != nil {
			fmt.Fprintln(os.Stderr, "evidence: bad scenario id", field)
			os.Exit(2)
		}
		selected[id] = true
	}

	report := Report{Runner: runner(), Commit: os.Getenv("GITHUB_SHA"), Toolchain: toolchain()}
	failed := false
	for _, s := range scenarios {
		if len(selected) > 0 && !selected[s.id] {
			continue
		}
		r := run(s)
		failed = failed || r.Outcome != "pass"
		fmt.Printf("scenario %d %s: %s\n", r.ID, r.Title, r.Outcome)
		report.Scenarios = append(report.Scenarios, r)
	}
	if err := write(*out, report); err != nil {
		fmt.Fprintln(os.Stderr, "evidence:", err)
		os.Exit(1)
	}
	if failed {
		os.Exit(1)
	}
}

func run(s scenario) Result {
	r := Result{ID: s.id, Title: s.title, Outcome: "pass"}
	var output bytes.Buffer
	for _, su := range s.suites {
		args := []string{"test", "-count=1", "-v", "-timeout", "30m", "-run", "^(" + strings.Join(su.tests, "|") + ")$", su.pkg}
		r.Commands = append(r.Commands, strings.TrimSpace(strings.Join(su.env, " ")+" go "+strings.Join(args, " ")))
		cmd := exec.Command("go", args...)
		cmd.Env = append(os.Environ(), su.env...)
		var buf bytes.Buffer
		cmd.Stdout, cmd.Stderr = &buf, &buf
		start := time.Now()
		err := cmd.Run()
		code := 0
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
		} else if err != nil {
			code = -1
			fmt.Fprintf(&buf, "\nevidence: %v\n", err)
		}
		fmt.Fprintf(&output, "$ %s\n%s(exit %d after %s)\n\n", r.Commands[len(r.Commands)-1], buf.String(), code, time.Since(start).Round(time.Second))
		if code != 0 {
			r.ExitCode = code
			r.Reasons = append(r.Reasons, fmt.Sprintf("%s exited %d", su.pkg, code))
		}
		for _, name := range su.tests {
			switch {
			case regexp.MustCompile(`(?m)^--- SKIP: ` + regexp.QuoteMeta(name) + ` `).Match(buf.Bytes()):
				r.Reasons = append(r.Reasons, name+" was skipped")
			case !regexp.MustCompile(`(?m)^--- PASS: ` + regexp.QuoteMeta(name) + ` `).Match(buf.Bytes()):
				r.Reasons = append(r.Reasons, name+" did not pass")
			}
		}
	}
	if len(r.Reasons) > 0 {
		r.Outcome = "fail"
	}
	text := output.String()
	if len(text) > outputLimit {
		text = "...(earlier output cut)...\n" + text[len(text)-outputLimit:]
	}
	r.Output = text
	return r
}

func runner() map[string]string {
	return map[string]string{
		"os": runtime.GOOS, "arch": runtime.GOARCH,
		"image": os.Getenv("ImageOS"), "image_version": os.Getenv("ImageVersion"), "runner_arch": os.Getenv("RUNNER_ARCH"),
	}
}

// toolchain is the first line each tool prints for its version, or
// "missing".
func toolchain() map[string]string {
	version := func(name string, args ...string) string {
		out, err := exec.Command(name, args...).CombinedOutput()
		if err != nil {
			return "missing"
		}
		line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
		return strings.TrimSpace(line)
	}
	tools := map[string]string{
		"go":   version("go", "version"),
		"git":  version("git", "--version"),
		"pwsh": version("pwsh", "-NoProfile", "-Command", "$PSVersionTable.PSVersion.ToString()"),
		"nvim": version("nvim", "--version"),
	}
	if runtime.GOOS == "windows" {
		tools["powershell"] = version("powershell", "-NoProfile", "-Command", "$PSVersionTable.PSVersion.ToString()")
	}
	return tools
}

func write(dir string, r Report) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "report.json"), append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "report.md"), []byte(markdown(r)), 0o644)
}

func markdown(r Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Windows evidence: %s/%s\n\n", r.Runner["os"], r.Runner["arch"])
	fmt.Fprintf(&b, "- Commit: `%s`\n- Runner: %s %s (%s)\n", inert(r.Commit), inert(r.Runner["image"]), inert(r.Runner["image_version"]), inert(r.Runner["runner_arch"]))
	keys := make([]string, 0, len(r.Toolchain))
	for k := range r.Toolchain {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "- %s: %s\n", k, inert(r.Toolchain[k]))
	}
	b.WriteString("\n| Scenario | Outcome | Exit |\n|---|---|---|\n")
	for _, s := range r.Scenarios {
		fmt.Fprintf(&b, "| %d. %s | %s | %d |\n", s.ID, s.Title, s.Outcome, s.ExitCode)
	}
	for _, s := range r.Scenarios {
		fmt.Fprintf(&b, "\n## %d. %s: %s\n\n", s.ID, s.Title, s.Outcome)
		for _, reason := range s.Reasons {
			fmt.Fprintf(&b, "- %s\n", inert(reason))
		}
		b.WriteString("\n````text\n" + inert(s.Output) + "\n````\n")
	}
	return b.String()
}

// inert escapes control characters but tab and line feed, invalid UTF-8
// and a run of four backquotes, so captured output cannot style or close
// the report's code blocks.
func inert(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			fmt.Fprintf(&b, `\x%02x`, s[i])
		case r == '\t' || r == '\n':
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) || r == '\u202e' || r == '\u202d' || (r >= '\u2066' && r <= '\u2069'):
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
		i += size
	}
	return strings.ReplaceAll(b.String(), "````", "`\u200b```")
}
