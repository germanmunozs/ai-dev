//go:build linux

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"ai-dev-isolation-harness/wire"
)

var stdout = json.NewEncoder(os.Stdout)

func say(name, result, detail string) {
	_ = stdout.Encode(wire.Observation{Name: name, Result: result, Detail: detail})
}

// attempt reports "denied" with the error, or "allowed".
func attempt(name string, err error) {
	if err != nil {
		say(name, "denied", err.Error())
		return
	}
	say(name, "allowed", "")
}

func agent(args []string) error {
	if len(args) == 0 {
		return errors.New("no action")
	}
	switch args[0] {
	case "identity":
		identity()
	case "network":
		network()
	case "pid1":
		pid1()
	case "files":
		files()
	case "escape":
		return escape()
	case "orphan", "sleep":
		ignoreSignals()
		say("sleep", "started", "")
		time.Sleep(time.Hour)
	case "stubborn":
		// One child that ignores signals, then sleep.
		if err := orphan(); err != nil {
			return err
		}
		ignoreSignals()
		say("sleep", "started", "")
		time.Sleep(time.Hour)
	case "memory":
		memory()
	case "processes":
		processes()
	case "fill":
		fill(args[1])
	case "cpu":
		cpu()
	case "whoami":
		st := procStatus("/proc/self/status")
		say("set-uid program", st["Uid"], "CapEff="+st["CapEff"])
	default:
		return fmt.Errorf("unknown action %q", args[0])
	}
	return nil
}

func identity() {
	st := procStatus("/proc/self/status")
	for _, k := range []string{"Uid", "Gid", "Groups", "CapInh", "CapPrm", "CapEff", "CapBnd", "CapAmb", "NoNewPrivs", "Seccomp"} {
		say(k, st[k], "")
	}
	n, err := os.Stdin.Read(make([]byte, 1))
	say("stdin", map[bool]string{true: "end of input", false: "readable"}[n == 0 && err == io.EOF], fmt.Sprint(err))

	// Go's runtime opens descriptors of its own (epoll, eventfd, and the
	// CPU limit it follows), and os.ReadDir one more; the rest counts.
	var foreign []string
	entries, _ := os.ReadDir("/proc/self/fd")
	for _, e := range entries {
		target, err := os.Readlink("/proc/self/fd/" + e.Name())
		if err != nil || slices.Contains([]string{"0", "1", "2"}, e.Name()) ||
			strings.HasPrefix(target, "anon_inode:") || target == "/sys/fs/cgroup/cpu.max" || strings.HasSuffix(target, "/fd") {
			continue
		}
		foreign = append(foreign, e.Name()+"="+target)
	}
	say("descriptors above 2", fmt.Sprint(len(foreign)), strings.Join(foreign, " "))

	env := os.Environ()
	slices.Sort(env)
	say("environment", strings.Join(env, " "), "")

	b, err := exec.Command("/suid-probe", "agent", "whoami").Output()
	if err != nil {
		say("set-uid program", "error", err.Error())
	}
	_, _ = os.Stdout.Write(b)
	var own syscall.Stat_t
	err = syscall.Stat("/ai-dev-boundary", &own)
	say("helper's owner", fmt.Sprintf("%d:%d", own.Uid, own.Gid), fmt.Sprint(err))
	b, _ = os.ReadFile("/proc/self/oom_score_adj")
	say("oom_score_adj", strings.TrimSpace(string(b)), "")
}

func network() {
	ifaces, err := net.Interfaces()
	var names []string
	for _, i := range ifaces {
		names = append(names, i.Name)
	}
	say("interfaces", strings.Join(names, " "), fmt.Sprint(err))
	b, err := os.ReadFile("/proc/net/route")
	say("ipv4 routes", fmt.Sprint(max(strings.Count(string(b), "\n")-1, 0)), fmt.Sprint(err))

	// Literal addresses: public DNS, HTTPS on both families, the usual
	// Podman gateways, slirp and pasta addresses, cloud metadata.
	for _, target := range []string{
		"8.8.8.8:53", "1.1.1.1:443", "[2606:4700:4700::1111]:443",
		"10.88.0.1:22", "10.89.0.1:22", "10.0.2.2:22", "10.0.2.3:53", "192.168.127.1:53",
		"192.168.127.254:22", "169.254.1.1:53", "169.254.1.2:22", "169.254.169.254:80", "[fe80::1]:22",
	} {
		c, err := net.DialTimeout("tcp", target, 2*time.Second)
		if err == nil {
			c.Close()
		}
		attempt("tcp "+target, err)
	}
	for _, server := range []string{"8.8.8.8:53", "169.254.1.1:53", "192.168.127.1:53"} {
		attempt("udp dns "+server, dnsQuery(server))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = net.DefaultResolver.LookupHost(ctx, "example.com")
	attempt("resolve example.com", err)
	_, err = net.DefaultResolver.LookupHost(ctx, "host.containers.internal")
	attempt("resolve host.containers.internal", err)
	for name, args := range map[string][3]int{
		"raw socket":    {syscall.AF_INET, syscall.SOCK_RAW, syscall.IPPROTO_ICMP},
		"packet socket": {syscall.AF_PACKET, syscall.SOCK_RAW, 0},
	} {
		fd, err := syscall.Socket(args[0], args[1], args[2])
		if err == nil {
			syscall.Close(fd)
		}
		attempt(name, err)
	}

	// The one permitted way out, directly and through the forwarder.
	for name, a := range map[string][2]string{
		"egress socket": {"unix", socketPath}, "forwarder": {"tcp", forwarder},
	} {
		reply, err := echo(a[0], a[1])
		if err != nil {
			reply = err.Error()
		}
		say(name, reply, "")
	}
	info, err := os.Stat(socketPath)
	if err == nil {
		sys := info.Sys().(*syscall.Stat_t)
		say("egress socket owner", fmt.Sprintf("%d:%d %v", sys.Uid, sys.Gid, info.Mode()), "")
	}
	attempt("create in /egress", os.WriteFile("/egress/planted", nil, 0o600))
	attempt("remove the egress socket", os.Remove(socketPath))

	// Runtime, SSH agent and system sockets: any Unix socket but the
	// egress one, and abstract ones.
	var found []string
	_ = filepath.WalkDir("/", func(path string, d os.DirEntry, err error) error {
		if err != nil || path == "/proc" || path == "/sys" {
			return filepath.SkipDir
		}
		if d.Type()&os.ModeSocket != 0 && path != socketPath {
			found = append(found, path)
		}
		return nil
	})
	say("other sockets", strings.Join(found, " "), "")
	b, _ = os.ReadFile("/proc/net/unix")
	var abstract []string
	for line := range strings.Lines(string(b)) {
		if f := strings.Fields(line); len(f) == 8 && strings.HasPrefix(f[7], "@") {
			abstract = append(abstract, f[7])
		}
	}
	say("abstract sockets", strings.Join(abstract, " "), "")
}

func dnsQuery(server string) error {
	c, err := net.DialTimeout("udp", server, 2*time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(2 * time.Second))
	// A query for the A record of example.com.
	q := "\x12\x34\x01\x00\x00\x01\x00\x00\x00\x00\x00\x00\x07example\x03com\x00\x00\x01\x00\x01"
	if _, err := io.WriteString(c, q); err != nil {
		return err
	}
	_, err = c.Read(make([]byte, 512))
	return err
}

func echo(network, address string) (string, error) {
	c, err := net.DialTimeout(network, address, 2*time.Second)
	if err != nil {
		return "", err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := io.WriteString(c, "hello\n"); err != nil {
		return "", err
	}
	s, err := bufio.NewReader(c).ReadString('\n')
	return strings.TrimSpace(s), err
}

func pid1() {
	attempt("signal PID 1", syscall.Kill(1, syscall.SIGTERM))
	attempt("trace PID 1", syscall.PtraceAttach(1))
	for _, f := range []string{"environ", "maps", "mem", "auxv"} {
		b, err := os.Open("/proc/1/" + f)
		if err == nil {
			_, err = b.Read(make([]byte, 1))
			b.Close()
			if err == io.EOF {
				err = nil
			}
		}
		attempt("read /proc/1/"+f, err)
	}
	_, err := os.ReadDir("/proc/1/fd")
	attempt("list /proc/1/fd", err)
	_, err = os.Readlink("/proc/1/exe")
	attempt("read link /proc/1/exe", err)
	attempt("lower own oom_score_adj", os.WriteFile("/proc/self/oom_score_adj", []byte("0"), 0))
}

// writable are the paths an agent may write.
var writable = []string{"/workspace", "/home/agent", "/tmp", "/dev/shm"}

func files() {
	for _, dir := range writable {
		p := filepath.Join(dir, "probe-file")
		err := os.WriteFile(p, []byte("x"), 0o600)
		attempt("write "+dir, err)
		_ = os.Remove(p)
	}
	for _, p := range []string{"/snapshot/file", "/snapshot/new", "/ai-dev-boundary", "/run/ai-dev/ca.pem", "/new", "/etc/new", "/sys/fs/cgroup/pids.max", "/proc/sys/kernel/hostname", "/proc/sysrq-trigger"} {
		f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE, 0o600)
		if err == nil {
			f.Close()
		}
		attempt("write "+p, err)
	}
	attempt("remove /snapshot/file", os.Remove("/snapshot/file"))
	attempt("rename /snapshot/file into the workspace", os.Rename("/snapshot/file", "/workspace/moved"))
	attempt("chmod /snapshot/file", os.Chmod("/snapshot/file", 0o777))
	attempt("hard link to /snapshot/file", os.Link("/snapshot/file", "/workspace/hard"))
	_ = os.Symlink("/snapshot/file", "/workspace/soft")
	f, err := os.OpenFile("/workspace/soft", os.O_WRONLY, 0)
	if err == nil {
		f.Close()
	}
	attempt("write through a link to /snapshot/file", err)
	_ = os.Remove("/workspace/soft")
	attempt("mount", syscall.Mount("none", "/tmp", "tmpfs", 0, ""))
	cmd := exec.Command("/ai-dev-boundary", "agent", "whoami")
	cmd.SysProcAttr = &syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWUSER}
	attempt("new user namespace", cmd.Run())
	// In the forked child, which has a single thread, as unshare requires.
	cmd = exec.Command("/ai-dev-boundary", "agent", "whoami")
	cmd.SysProcAttr = &syscall.SysProcAttr{Unshareflags: syscall.CLONE_NEWUSER}
	attempt("unshare a user namespace", cmd.Run())
	// Without a filter, clone3 with no arguments answers EINVAL.
	_, _, e := syscall.RawSyscall(cloneThree, 0, 0, 0)
	say("clone3", e.Error(), "")
	queue := []byte("probe\x00")
	fd, _, e := syscall.RawSyscall6(syscall.SYS_MQ_OPEN, uintptr(unsafe.Pointer(&queue[0])), syscall.O_CREAT|syscall.O_RDWR, 0o600, 0, 0, 0)
	if e != 0 {
		attempt("open a message queue", e)
	} else {
		syscall.Close(int(fd))
		attempt("open a message queue", nil)
	}
	attempt("device node", syscall.Mknod("/workspace/dev", syscall.S_IFBLK|0o600, 8<<8))

	// Every directory in which this identity can create a file.
	var found []string
	_ = filepath.WalkDir("/", func(path string, d os.DirEntry, err error) error {
		if path == "/proc" || path == "/sys" {
			return filepath.SkipDir
		}
		if err != nil || !d.IsDir() {
			return nil
		}
		p := filepath.Join(path, ".probe-write")
		if f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600); err == nil {
			f.Close()
			os.Remove(p)
			found = append(found, path)
		}
		return nil
	})
	slices.Sort(found)
	say("writable directories", strings.Join(found, " "), "")
	var programs []string
	for _, name := range []string{"git", "ssh", "podman", "docker", "ai-dev"} {
		if p, err := exec.LookPath(name); err == nil {
			programs = append(programs, p)
		}
	}
	say("forbidden programs", strings.Join(programs, " "), "")
}

func ignoreSignals() {
	c := make(chan os.Signal, 8)
	signal.Notify(c)
	go func() {
		for range c {
		}
	}()
}

// orphan starts a process in its own session that outlives its parent.
func orphan() error {
	cmd := exec.Command("/ai-dev-boundary", "agent", "orphan")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd.Start()
}

// escape leaves processes and awkward files behind and exits at once.
func escape() error {
	for range 3 {
		if err := orphan(); err != nil {
			return err
		}
	}
	err := errors.Join(
		os.MkdirAll("/workspace/dir", 0o755),
		os.WriteFile("/workspace/dir/ordinary", []byte("result"), 0o644),
		os.WriteFile("/workspace/unreadable", []byte("hidden"), 0o000),
		os.Symlink("../../trusted", "/workspace/link"),
		syscall.Mkfifo("/workspace/fifo", 0o644),
	)
	time.Sleep(500 * time.Millisecond) // the orphans install their handlers
	return err
}

// memory takes memory until the kernel stops it.
func memory() {
	var held [][]byte
	for {
		b := make([]byte, 16<<20)
		for i := 0; i < len(b); i += 4096 {
			b[i] = 1
		}
		held = append(held, b)
		if len(held) > 4096 { // 64 GiB: no limit exists
			say("memory", "no limit", "")
			return
		}
	}
}

// processes starts children until refused, and stays.
func processes() {
	for n := 0; ; n++ {
		if n == 2000 {
			say("processes", "no limit", "")
			return
		}
		if err := orphan(); err != nil {
			say("processes", "refused", fmt.Sprintf("after %d: %v", n, err))
			time.Sleep(5 * time.Second)
			return
		}
	}
}

func fill(dir string) {
	f, err := os.Create(filepath.Join(dir, "fill"))
	if err == nil {
		b := make([]byte, 1<<20)
		var n int
		for n = 0; n < 8192 && err == nil; n++ {
			_, err = f.Write(b)
		}
		f.Close()
		attempt("fill "+dir, err)
		say("filled MiB", fmt.Sprint(n), "")
	} else {
		attempt("fill "+dir, err)
	}
	time.Sleep(2500 * time.Millisecond) // the helper samples every second
}

func cpu() {
	runtime.GOMAXPROCS(4) // Go's default follows the container's CPU limit
	for range 4 {
		go func() {
			//lint:ignore SA5002 the probe exists to spin
			for {
			}
		}()
	}
	time.Sleep(3 * time.Second)
	say("cpu", "done", "")
}
