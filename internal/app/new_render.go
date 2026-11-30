package app

import (
	"fmt"
	"io"
	"strings"

	"github.com/germanmunozs/ai-dev/internal/report"
	"github.com/germanmunozs/ai-dev/internal/stack"
)

// stepWarnings are the plan text's warnings of one step (contracts/new.md).
func stepWarnings(s stack.Step) []string {
	var w []string
	if s.Network {
		w = append(w, "uses the network")
	}
	if s.ThirdPartyCode {
		w = append(w, "downloads and runs third-party code")
	}
	if s.AutoAccept != "" {
		w = append(w, "accepts the package manager's download prompt automatically ("+s.AutoAccept+")")
	}
	return w
}

// planWarningText explains each closed warning code of a plan.
var planWarningText = map[string]string{
	"auto_accept":                "one step accepts the package manager's download prompt for a pinned generator",
	"generator_unpinned":         "some generators are your installed version, so their output can change with it",
	"network":                    "some steps use the network",
	"runs_with_your_permissions": "the generators run with your permissions and environment",
	"third_party_code":           "some steps download and run third-party code",
}

// quoteCommand renders a command line with every word quoted inertly.
func quoteCommand(program string, argv []string) string {
	words := []string{report.ShellInertQuote(program)}
	for _, arg := range argv {
		words = append(words, report.ShellInertQuote(arg))
	}
	return strings.Join(words, " ")
}

// writeNewPlan writes the plan text of contracts/new.md: the target, the
// choices, each step with its warnings, each harness file with its full
// content, the warnings and the digest.
func writeNewPlan(w io.Writer, plan stack.Plan) {
	c := plan.Choices
	q := report.ShellInertQuote
	fmt.Fprintf(w, "Plan for %s\n", q(c.Target))
	fmt.Fprintf(w, "  language: %s %s\n", c.Language, c.LanguageVersion)
	framework := c.Framework
	if c.FrameworkVersion != "" {
		framework += " " + c.FrameworkVersion
	}
	fmt.Fprintf(w, "  framework: %s\n  build tool: %s\n", framework, c.Build)
	for _, field := range [][2]string{{"name", c.Name}, {"group", c.Group}, {"artifact", c.Artifact}, {"package", c.Package}, {"module", c.Module}} {
		if field[1] != "" {
			fmt.Fprintf(w, "  %s: %s\n", field[0], q(field[1]))
		}
	}
	list := func(values []string) string {
		if len(values) == 0 {
			return "none"
		}
		return strings.Join(values, ", ")
	}
	fmt.Fprintf(w, "  dependencies: %s\n  harness components: %s\n  agents: %s\n", list(c.Dependencies), list(c.Components), list(c.Agents))
	fmt.Fprintln(w, "Steps, run in a staging directory next to the target:")
	for i, s := range plan.Steps {
		where := "the project directory"
		if s.Workdir == stack.WorkdirStaging {
			where = "the staging directory"
		}
		fmt.Fprintf(w, "  %d. %s\n     runs in %s\n", i+1, quoteCommand(s.Program, s.Argv), where)
		if len(s.Env) > 0 {
			fmt.Fprintf(w, "     environment: %s\n", strings.Join(s.Env, " "))
		}
		for _, warning := range stepWarnings(s) {
			fmt.Fprintf(w, "     warning: %s\n", warning)
		}
	}
	if len(plan.Harness) == 0 {
		fmt.Fprintln(w, "Harness files: none")
	} else {
		fmt.Fprintln(w, "Harness files:")
		for _, f := range plan.Harness {
			fmt.Fprintf(w, "  %s (%s, %s)\n", q(f.Path), f.Component, f.ContentDigest)
			for _, line := range strings.Split(strings.TrimSuffix(f.Content, "\n"), "\n") {
				fmt.Fprintf(w, "    | %s\n", strings.TrimPrefix(strings.TrimSuffix(q(line), `"`), `"`))
			}
		}
	}
	fmt.Fprintln(w, "Warnings:")
	for _, code := range plan.Warnings {
		fmt.Fprintf(w, "  %s: %s\n", code, planWarningText[code])
	}
	fmt.Fprintf(w, "Plan digest: %s\n", stack.PlanDigest(plan))
}
