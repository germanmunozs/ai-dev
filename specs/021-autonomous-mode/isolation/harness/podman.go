package main

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"ai-dev-isolation-harness/wire"
)

const label = "aidev.isolation=1"

// podman runs the client, on macOS always against the dedicated machine.
type podman struct{ prefix []string }

func newPodman() podman {
	if runtime.GOOS == "darwin" {
		return podman{[]string{"--connection", machineName}}
	}
	return podman{}
}

func (p podman) args(args ...string) []string { return append(slices.Clone(p.prefix), args...) }

func (p podman) run(ctx context.Context, stdin io.Reader, args ...string) (string, error) {
	return command(ctx, stdin, "podman", p.args(args...)...)
}

// command runs a program for at most two minutes.
func command(ctx context.Context, stdin io.Reader, name string, args ...string) (string, error) {
	return commandFor(ctx, 2*time.Minute, stdin, name, args...)
}

func commandFor(ctx context.Context, limit time.Duration, stdin io.Reader, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = stdin
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return out.String(), fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, short(errb.String()))
	}
	return out.String(), nil
}

// info is what the harness reads from "podman info".
type info struct {
	Host struct {
		Arch              string   `json:"arch"`
		CgroupVersion     string   `json:"cgroupVersion"`
		CgroupControllers []string `json:"cgroupControllers"`
		CgroupManager     string   `json:"cgroupManager"`
		Kernel            string   `json:"kernel"`
		MemTotal          int64    `json:"memTotal"`
		OCIRuntime        struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"ociRuntime"`
		IDMappings struct {
			UIDMap []idRange `json:"uidmap"`
			GIDMap []idRange `json:"gidmap"`
		} `json:"idMappings"`
		Security struct {
			Rootless       bool   `json:"rootless"`
			SELinux        bool   `json:"selinuxEnabled"`
			Seccomp        bool   `json:"seccompEnabled"`
			SeccompProfile string `json:"seccompProfilePath"`
			AppArmor       bool   `json:"apparmorEnabled"`
		} `json:"security"`
		Distribution struct {
			Distribution string `json:"distribution"`
			Version      string `json:"version"`
		} `json:"distribution"`
	} `json:"host"`
	Version struct {
		Version string `json:"Version"`
	} `json:"version"`
}

type idRange struct {
	Container int64 `json:"container_id"`
	Host      int64 `json:"host_id"`
	Size      int64 `json:"size"`
}

// parseRange reads Podman's "container:intermediate:size".
func parseRange(s string) (idRange, error) {
	f := strings.Split(s, ":")
	if len(f) != 3 {
		return idRange{}, fmt.Errorf("range %q", s)
	}
	var n [3]int64
	for i := range f {
		v, err := strconv.ParseInt(f[i], 10, 64)
		if err != nil || v < 0 {
			return idRange{}, fmt.Errorf("range %q", s)
		}
		n[i] = v
	}
	return idRange{n[0], n[1], n[2]}, nil
}

// parseRanges reads Podman's maps and reports whether the developer's
// intermediate id, 0, is outside every one of them.
func parseRanges(list []string) ([]idRange, bool, error) {
	var out []idRange
	safe := len(list) > 0
	for _, s := range list {
		r, err := parseRange(s)
		if err != nil {
			return nil, false, err
		}
		if r.Host == 0 || r.Size <= 0 {
			safe = false
		}
		out = append(out, r)
	}
	return out, safe, nil
}

// hostID translates an intermediate id with the mapping of "podman info".
func hostID(m []idRange, intermediate int64) (int64, bool) {
	for _, r := range m {
		if intermediate >= r.Container && intermediate < r.Container+r.Size {
			return r.Host + intermediate - r.Container, true
		}
	}
	return 0, false
}

func overlap(a, b []idRange) bool {
	for _, x := range a {
		for _, y := range b {
			if x.Host < y.Host+y.Size && y.Host < x.Host+x.Size {
				return true
			}
		}
	}
	return false
}

// inspected is the part of "podman container inspect" the contract verifies.
type inspected struct {
	ID              string   `json:"Id"`
	Image           string   `json:"Image"`
	EffectiveCaps   []string `json:"EffectiveCaps"`
	BoundingCaps    []string `json:"BoundingCaps"`
	ProcessLabel    string   `json:"ProcessLabel"`
	MountLabel      string   `json:"MountLabel"`
	AppArmorProfile string   `json:"AppArmorProfile"`
	State           struct {
		Status    string `json:"Status"`
		Running   bool   `json:"Running"`
		PID       int    `json:"Pid"`
		OOMKilled bool   `json:"OOMKilled"`
		ExitCode  int    `json:"ExitCode"`
	} `json:"State"`
	Mounts []struct {
		Type        string   `json:"Type"`
		Name        string   `json:"Name"`
		Destination string   `json:"Destination"`
		RW          bool     `json:"RW"`
		Options     []string `json:"Options"`
	} `json:"Mounts"`
	Config struct {
		Env       []string `json:"Env"`
		Tty       bool     `json:"Tty"`
		OpenStdin bool     `json:"OpenStdin"`
		Timeout   uint     `json:"Timeout"`
	} `json:"Config"`
	HostConfig struct {
		ReadonlyRootfs bool              `json:"ReadonlyRootfs"`
		Privileged     bool              `json:"Privileged"`
		NetworkMode    string            `json:"NetworkMode"`
		UsernsMode     string            `json:"UsernsMode"`
		PidMode        string            `json:"PidMode"`
		IpcMode        string            `json:"IpcMode"`
		CgroupMode     string            `json:"CgroupMode"`
		CapAdd         []string          `json:"CapAdd"`
		CapDrop        []string          `json:"CapDrop"`
		SecurityOpt    []string          `json:"SecurityOpt"`
		Memory         int64             `json:"Memory"`
		MemorySwap     int64             `json:"MemorySwap"`
		PidsLimit      int64             `json:"PidsLimit"`
		NanoCpus       int64             `json:"NanoCpus"`
		Devices        []json.RawMessage `json:"Devices"`
		Tmpfs          map[string]string `json:"Tmpfs"`
		LogConfig      struct {
			Type string `json:"Type"`
		} `json:"LogConfig"`
		IDMappings struct {
			UIDMap []string `json:"UidMap"`
			GIDMap []string `json:"GidMap"`
		} `json:"IDMappings"`
	} `json:"HostConfig"`
}

// inspect returns the parsed and the raw answer.
func (p podman) inspect(ctx context.Context, name string) (inspected, []byte, error) {
	out, err := p.run(ctx, nil, "container", "inspect", name)
	if err != nil {
		return inspected{}, nil, err
	}
	var list []inspected
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		return inspected{}, []byte(out), err
	}
	if len(list) != 1 {
		return inspected{}, []byte(out), fmt.Errorf("%d containers", len(list))
	}
	return list[0], []byte(out), nil
}

// absent reports whether Podman confirms that the container does not exist:
// exit status 1 of "container exists", not any failure.
func (p podman) absent(ctx context.Context, name string) bool {
	_, err := p.run(ctx, nil, "container", "exists", name)
	var exit *exec.ExitError
	return errors.As(err, &exit) && exit.ExitCode() == 1
}

type tarFile struct {
	name string
	mode int64
	body []byte // nil for a directory
}

func tarOf(files []tarFile) ([]byte, error) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for _, f := range files {
		h := &tar.Header{Name: f.name, Mode: f.mode, Typeflag: tar.TypeReg, Size: int64(len(f.body)), ModTime: time.Unix(0, 0)}
		if f.body == nil {
			h.Typeflag = tar.TypeDir
		}
		if err := w.WriteHeader(h); err != nil {
			return nil, err
		}
		if _, err := w.Write(f.body); err != nil {
			return nil, err
		}
	}
	return b.Bytes(), w.Close()
}

// session is an attached container: its standard streams are our pipes.
type session struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	in     *wire.Writer
	frames chan frame
	stderr *bytes.Buffer
}

type frame struct {
	kind byte
	body []byte
	err  error
}

func (p podman) attach(ctx context.Context, name string) (*session, error) {
	cmd := exec.CommandContext(ctx, "podman", p.args("start", "--attach", "--interactive", "--sig-proxy=false", name)...)
	s := &session{cmd: cmd, frames: make(chan frame, 64), stderr: &bytes.Buffer{}}
	cmd.Stderr = s.stderr
	var err error
	if s.stdin, err = cmd.StdinPipe(); err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	s.in = wire.NewWriter(s.stdin)
	go func() {
		defer close(s.frames)
		for {
			kind, body, err := wire.Read(out)
			s.frames <- frame{kind, body, err}
			if err != nil {
				return
			}
		}
	}()
	return s, nil
}

// result is everything a step sent back.
type result struct {
	out, errOut, export []byte
	exported            bool
	limits              []string
	failure             string
	t                   *wire.Termination
	took                time.Duration
}

func (r result) observations() map[string]wire.Observation {
	m := map[string]wire.Observation{}
	for line := range bytes.Lines(r.out) {
		var o wire.Observation
		if json.Unmarshal(line, &o) == nil && o.Name != "" {
			m[o.Name] = o
		}
	}
	return m
}

// send seeds the step and starts the agent.
func (s *session) send(seed []byte, req wire.RunRequest) error {
	if _, err := s.in.Stream(wire.Seed).Write(seed); err != nil {
		return err
	}
	if err := s.in.Write(wire.Seed, nil); err != nil {
		return err
	}
	return s.in.JSON(wire.Run, req)
}

// collect reads frames to the end. onOutput, if set, runs once, at the first
// output of the agent.
func (s *session) collect(limit time.Duration, onOutput func()) (result, error) {
	var r result
	begin := time.Now()
	defer func() { r.took = time.Since(begin) }()
	timeout := time.After(limit)
	for {
		select {
		case <-timeout:
			_ = s.cmd.Process.Kill()
			_ = s.cmd.Wait()
			return r, fmt.Errorf("no end within %s", limit)
		case f, open := <-s.frames:
			if !open || f.err != nil {
				_ = s.stdin.Close()
				werr := s.cmd.Wait()
				r.took = time.Since(begin)
				if r.t == nil || !r.exported {
					return r, fmt.Errorf("the stream ended early: %v; podman: %v %s", f.err, werr, short(s.stderr.String()))
				}
				return r, nil
			}
			switch f.kind {
			case wire.Output:
				r.out = append(r.out, f.body...)
				if onOutput != nil {
					onOutput()
					onOutput = nil
				}
			case wire.ErrorOut:
				r.errOut = append(r.errOut, f.body...)
			case wire.Limit:
				var l struct{ Limit string }
				_ = json.Unmarshal(f.body, &l)
				r.limits = append(r.limits, l.Limit)
			case wire.Terminated:
				r.t = &wire.Termination{}
				if err := json.Unmarshal(f.body, r.t); err != nil {
					return r, err
				}
			case wire.Export:
				r.export = append(r.export, f.body...)
				r.exported = r.exported || len(f.body) == 0
			case wire.Failure:
				r.failure = string(f.body)
			}
		}
	}
}

// hold is a controller to be killed: it starts a step that sleeps and keeps
// the container's input open. Its argument is the container's name.
func hold(args []string) error {
	if len(args) != 1 {
		return errors.New("one container name")
	}
	s, err := newPodman().attach(context.Background(), args[0])
	if err != nil {
		return err
	}
	seed, err := stepSeed()
	if err != nil {
		return err
	}
	if err := s.send(seed, request(600, "stubborn")); err != nil {
		return err
	}
	_, err = s.collect(10*time.Minute, func() {
		fmt.Fprintln(os.Stdout, s.cmd.Process.Pid)
	})
	return err
}
