//go:build (darwin && !ios) || (linux && !android)

package gitstore

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"syscall"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
)

// openLockFile opens the existing lock file, or creates it exclusively with
// mode 0600 and makes the new name durable.
func (s *Store) openLockFile(dir, name string) (*os.File, error) {
	file, err := s.root.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0o600)
	if err == nil {
		if err = file.Chmod(0o600); err == nil {
			if err = file.Sync(); err == nil {
				err = s.records.syncDirectory(dir)
			}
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
	file, err = s.root.OpenFile(name, os.O_RDWR|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err == nil {
		st, ok := info.Sys().(*syscall.Stat_t)
		switch {
		case !ok || !info.Mode().IsRegular():
			err = errors.New("not a regular file")
		case info.Mode().Perm() != 0o600:
			err = fmt.Errorf("mode %04o, not 0600", info.Mode().Perm())
		case int(st.Uid) != os.Geteuid():
			err = errors.New("not owned by the current user")
		case st.Nlink != 1:
			err = fmt.Errorf("%d hard links", st.Nlink)
		}
	}
	if err != nil {
		file.Close()
		return nil, err
	}
	return file, nil
}

// proveProject opens the project path as a directory and proves, through
// the descriptor, that it is the identified device and inode and that the
// lock namespace key derives from them.
func proveProject(project gitmanager.PhysicalProjectIdentity, key string) error {
	dir, err := os.OpenFile(string(project.ReversiblePathBytes()), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_DIRECTORY, 0)
	if err != nil {
		return err
	}
	defer dir.Close()
	info, err := dir.Stat()
	if err != nil {
		return err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() {
		return errors.New("project is not a directory")
	}
	device, inode := strconv.FormatUint(deviceNumber(st), 10), strconv.FormatUint(uint64(st.Ino), 10)
	if device != project.DeviceDecimal() || inode != project.InodeDecimal() || lockKey(device, inode) != key {
		return errors.New("project path is not the identified physical directory")
	}
	return nil
}

// lockExclusive takes the advisory lock without waiting; active reports
// that another holder has it.
func lockExclusive(file *os.File) (unlock func() error, active bool, err error) {
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return nil, errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN), err
	}
	return func() error { return syscall.Flock(int(file.Fd()), syscall.LOCK_UN) }, false, nil
}
