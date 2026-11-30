//go:build (darwin && !ios) || (linux && !android)

package planoutput

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// Write writes a plan as an explicit external write. The destination parent
// is resolved physically and must lie outside every prohibited area and pass
// the parent check; an existing destination is output_exists and anything
// unsafe or unverifiable is unsafe_output_path, both before anything is
// created. The file is created exclusively with mode 0600, synced, and its
// parent directory synced. A failure after creation is output_failed, and
// the partial file this call created is removed only if it is still the same
// file. It returns the physical path written.
func Write(req Request, data []byte) (string, *Rejection) {
	unsafe := func(code, detail string) (string, *Rejection) {
		return "", reject(ReasonUnsafeOutputPath, code, detail)
	}
	path := req.Path
	if path == "" || strings.ContainsRune(path, 0) {
		return unsafe("invalid_path", "the output path is empty or contains NUL")
	}
	if !filepath.IsAbs(path) {
		if !filepath.IsAbs(req.WorkingDir) {
			return unsafe("working_directory", "the working directory is not absolute")
		}
		path = req.WorkingDir + "/" + path
	}
	name := filepath.Base(path)
	if strings.HasSuffix(path, "/") || name == "." || name == ".." || name == "/" {
		return unsafe("not_a_file", "the output path does not name a file")
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return unsafe("unresolved_directory", "the output directory cannot be resolved")
	}
	final := parent + "/" + name
	if parent == "/" {
		final = "/" + name
	}
	if req.CheckPath == nil || req.CheckPath([]byte(final)) != nil {
		return unsafe("path_bounds", "the output path exceeds the path bounds")
	}
	if _, err := os.Lstat(final); err == nil {
		return "", reject(ReasonOutputExists, "file_exists", "the output file already exists")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return unsafe("uninspectable", "the output path cannot be inspected")
	}
	for _, area := range req.Prohibited {
		if insideArea(parent, area) || insideByIdentity(parent, area) {
			return unsafe("prohibited_area", "the output path is inside the project or a Git area")
		}
	}
	if req.CheckParent == nil {
		return unsafe("filesystem_unobservable", "the output filesystem cannot be observed")
	}
	if err := req.CheckParent(parent); err != nil {
		return unsafe("filesystem_refused", err.Error())
	}
	writeData := req.WriteData
	if writeData == nil {
		writeData = func(file *os.File, data []byte) error {
			_, err := file.Write(data)
			return err
		}
	}
	directory, err := os.OpenFile(parent, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return unsafe("directory_unopenable", "the output directory cannot be opened")
	}
	defer directory.Close()
	file, err := os.OpenFile(final, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return "", reject(ReasonOutputExists, "file_exists", "the output file already exists")
	}
	if err != nil {
		return unsafe("not_exclusive", "the output file cannot be created exclusively")
	}
	created, statErr := file.Stat()
	fail := func() (string, *Rejection) {
		file.Close()
		if current, err := os.Lstat(final); err == nil && statErr == nil && os.SameFile(created, current) {
			_ = os.Remove(final)
		}
		return "", reject(ReasonOutputFailed, "write_failed", "the plan could not be written durably")
	}
	if statErr != nil || file.Chmod(0o600) != nil || writeData(file, data) != nil || file.Sync() != nil {
		return fail()
	}
	if err := file.Close(); err != nil {
		return fail()
	}
	if err := directory.Sync(); err != nil {
		return "", reject(ReasonOutputFailed, "sync_failed", "the output directory could not be synced")
	}
	return final, nil
}

// insideByIdentity reports whether parent or one of its ancestors is the
// directory area. On a case-insensitive filesystem the resolved parent
// keeps the letter case that was typed, so comparing bytes alone misses
// /x/PROJ inside /x/Proj (016 review M1). An area that cannot be read is
// left to the byte comparison.
func insideByIdentity(parent, area string) bool {
	areaInfo, err := os.Stat(area)
	if err != nil {
		return false
	}
	for dir := parent; ; dir = filepath.Dir(dir) {
		if info, err := os.Stat(dir); err == nil && os.SameFile(info, areaInfo) {
			return true
		}
		if dir == filepath.Dir(dir) {
			return false
		}
	}
}
