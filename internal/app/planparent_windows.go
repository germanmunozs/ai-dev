package app

import (
	"errors"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// planOutputParentCheck accepts a plan output's directory on Windows only
// on a local NTFS volume of a fixed disk (Feature 020, research R-07).
// Git Management's filesystem observation comes to Windows in v0.9.0
// (T112–T113); the plan outputs of `new` and `advise` need only the volume.
func planOutputParentCheck(func(string) (gitmanager.FilesystemObservation, error)) func(string) error {
	return func(parent string) error {
		if winfs.CheckVolume(parent) != nil {
			return errors.New("the output directory is not on a supported production filesystem")
		}
		return nil
	}
}

// planOutputNameCheck is Windows' name rule for the plan file's name.
func planOutputNameCheck(name string) error { return winfs.ValidName(name) }
