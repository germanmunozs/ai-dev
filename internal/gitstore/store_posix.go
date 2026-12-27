//go:build (darwin && !ios) || (linux && !android)

package gitstore

import (
	"os"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
)

// prepareStateRoot creates the state root with mode 0700 and accepts it
// only as a private directory owned by this user.
func prepareStateRoot(rootPath string) error {
	if err := os.MkdirAll(rootPath, 0o700); err != nil {
		return &PlatformError{Reason: gitmanager.ReasonAuditUnavailable, Detail: "create state root: " + err.Error()}
	}
	return requirePrivateDirectory(rootPath)
}
