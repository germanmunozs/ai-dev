package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/germanmunozs/ai-dev/internal/selection"
)

// unquotePowerShell reverses powershellQuote.
func unquotePowerShell(t *testing.T, quoted string) string {
	t.Helper()
	runes := []rune(quoted)
	if len(runes) < 2 || runes[0] != '\'' || runes[len(runes)-1] != '\'' {
		t.Fatalf("not single-quoted: %q", quoted)
	}
	var out []rune
	inner := runes[1 : len(runes)-1]
	for i := 0; i < len(inner); i++ {
		if strings.ContainsRune(powershellQuotes, inner[i]) {
			if i+1 >= len(inner) || inner[i+1] != inner[i] {
				t.Fatalf("lone quote character in %q", quoted)
			}
			i++
		}
		out = append(out, inner[i])
	}
	return string(out)
}

// F020-FR-012, research R-13, data-model "Guide Shell".
func TestPowerShellQuote(t *testing.T) {
	for value, want := range map[string]string{
		"f":         `'f'`,
		"it's":      `'it''s'`,
		"‘a’‚b‛":    "'‘‘a’’‚‚b‛‛'",
		"$(calc)":   `'$(calc)'`,
		"`x`":       "'`x`'",
		"a b;c|d&e": `'a b;c|d&e'`,
		"ñandú":     `'ñandú'`,
		"--":        `'--'`,
		"@(x)":      `'@(x)'`,
		"%PATH%":    `'%PATH%'`,
	} {
		got := powershellQuote(value)
		if got != want || unquotePowerShell(t, got) != value {
			t.Errorf("powershellQuote(%q) = %q, want %q", value, got, want)
		}
	}
}

func TestPowerShellLiteral(t *testing.T) {
	for _, value := range []string{"f", "001-feature", "it's", "$(x)", "a b", "ñ", "‘q’"} {
		if !powershellLiteral(value) {
			t.Errorf("powershellLiteral(%q) = false", value)
		}
	}
	for _, value := range []string{"", "a\"b", `a\b`, "a\nb", "a\x1bb", "a\x00b", "a\x7fb", "a\xffb"} {
		if powershellLiteral(value) {
			t.Errorf("powershellLiteral(%q) = true", value)
		}
	}
}

func TestPowerShellInertQuote(t *testing.T) {
	for value, want := range map[string]string{
		"f":                      `'f'`,
		"x$(calc)":               `'x$(calc)'`,
		"a\nb":                   `'a\nb'`,
		"010-\x1b]52;c;aGk=\x07": `'010-\x1b]52;c;aGk=\a'`,
		`a"b`:                    `'a"b'`,
		"it's":                   `'it''s'`,
	} {
		if got := powershellInertQuote(value); got != want || strings.ContainsAny(got, "\n\r\x1b") {
			t.Errorf("powershellInertQuote(%q) = %q, want %q", value, got, want)
		}
	}
}

// FuzzPowerShellQuote: the quoted form always reverses to the value and
// holds no lone quote character.
func FuzzPowerShellQuote(f *testing.F) {
	for _, seed := range []string{"f", "it's", "‘’", "''", "$(x)"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		if utf8.ValidString(value) && unquotePowerShell(t, powershellQuote(value)) != value {
			t.Fatalf("round trip of %q", value)
		}
		if inert := powershellInertQuote(value); strings.ContainsAny(inert, "\n\r") {
			t.Fatalf("inert quote of %q spans lines: %q", value, inert)
		}
	})
}

// Contract "workflow guide — --shell": the PowerShell report, text and v2
// JSON, and a withheld template.
func TestGuideReportPowerShell(t *testing.T) {
	report := guideReport(t, "it's", "specified", selection.RoleSelected, false)
	var text, wire bytes.Buffer
	if err := WriteGuideTextShell(&text, report, ShellPowerShell); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"ai-dev: outcome=step_recommended feature='it''s' state=specified ",
		"  & 'ai-dev' 'workflow' 'transition' '--' 'it''s' )target-state(\n",
		"  & 'ai-dev' 'workflow' 'approve' '--approver' )approver( '--' 'it''s' )target-state(\n",
	} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("text lacks %q:\n%s", want, text.String())
		}
	}
	if err := WriteGuideJSONShell(&wire, report, ShellPowerShell); err != nil {
		t.Fatal(err)
	}
	var object map[string]any
	if err := json.Unmarshal(wire.Bytes(), &object); err != nil {
		t.Fatal(err)
	}
	if object["schema_version"] != WorkflowGuideSchemaVersionV2 || object["shell"] != "powershell" {
		t.Errorf("JSON %s", wire.String())
	}

	var posix bytes.Buffer
	if err := WriteGuideJSONShell(&posix, report, ShellPOSIX); err != nil {
		t.Fatal(err)
	}
	var v1 bytes.Buffer
	if err := WriteGuideJSON(&v1, report); err != nil {
		t.Fatal(err)
	}
	if posix.String() != v1.String() || strings.Contains(v1.String(), `"shell"`) || strings.Contains(v1.String(), `"withheld"`) {
		t.Errorf("the POSIX report changed: %s", posix.String())
	}

	withheld := guideReport(t, `a"b`, "specified", selection.RoleSelected, false)
	text.Reset()
	wire.Reset()
	if err := WriteGuideTextShell(&text, withheld, ShellPowerShell); err != nil {
		t.Fatal(err)
	}
	if err := WriteGuideJSONShell(&wire, withheld, ShellPowerShell); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(text.String(), "& 'ai-dev'") || !strings.Contains(text.String(), "  # "+withheldNote+"\n") ||
		!strings.Contains(wire.String(), `"command":"","human_slots"`) || !strings.Contains(wire.String(), `"withheld":true`) {
		t.Errorf("withheld template:\n%s\n%s", text.String(), wire.String())
	}
}
