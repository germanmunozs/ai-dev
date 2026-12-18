package gitmanager

import (
	"io/fs"
	"os"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// sourceFileIdentity is the volume serial number and file ID of an open
// source.
func sourceFileIdentity(file *os.File, _ fs.FileInfo) (device, inode string, ok bool) {
	volume, id, err := winfs.FileIdentity(file)
	return volume, id, err == nil
}
