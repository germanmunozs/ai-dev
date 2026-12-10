//go:build windows

package gatestore

import (
	"errors"
	"io/fs"
	"os"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// defaultOps on Windows: the project must be on local NTFS, the feature
// directory must not be a reparse point (os.Root also refuses one on the
// way), file modes have no meaning, and a directory cannot be flushed, so
// the rename, journaled by NTFS, is the commit (research R-03, R-07, R-08).
func defaultOps() ops {
	return ops{
		openRoot: func(dir string) (*os.Root, error) {
			if err := winfs.CheckVolume(dir); err != nil {
				return nil, err
			}
			return os.OpenRoot(dir)
		},
		openDir: func(root *os.Root, name string) (*os.File, error) {
			file, err := root.Open(name)
			if err != nil {
				return nil, err
			}
			if reparse, err := winfs.IsReparseFile(file); err != nil || reparse {
				_ = file.Close()
				if err == nil {
					err = errors.New("the feature directory is a reparse point")
				}
				return nil, err
			}
			// specs/F opens specs/f on NTFS; a decision is recorded only
			// under the path the directory is named with (T096, review R8).
			if !winfs.HasSpelling(file, name) {
				_ = file.Close()
				return nil, errors.New("the feature directory is named with another spelling")
			}
			return file, nil
		},
		lstat:    func(root *os.Root, name string) (fs.FileInfo, error) { return root.Lstat(name) },
		lock:     lockDir,
		readFile: func(root *os.Root, name string) ([]byte, error) { return root.ReadFile(name) },
		openTmp: func(root *os.Root, name string, flag int, perm fs.FileMode) (*os.File, error) {
			return root.OpenFile(name, flag, perm)
		},
		chmodTmp: func(*os.File, fs.FileMode) error { return nil },
		writeTmp: func(file *os.File, data []byte) error { _, err := file.Write(data); return err },
		syncTmp:  func(file *os.File) error { return file.Sync() },
		closeTmp: func(file *os.File) error { return file.Close() },
		// A program holding the record without delete sharing (an antivirus
		// scanner) delays the replace a bounded time (R-04, review Q5).
		rename: func(root *os.Root, oldname, newname string) error {
			return winfs.RenameRetry(func() error { return root.Rename(oldname, newname) })
		},
		remove:    func(root *os.Root, name string) error { return root.Remove(name) },
		syncDir:   func(*os.File) error { return nil },
		closeDir:  func(file *os.File) error { return file.Close() },
		afterStep: func(string) {},
	}
}
