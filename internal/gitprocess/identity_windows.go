package gitprocess

import (
	"io/fs"
	"os"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// deviceInode reports the volume serial number and the 128-bit file ID
// of the open file, in decimal (Feature 020, research-git.md G-01.3).
func deviceInode(file *os.File, _ fs.FileInfo) (string, string, error) {
	return winfs.FileIdentity(file)
}
