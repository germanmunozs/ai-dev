//go:build (darwin && !ios) || (linux && !android)

package gatestore

import (
	"io/fs"
	"os"
)

func defaultOps() ops {
	return ops{
		openRoot: os.OpenRoot,
		openDir:  func(root *os.Root, name string) (*os.File, error) { return root.Open(name) },
		lstat:    func(root *os.Root, name string) (fs.FileInfo, error) { return root.Lstat(name) },
		lock:     lockDir,
		readFile: func(root *os.Root, name string) ([]byte, error) { return root.ReadFile(name) },
		openTmp: func(root *os.Root, name string, flag int, perm fs.FileMode) (*os.File, error) {
			return root.OpenFile(name, flag, perm)
		},
		chmodTmp:  func(file *os.File, perm fs.FileMode) error { return file.Chmod(perm) },
		writeTmp:  func(file *os.File, data []byte) error { _, err := file.Write(data); return err },
		syncTmp:   func(file *os.File) error { return file.Sync() },
		closeTmp:  func(file *os.File) error { return file.Close() },
		rename:    func(root *os.Root, oldname, newname string) error { return root.Rename(oldname, newname) },
		remove:    func(root *os.Root, name string) error { return root.Remove(name) },
		syncDir:   func(file *os.File) error { return file.Sync() },
		closeDir:  func(file *os.File) error { return file.Close() },
		afterStep: func(string) {},
	}
}
