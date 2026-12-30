package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	statusPass  = "pass"
	statusFail  = "fail"
	statusInfo  = "info" // a recorded value, with no expectation
	statusError = "error"
)

type item struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Expected string `json:"expected"`
	Observed string `json:"observed"`
}

type report struct {
	Measurement string            `json:"measurement"`
	Date        string            `json:"date"`
	Host        string            `json:"host"`
	Facts       map[string]string `json:"facts"`
	Items       []item            `json:"items"`

	dir string
}

func newReport(name, dir string) (*report, error) {
	if dir == "" {
		return nil, errors.New("-out is required")
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		return nil, err
	}
	return &report{
		Measurement: name, Date: time.Now().UTC().Format(time.RFC3339),
		Host: runtime.GOOS + "/" + runtime.GOARCH, Facts: map[string]string{}, dir: dir,
	}, nil
}

func (r *report) add(id, title, status, expected, observed string) {
	observed = scrub(observed)
	r.Items = append(r.Items, item{id, title, status, expected, observed})
	fmt.Printf("%-5s %-6s %s: %s\n", status, id, title, short(observed))
}

// check records a pass or a fail.
func (r *report) check(id, title string, ok bool, expected, observed string) bool {
	status := statusFail
	if ok {
		status = statusPass
	}
	r.add(id, title, status, expected, observed)
	return ok
}

func (r *report) bad() int {
	n := 0
	for _, i := range r.Items {
		if i.Status == statusFail || i.Status == statusError {
			n++
		}
	}
	return n
}

func (r *report) save() error {
	for k, v := range r.Facts {
		r.Facts[k] = scrub(v)
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return errors.Join(
		os.WriteFile(filepath.Join(r.dir, "report.json"), append(b, '\n'), 0o644),
		os.WriteFile(filepath.Join(r.dir, "report.md"), []byte(r.markdown()), 0o644),
	)
}

func (r *report) markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# G-ISOLATION: %s\n\n- Date: %s\n- Host: %s\n", r.Measurement, r.Date, r.Host)
	for _, k := range sortedKeys(r.Facts) {
		fmt.Fprintf(&b, "- %s: %s\n", k, cell(r.Facts[k]))
	}
	b.WriteString("\n| Id | Status | What | Expected | Observed |\n|---|---|---|---|---|\n")
	for _, i := range r.Items {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", i.ID, i.Status, cell(i.Title), cell(i.Expected), cell(i.Observed))
	}
	return b.String()
}

func cell(s string) string {
	return strings.NewReplacer("|", "\\|", "\r", " ", "\n", " ", "<", "&lt;").Replace(strings.TrimSpace(s))
}

func short(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 140 {
		return s[:140] + "…"
	}
	return s
}

// scrub keeps the developer's directory and name out of a report that is
// committed to a public repository.
func scrub(s string) string {
	if home, err := os.UserHomeDir(); err == nil && len(home) > 1 {
		s = strings.ReplaceAll(s, home, "~")
	}
	if u, err := user.Current(); err == nil && len(u.Username) > 2 {
		s = strings.ReplaceAll(s, u.Username, "<user>")
	}
	return s
}
