//go:build unix || windows

package gitmanager

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The sentinels Git runs are the T018 program (internal/testutil/sentinel)
// on every platform (Feature 020, T114). The file keeps its name: the 008
// boundary test lets only it and testhelpers_test.go start processes.

func TestHostileGitSentinelsRecordRealGitInvocations(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skipf("Git unavailable: %v", err)
	}
	tests := []struct {
		mechanism string
		trigger   func(*testing.T, string, string, hostileGitSentinels) commandObservation
	}{
		{"editor", triggerEditor},
		{"pager", triggerPager},
		{"askpass", triggerAskpass},
		{"ssh", triggerSSH},
		{"gpg", triggerGPG},
		{"fsmonitor", triggerFSMonitor},
		{"filter", triggerCleanFilter},
	}
	for _, test := range tests {
		test := test
		t.Run(test.mechanism, func(t *testing.T) {
			if test.mechanism == "pager" && runtime.GOOS == "windows" {
				t.Skip("posix-mechanism: Git pages only to a terminal, which these tests drive through a POSIX pseudo-terminal")
			}
			repository := newIsolatedGitRepository(t, git)
			sentinels := newHostileGitSentinels(t)
			observation := test.trigger(t, git, repository, sentinels)
			if err := verifySentinelInvocation(sentinels, test.mechanism); err != nil {
				t.Fatalf("%s; Git exit error=%v output=%q", err, observation.err, observation.output)
			}
			t.Logf("%s: helper executed and append-only marker recorded (Git error=%v)", test.mechanism, observation.err)
		})
	}
}

func TestSentinelVerificationRejectsExecutionWithoutMarker(t *testing.T) {
	markerParent := t.TempDir()
	marker := filepath.Join(markerParent, "marker")
	witness := filepath.Join(t.TempDir(), "witness")
	sentinels := newHostileGitSentinelsAt(t, marker, witness)
	if err := os.Remove(markerParent); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(markerParent, []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	_ = exec.Command(sentinels.Commands["pager"]).Run()
	err := verifySentinelInvocation(sentinels, "pager")
	if err == nil || !strings.Contains(err.Error(), "executed but marker is absent") {
		t.Fatalf("verification error=%v", err)
	}
}

func TestSentinelMarkerIsAppendOnly(t *testing.T) {
	sentinels := newHostileGitSentinels(t)
	for invocation := 0; invocation < 2; invocation++ {
		if output, err := exec.Command(sentinels.Commands["pager"]).CombinedOutput(); err != nil {
			t.Fatalf("sentinel invocation %d: %v: %s", invocation, err, output)
		}
	}
	marker, err := os.ReadFile(sentinels.MarkerPath)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, line := range bytes.Split(marker, []byte{'\n'}) {
		if string(line) == "pager" {
			count++
		}
	}
	if count != 2 {
		t.Fatalf("marker invocation count=%d, want 2; marker=%q", count, marker)
	}
}
