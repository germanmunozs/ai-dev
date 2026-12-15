package system

import (
	"strings"
	"testing"
)

func shim(rel string) []byte { return []byte(cmdShimHead + rel + cmdShimTail) }

// F020-FR-008, research R-10, data-model "Batch Launcher".
func TestParseCmdShim(t *testing.T) {
	rel := `node_modules\@anthropic-ai\claude-code\cli.js`
	if got, ok := parseCmdShim(shim(rel)); !ok || got != rel {
		t.Fatalf("parseCmdShim = %q, %v", got, ok)
	}
	for name, content := range map[string]string{
		"LF line endings":        strings.ReplaceAll(string(shim(rel)), "\r\n", "\n"),
		"extra command":          string(shim(rel)) + "calc\r\n",
		"%1 instead of %*":       strings.Replace(string(shim(rel)), "%*", "%1", 1),
		"command in the path":    string(shim(`x" & calc & "y.js`)),
		"variable in the path":   string(shim(`%PATH%\x.js`)),
		"delayed expansion":      string(shim(`!x!\y.js`)),
		"absolute path":          string(shim(`C:\x.js`)),
		"empty path":             string(shim(``)),
		"control character":      string(shim("x\ty.js")),
		"other interpreter":      strings.Replace(string(shim(rel)), `SET "_prog=node"`, `SET "_prog=python"`, 1),
		"prefix only":            cmdShimHead,
		"arbitrary batch file":   "@echo off\r\nnode cli.js %*\r\n",
		"leading byte":           " " + string(shim(rel)),
		"second launch appended": string(shim(rel)) + string(shim(rel)),
	} {
		if got, ok := parseCmdShim([]byte(content)); ok {
			t.Errorf("%s: accepted, script %q", name, got)
		}
	}
}

func TestInertArg(t *testing.T) {
	for _, arg := range []string{"init", "--type", "java-application", "-DgroupId=com.example", "--package=create-vite@9.4.0", `C:\x\y`, "a,b", "x+y"} {
		if !inertArg(arg) {
			t.Errorf("inertArg(%q) = false", arg)
		}
	}
	for _, arg := range []string{"", "a b", "a&b", "a|b", "a<b", "a>b", "a^b", `a"b`, "%PATH%", "!x!", "(x)", "a\nb", "a\tb", "ñ", "a;b", "a'b", "a`b", "a*b", "a?b"} {
		if inertArg(arg) {
			t.Errorf("inertArg(%q) = true", arg)
		}
	}
}

// FuzzCmdShim: accepted content is exactly the template around a path with
// no special character.
func FuzzCmdShim(f *testing.F) {
	f.Add(shim(`node_modules\x\cli.js`))
	f.Add(shim(`a" & calc & "b`))
	f.Add([]byte("@echo off\r\n"))
	f.Fuzz(func(t *testing.T, content []byte) {
		rel, ok := parseCmdShim(content)
		if !ok {
			return
		}
		if string(shim(rel)) != string(content) || strings.ContainsAny(rel, `"%!^&|<>:*?`) {
			t.Fatalf("accepted %q with script %q", content, rel)
		}
	})
}
