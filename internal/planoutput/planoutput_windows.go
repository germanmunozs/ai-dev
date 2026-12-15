package planoutput

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Write writes a plan as on macOS and Linux (planoutput_posix.go), with
// Windows' rules (Feature 020, F020-FR-005): the file name must pass
// CheckName, the caller's Windows name rule; areas are compared without regard to letter case
// and by directory identity; the bounds are checked on the path with
// forward slashes; and the parent directory is not synced, which Windows
// cannot do, while the file itself is flushed. The file is created with
// CREATE_NEW, which fails on any existing name, a link included.
func Write(req Request, data []byte) (string, *Rejection) {
	unsafe := func(code, detail string) (string, *Rejection) {
		return "", reject(ReasonUnsafeOutputPath, code, detail)
	}
	path := req.Path
	if path == "" || strings.ContainsRune(path, 0) {
		return unsafe("invalid_path", "the output path is empty or contains NUL")
	}
	if strings.HasSuffix(path, "/") || strings.HasSuffix(path, `\`) {
		return unsafe("not_a_file", "the output path does not name a file")
	}
	if !filepath.IsAbs(path) {
		if !filepath.IsAbs(req.WorkingDir) {
			return unsafe("working_directory", "the working directory is not absolute")
		}
		path = filepath.Join(req.WorkingDir, path)
	}
	name := filepath.Base(path)
	if name == "." || name == ".." || name == `\` {
		return unsafe("not_a_file", "the output path does not name a file")
	}
	if req.CheckName == nil || req.CheckName(name) != nil {
		return unsafe("invalid_name", "the output file name is not one Windows stores as given")
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return unsafe("unresolved_directory", "the output directory cannot be resolved")
	}
	final := filepath.Join(parent, name)
	if req.CheckPath == nil || req.CheckPath([]byte(filepath.ToSlash(final))) != nil {
		return unsafe("path_bounds", "the output path exceeds the path bounds")
	}
	if _, err := os.Lstat(final); err == nil {
		return "", reject(ReasonOutputExists, "file_exists", "the output file already exists")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return unsafe("uninspectable", "the output path cannot be inspected")
	}
	for _, area := range req.Prohibited {
		if insideAreaFold(parent, area) || insideByIdentity(parent, area) {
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
	file, err := os.OpenFile(final, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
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
	if statErr != nil || writeData(file, data) != nil || file.Sync() != nil {
		return fail()
	}
	if err := file.Close(); err != nil {
		return fail()
	}
	return final, nil
}

// insideAreaFold is insideArea for Windows paths: either separator, and
// letters compared without regard to case, as NTFS looks names up.
func insideAreaFold(path, area string) bool {
	path, area = filepath.Clean(path), filepath.Clean(area)
	if strings.EqualFold(path, area) {
		return true
	}
	prefix := area
	if !strings.HasSuffix(prefix, `\`) {
		prefix += `\`
	}
	return len(path) > len(prefix) && strings.EqualFold(path[:len(prefix)], prefix)
}
