//go:build linux

package main

import (
	"archive/tar"
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"ai-dev-isolation-harness/wire"
)

const (
	agentID    = 1000
	socketPath = "/egress/proxy.sock"
	forwarder  = "127.0.0.1:8080"
	cgroup     = "/sys/fs/cgroup/"

	prSetDumpable    = 4
	prCapBSetDrop    = 24
	prSetNoNewPrivs  = 38
	prCapAmbient     = 47
	prAmbientClear   = 4
	closeRangeCall   = 436
	closeRangeOnExec = 4
	capVersion3      = 0x20080522
	lastCapability   = 63
)

// Directories the agent may fill, by the limit that names them.
var scratch = map[string]string{
	"/workspace": "workspace", "/home/agent": "scratch", "/tmp": "scratch", "/dev/shm": "scratch",
}

// step is PID 1 of an agent container.
func step() error {
	out := wire.NewWriter(os.Stdout)
	if err := runStep(out); err != nil {
		_ = out.JSON(wire.Failure, map[string]string{"reason": err.Error()})
		return err
	}
	return nil
}

func runStep(out *wire.Writer) error {
	if os.Getpid() != 1 {
		return fmt.Errorf("pid %d, not 1", os.Getpid())
	}
	if _, _, e := syscall.RawSyscall(syscall.SYS_PRCTL, prSetDumpable, 0, 0); e != 0 {
		return fmt.Errorf("dumpable: %w", e)
	}
	in := bufio.NewReader(os.Stdin)
	if err := seed(in); err != nil {
		return fmt.Errorf("seed: %w", err)
	}
	for _, dir := range []string{"/workspace", "/home/agent"} {
		if err := os.Chown(dir, agentID, agentID); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	// Podman mounts the message queues for everyone to write.
	if err := os.Chmod("/dev/mqueue", 0o700); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := forward(); err != nil {
		return fmt.Errorf("forwarder: %w", err)
	}

	kind, payload, err := wire.Read(in)
	if err != nil || kind != wire.Run {
		return fmt.Errorf("no run frame: %q %v", kind, err)
	}
	var req wire.RunRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		return err
	}

	ended := make(chan string, 4) // "stop" or "eof"
	go func() {
		for {
			kind, _, err := wire.Read(in)
			if err != nil {
				ended <- "eof"
				return
			}
			if kind == wire.Stop {
				ended <- "stop"
			}
		}
	}()

	t := wire.Termination{LeakedFD: -1, CgroupErrors: map[string]string{}}
	if req.LeakDescriptor {
		if err := os.WriteFile("/run/ai-dev/root-only", []byte("root-only"), 0o600); err != nil {
			return err
		}
		fd, err := syscall.Open("/run/ai-dev/root-only", syscall.O_RDWR, 0)
		if err != nil {
			return err
		}
		t.LeakedFD = fd
	}

	pid, drained, err := start(req, out)
	if err != nil {
		return fmt.Errorf("start: %w", err)
	}

	exited := make(chan syscall.WaitStatus, 1)
	go reap(pid, exited)

	deadline := time.NewTimer(time.Duration(req.DeadlineSeconds) * time.Second)
	sample := time.NewTicker(time.Second)
	sent := map[string]bool{}
	var status syscall.WaitStatus
	var haveStatus bool
wait:
	for {
		select {
		case status = <-exited:
			haveStatus, t.EndedBy = true, "agent"
			break wait
		case why := <-ended:
			if why == "eof" {
				// Nobody is left to read an export.
				killAll()
				os.Exit(3)
			}
			t.EndedBy = why
			break wait
		case <-deadline.C:
			t.EndedBy = "deadline"
			break wait
		case <-sample.C:
			limits(out, sent)
		}
	}

	limits(out, sent)
	t.KilledPIDs = len(others())
	t.RemainingPIDs = killAll()
	t.Confirmed = len(t.RemainingPIDs) == 0
	if !haveStatus {
		select {
		case status = <-exited:
		case <-time.After(5 * time.Second):
		}
	}
	if status.Exited() {
		t.ExitCode = status.ExitStatus()
	} else if status.Signaled() {
		t.ExitCode, t.Signal = -1, int(status.Signal())
	}
	select {
	case <-drained:
	case <-time.After(5 * time.Second):
	}
	measure(&t)
	if err := out.JSON(wire.Terminated, t); err != nil {
		return err
	}
	if !t.Confirmed {
		return errors.New("termination not confirmed")
	}
	return export(out)
}

// seed extracts the S frames, a tar stream, below /.
func seed(in io.Reader) error {
	pr, pw := io.Pipe()
	go func() {
		for {
			kind, p, err := wire.Read(in)
			if err == nil && kind != wire.Seed {
				err = fmt.Errorf("frame %q in the seed", kind)
			}
			if err != nil {
				pw.CloseWithError(err)
				return
			}
			if len(p) == 0 {
				pw.Close()
				return
			}
			if _, err := pw.Write(p); err != nil {
				return
			}
		}
	}()
	tr := tar.NewReader(pr)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			_, err = io.Copy(io.Discard, pr) // the tar padding
			return err
		}
		if err != nil {
			return err
		}
		path := filepath.Join("/", h.Name)
		switch h.Typeflag {
		case tar.TypeDir:
			err = os.MkdirAll(path, 0o755)
		case tar.TypeReg:
			var f *os.File
			if f, err = os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600); err == nil {
				_, err = io.Copy(f, tr)
				err = errors.Join(err, f.Close())
			}
		default:
			err = fmt.Errorf("entry type %q", h.Typeflag)
		}
		// The mode first: without CAP_FOWNER, root cannot change the mode of
		// a file that it has given to the agent.
		if err == nil {
			err = os.Chmod(path, fs.FileMode(h.Mode).Perm())
		}
		if err == nil && strings.HasPrefix(path, "/workspace/") {
			err = os.Chown(path, agentID, agentID)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", h.Name, err)
		}
	}
}

// forward relays the loopback listener to the egress socket.
func forward() error {
	l, err := net.Listen("tcp", forwarder)
	if err != nil {
		return err
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				u, err := net.Dial("unix", socketPath)
				if err != nil {
					return
				}
				defer u.Close()
				go func() { _, _ = io.Copy(u, c); _ = u.(*net.UnixConn).CloseWrite() }()
				_, _ = io.Copy(c, u)
			}()
		}
	}()
	return nil
}

// start runs the agent through "enter", with an empty, closed standard input.
func start(req wire.RunRequest, out *wire.Writer) (int, <-chan struct{}, error) {
	inR, inW, err := os.Pipe()
	if err != nil {
		return 0, nil, err
	}
	inW.Close()
	defer inR.Close()
	outR, outW, err := os.Pipe()
	if err != nil {
		return 0, nil, err
	}
	defer outW.Close()
	errR, errW, err := os.Pipe()
	if err != nil {
		return 0, nil, err
	}
	defer errW.Close()

	argv := append([]string{"/ai-dev-boundary", "enter"}, req.Argv...)
	pid, err := syscall.ForkExec(argv[0], argv, &syscall.ProcAttr{
		Dir: req.Dir, Env: req.Env,
		Files: []uintptr{inR.Fd(), outW.Fd(), errW.Fd()},
		Sys:   &syscall.SysProcAttr{Setsid: true},
	})
	if err != nil {
		return 0, nil, err
	}
	drained := make(chan struct{})
	go func() {
		done := make(chan struct{})
		go func() { _, _ = io.Copy(out.Stream(wire.ErrorOut), errR); close(done) }()
		_, _ = io.Copy(out.Stream(wire.Output), outR)
		<-done
		close(drained)
	}()
	return pid, drained, nil
}

// enter gives up every privilege on the calling thread and executes argv:
// execve keeps the credentials of the thread that calls it.
func enter(argv []string) error {
	if len(argv) == 0 {
		return errors.New("no program")
	}
	runtime.LockOSThread()
	if err := os.WriteFile("/proc/self/oom_score_adj", []byte("1000"), 0); err != nil {
		return err
	}
	raw := func(what string, num, a, b, c uintptr) error {
		if _, _, e := syscall.RawSyscall6(num, a, b, c, 0, 0, 0); e != 0 {
			return fmt.Errorf("%s: %w", what, e)
		}
		return nil
	}
	for c := uintptr(0); c <= lastCapability; c++ {
		// EINVAL ends the kernel's list of capabilities.
		if err := raw("bounding set", syscall.SYS_PRCTL, prCapBSetDrop, c, 0); errors.Is(err, syscall.EINVAL) {
			break
		} else if err != nil {
			return err
		}
	}
	header := struct{ version, pid uint32 }{version: capVersion3}
	var none [6]uint32
	for _, s := range []struct {
		what      string
		num, a, b uintptr
		c         uintptr
	}{
		{"ambient set", syscall.SYS_PRCTL, prCapAmbient, prAmbientClear, 0},
		{"no_new_privs", syscall.SYS_PRCTL, prSetNoNewPrivs, 1, 0},
		{"groups", syscall.SYS_SETGROUPS, 0, 0, 0},
		{"gid", syscall.SYS_SETRESGID, agentID, agentID, agentID},
		{"uid", syscall.SYS_SETRESUID, agentID, agentID, agentID},
		{"capabilities", syscall.SYS_CAPSET, uintptr(unsafe.Pointer(&header)), uintptr(unsafe.Pointer(&none)), 0},
		{"descriptors", closeRangeCall, 3, uintptr(^uint32(0)), closeRangeOnExec},
	} {
		if err := raw(s.what, s.num, s.a, s.b, s.c); err != nil {
			return err
		}
	}
	runtime.KeepAlive(&header)
	runtime.KeepAlive(&none)
	if err := filter(); err != nil {
		return err
	}
	return fmt.Errorf("exec %s: %w", argv[0], syscall.Exec(argv[0], argv, os.Environ()))
}

// reap collects every child, as PID 1 must, and reports the agent's status.
func reap(agent int, exited chan<- syscall.WaitStatus) {
	for {
		var ws syscall.WaitStatus
		pid, err := syscall.Wait4(-1, &ws, 0, nil)
		switch {
		case err == syscall.EINTR:
		case err != nil: // no child left
			time.Sleep(20 * time.Millisecond)
		case pid == agent:
			exited <- ws
		}
	}
}

// others lists the live processes of the namespace besides PID 1.
func others() []int {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return []int{-1}
	}
	var pids []int
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == 1 {
			continue
		}
		stat, err := os.ReadFile("/proc/" + e.Name() + "/stat")
		if err != nil {
			continue // gone
		}
		// The state follows the last ")" of the command name.
		if i := strings.LastIndexByte(string(stat), ')'); i >= 0 && i+2 < len(stat) && stat[i+2] == 'Z' {
			continue
		}
		pids = append(pids, pid)
	}
	return pids
}

// killAll kills everything else and returns what is left after 10 seconds.
func killAll() []int {
	var left []int
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		_ = syscall.Kill(-1, syscall.SIGKILL)
		if left = others(); len(left) == 0 {
			return nil
		}
	}
	return left
}

func cgroupValue(file, key string) (int64, error) {
	b, err := os.ReadFile(cgroup + file)
	if err != nil {
		return 0, err
	}
	if key == "" {
		return strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	}
	for line := range strings.Lines(string(b)) {
		if f := strings.Fields(line); len(f) == 2 && f[0] == key {
			return strconv.ParseInt(f[1], 10, 64)
		}
	}
	return 0, fmt.Errorf("no %s in %s", key, file)
}

// limits reports each limit once, by the contract's rules.
func limits(out *wire.Writer, sent map[string]bool) {
	hit := func(name string) {
		if !sent[name] {
			sent[name] = true
			_ = out.JSON(wire.Limit, map[string]string{"limit": name})
		}
	}
	if n, err := cgroupValue("memory.events", "oom_kill"); err == nil && n > 0 {
		hit("memory")
	}
	if n, err := cgroupValue("pids.events", "max"); err == nil && n > 0 {
		hit("processes")
	}
	for dir, name := range scratch {
		var s syscall.Statfs_t
		if err := syscall.Statfs(dir, &s); err != nil || s.Blocks == 0 {
			continue
		}
		free, total := s.Bavail*uint64(s.Bsize), s.Blocks*uint64(s.Bsize)
		if free < total/100 || free < 1<<20 {
			hit(name)
		}
	}
}

func measure(t *wire.Termination) {
	for _, v := range []struct {
		to        *int64
		file, key string
	}{
		{&t.MemoryPeak, "memory.peak", ""},
		{&t.OOMKills, "memory.events", "oom_kill"},
		{&t.PIDsPeak, "pids.peak", ""},
		{&t.PIDsMaxEvents, "pids.events", "max"},
		{&t.CPUUsec, "cpu.stat", "usage_usec"},
		{&t.CPUThrottled, "cpu.stat", "nr_throttled"},
	} {
		n, err := cgroupValue(v.file, v.key)
		if err != nil {
			t.CgroupErrors[strings.TrimSpace(v.file+" "+v.key)] = err.Error()
		}
		*v.to = n
	}
	if b, err := os.ReadFile(cgroup + "cpu.max"); err == nil {
		t.CPUMax = strings.TrimSpace(string(b))
	}
	var s syscall.Statfs_t
	if err := syscall.Statfs("/workspace", &s); err == nil {
		t.WorkspaceBytes = int64(s.Blocks-s.Bfree) * int64(s.Bsize)
	}
}

// export streams /workspace as tar, never following links and never opening
// special files, which the controller must be able to see and refuse.
func export(out *wire.Writer) error {
	tw := tar.NewWriter(out.Stream(wire.Export))
	err := filepath.WalkDir("/workspace", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil || path == "/workspace" {
			return err
		}
		link := ""
		if info.Mode()&fs.ModeSymlink != 0 {
			if link, err = os.Readlink(path); err != nil {
				return err
			}
		}
		h, err := tar.FileInfoHeader(info, link)
		if err != nil {
			return err
		}
		h.Name, _ = filepath.Rel("/", path)
		if err := tw.WriteHeader(h); err != nil || !info.Mode().IsRegular() {
			return err
		}
		f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(tw, f)
		return err
	})
	if err = errors.Join(err, tw.Close()); err != nil {
		return err
	}
	return out.Write(wire.Export, nil)
}

// socket stands in for the proxy.
func socket() error {
	out := wire.NewWriter(os.Stdout)
	if err := os.Chmod("/egress", 0o755); err != nil {
		return err
	}
	l, err := net.Listen("unix", socketPath)
	if err != nil {
		return err
	}
	if err := os.Chmod(socketPath, 0o666); err != nil {
		return err
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				line, err := bufio.NewReader(io.LimitReader(c, 256)).ReadString('\n')
				if err == nil {
					_, _ = io.WriteString(c, "echo:"+line)
				}
			}()
		}
	}()
	st := procStatus("/proc/self/status")
	var parts []string
	for k, v := range st {
		parts = append(parts, k+"="+v)
	}
	slices.Sort(parts)
	if err := out.JSON(wire.Ready, wire.Observation{Name: "socket", Result: "listening", Detail: strings.Join(parts, " ")}); err != nil {
		return err
	}
	_, err = io.Copy(io.Discard, os.Stdin) // exit at the end of input
	return err
}

// procStatus reads the identity and privilege fields of a status file.
func procStatus(path string) map[string]string {
	m := map[string]string{}
	b, _ := os.ReadFile(path)
	for line := range strings.Lines(string(b)) {
		k, v, _ := strings.Cut(line, ":")
		switch k {
		case "Uid", "Gid", "Groups", "CapInh", "CapPrm", "CapEff", "CapBnd", "CapAmb", "NoNewPrivs", "Seccomp":
			m[k] = strings.Join(strings.Fields(v), ",")
		}
	}
	return m
}
