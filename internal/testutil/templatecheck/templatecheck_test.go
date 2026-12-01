package templatecheck

import "testing"

func TestViolations(t *testing.T) {
	for _, text := range []string{
		"run npx -y pkg", "--yes", `{"trust": true}`, `"permission": "allow"`, "edit = allow", `approvalMode: "yolo"`,
		"uvx ruff", "npx pkg", "bypassPermissions",
	} {
		if len(Violations(text)) == 0 {
			t.Errorf("%q passed", text)
		}
	}
	for _, text := range []string{
		"make test", `approvalMode: "plan"`, "npx --no-install prettier --check .", "uv run pytest", "",
	} {
		if v := Violations(text); len(v) != 0 {
			t.Errorf("%q: %v", text, v)
		}
	}
}
