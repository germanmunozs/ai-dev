package gatestore

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/gate"
	"github.com/germanmunozs/ai-dev/internal/workflow"
)

// T096, F020-FR-005: on Windows a decision is recorded only under the
// identifier the feature directory is named with.
func TestCommitRefusesAnotherSpelling(t *testing.T) {
	repo := makeStoreRepo(t, `{"state":"draft"}`)
	record := filepath.Join(repo, "specs", "f", workflow.RecordFileName)
	before, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	status, _ := New(repo).Commit("F", workflow.Draft, testEvidence(workflow.Draft, workflow.Specified, "", false))
	after, _ := os.ReadFile(record)
	if status == gate.Committed || string(after) != string(before) {
		t.Fatalf("status=%v record=%q", status, after)
	}
	if status, _ := New(repo).Commit("f", workflow.Draft, testEvidence(workflow.Draft, workflow.Specified, "", false)); status != gate.Committed {
		t.Fatalf("exact spelling: status=%v", status)
	}
}

// Review R8: every component counts, specs included.
func TestCommitRefusesAnotherSpellingOfSpecs(t *testing.T) {
	repo := makeStoreRepo(t, `{"state":"draft"}`)
	if err := os.Rename(filepath.Join(repo, "specs"), filepath.Join(repo, "Specs")); err != nil {
		t.Fatal(err)
	}
	status, _ := New(repo).Commit("f", workflow.Draft, testEvidence(workflow.Draft, workflow.Specified, "", false))
	if status == gate.Committed {
		t.Fatal("committed through Specs for specs")
	}
}
