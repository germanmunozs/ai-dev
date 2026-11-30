// Package templatecheck refuses template texts that relax an agent's
// approvals, permissions, trust or sandbox. It is imported only from test
// files: by Feature 016's advisor and Feature 017's harness templates
// (F016-FR-011, F017-FR-014, SC-005).
package templatecheck

import (
	"regexp"
	"strings"
	"testing"
)

// forbidden are the strings no template may contain, compared without case.
var forbidden = []string{
	"npx -y", "npx --yes", " -y ", "--yes", "trust: true", `"trust":true`, `"trust": true`, "autoApprove", "allowed-tools", "allowedTools",
	"permissionMode", `permission = "always"`, `"allow"`, "bypassPermissions", "acceptEdits", "yolo", "dangerously", "uvx", "pipx run", "docker run",
}

var (
	allowValue = regexp.MustCompile(`(?im)(decision|permission|edit|bash|write)"?\s*[:=]\s*"?allow`)
	approval   = regexp.MustCompile(`approvalMode"?\s*[:=]\s*"?([A-Za-z-]+)`)
)

// Violations returns why text relaxes an agent's safety, or nothing.
func Violations(text string) []string {
	var found []string
	lower := strings.ToLower(text)
	for _, f := range forbidden {
		if strings.Contains(lower, strings.ToLower(f)) {
			found = append(found, "contains "+strings.TrimSpace(f))
		}
	}
	if allowValue.MatchString(text) {
		found = append(found, "grants a permission: "+allowValue.FindString(text))
	}
	for _, m := range approval.FindAllStringSubmatch(text, -1) {
		if m[1] != "plan" {
			found = append(found, "approvalMode "+m[1])
		}
	}
	for rest := text; ; {
		i := strings.Index(rest, "npx ")
		if i < 0 {
			break
		}
		rest = rest[i+len("npx "):]
		if !strings.HasPrefix(rest, "--no-install ") {
			found = append(found, "npx without --no-install")
		}
	}
	return found
}

// CheckNeverRelaxes reports every violation in texts, keyed by name.
func CheckNeverRelaxes(t *testing.T, texts map[string]string) {
	t.Helper()
	for name, text := range texts {
		for _, v := range Violations(text) {
			t.Errorf("%s: %s", name, v)
		}
	}
}
