// Command sentinel stands in for a program Git would run (an editor, a
// pager, a credential helper, a filter, a hook…). It reads what to do from
// the file beside it, <executable>.sentinel, never from its environment:
// Git Management runs Git with an environment it controls, so a sentinel
// that depended on inherited variables could not report that it ran.
// It appends its mechanism to the witness and marker files, then responds
// as the mechanism must for Git to go on.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	self, err := os.Executable()
	if err != nil {
		fail(err)
	}
	spec, err := readSpec(self + ".sentinel")
	if err != nil {
		fail(err)
	}
	for _, file := range []string{spec["witness"], spec["marker"]} {
		if file != "" {
			if err := appendLine(file, spec["mechanism"]); err != nil {
				fail(err)
			}
		}
	}
	switch spec["response"] {
	case "cat":
		_, _ = io.Copy(os.Stdout, os.Stdin)
	case "discard":
		// A pager that exits before reading would let Git die of a broken
		// pipe when it writes after the exit.
		_, _ = io.Copy(io.Discard, os.Stdin)
	case "reply":
		fmt.Println("synthetic-response")
	case "editor":
		if len(os.Args) > 1 {
			_ = os.WriteFile(os.Args[len(os.Args)-1], []byte("synthetic commit message\n"), 0o600)
		}
	case "fail":
		os.Exit(1)
	}
}

// readSpec reads "key=value" lines.
func readSpec(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	spec := map[string]string{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if key, value, ok := strings.Cut(scanner.Text(), "="); ok {
			spec[key] = value
		}
	}
	return spec, scanner.Err()
}

func appendLine(path, line string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(file, line); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "sentinel:", err)
	os.Exit(2)
}
