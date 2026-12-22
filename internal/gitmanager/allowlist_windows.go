package gitmanager

import (
	"errors"
	"io"
	"os"
	"strings"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// errLiteralFile reports an allowlisted path that is not, or is no longer,
// one literal regular file beneath the physical root.
var errLiteralFile = errors.New("not a literal regular file beneath the project root")

// readLiteralFile reads one allowlisted file on NTFS (F008-FR-087, 089, 191
// Phase 1 steps 1–5; Feature 020). Every directory component and the file
// are opened without following a reparse point, and the file must be named
// with its stored spelling, since NTFS also opens it under another case.
// Its type and identity come from the handle; after the read its file ID,
// size and last write time must be unchanged, and every component must
// still be the directory that was opened.
func readLiteralFile(root []byte, rel string, limit int64) (FileContent, error) {
	parts := strings.Split(rel, "/")
	paths := []string{string(root)}
	for i := range parts {
		paths = append(paths, string(root)+"/"+strings.Join(parts[:i+1], "/"))
	}
	var opened []*os.File
	defer func() {
		for _, file := range opened {
			file.Close()
		}
	}()
	for _, path := range paths[:len(paths)-1] {
		dir, err := openWindowsFile(path, os.O_RDONLY, 0)
		if err != nil {
			return FileContent{}, errLiteralFile
		}
		opened = append(opened, dir)
		if info, err := dir.Stat(); err != nil || !info.IsDir() {
			return FileContent{}, errLiteralFile
		}
	}
	file, err := openWindowsFile(paths[len(paths)-1], os.O_RDONLY, 0)
	if err != nil {
		return FileContent{}, errLiteralFile
	}
	opened = append(opened, file)
	// The handle's final path is the literal path: no reparse point on the
	// way and the stored spelling of every component, since root is
	// physical (T117 review R3).
	final, err := winfs.FinalPath(file)
	if form, ok := windowsGitForm(final); err != nil || !ok || form != string(root)+"/"+rel {
		return FileContent{}, errLiteralFile
	}
	before, err := descriptorStat(file)
	if err != nil || !regularStat(before) {
		return FileContent{}, errLiteralFile
	}
	if before.Size > limit {
		return FileContent{}, &LimitError{Kind: LimitAuthorizedFileBytes, Reason: ReasonRepositoryStateIncompatible, Max: limit, Observed: before.Size}
	}
	data, err := io.ReadAll(io.LimitReader(file, before.Size+1))
	after, statErr := descriptorStat(file)
	if err != nil || statErr != nil || int64(len(data)) != before.Size || !sameMetadata(before, after) {
		return FileContent{}, errLiteralFile
	}
	for i, handle := range opened {
		held, err := descriptorStat(handle)
		named, namedErr := lstatFile(paths[i])
		if err != nil || namedErr != nil || !sameInode(held, named) {
			return FileContent{}, errLiteralFile
		}
	}
	return FileContent{Identity: FileIdentity{DeviceDecimal: after.Volume, InodeDecimal: after.ID, Mode: after.Mode, Size: after.Size}, Data: data}, nil
}

// sameMetadata is the before/after barrier of one handle read: the file ID,
// type, size, link count and last write and change times (T117 review R3).
func sameMetadata(a, b fileStat) bool {
	return sameInode(a, b) && a.Mode == b.Mode && a.Size == b.Size && a.ModTime.Equal(b.ModTime) &&
		a.Links == b.Links && a.ChangeTime == b.ChangeTime
}
