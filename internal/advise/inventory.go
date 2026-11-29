package advise

import (
	"bytes"
	"io/fs"
	"slices"
	"strings"
)

// Inventory returns the extensions found at every supported matrix
// location, for every catalog agent (F016-FR-006).
func Inventory(root fs.FS) []Existing {
	return collectInventory(newReader(root))
}

func collectInventory(r *reader) []Existing {
	var items []Existing
	for _, e := range matrix {
		if e.Status != Supported {
			continue
		}
		for _, location := range e.Locations {
			items = append(items, inventoryLocation(r, e.Agent, e.Kind, location)...)
		}
	}
	slices.SortStableFunc(items, func(a, b Existing) int {
		if c := agentIndex(a.Agent) - agentIndex(b.Agent); c != 0 {
			return c
		}
		if c := kindIndex(a.Kind) - kindIndex(b.Kind); c != 0 {
			return c
		}
		return strings.Compare(a.Path, b.Path)
	})
	return nonNil(items)
}

// inventoryLocation expands one location pattern. "<name>" is each entry of
// the directory before it; a "/SKILL.md" after it names a file inside each
// entry, and any other suffix filters file names.
func inventoryLocation(r *reader, agent string, kind Kind, location string) []Existing {
	dir, suffix, pattern := strings.Cut(location, "<name>")
	if !pattern {
		if _, reason, err := r.lstat(location); err != nil && reason == "" {
			return nil
		}
		return []Existing{inspect(r, agent, kind, location, "")}
	}
	dir = strings.TrimSuffix(dir, "/")
	entries, reason := r.list(dir)
	if reason != "" {
		return []Existing{unreadableItem(agent, kind, dir, reason)}
	}
	var items []Existing
	for _, entry := range entries {
		name := entry.Name()
		if inner, ok := strings.CutPrefix(suffix, "/"); ok {
			target := joinPath(dir, name, inner)
			if _, reason, err := r.lstat(target); err != nil && reason == "" {
				continue
			}
			items = append(items, inspect(r, agent, kind, target, name))
			continue
		}
		base, ok := strings.CutSuffix(name, suffix)
		if !ok || base == "" {
			continue
		}
		items = append(items, inspect(r, agent, kind, joinPath(dir, name), base))
	}
	return items
}

func unreadableItem(agent string, kind Kind, path, reason string) Existing {
	status := StatusUnreadable
	if reason == reasonTooLarge || reason == reasonFormat || reason == reasonFrontmatter {
		status = StatusUnknown
	}
	return Existing{Agent: agent, Kind: kind, Path: path, Status: status, Reason: strPtr(reason), Findings: []Finding{}}
}

// inspect reads one item by its extension: JSON strictly, Markdown's
// frontmatter with the restricted reader, other formats not at all. An
// instruction file is reported by presence only and never opened.
func inspect(r *reader, agent string, kind Kind, path, name string) Existing {
	item := Existing{Agent: agent, Kind: kind, Path: path, Status: StatusReadable, Findings: []Finding{}}
	if safeName(name) {
		item.Name = name
	}
	info, reason, err := r.lstat(path)
	switch {
	case err != nil:
		return unreadableItem(agent, kind, path, reasonUnreadable)
	case reason != "":
		return unreadableItem(agent, kind, path, reason)
	case !info.Mode().IsRegular():
		return unreadableItem(agent, kind, path, reasonNotRegular)
	}
	fail := func(reason string) Existing {
		failed := unreadableItem(agent, kind, path, reason)
		failed.Name = item.Name
		return failed
	}
	switch {
	case kind == Instructions:
		return item
	case strings.HasSuffix(path, ".json"):
		data, reason := r.read(path, MaxJSONFile, false)
		if reason != "" {
			return fail(reason)
		}
		doc, err := decodeStrict(data)
		if err != nil {
			return fail(err.Error())
		}
		item.doc = doc
	case strings.HasSuffix(path, ".md"):
		data, reason := r.read(path, MaxFrontmatter, true)
		if reason != "" {
			return fail(reason)
		}
		front, reason := parseFrontmatter(data)
		if reason != "" {
			return fail(reason)
		}
		item.front = front
	default:
		return fail(reasonFormat)
	}
	item.Findings = nonNil(findings(agent, kind, path, item.doc, item.front))
	return item
}

// parseFrontmatter reads the restricted frontmatter of research R-02: an
// opening "---" on the first line, top-level "key: scalar" lines, and a
// closing "---" within 64 KiB. A file without an opening line has no
// frontmatter. data holds at most 64 KiB + 1 bytes of the file.
func parseFrontmatter(data []byte) (map[string]string, string) {
	front := map[string]string{}
	rest, ok := cutLine(data, "---")
	if !ok {
		return front, ""
	}
	for {
		line, next, found := bytes.Cut(rest, []byte("\n"))
		if !found {
			if len(data) > MaxFrontmatter {
				return nil, reasonTooLarge
			}
			return nil, reasonFrontmatter
		}
		rest = next
		text := strings.TrimSuffix(string(line), "\r")
		if text == "---" {
			if len(data)-len(rest) > MaxFrontmatter {
				return nil, reasonTooLarge
			}
			return front, ""
		}
		if strings.TrimSpace(text) == "" || strings.HasPrefix(text, "#") {
			continue
		}
		key, value, ok := strings.Cut(text, ":")
		if !ok || key == "" || strings.ContainsAny(key, " \t\"'") || text[0] == '-' {
			return nil, reasonFrontmatter
		}
		value = strings.TrimSpace(value)
		if value == "" || strings.ContainsAny(value[:1], "[{|>&*!") {
			return nil, reasonFrontmatter
		}
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		if _, dup := front[key]; dup {
			return nil, reasonFrontmatter
		}
		front[key] = value
	}
}

func cutLine(data []byte, want string) ([]byte, bool) {
	line, rest, ok := bytes.Cut(data, []byte("\n"))
	if !ok || strings.TrimSuffix(string(line), "\r") != want {
		return nil, false
	}
	return rest, true
}
