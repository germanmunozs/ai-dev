package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

type machineEntry struct {
	Name    string
	Default bool
	VMType  string
	Created string
}

func machines(ctx context.Context) ([]machineEntry, error) {
	out, err := command(ctx, nil, "podman", "machine", "list", "--format", "json")
	if err != nil {
		return nil, err
	}
	var list []machineEntry
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		return nil, err
	}
	slices.SortFunc(list, func(a, b machineEntry) int { return strings.Compare(a.Name, b.Name) })
	return list, nil
}

func initArgs(memory int) []string {
	return []string{"machine", "init", "--cpus", "4", "--memory", fmt.Sprint(memory), "--disk-size", "40",
		"--volume", "", "--update-connection=false", machineName}
}

// machine creates and starts the dedicated machine and reads its mounts.
func machine(ctx context.Context, r *report, memory int) error {
	if runtime.GOOS != "darwin" {
		return errors.New("the machine exists only on macOS")
	}
	before, err := machines(ctx)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(before, func(m machineEntry) bool { return m.Name == machineName }) {
		return fmt.Errorf("a machine named %s exists; look at it before removing it", machineName)
	}
	connection := func() (string, error) {
		// One line for each connection, empty but for the default.
		out, err := command(ctx, nil, "podman", "system", "connection", "list", "--format", "{{if .Default}}{{.Name}}{{end}}")
		return strings.TrimSpace(out), err
	}
	defaultBefore, err := connection()
	if err != nil {
		return err
	}

	args := initArgs(memory)
	r.Facts["init command"] = fmt.Sprintf("podman %q", args)
	begin := time.Now()
	if _, err := commandFor(ctx, 30*time.Minute, nil, "podman", args...); err != nil {
		return err
	}
	r.add("M-01", "Create the machine with an empty --volume", statusPass, "podman accepts the command", "created in "+time.Since(begin).Round(time.Second).String())

	mounts, err := configuredMounts()
	if err != nil {
		r.add("M-02", "Mounts in the machine's configuration", statusError, "none", err.Error())
	} else {
		r.check("M-02", "Mounts in the machine's configuration", len(mounts) == 0, "none", fmt.Sprintf("%d %v", len(mounts), mounts))
	}
	raw, err := command(ctx, nil, "podman", "machine", "inspect", machineName)
	if err != nil {
		return err
	}
	r.add("M-03", "Does podman machine inspect list mounts?", statusInfo, "", fmt.Sprint(strings.Contains(raw, `"Mounts"`)))

	begin = time.Now()
	if _, err := commandFor(ctx, 10*time.Minute, nil, "podman", "machine", "start", "--update-connection=false", machineName); err != nil {
		return err
	}
	r.add("M-04", "Start the machine", statusPass, "it starts", "started in "+time.Since(begin).Round(time.Second).String())

	// The machine's own view: no host file system of any kind.
	table, err := command(ctx, nil, "podman", "machine", "ssh", machineName, "cat /proc/self/mountinfo")
	if err != nil {
		return err
	}
	shared := hostMounts(table)
	r.check("M-05", "Host file systems mounted inside the machine", len(shared) == 0, "none (virtiofs, 9p, nfs, fuse shares)", strings.Join(shared, "; "))
	out, err := command(ctx, nil, "podman", "machine", "ssh", machineName, "ls -d /Users /private /var/folders 2>/dev/null; true")
	if err != nil {
		return err
	}
	r.check("M-06", "Host directories inside the machine", strings.TrimSpace(out) == "", "none", out)

	after, err := machines(ctx)
	if err != nil {
		return err
	}
	for _, m := range after {
		if m.Name == machineName {
			r.Facts["provider"] = m.VMType
		}
	}
	others := slices.DeleteFunc(after, func(m machineEntry) bool { return m.Name == machineName })
	r.check("M-07", "The other machines", slices.Equal(before, others), "unchanged", fmt.Sprintf("%d before, %d after", len(before), len(others)))
	defaultAfter, err := connection()
	if err != nil {
		return err
	}
	r.check("M-08", "The default connection", defaultBefore == defaultAfter, "unchanged", defaultAfter)
	return nil
}

// configuredMounts reads the machine's configuration file, because "podman
// machine inspect" shows no mounts (6.1.2).
func configuredMounts() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	found, err := filepath.Glob(filepath.Join(home, ".config/containers/podman/machine/*", machineName+".json"))
	if err != nil {
		return nil, err
	}
	if len(found) != 1 {
		return nil, fmt.Errorf("%d configuration files", len(found))
	}
	b, err := os.ReadFile(found[0])
	if err != nil {
		return nil, err
	}
	return parseMounts(b)
}

func parseMounts(b []byte) ([]string, error) {
	var c struct {
		Mounts *[]struct{ Source, Target string }
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	if c.Mounts == nil {
		// An absent or null list is not taken for an empty one silently.
		if !strings.Contains(string(b), `"Mounts"`) {
			return nil, errors.New("no Mounts member")
		}
		return nil, nil
	}
	var out []string
	for _, m := range *c.Mounts {
		out = append(out, m.Source+" on "+m.Target)
	}
	return out, nil
}

// hostMounts finds file systems shared from the host in a mountinfo table.
func hostMounts(table string) []string {
	var out []string
	for line := range strings.Lines(table) {
		left, right, ok := strings.Cut(line, " - ")
		l, f := strings.Fields(left), strings.Fields(right)
		if !ok || len(l) < 5 || len(f) < 2 {
			continue
		}
		switch t := f[0]; {
		case t == "virtiofs", t == "9p", strings.HasPrefix(t, "nfs"), t == "fuse.sshfs", t == "cifs":
			out = append(out, t+" "+f[1]+" on "+l[4])
		}
	}
	return out
}
