package advise

import (
	"regexp"
	"strings"
	"testing"
)

// templateTexts returns every text a template can produce, for every agent,
// with every formatter and test command selected, and every plan content
// built from them in a project where every rule fires.
func templateTexts(t *testing.T) map[string]string {
	t.Helper()
	texts := map[string]string{
		"reviewer.md": reviewerText, "run-tests.md": runTestsText, "commit-message.md": commitMessageText, "agents.md": agentsText,
	}
	all := params{formatters: formatters, testers: testers}
	for _, rl := range rules {
		if rl.template == nil {
			continue
		}
		for _, agent := range MatrixAgents() {
			for i, part := range rl.template(agent, all) {
				name := rl.id + "/" + agent + "/" + part.Path + "#" + string(rune('0'+i))
				var b strings.Builder
				b.WriteString(part.Create + part.TOMLAppend)
				for _, add := range part.Adds {
					b.WriteString(add.Member + " " + add.Value + "\n")
				}
				for _, e := range part.Executes {
					b.WriteString(e + "\n")
				}
				texts[name] = b.String()
			}
		}
	}
	root := project(map[string]string{"Cargo.toml": "", "package.json": "{}", "ruff.toml": "", ".prettierrc": "{}"})
	report := Evaluate(root, agentTargets(MatrixAgents()...), githubRemote, Filters{})
	for _, rec := range report.Recommendations {
		if !rec.Selectable {
			continue
		}
		plan, refusal := BuildPlan(report, []string{rec.ID}, root)
		if refusal != nil {
			t.Fatalf("%s: %+v", rec.ID, *refusal)
		}
		for _, target := range plan.Targets {
			texts["plan "+rec.ID+" "+target.Path] = target.Content + strings.Join(target.Executes, "\n")
		}
	}
	return texts
}

// F016-FR-011, F016-FR-020, SC-004: no template relaxes a permission,
// accepts automatically or fetches an unpinned package.
func TestTemplatesNeverRelax(t *testing.T) {
	forbidden := []string{
		"npx -y", "npx --yes", " -y ", "--yes", "trust: true", `"trust":true`, `"trust": true`, "autoApprove", "allowed-tools", "allowedTools",
		"permissionMode", `permission = "always"`, `"allow"`, "bypassPermissions", "acceptEdits", "yolo", "dangerously", "uvx", "pipx run", "docker run",
	}
	allowValue := regexp.MustCompile(`(?im)(decision|permission|edit|bash|write)"?\s*[:=]\s*"?allow`)
	approval := regexp.MustCompile(`approvalMode"?\s*[:=]\s*"?([A-Za-z-]+)`)
	texts := templateTexts(t)
	if len(texts) < 60 {
		t.Fatalf("only %d texts", len(texts))
	}
	for name, text := range texts {
		lower := strings.ToLower(text)
		for _, f := range forbidden {
			if strings.Contains(lower, strings.ToLower(f)) {
				t.Errorf("%s contains %q", name, f)
			}
		}
		if allowValue.MatchString(text) {
			t.Errorf("%s grants a permission: %q", name, allowValue.FindString(text))
		}
		for _, m := range approval.FindAllStringSubmatch(text, -1) {
			if m[1] != "plan" {
				t.Errorf("%s: approvalMode %s", name, m[1])
			}
		}
		for rest := text; ; {
			i := strings.Index(rest, "npx ")
			if i < 0 {
				break
			}
			rest = rest[i+len("npx "):]
			if !strings.HasPrefix(rest, "--no-install ") {
				t.Errorf("%s: npx without --no-install", name)
			}
		}
	}
}

// Every third-party MCP template names a server of the rule data, which
// cites an official source and the version verified (F016-FR-011).
func TestThirdPartyServersCiteTheirSource(t *testing.T) {
	for _, s := range thirdPartyServers {
		if !strings.HasPrefix(s.Source, "https://") || s.Version == "" || s.VerifiedOn != VerifiedOn || !strings.HasPrefix(s.URL, "https://") {
			t.Errorf("server %+v", s)
		}
	}
	all := params{formatters: formatters, testers: testers}
	found := 0
	for _, agent := range MatrixAgents() {
		for _, part := range githubTemplate(agent, all) {
			found++
			text := part.Create
			for _, add := range part.Adds {
				text += add.Value
			}
			named := false
			for _, s := range thirdPartyServers {
				named = named || strings.Contains(text, s.URL)
			}
			if !named {
				t.Errorf("%s %s names no cited server", agent, part.Path)
			}
		}
	}
	if found != 5 {
		t.Fatalf("%d GitHub templates, want 5 (owner decision 4 as narrowed)", found)
	}
}
