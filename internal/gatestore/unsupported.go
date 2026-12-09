package gatestore

import (
	"github.com/germanmunozs/ai-dev/internal/gate"
	"github.com/germanmunozs/ai-dev/internal/workflow"
)

const unsupportedPlatformWarning = "ai-dev: warning: human gate persistence is supported only on macOS, Linux and Windows"

type unsupportedStore struct{}

func (unsupportedStore) Commit(string, workflow.State, gate.Evidence) (gate.CommitStatus, []string) {
	return gate.Failed, []string{unsupportedPlatformWarning}
}
