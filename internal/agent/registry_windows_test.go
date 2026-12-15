package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// F020-FR-008: an agent found only as a batch file ai-dev would refuse is
// unavailable, with the unsafe_launcher note and its reason.
func TestRegistryNotesUnsafeLaunchers(t *testing.T) {
	dir := t.TempDir()
	batch := filepath.Join(dir, "claude.cmd")
	if err := os.WriteFile(batch, []byte("@echo off\r\nnode cli.js %*\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	native := filepath.Join(dir, "codex.exe")
	if err := os.WriteFile(native, []byte("MZ"), 0o755); err != nil {
		t.Fatal(err)
	}
	statuses := NewRegistry(&recordingExecutor{paths: map[string]string{"claude": batch, "codex": native}}).List()
	claude, codex := statuses[0], statuses[1]
	if claude.Availability != Unavailable || claude.Note != NoteUnsafeLauncher || !strings.HasPrefix(claude.Detail, "unsafe_launcher: "+batch) {
		t.Errorf("claude %+v", claude)
	}
	if codex.Availability != Available || codex.Note != "" || codex.Detail != "" {
		t.Errorf("codex %+v", codex)
	}
}
