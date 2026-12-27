//go:build (darwin && !ios) || (linux && !android) || windows

package gatestore

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"

	"github.com/germanmunozs/ai-dev/internal/gate"
	"github.com/germanmunozs/ai-dev/internal/workflow"
)

// fileStore commits a record by an atomic replace in the feature
// directory, locked against concurrent commits, on macOS, Linux and Windows
// (Feature 020); ops holds what differs between them.
type fileStore struct {
	dir string
	ops ops
}

type lockResult int

const (
	lockAcquired lockResult = iota + 1
	lockHeld
	lockAmbiguous
)

func newPlatformStore(dir string) gate.Store { return &fileStore{dir: dir, ops: defaultOps()} }

func (s *fileStore) Commit(featureID string, expected workflow.State, entry gate.Evidence) (status gate.CommitStatus, warnings []string) {
	// fail gives Failed with the step that failed, so persistence_failed
	// says why (audit finding 4).
	fail := func(format string, args ...any) (gate.CommitStatus, []string) {
		return gate.Failed, []string{failedWarningPrefix + fmt.Sprintf(format, args...)}
	}
	dir, ok := workflow.FeatureDir(featureID)
	if !ok {
		return fail("the feature has no directory")
	}
	root, err := s.ops.openRoot(s.dir)
	if err != nil {
		return fail("cannot open the project directory: %v", err)
	}
	defer root.Close()
	dirFile, err := s.ops.openDir(root, dir)
	if err != nil {
		return fail("cannot open the feature directory: %v", err)
	}
	defer func() {
		if err := s.ops.closeDir(dirFile); err != nil {
			if status == gate.Committed {
				warnings = append(warnings, fmt.Sprintf("ai-dev: warning: committed, but directory close failed: %v", err))
			} else {
				warnings = append(warnings, fmt.Sprintf("ai-dev: warning: directory close failed: %v", err))
			}
		}
	}()

	unlock, lockErr := s.ops.lock(dirFile)
	switch classifyLock(lockErr) {
	case lockHeld:
		return gate.Conflict, nil
	case lockAmbiguous:
		return fail("cannot lock the feature directory: %v", lockErr)
	}
	defer unlock()
	s.ops.afterStep("locked")
	openedInfo, err := dirFile.Stat()
	if err != nil {
		return gate.Conflict, nil
	}
	pathInfo, err := s.ops.lstat(root, dir)
	if err != nil || !pathInfo.IsDir() || pathInfo.Mode()&fs.ModeSymlink != 0 || !os.SameFile(openedInfo, pathInfo) {
		return gate.Conflict, nil
	}
	rootFS := root.FS()
	if !workflow.FeatureExists(rootFS, featureID) {
		return gate.Conflict, nil
	}
	current, invalid := workflow.ResolveRecordLocked(rootFS, featureID)
	if invalid || current != expected {
		return gate.Conflict, nil
	}

	recordPath := path.Join(dir, workflow.RecordFileName)
	existing, err := s.ops.readFile(root, recordPath)
	exists := true
	perm := fs.FileMode(0o644)
	if errors.Is(err, fs.ErrNotExist) {
		exists = false
		existing = nil
	} else if err != nil {
		return fail("cannot read %s: %v", workflow.RecordFileName, err)
	} else {
		info, err := s.ops.lstat(root, recordPath)
		if err != nil {
			return fail("cannot inspect %s: %v", workflow.RecordFileName, err)
		}
		if !info.Mode().IsRegular() || info.Mode()&fs.ModeSymlink != 0 {
			return fail("%s is not a regular file", workflow.RecordFileName)
		}
		perm = info.Mode().Perm()
	}
	data, err := buildRecord(existing, exists, entry.ToState, entry)
	if err != nil {
		return fail("the existing Human Gate evidence cannot be preserved: %v", err)
	}
	tmpPath, err := temporaryPath(dir)
	if err != nil {
		return fail("cannot name a temporary file: %v", err)
	}
	tmp, err := s.ops.openTmp(root, tmpPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return fail("cannot create a temporary file: %v", err)
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = s.ops.remove(root, tmpPath)
		}
	}()
	if exists {
		if err := s.ops.chmodTmp(tmp, perm); err != nil {
			_ = s.ops.closeTmp(tmp)
			return fail("cannot set the temporary file mode: %v", err)
		}
	}
	if err := s.ops.writeTmp(tmp, data); err != nil {
		_ = s.ops.closeTmp(tmp)
		return fail("cannot write the temporary file: %v", err)
	}
	if err := s.ops.syncTmp(tmp); err != nil {
		_ = s.ops.closeTmp(tmp)
		return fail("cannot sync the temporary file: %v", err)
	}
	if err := s.ops.closeTmp(tmp); err != nil {
		return fail("cannot close the temporary file: %v", err)
	}
	s.ops.afterStep("tmp-written")
	if err := s.ops.rename(root, tmpPath, recordPath); err != nil {
		return fail("cannot replace %s: %v", workflow.RecordFileName, err)
	}
	cleanup = false
	s.ops.afterStep("renamed")
	status = gate.Committed
	if err := s.ops.syncDir(dirFile); err != nil {
		warnings = append(warnings, fmt.Sprintf("ai-dev: warning: committed, but directory flush failed: %v", err))
	}
	s.ops.afterStep("dir-synced")
	return status, warnings
}

func temporaryPath(dir string) (string, error) {
	random := make([]byte, 8)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	return path.Join(dir, tempPrefix+hex.EncodeToString(random)+".tmp"), nil
}
