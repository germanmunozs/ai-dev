package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/germanmunozs/ai-dev/internal/advise"
	"github.com/germanmunozs/ai-dev/internal/gitmanager"
	"github.com/germanmunozs/ai-dev/internal/planoutput"
	"github.com/germanmunozs/ai-dev/internal/report"
	"github.com/germanmunozs/ai-dev/internal/stack"
	"github.com/germanmunozs/ai-dev/internal/stackapply"
)

const (
	newOptionsUsage = "Usage: ai-dev new options [--format text|json]"
	newPlanUsage    = "Usage: ai-dev new plan [--project-dir PATH] --lang LANG --version V [--framework F] [--framework-version FV] --build B " +
		"[--name N] [--group G] [--artifact A] [--package P] [--module M] [--dependency D]... [--harness COMPONENT]... [--agent ID]... " +
		"--output FILE [--format text|json]"
	newApplyUsage = "Usage: ai-dev new apply --plan FILE --confirm-plan sha256:DIGEST [--format text|json]"
)

// NewResultSchema is the schema of `new plan` and `new apply` results.
const NewResultSchema = "ai-dev.new-result/v1"

type newStepResult struct {
	Program  string `json:"program"`
	ExitCode int    `json:"exit_code"`
}

// newResult is ai-dev.new-result/v1 (contracts/new.md).
type newResult struct {
	SchemaVersion string          `json:"schema_version"`
	Outcome       string          `json:"outcome"`
	PlanDigest    *string         `json:"plan_digest"`
	Output        *string         `json:"output"`
	Target        *string         `json:"target"`
	Steps         []newStepResult `json:"steps"`
	Reason        *string         `json:"reason"`
	Subject       *string         `json:"subject"`
	Notices       []string        `json:"notices"`
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func newOutcome(outcome, reason, subject string) newResult {
	return newResult{SchemaVersion: NewResultSchema, Outcome: outcome, Steps: []newStepResult{}, Notices: []string{},
		Reason: optional(reason), Subject: optional(subject)}
}

// runNewCommand routes `ai-dev new` and its subcommands. SIGTERM, and
// SIGHUP when the terminal closes, cancel like the terminal's SIGINT, which
// the entrypoint already turns into cancellation, so an interrupted apply
// removes its staging folder (review M2, as INT-01 for init).
func runNewCommand(ctx context.Context, args []string, nd newDeps) int {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	if len(args) > 0 {
		switch args[0] {
		case "options":
			return runNewOptions(args[1:], nd)
		case "plan":
			return runNewPlan(ctx, args[1:], nd)
		case "apply":
			return runNewApply(ctx, args[1:], nd)
		}
		if !strings.HasPrefix(args[0], "-") {
			fmt.Fprintln(nd.Stderr, newWizardUsage)
			return 2
		}
	}
	return runNewWizard(ctx, args, nd)
}

// workingDir is the directory relative paths are resolved against.
func (nd newDeps) workingDir() (string, error) {
	if nd.WorkingDir != nil {
		return nd.WorkingDir()
	}
	return os.Getwd()
}

// resolve joins a relative path to the working directory.
func (nd newDeps) resolve(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}
	wd, err := nd.workingDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(wd, path), nil
}

func formatFlag(value string) bool { return value == "text" || value == "json" }

// runNewOptions lists the catalog (F017-FR-018).
func runNewOptions(args []string, nd newDeps) int {
	flags := newFlagSet("new options")
	format := &onceValue{value: "text"}
	flags.Var(format, "format", "")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 || !formatFlag(format.value) {
		fmt.Fprintln(nd.Stderr, newOptionsUsage)
		return 2
	}
	if format.value == "json" {
		nd.Stdout.Write(stack.OptionsDocument())
		return 0
	}
	writeNewOptionsText(nd.Stdout, stack.Builtin().OptionsOf())
	return 0
}

func writeNewOptionsText(w io.Writer, o stack.Options) {
	fmt.Fprintf(w, "Stack catalog %s\n\nLanguages:\n", o.CatalogVersion)
	for _, l := range o.Languages {
		fmt.Fprintf(w, "  %s %s (default %s), verified %s from %s\n", l.ID, strings.Join(l.Versions, ", "), l.DefaultVersion, l.VerifiedOn, l.Source)
		for _, f := range l.Frameworks {
			name := f.ID
			if len(f.Versions) > 0 {
				name += " " + strings.Join(f.Versions, ", ")
			}
			fmt.Fprintf(w, "    %s: build with %s\n", name, strings.Join(f.BuildTools, ", "))
			if len(f.Dependencies) > 0 {
				fmt.Fprintf(w, "      dependencies: %s\n", strings.Join(f.Dependencies, ", "))
			}
		}
	}
	fmt.Fprintln(w, "\nRules:")
	for _, r := range o.Rules {
		fmt.Fprintf(w, "  %s\n", r.ID)
	}
	fmt.Fprintf(w, "\nHarness components: %s\n\nGenerators:\n", strings.Join(o.Components, ", "))
	for _, g := range o.Generators {
		subject := g.Language + " " + g.Framework + " " + g.Build
		if g.Component != "" {
			subject = g.Component
		}
		var warnings []string
		if g.Network {
			warnings = append(warnings, "uses the network")
		}
		if g.ThirdPartyCode {
			warnings = append(warnings, "downloads and runs third-party code")
		}
		if g.AutoAccept != "" {
			warnings = append(warnings, "accepts npm's download prompt for the pinned generator automatically")
			if g.Program == "specify" {
				warnings[len(warnings)-1] = "accepts Spec Kit's not-empty confirmation in its own staging folder"
			}
		}
		line := fmt.Sprintf("  %s: %s (install: %s)", subject, g.Program, g.InstallReference)
		if len(warnings) > 0 {
			line += "; " + strings.Join(warnings, "; ")
		}
		fmt.Fprintln(w, line)
	}
	fmt.Fprintln(w, "\nPinned tools:")
	for _, t := range o.Tools {
		fmt.Fprintf(w, "  %s %s\n", t.Name, t.Version)
	}
}

// newPlanFlags are the options of `new plan`.
type newPlanFlags struct {
	format, projectDir, lang, version, framework, frameworkVersion, build, output onceValue
	metadata                                                                      map[string]*onceValue
	dependencies, harness, agents                                                 repeated
}

// runNewPlan writes a plan outside the target (F017-FR-015).
func runNewPlan(ctx context.Context, args []string, nd newDeps) int {
	f := newPlanFlags{metadata: map[string]*onceValue{}}
	f.format.value, f.projectDir.value, f.framework.value = "text", ".", "none"
	flags := newFlagSet("new plan")
	for name, v := range map[string]*onceValue{"format": &f.format, "project-dir": &f.projectDir, "lang": &f.lang, "version": &f.version,
		"framework": &f.framework, "framework-version": &f.frameworkVersion, "build": &f.build, "output": &f.output} {
		flags.Var(v, name, "")
	}
	for _, field := range []string{"name", "group", "artifact", "package", "module"} {
		f.metadata[field] = &onceValue{}
		flags.Var(f.metadata[field], field, "")
	}
	flags.Var(&f.dependencies, "dependency", "")
	flags.Var(&f.harness, "harness", "")
	flags.Var(&f.agents, "agent", "")
	usage := func() int {
		fmt.Fprintln(nd.Stderr, newPlanUsage)
		return 2
	}
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 || !formatFlag(f.format.value) ||
		!f.lang.set || !f.version.set || !f.build.set || !f.output.set || f.output.value == "" {
		return usage()
	}
	format := f.format.value
	projectDir, err := nd.resolve(f.projectDir.value)
	if err != nil {
		return usage()
	}
	target, refusal := stackapply.CheckTarget(projectDir)
	if refusal != nil {
		return writeNewResult(nd, format, newOutcome(refusal.Outcome, refusal.Reason, refusal.Subject), nil)
	}
	given := map[string]string{}
	for field, v := range f.metadata {
		if v.set {
			given[field] = v.value
		}
	}
	request := stack.Request{
		Target: target, Metadata: given, Dependencies: f.dependencies, Components: f.harness, Agents: f.agents,
		Choice: stack.Choice{Language: f.lang.value, LanguageVersion: f.version.value, Framework: f.framework.value,
			FrameworkVersion: f.frameworkVersion.value, Build: f.build.value},
	}
	for _, c := range f.harness {
		if c == "speckit-constitution" {
			request.CreatedOn = nd.Today()
		}
	}
	plan, refusal := stack.BuildPlan(request)
	if refusal != nil && refusal.Outcome == stack.OutcomeUsage {
		fmt.Fprintf(nd.Stderr, "ai-dev: new plan: %s %s\n", refusal.Reason, report.ShellInertQuote(refusal.Subject))
		return usage()
	}
	if refusal != nil {
		return writeNewResult(nd, format, newOutcome(refusal.Outcome, refusal.Reason, refusal.Subject), nil)
	}
	if program, reference := stackapply.MissingProgram(plan, nd.LookPath); program != "" {
		if format == "text" {
			fmt.Fprintf(nd.Stderr, "ai-dev: new plan: generator_missing: %s is not installed; see %s\n", report.ShellInertQuote(program), reference)
			return 1
		}
		return writeNewResult(nd, format, newOutcome("generator_missing", "not_found", program), nil)
	}
	notice := stackapply.LanguageNotice(ctx, request.Choice, nd.GOOS, nd.Launcher)
	written, code, rejection := writeNewPlanFile(ctx, nd, plan, f.output.value)
	if rejection != nil {
		result := newOutcome(rejection.Reason, rejection.Code, "")
		result.Target = &target
		return writeNewResultCode(nd, format, result, nil, code)
	}
	digest := stack.PlanDigest(plan)
	result := newOutcome("plan_written", "", "")
	result.PlanDigest, result.Output, result.Target = &digest, &written, &target
	if notice != "" {
		result.Notices = []string{notice}
	}
	return writeNewResult(nd, format, result, &plan)
}

// writeNewPlanFile writes the plan under 008's location rules: never in
// the target, nor in the Git areas of a work tree holding the target's
// parent (research R-09).
func writeNewPlanFile(ctx context.Context, nd newDeps, plan stack.Plan, output string) (string, int, *planoutput.Rejection) {
	wd, err := nd.workingDir()
	if err != nil {
		return "", 2, &planoutput.Rejection{Reason: planoutput.ReasonUnsafeOutputPath, Code: "working_dir"}
	}
	areas := append([]string{plan.Choices.Target}, gitAreasOf(ctx, nd, filepath.Dir(plan.Choices.Target))...)
	written, rejection := planoutput.Write(planoutput.Request{
		Path: output, WorkingDir: wd, Prohibited: areas, CheckPath: gitmanager.CheckPathBytes, CheckParent: nd.CheckParent,
		CheckName: planOutputNameCheck,
	}, stack.EncodePlanFile(plan))
	return written, 2, rejection
}

// gitAreasOf reads, read-only, the Git areas of the work tree holding dir,
// as `advise plan` does; none when dir is in no work tree.
func gitAreasOf(ctx context.Context, nd newDeps, dir string) []string {
	if nd.Executor == nil {
		return nil
	}
	out, err := nd.Executor.Run(ctx, "git", append([]string{"-C", dir}, gitAreasArgs...)...)
	if err != nil {
		return nil
	}
	var areas []string
	for _, line := range strings.Split(out, "\n") {
		if line != "" {
			areas = append(areas, physicalPath(line))
		}
	}
	if list, err := nd.Executor.Run(ctx, "git", append([]string{"-C", dir}, worktreeListArgs...)...); err == nil {
		for _, line := range strings.Split(list, "\n") {
			if p, ok := strings.CutPrefix(line, "worktree "); ok && p != "" {
				areas = append(areas, physicalPath(p))
			}
		}
	}
	return areas
}

// runNewApply creates the project of a confirmed plan (F017-FR-016).
func runNewApply(ctx context.Context, args []string, nd newDeps) int {
	flags := newFlagSet("new apply")
	format := &onceValue{value: "text"}
	var planPath, confirm onceValue
	flags.Var(format, "format", "")
	flags.Var(&planPath, "plan", "")
	flags.Var(&confirm, "confirm-plan", "")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 || !formatFlag(format.value) ||
		!planPath.set || planPath.value == "" || !advise.ValidDigest(confirm.value) {
		fmt.Fprintln(nd.Stderr, newApplyUsage)
		return 2
	}
	wd, err := nd.workingDir()
	if err != nil {
		fmt.Fprintln(nd.Stderr, newApplyUsage)
		return 2
	}
	data, err := readAdvisePlanFile(wd, planPath.value)
	if err != nil {
		return writeNewResult(nd, format.value, newOutcome("plan_invalid", "unreadable", ""), nil)
	}
	plan, refusal := stack.ParsePlan(data)
	if refusal != nil {
		return writeNewResult(nd, format.value, newOutcome(refusal.Outcome, refusal.Reason, ""), nil)
	}
	digest := stack.PlanDigest(plan)
	target := plan.Choices.Target
	if digest != confirm.value {
		result := newOutcome("digest_mismatch", "", "")
		result.PlanDigest, result.Target = &digest, &target
		return writeNewResult(nd, format.value, result, nil)
	}
	if !stack.Reproduces(plan) {
		result := newOutcome("plan_not_reproduced", "", "")
		result.PlanDigest, result.Target = &digest, &target
		return writeNewResult(nd, format.value, result, nil)
	}
	opts := nd.Apply
	opts.LookPath = nd.LookPath
	opts.Stdout, opts.Stderr = nd.Stdout, nd.Stderr
	if format.value == "json" {
		// The JSON document alone goes to standard output.
		opts.Stdout = nd.Stderr
	}
	applied := stackapply.Apply(ctx, plan, nd.Launcher, opts)
	if format.value == "text" {
		return writeNewApplyText(nd, plan, applied)
	}
	result := newOutcome(applied.Outcome, applied.Reason, applied.Subject)
	if applied.Outcome == "created" {
		result.Reason, result.Subject = nil, nil
	}
	result.PlanDigest, result.Target = &digest, &target
	if applied.StagingLeft != "" {
		result.Notices = append(result.Notices, "staging_left")
	}
	for _, s := range applied.Steps {
		result.Steps = append(result.Steps, newStepResult{s.Program, s.ExitCode})
	}
	return writeNewResultCode(nd, format.value, result, nil, newApplyExit(applied.Outcome))
}

// newExit is the exit code of a result outcome (contracts/new.md).
func newExit(outcome string) int {
	switch outcome {
	case "report_produced", "plan_written", "created":
		return 0
	case "output_exists", "unsafe_output_path", "output_failed", "internal_failure", "cancelled":
		return 2
	}
	return 1
}

func writeNewResult(nd newDeps, format string, result newResult, plan *stack.Plan) int {
	return writeNewResultCode(nd, format, result, plan, newExit(result.Outcome))
}

// writeNewNotice writes a plan's notice by its code, for `new plan` and
// the assistant. The language notice says when `new apply` itself needs
// the version, and how to install it (T053, F1).
func writeNewNotice(w io.Writer, notice string, plan stack.Plan) {
	if notice != stackapply.NoticeLanguageVersionMissing {
		fmt.Fprintf(w, "Notice: %s\n", notice)
		return
	}
	lang, version := plan.Choices.Language, plan.Choices.LanguageVersion
	if stack.NeedsLanguageVersionAtApply(plan) {
		fmt.Fprintf(w, "Notice: %s: %s %s does not seem installed; new apply needs it (uv add runs with Python downloads off): install it with uv python install %s.\n",
			notice, lang, version, version)
		return
	}
	fmt.Fprintf(w, "Notice: %s: %s %s does not seem installed; the project's own commands will need it.\n", notice, lang, version)
}

// writeNewResultCode writes a result in JSON, one canonical line, or as
// text, and returns code.
func writeNewResultCode(nd newDeps, format string, result newResult, plan *stack.Plan, code int) int {
	if format == "json" {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(result); err != nil {
			return 2
		}
		nd.Stdout.Write(buf.Bytes())
		return code
	}
	if plan != nil {
		writeNewPlan(nd.Stdout, *plan)
		for _, notice := range result.Notices {
			writeNewNotice(nd.Stdout, notice, *plan)
		}
		fmt.Fprintf(nd.Stdout, "Plan written to %s\n", report.ShellInertQuote(*result.Output))
		return code
	}
	line := "ai-dev: new: " + result.Outcome
	if result.Reason != nil {
		line += ": " + report.ShellInertQuote(*result.Reason)
	}
	if result.Subject != nil {
		line += " " + report.ShellInertQuote(*result.Subject)
	}
	fmt.Fprintln(nd.Stderr, line)
	return code
}
