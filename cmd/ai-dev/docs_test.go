package main

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
)

// The documentation is kept in English (NAME.md) and Spanish (NAME.es.md).
// These tests keep the pairs in step and the links working.

// documents lists the repository's top-level Markdown files and those under
// docs/, relative to the repository root.
func documents(t *testing.T, root string) []string {
	t.Helper()
	var names []string
	top, err := filepath.Glob(filepath.Join(root, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range top {
		names = append(names, filepath.Base(path))
	}
	err = filepath.WalkDir(filepath.Join(root, "docs"), func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.HasSuffix(path, ".md") {
			rel, _ := filepath.Rel(root, path)
			names = append(names, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(names)
	return names
}

// markdownLine is one line outside code fences, or a fence line itself.
type markdownLine struct {
	number int
	text   string
	fence  bool
}

func readMarkdown(t *testing.T, path string) []markdownLine {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var lines []markdownLine
	inFence := false
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	for number := 1; scanner.Scan(); number++ {
		text := scanner.Text()
		if strings.HasPrefix(text, "```") {
			inFence = !inFence
			lines = append(lines, markdownLine{number: number, text: text, fence: true})
			continue
		}
		if !inFence {
			lines = append(lines, markdownLine{number: number, text: text})
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return lines
}

var headingPattern = regexp.MustCompile(`^(#{1,6}) (.*)$`)

// structure is a document's shape: each heading's level and each code
// fence, in order.
func structure(lines []markdownLine) []string {
	var shape []string
	for _, line := range lines {
		if line.fence {
			shape = append(shape, "fence")
		} else if m := headingPattern.FindStringSubmatch(line.text); m != nil {
			shape = append(shape, m[1])
		}
	}
	return shape
}

func TestDocumentationTranslationsMatch(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	names := documents(t, root)
	for _, name := range names {
		if strings.HasSuffix(name, ".es.md") {
			if !slices.Contains(names, strings.TrimSuffix(name, ".es.md")+".md") {
				t.Errorf("%s has no English original", name)
			}
			continue
		}
		spanish := strings.TrimSuffix(name, ".md") + ".es.md"
		if !slices.Contains(names, spanish) {
			// Top-level files without a translation (LICENSE-like notes)
			// are allowed; every document under docs/ has one.
			if strings.HasPrefix(name, "docs/") {
				t.Errorf("%s has no Spanish translation %s", name, spanish)
			}
			continue
		}
		english := structure(readMarkdown(t, filepath.Join(root, name)))
		translated := structure(readMarkdown(t, filepath.Join(root, spanish)))
		if !slices.Equal(english, translated) {
			t.Errorf("%s and %s differ in headings or code blocks:\n  en %v\n  es %v", name, spanish, english, translated)
		}
	}
}

var (
	linkPattern   = regexp.MustCompile(`\]\(([^)\s]*)\)`)
	schemePattern = regexp.MustCompile(`^[a-z]+:`)
)

// anchor is the identifier GitHub gives a heading: lower case, letters,
// digits, spaces, hyphens and underscores kept, spaces turned into hyphens.
func anchor(heading string) string {
	var out strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(heading)) {
		switch {
		case r == ' ':
			out.WriteByte('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
			out.WriteRune(r)
		}
	}
	return out.String()
}

func TestDocumentationLinksResolve(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	anchors := map[string][]string{}
	anchorsOf := func(path string) []string {
		if list, ok := anchors[path]; ok {
			return list
		}
		var list []string
		for _, line := range readMarkdown(t, path) {
			if m := headingPattern.FindStringSubmatch(line.text); m != nil && !line.fence {
				list = append(list, anchor(m[2]))
			}
		}
		anchors[path] = list
		return list
	}
	for _, name := range documents(t, root) {
		for _, line := range readMarkdown(t, filepath.Join(root, name)) {
			if line.fence {
				continue
			}
			for _, m := range linkPattern.FindAllStringSubmatch(line.text, -1) {
				target := m[1]
				if schemePattern.MatchString(target) {
					continue
				}
				file, fragment, _ := strings.Cut(target, "#")
				path := filepath.Join(root, name)
				if file != "" {
					path = filepath.Join(root, filepath.Dir(name), filepath.FromSlash(file))
				}
				if _, err := os.Stat(path); err != nil {
					t.Errorf("%s:%d: %s: no such file", name, line.number, target)
					continue
				}
				if fragment != "" && strings.HasSuffix(path, ".md") && !slices.Contains(anchorsOf(path), fragment) {
					t.Errorf("%s:%d: %s: no such heading", name, line.number, target)
				}
			}
		}
	}
}
