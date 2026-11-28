package advise

import (
	"io/fs"
	"strings"
	"testing/fstest"
)

// tree builds a MapFS from path → content; a content starting with "->"
// is a symbolic link to the rest, and a path ending in "/" is a directory.
func tree(files map[string]string) fstest.MapFS {
	m := fstest.MapFS{}
	for path, content := range files {
		switch {
		case strings.HasSuffix(path, "/"):
			m[strings.TrimSuffix(path, "/")] = &fstest.MapFile{Mode: fs.ModeDir | 0o755}
		case strings.HasPrefix(content, "->"):
			m[path] = &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte(strings.TrimPrefix(content, "->"))}
		default:
			m[path] = &fstest.MapFile{Data: []byte(content), Mode: 0o644}
		}
	}
	return m
}

// countingFS counts the bytes read and the files opened through it.
type countingFS struct {
	fs.FS
	read   int64
	opened []string
}

func (c *countingFS) Open(name string) (fs.File, error) {
	f, err := c.FS.Open(name)
	if err != nil {
		return nil, err
	}
	c.opened = append(c.opened, name)
	return &countingFile{File: f, fs: c}, nil
}

func (c *countingFS) ReadLink(name string) (string, error)       { return fs.ReadLink(c.FS, name) }
func (c *countingFS) Lstat(name string) (fs.FileInfo, error)     { return fs.Lstat(c.FS, name) }
func (c *countingFS) ReadDir(name string) ([]fs.DirEntry, error) { return fs.ReadDir(c.FS, name) }

type countingFile struct {
	fs.File
	fs *countingFS
}

func (f *countingFile) Read(p []byte) (int, error) {
	n, err := f.File.Read(p)
	f.fs.read += int64(n)
	return n, err
}

func signalIDs(signals []Signal) []string {
	var ids []string
	for _, s := range signals {
		ids = append(ids, s.ID)
	}
	return ids
}

func identity(s string) string { return s }

func builtin() Targets {
	return Targets{Source: SourceBuiltinAssignment, Agents: []string{"claude-code", "codex-cli"}}
}

func findRec(r Report, id string) (Recommendation, bool) {
	for _, rec := range r.Recommendations {
		if rec.ID == id {
			return rec, true
		}
	}
	return Recommendation{}, false
}
