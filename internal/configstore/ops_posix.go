//go:build (darwin && !ios) || (linux && !android)

package configstore

import (
	"io/fs"
	"os"
)

func openProject(dir string) (*os.Root, error) { return os.OpenRoot(dir) }

func defaultOps() ops {
	return ops{
		lstat:   func(root *os.Root, name string) (fs.FileInfo, error) { return root.Lstat(name) },
		mkdir:   func(root *os.Root, name string) error { return root.Mkdir(name, 0o755) },
		openDir: func(root *os.Root, name string) (*os.File, error) { return root.Open(name) },
		openTmp: func(root *os.Root, name string) (*os.File, error) {
			return root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		},
		chmodTmp:  func(file *os.File, perm fs.FileMode) error { return file.Chmod(perm) },
		writeTmp:  func(file *os.File, data []byte) error { _, err := file.Write(data); return err },
		syncTmp:   func(file *os.File) error { return file.Sync() },
		closeTmp:  func(file *os.File) error { return file.Close() },
		rename:    func(root *os.Root, oldname, newname string) error { return root.Rename(oldname, newname) },
		remove:    func(root *os.Root, name string) error { return root.Remove(name) },
		syncDir:   func(file *os.File) error { return file.Sync() },
		afterStep: func(string) {},
	}
}
