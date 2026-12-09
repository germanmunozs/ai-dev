//go:build windows

package configstore

import (
	"io/fs"
	"os"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// openProject accepts only a project on local NTFS (research R-07).
func openProject(dir string) (*os.Root, error) {
	if err := winfs.CheckVolume(dir); err != nil {
		return nil, err
	}
	return os.OpenRoot(dir)
}

// defaultOps on Windows: a directory cannot be flushed, so the rename,
// journaled by NTFS, is the commit (research R-03); os.Root refuses reparse
// points on the way.
func defaultOps() ops {
	return ops{
		lstat:   func(root *os.Root, name string) (fs.FileInfo, error) { return root.Lstat(name) },
		mkdir:   func(root *os.Root, name string) error { return root.Mkdir(name, 0o755) },
		openDir: func(root *os.Root, name string) (*os.File, error) { return root.Open(name) },
		openTmp: func(root *os.Root, name string) (*os.File, error) {
			return root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		},
		// The read-only attribute is the only mode on Windows; copied to
		// the temporary file, it would make the rename fail (review R3).
		chmodTmp:  func(*os.File, fs.FileMode) error { return nil },
		writeTmp:  func(file *os.File, data []byte) error { _, err := file.Write(data); return err },
		syncTmp:   func(file *os.File) error { return file.Sync() },
		closeTmp:  func(file *os.File) error { return file.Close() },
		rename:    func(root *os.Root, oldname, newname string) error { return root.Rename(oldname, newname) },
		remove:    func(root *os.Root, name string) error { return root.Remove(name) },
		syncDir:   func(*os.File) error { return nil },
		afterStep: func(string) {},
	}
}
