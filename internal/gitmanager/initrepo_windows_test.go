package gitmanager

import (
	"slices"
	"strings"
	"testing"
)

// G-03.5: on Windows the init postconditions expect exactly the local
// settings Git writes on NTFS; a POSIX root gets none.
func TestWindowsInitPostconditions(t *testing.T) {
	want := []Condition{
		{Kind: ConditionConfigValue, Subject: "core.filemode", Expected: "false"},
		{Kind: ConditionConfigValue, Subject: "core.ignorecase", Expected: "true"},
		{Kind: ConditionConfigValue, Subject: "core.symlinks", Expected: "false"},
	}
	if got := windowsInitPostconditions([]byte("C:/Users/u/project")); !slices.Equal(got, want) {
		t.Fatalf("Windows root: %v", got)
	}
	for _, root := range []string{"/home/u/project", "c:/Users/u/project", `C:\Users\u\project`} {
		if got := windowsInitPostconditions([]byte(root)); got != nil {
			t.Fatalf("%s: %v", root, got)
		}
	}
}

// G-03.5 against real Git: in an environment with no system or global
// configuration, git init writes exactly the POSIX keys plus the three
// Windows ones with the expected values, and no other key.
func TestWindowsInitConfigRealGit(t *testing.T) {
	expected := map[string]string{"core.repositoryformatversion": "0", "core.bare": "false", "core.logallrefupdates": "true"}
	for _, condition := range windowsInitPostconditions([]byte("C:/")) {
		expected[condition.Subject] = condition.Expected
	}
	for _, git := range hostGits(t) {
		t.Run(git, func(t *testing.T) {
			repository := t.TempDir()
			if observation := runIsolatedGit(t, git, repository, hostileGitSentinels{}, "", nil, "init", "-q", "--", repository); observation.err != nil {
				t.Fatalf("init: %v: %s", observation.err, observation.output)
			}
			observation := runIsolatedGit(t, git, repository, hostileGitSentinels{}, "", nil, "config", "--local", "--list")
			if observation.err != nil {
				t.Fatalf("config: %v: %s", observation.err, observation.output)
			}
			got := map[string]string{}
			for _, line := range strings.Split(strings.TrimSpace(observation.output), "\n") {
				key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
				got[key] = value
			}
			for key, value := range expected {
				if got[key] != value {
					t.Errorf("%s = %q, want %q", key, got[key], value)
				}
			}
			for key, value := range got {
				if _, ok := expected[key]; !ok {
					t.Errorf("git init wrote an unexpected key %s = %q", key, value)
				}
			}
		})
	}
}
