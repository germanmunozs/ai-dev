package advise

import (
	"errors"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// The read limits of research R-04.
const (
	MaxJSONFile    = 1 << 20
	MaxFrontmatter = 64 << 10
	MaxTotalRead   = 8 << 20
	maxDirEntries  = 500
)

// The reasons an item cannot be read (data-model Existing Extension).
const (
	reasonSymlink     = "symlink"
	reasonNotRegular  = "not_regular"
	reasonOutside     = "outside_project"
	reasonTooLarge    = "too_large"
	reasonUnreadable  = "unreadable"
	reasonFormat      = "format_unsupported"
	reasonFrontmatter = "frontmatter_unparsed"
	reasonNoTemplate  = "no_verified_template"
)

// reader reads project files as untrusted input: every path component is
// checked with Lstat so no link is followed, and reads are bounded per file
// and in total (F016-FR-007, research R-04). Results are cached, so a file
// two agents share is read once.
type reader struct {
	root  fs.FS
	used  int64
	cache map[string]readResult
}

type readResult struct {
	data   []byte
	reason string
}

func newReader(root fs.FS) *reader { return &reader{root: root, cache: map[string]readResult{}} }

// lstat returns the file's information after checking that name is a
// valid project path and that no component of it is a symbolic link. A
// missing file gives fs.ErrNotExist; a link gives reasonSymlink.
func (r *reader) lstat(name string) (fs.FileInfo, string, error) {
	if !fs.ValidPath(name) || name == "." {
		return nil, reasonOutside, nil
	}
	if _, ok := r.root.(fs.ReadLinkFS); !ok {
		// Links could not be told apart, so nothing is read.
		return nil, reasonUnreadable, nil
	}
	parts := strings.Split(name, "/")
	for i := range parts {
		info, err := fs.Lstat(r.root, strings.Join(parts[:i+1], "/"))
		if errors.Is(err, fs.ErrNotExist) {
			return nil, "", fs.ErrNotExist
		}
		if err != nil {
			return nil, reasonUnreadable, nil
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return nil, reasonSymlink, nil
		}
		if i < len(parts)-1 && !info.IsDir() {
			return nil, "", fs.ErrNotExist
		}
		if i == len(parts)-1 {
			return info, "", nil
		}
	}
	return nil, "", fs.ErrNotExist
}

// exists reports a regular file (or directory, when dir) at name. A link or
// special file never counts.
func (r *reader) exists(name string, dir bool) bool {
	info, reason, err := r.lstat(name)
	if err != nil || reason != "" {
		return false
	}
	if dir {
		return info.IsDir()
	}
	return info.Mode().IsRegular()
}

// read returns at most limit bytes of a regular file. A larger file is
// too_large without being read past the limit when prefix is false; with
// prefix, the first limit+1 bytes are returned so a caller can look for a
// frontmatter end inside the limit.
func (r *reader) read(name string, limit int64, prefix bool) ([]byte, string) {
	if cached, ok := r.cache[name]; ok && !prefix {
		return cached.data, cached.reason
	}
	data, reason := r.readUncached(name, limit, prefix)
	if !prefix {
		r.cache[name] = readResult{data, reason}
	}
	return data, reason
}

func (r *reader) readUncached(name string, limit int64, prefix bool) ([]byte, string) {
	info, reason, err := r.lstat(name)
	if err != nil {
		return nil, reasonUnreadable
	}
	if reason != "" {
		return nil, reason
	}
	if !info.Mode().IsRegular() {
		return nil, reasonNotRegular
	}
	want := info.Size()
	if want > limit {
		if !prefix {
			return nil, reasonTooLarge
		}
		want = limit + 1
	}
	if r.used+want > MaxTotalRead {
		return nil, reasonTooLarge
	}
	f, err := r.root.Open(name)
	if err != nil {
		return nil, reasonUnreadable
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, want))
	r.used += int64(len(data))
	if err != nil {
		return nil, reasonUnreadable
	}
	if !prefix && int64(len(data)) > limit {
		return nil, reasonTooLarge
	}
	return data, ""
}

// list returns at most 500 entry names of a directory, in name order. A
// missing directory gives none; a link gives reasonSymlink.
func (r *reader) list(dir string) ([]fs.DirEntry, string) {
	info, reason, err := r.lstat(dir)
	if err != nil {
		return nil, ""
	}
	if reason != "" {
		return nil, reason
	}
	if !info.IsDir() {
		return nil, reasonNotRegular
	}
	entries, err := fs.ReadDir(r.root, dir)
	if err != nil {
		return nil, reasonUnreadable
	}
	slices.SortFunc(entries, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	if len(entries) > maxDirEntries {
		entries = entries[:maxDirEntries]
	}
	return entries, ""
}

func joinPath(elem ...string) string { return path.Join(elem...) }
