package workflow

import (
	"io/fs"
	"os"
	"time"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// recordWriterWait bounds how long a reader waits for the gate writer of a
// feature directory: one record replace.
const recordWriterWait = 2 * time.Second

// awaitRecordWriter is called when the record of dir is missing. On NTFS a
// replace with POSIX semantics can leave the record's name absent for tens
// of milliseconds (measured on GitHub's runners), and the gate store
// replaces it holding the directory's lock (winfs.LockDirectory). So the
// reader waits for that lock to be free and reports whether to look again:
// only when the directory has ever been locked. It writes nothing and
// fails open to the first answer.
func awaitRecordWriter(root fs.FS, dir string) bool {
	d, err := root.Open(dir)
	if err != nil {
		return false
	}
	defer d.Close()
	f, ok := d.(*os.File)
	if !ok {
		return false
	}
	locked, _ := winfs.WaitDirectoryUnlocked(f, recordWriterWait)
	return locked
}
