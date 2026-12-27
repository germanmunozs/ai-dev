package gitstore

import (
	"os"
	"path/filepath"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// prepareStateRoot creates the state root owner-only (research R-06) and
// accepts it only as an owner-only directory on a local NTFS volume whose
// path is spelled as stored: an 8.3 or case-variant spelling would name the
// same directory under another state root identity (Feature 020, T098).
func prepareStateRoot(rootPath string) error {
	refuse := func(detail string) error {
		return &PlatformError{Reason: gitmanager.ReasonAuditUnavailable, Detail: detail}
	}
	native := filepath.FromSlash(rootPath)
	if err := winfs.CheckVolume(filepath.VolumeName(native) + `\`); err != nil {
		return refuse("state root volume: " + err.Error())
	}
	if err := winfs.MkdirAllOwnerOnly(native); err != nil {
		return refuse("create state root: " + err.Error())
	}
	if err := requirePrivateDirectory(rootPath); err != nil {
		return err
	}
	dir, err := os.Open(native)
	if err != nil {
		return refuse("open state root: " + err.Error())
	}
	defer dir.Close()
	if final, err := winfs.FinalPath(dir); err != nil || final != native {
		return refuse("state root " + rootPath + " is not spelled as stored")
	}
	return nil
}
