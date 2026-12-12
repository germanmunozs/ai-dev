package gitstore

import (
	"runtime"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
)

// The fail-closed implementations are compiled on every platform so they
// can be tested on any host; unsupported_other.go selects them.

func unsupportedError() error {
	return unsupportedErrorOn(runtime.GOOS)
}

// unsupportedErrorOn names v0.9.0 and WSL2 on Windows (F020-FR-020).
func unsupportedErrorOn(goos string) error {
	detail := "durable Git state is supported only on macOS and Linux"
	if goos == "windows" {
		detail = gitmanager.WindowsDeferral
	}
	return &PlatformError{Reason: gitmanager.ReasonPlatformUnsupported, Detail: detail}
}

func unsupportedObserveFilesystem(string) (gitmanager.FilesystemObservation, error) {
	return gitmanager.FilesystemObservation{}, unsupportedError()
}

func unsupportedProbePrimitives(string) (gitmanager.FilesystemPrimitives, error) {
	return gitmanager.FilesystemPrimitives{}, unsupportedError()
}

func unsupportedOpen(gitmanager.ObservedPath) (*Store, error) { return nil, unsupportedError() }
