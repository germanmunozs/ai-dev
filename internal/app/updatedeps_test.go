package app

import (
	"testing"

	"github.com/germanmunozs/ai-dev/internal/update"
)

// TestZeroDependenciesHaveNoUpdateSource guards SC-006: the Dependencies
// tests build by hand reach no release source.
func TestZeroDependenciesHaveNoUpdateSource(t *testing.T) {
	if (Dependencies{}).Update.Source != nil {
		t.Fatal("zero Dependencies has an update source")
	}
	d := DefaultUpdateDependencies()
	if d.Source == nil || d.Source.RepoURL != update.DefaultSource().RepoURL || d.LookupEnv == nil || d.Now == nil ||
		d.Executable == nil || d.Version == nil || d.Executor == nil || d.GOOS == "" || d.GOARCH == "" {
		t.Fatalf("defaults incomplete: %+v", d)
	}
}

// TestUpdateStateDir proves research R-09: the cache lives in the parent of
// Git Management's state root.
func TestUpdateStateDir(t *testing.T) {
	env := func(m map[string]string) func(string) (string, bool) {
		return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
	}
	cases := []struct {
		goos string
		env  map[string]string
		want string
		ok   bool
	}{
		{"darwin", map[string]string{"HOME": "/Users/me"}, "/Users/me/Library/Application Support/ai-dev/state", true},
		{"linux", map[string]string{"HOME": "/home/me"}, "/home/me/.local/state/ai-dev", true},
		{"linux", map[string]string{"HOME": "/home/me", "XDG_STATE_HOME": "/xdg"}, "/xdg/ai-dev", true},
		{"linux", map[string]string{}, "", false},
		{"linux", map[string]string{"HOME": "relative"}, "", false},
		{"windows", map[string]string{"LOCALAPPDATA": `C:\Users\me\AppData\Local`}, `C:\Users\me\AppData\Local\ai-dev\state`, true},
		{"windows", map[string]string{"LOCALAPPDATA": `d:/profiles/me/`}, `d:/profiles/me\ai-dev\state`, true},
		{"windows", map[string]string{"HOME": "/home/me"}, "", false},
		{"windows", map[string]string{"LOCALAPPDATA": ""}, "", false},
		{"windows", map[string]string{"LOCALAPPDATA": `AppData\Local`}, "", false},
		{"windows", map[string]string{"LOCALAPPDATA": `C:AppData`}, "", false},
		{"windows", map[string]string{"LOCALAPPDATA": `\\server\share\me`}, "", false},
		{"windows", map[string]string{"LOCALAPPDATA": `C:\`}, "", false},
	}
	for _, c := range cases {
		got, ok := updateStateDir(UpdateDependencies{GOOS: c.goos, LookupEnv: env(c.env)})
		if got != c.want || ok != c.ok {
			t.Errorf("%s %v: %q, %v; want %q, %v", c.goos, c.env, got, ok, c.want, c.ok)
		}
	}
}
