package winfs

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

// OpenShared opens path for reading with every sharing mode, delete
// included, so a concurrent replacement of the file by rename succeeds
// (research R-04). An open that meets the replacement itself is retried as
// RenameRetry retries. A reparse point is refused.
func OpenShared(path string) (*os.File, error) {
	var h windows.Handle
	err := RenameRetry(func() (err error) {
		h, err = openNoFollow(path, windows.GENERIC_READ)
		return err
	})
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	if reparse, err := isReparseHandle(h); err != nil || reparse {
		closeHandle(h)
		if err == nil {
			err = &Error{Code: "reparse_point", Path: path}
		}
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}

// replaceWindow bounds how long a replacement waits for other programs,
// such as antivirus scanners or indexers, to close the target.
const replaceWindow = 2 * time.Second

// RenameRetry runs rename until it succeeds, fails for a reason other than
// a sharing conflict, or replaceWindow has passed. With Rename, only a
// program that opened the target without delete sharing (os.Open, many
// antivirus scanners) causes a conflict.
func RenameRetry(rename func() error) error {
	deadline := time.Now().Add(replaceWindow)
	delay := 10 * time.Millisecond
	for {
		err := rename()
		if err == nil || !sharingConflict(err) || time.Now().Add(delay).After(deadline) {
			return err
		}
		time.Sleep(delay)
		delay = min(2*delay, 250*time.Millisecond)
	}
}

func sharingConflict(err error) bool {
	return errors.Is(err, windows.ERROR_ACCESS_DENIED) || errors.Is(err, windows.ERROR_SHARING_VIOLATION)
}
