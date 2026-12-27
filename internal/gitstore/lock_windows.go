package gitstore

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// openLockFile opens the existing lock file, or creates it exclusively.
// An existing one must be a regular file, not a reparse point, with a
// single link, owned by this user (or by Administrators for an elevated
// one); file modes have no meaning on Windows, and the state root's
// owner-only DACL keeps it private.
func (s *Store) openLockFile(dir, name string) (*os.File, error) {
	file, err := s.root.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err == nil {
		if err = file.Sync(); err == nil {
			err = s.records.syncDirectory(dir)
		}
		if err != nil {
			file.Close()
			return nil, err
		}
		return file, nil
	}
	if !errors.Is(err, os.ErrExist) {
		return nil, err
	}
	named, err := s.root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !named.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	file, err = s.root.OpenFile(name, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	if err := checkLockFile(file, named); err != nil {
		file.Close()
		return nil, err
	}
	return file, nil
}

func checkLockFile(file *os.File, named os.FileInfo) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || !os.SameFile(info, named) {
		return errors.New("not the regular file named")
	}
	owner, err := winfs.Owner(file)
	if err != nil {
		return err
	}
	owners, err := winfs.CurrentOwners()
	if err != nil || !slices.Contains(owners, owner) {
		return errors.New("not owned by the current user")
	}
	if links, err := winfs.LinkCount(file); err != nil || links != 1 {
		return fmt.Errorf("%d hard links", links)
	}
	return nil
}

// proveProject opens the project path as a directory, refusing a reparse
// point, and proves through the handle that it is the identified volume
// serial number and file ID and that the lock namespace key derives from
// them.
func proveProject(project gitmanager.PhysicalProjectIdentity, key string) error {
	dir, err := winfs.OpenShared(filepath.FromSlash(string(project.ReversiblePathBytes())))
	if err != nil {
		return err
	}
	defer dir.Close()
	info, err := dir.Stat()
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("project is not a directory")
	}
	device, inode, err := winfs.FileIdentity(dir)
	if err != nil {
		return err
	}
	if device != project.DeviceDecimal() || inode != project.InodeDecimal() || lockKey(device, inode) != key {
		return errors.New("project path is not the identified physical directory")
	}
	return nil
}

// lockExclusive takes LockFileEx without waiting, as the gate store does
// (T040–T041); active reports that another holder has it.
func lockExclusive(file *os.File) (unlock func() error, active bool, err error) {
	unlock, err = winfs.LockFile(file)
	if err != nil {
		return nil, errors.Is(err, winfs.ErrLockHeld), err
	}
	return unlock, false, nil
}
