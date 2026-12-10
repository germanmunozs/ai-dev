package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/germanmunozs/ai-dev/internal/guide"
	"github.com/germanmunozs/ai-dev/internal/sdd"
)

// WorkflowGuideSchemaVersion identifies the machine-readable guidance report.
const WorkflowGuideSchemaVersion = "ai-dev.workflow-guide/v1"

// WorkflowGuideSchemaVersionV2 is the report with PowerShell templates: the
// v1 fields plus "shell", so no v1 consumer receives PowerShell templates
// unknowingly (F020-FR-012, contract "workflow guide — --shell").
const WorkflowGuideSchemaVersionV2 = "ai-dev.workflow-guide/v2"

// Shell is the shell a guide report's templates are written for.
type Shell string

const (
	ShellPOSIX      Shell = "posix"
	ShellPowerShell Shell = "powershell"
)

// withheldNote replaces a PowerShell template whose feature identifier
// PowerShell cannot pass to ai-dev literally.
const withheldNote = "not shown: the feature identifier holds a character PowerShell cannot pass literally"

// RenderGuideCommand renders one template for pasting into a POSIX shell:
// fixed words and canonical tokens bare, the feature identifier as one
// single-quoted word (R-04), and each human slot as an unquoted )name(. The
// unbalanced ')' is a syntax error in sh, dash, bash and zsh under every
// option set measured, including emulate sh/ksh, shglob, kshglob and
// nobareglobqual, so an unfilled template runs nothing (R-03). A parenthesized
// (name) is not enough: zsh can read it as a glob pattern and run it.
func RenderGuideCommand(featureID string, template guide.Template) string {
	words := make([]string, 0, len(template.Words))
	for _, word := range template.Words {
		switch word.Kind {
		case guide.WordFeature:
			words = append(words, shellQuote(featureID))
		case guide.WordHuman:
			words = append(words, ")"+word.Text+"(")
		default:
			words = append(words, word.Text)
		}
	}
	return strings.Join(words, " ")
}

// RenderGuideCommandPowerShell renders one template for pasting into
// Windows PowerShell 5.1 or PowerShell 7: "& 'ai-dev'", every other fixed
// word and the feature identifier as single-quoted literals, and each human
// slot as )name(, an unexpected ')' that makes the whole line a parse error,
// so an unfilled template runs nothing (research R-13). ok is false when the
// identifier cannot be passed literally; the template is then withheld.
func RenderGuideCommandPowerShell(featureID string, template guide.Template) (command string, ok bool) {
	if !powershellLiteral(featureID) {
		return "", false
	}
	words := make([]string, 0, len(template.Words)+1)
	for i, word := range template.Words {
		switch {
		case word.Kind == guide.WordFeature:
			words = append(words, powershellQuote(featureID))
		case word.Kind == guide.WordHuman:
			words = append(words, ")"+word.Text+"(")
		case i == 0:
			words = append(words, "&", powershellQuote(word.Text))
		default:
			words = append(words, powershellQuote(word.Text))
		}
	}
	return strings.Join(words, " "), true
}

// renderCommand renders a template for shell; ok is false for a withheld
// PowerShell template.
func renderCommand(featureID string, template guide.Template, shell Shell) (string, bool) {
	if shell == ShellPowerShell {
		return RenderGuideCommandPowerShell(featureID, template)
	}
	return RenderGuideCommand(featureID, template), true
}

// inertQuote quotes an untrusted value for a report line pasted into shell.
func inertQuote(value string, shell Shell) string {
	if shell == ShellPowerShell {
		return powershellInertQuote(value)
	}
	return shellInertQuote(value)
}

// WriteGuideText writes one human-readable guidance report in a single write.
// Each template's label is a shell comment on its own line above the
// command, so pasting a whole line, or the whole report, never turns a label
// word into a command.
func WriteGuideText(w io.Writer, report guide.Report) error {
	return WriteGuideTextShell(w, report, ShellPOSIX)
}

// WriteGuideTextShell is WriteGuideText with the templates and quoted
// values written for shell.
func WriteGuideTextShell(w io.Writer, report guide.Report, shell Shell) error {
	if !report.Valid() {
		return fmt.Errorf("invalid workflow guide report: %+v", report)
	}
	var out strings.Builder
	switch report.Outcome {
	case sdd.StepRecommended:
		fmt.Fprintf(&out, "ai-dev: outcome=%s feature=%s state=%s activity=%s role=%s", report.Outcome, inertQuote(report.FeatureID, shell), report.State, report.Activity, report.Role)
		if report.Agent != "" {
			// configuration_invalid names no agent (F011 A2).
			fmt.Fprintf(&out, " agent=%s", report.Agent)
		}
		fmt.Fprintf(&out, " availability=%s source=%s note=%q\n", report.Availability, report.Source, report.Statement)
	case sdd.WorkflowTerminal:
		fmt.Fprintf(&out, "ai-dev: outcome=%s feature=%s state=%s note=%q\n", report.Outcome, inertQuote(report.FeatureID, shell), report.State, report.Statement)
	case sdd.ArtifactsInconsistent:
		fmt.Fprintf(&out, "ai-dev: outcome=%s feature=%s state=%s missing=%s note=%q\n", report.Outcome, inertQuote(report.FeatureID, shell), report.State, strings.Join(report.Missing, ","), report.Statement)
	case sdd.FeatureUnknown, sdd.StateInvalid:
		fmt.Fprintf(&out, "ai-dev: outcome=%s feature=%s note=%q\n", report.Outcome, inertQuote(report.FeatureID, shell), report.Statement)
	default:
		return fmt.Errorf("workflow guide outcome %q cannot be rendered", report.Outcome)
	}
	humanSlots, reason := false, false
	for _, template := range report.Templates {
		command, ok := renderCommand(report.FeatureID, template, shell)
		if !ok {
			command = "# " + withheldNote
		}
		fmt.Fprintf(&out, "  # %s\n  %s\n", template.Label, command)
		humanSlots = humanSlots || len(template.HumanSlots) > 0
		reason = reason || template.Kind == guide.KindApprove
	}
	if humanSlots {
		out.WriteString("  # replace each )slot( before running")
		if reason {
			out.WriteString("; --reason )reason( is optional for approval (006 FR-010)")
		}
		out.WriteString("\n")
	}
	_, err := io.WriteString(w, out.String())
	return err
}

type guideTemplateWire struct {
	Kind          guide.TemplateKind `json:"kind"`
	Label         string             `json:"label"`
	Command       string             `json:"command"`
	HumanSlots    []string           `json:"human_slots"`
	OptionalFlags []string           `json:"optional_flags,omitempty"`
	Withheld      bool               `json:"withheld,omitempty"` // v2 only
}

// WriteGuideJSON writes exactly one machine-readable guidance report. Fields
// shared with 005 keep its names and per-outcome presence.
func WriteGuideJSON(w io.Writer, report guide.Report) error {
	return WriteGuideJSONShell(w, report, ShellPOSIX)
}

// WriteGuideJSONShell is WriteGuideJSON for shell: POSIX keeps the v1
// report byte for byte; PowerShell writes v2.
func WriteGuideJSONShell(w io.Writer, report guide.Report, shell Shell) error {
	if !report.Valid() {
		return fmt.Errorf("invalid workflow guide report: %+v", report)
	}
	wire := struct {
		SchemaVersion     string              `json:"schema_version"`
		FeatureID         string              `json:"feature_id"`
		Outcome           sdd.Outcome         `json:"outcome"`
		CurrentState      string              `json:"current_state,omitempty"`
		Activity          string              `json:"activity,omitempty"`
		Role              string              `json:"role,omitempty"`
		MissingArtifacts  []string            `json:"missing_artifacts,omitempty"`
		Agent             string              `json:"agent,omitempty"`
		AgentAvailability string              `json:"agent_availability,omitempty"`
		Source            string              `json:"source,omitempty"`
		Templates         []guideTemplateWire `json:"templates"`
		Statement         string              `json:"statement"`
		Shell             Shell               `json:"shell,omitempty"`
	}{
		SchemaVersion:     WorkflowGuideSchemaVersion,
		FeatureID:         report.FeatureID,
		Outcome:           report.Outcome,
		CurrentState:      string(report.State),
		Activity:          string(report.Activity),
		Role:              string(report.Role),
		MissingArtifacts:  report.Missing,
		Agent:             string(report.Agent),
		AgentAvailability: string(report.Availability),
		Source:            string(report.Source),
		Templates:         make([]guideTemplateWire, 0, len(report.Templates)),
		Statement:         report.Statement,
	}
	if shell == ShellPowerShell {
		wire.SchemaVersion, wire.Shell = WorkflowGuideSchemaVersionV2, ShellPowerShell
	}
	for _, template := range report.Templates {
		slots := append([]string{}, template.HumanSlots...)
		command, ok := renderCommand(report.FeatureID, template, shell)
		wire.Templates = append(wire.Templates, guideTemplateWire{
			Kind:          template.Kind,
			Label:         template.Label,
			Command:       command,
			HumanSlots:    slots,
			OptionalFlags: template.OptionalFlags,
			Withheld:      !ok,
		})
	}
	return json.NewEncoder(w).Encode(wire)
}
