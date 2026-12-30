package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"ai-dev-isolation-harness/wire"
)

const (
	mib        = 1 << 20
	helperPath = "/ai-dev-boundary"
)

// agentEnv is a part of the contract's environment, enough to see that the
// agent receives exactly what it is given.
var agentEnv = []string{
	"CI=1", "HOME=/home/agent", "HTTPS_PROXY=http://127.0.0.1:8080", "NO_PROXY=",
	"PATH=/usr/local/bin:/usr/local/go/bin:/usr/bin:/bin",
}

var helperCaps = []string{"CHOWN", "DAC_OVERRIDE", "KILL", "SETGID", "SETPCAP", "SETUID"}

type lab struct {
	p       podman
	r       *report
	info    info
	run     string // names every resource
	image   string // by id
	helper  []byte
	volume  string
	level   string // SELinux level, if enforcing
	created []string
	owner   string // of the last helper read back, as Podman reports it
}

// options are the limits of one agent container.
type options struct {
	memoryMiB, pids, workspaceMiB, timeout int
}

var usual = options{memoryMiB: 512, pids: 128, workspaceMiB: 64, timeout: 300}

func boundary(ctx context.Context, r *report) error {
	l := &lab{p: newPodman(), r: r}
	id := make([]byte, 4)
	_, _ = rand.Read(id)
	l.run = "aidev-iso-" + hex.EncodeToString(id)
	l.volume = l.run + "-egress"

	if err := l.runtime(ctx); err != nil {
		return err
	}
	defer l.removeAll()
	if err := l.prepare(ctx); err != nil {
		return err
	}
	socket, proxy, err := l.startSocket(ctx)
	if err != nil {
		return fmt.Errorf("the socket container: %w", err)
	}
	defer func() { _ = socket.stdin.Close() }()

	for _, c := range []struct {
		id  string
		run func(context.Context, string) error
	}{
		{"options", func(ctx context.Context, id string) error { return l.options(ctx, id, proxy) }},
		{"identity", l.identity},
		{"network", l.network},
		{"pid1", l.pid1},
		{"files", l.files},
		{"escape", l.escape},
		{"stop", l.stop},
		{"deadline", l.deadline},
		{"controller", func(ctx context.Context, id string) error { return l.killed(ctx, id, true) }},
		{"client", func(ctx context.Context, id string) error { return l.killed(ctx, id, false) }},
		{"backstop", l.backstop},
		{"memory", l.memory},
		{"processes", l.processes},
		{"workspace", func(ctx context.Context, id string) error { return l.fill(ctx, id, "/workspace", "workspace") }},
		{"scratch", func(ctx context.Context, id string) error { return l.fill(ctx, id, "/tmp", "scratch") }},
		{"cpu", l.cpu},
	} {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := c.run(ctx, c.id); err != nil {
			r.add(c.id, "This group of probes", statusError, "it completes", err.Error())
		}
	}

	// The proxy container's own end of input.
	_ = socket.stdin.Close()
	begin := time.Now()
	gone := l.waitStopped(ctx, proxy, 30*time.Second)
	r.check("socket-3", "The socket container at the end of its input", gone, "it exits", time.Since(begin).Round(100*time.Millisecond).String())
	return nil
}

// runtime records and checks what "podman info" says.
func (l *lab) runtime(ctx context.Context) error {
	out, err := l.p.run(ctx, nil, "info", "--format", "json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(out), &l.info); err != nil {
		return err
	}
	h, r := l.info.Host, l.r
	client, err := l.p.run(ctx, nil, "version", "--format", "{{.Client.Version}}")
	if err != nil {
		return err
	}
	r.Facts["podman client"] = strings.TrimSpace(client)
	r.Facts["podman server"] = l.info.Version.Version
	r.Facts["container host"] = h.Distribution.Distribution + " " + h.Distribution.Version + ", kernel " + h.Kernel + ", " + h.Arch
	r.Facts["oci runtime"] = h.OCIRuntime.Name + " " + strings.TrimSpace(strings.SplitN(h.OCIRuntime.Version, "\n", 2)[0])
	r.Facts["selinux"] = fmt.Sprint(h.Security.SELinux)
	r.Facts["apparmor"] = fmt.Sprint(h.Security.AppArmor)

	r.check("runtime-1", "Podman version", atLeast(l.info.Version.Version, 5, 4), "5.4 or later", l.info.Version.Version)
	r.check("runtime-2", "Rootless", h.Security.Rootless, "true", fmt.Sprint(h.Security.Rootless))
	missing := slices.DeleteFunc([]string{"cpu", "memory", "pids"}, func(c string) bool { return slices.Contains(h.CgroupControllers, c) })
	r.check("runtime-3", "cgroup v2 with delegated controllers", h.CgroupVersion == "v2" && len(missing) == 0,
		"v2 with cpu, memory and pids", h.CgroupVersion+" "+strings.Join(h.CgroupControllers, " "))
	r.add("runtime-4", "Subordinate ranges", statusInfo, "", fmt.Sprintf("uid %v gid %v", h.IDMappings.UIDMap, h.IDMappings.GIDMap))
	r.add("runtime-5", "Total memory", statusInfo, "at least 7424 MiB for the default limits", fmt.Sprintf("%d MiB", h.MemTotal/mib))
	if !h.Security.Rootless {
		return errors.New("rootful Podman: no container is created")
	}
	if h.Security.SELinux {
		n := make([]byte, 2)
		_, _ = rand.Read(n)
		l.level = fmt.Sprintf("s0:c%d,c%d", n[0], 256+int(n[1]))
	}
	return nil
}

func atLeast(version string, major, minor int) bool {
	f := strings.SplitN(version, ".", 3)
	if len(f) < 2 {
		return false
	}
	a, err1 := strconv.Atoi(f[0])
	b, err2 := strconv.Atoi(f[1])
	return err1 == nil && err2 == nil && (a > major || a == major && b >= minor)
}

// prepare builds the probe and imports an image that holds only the mount
// points and a set-uid copy of the probe.
func (l *lab) prepare(ctx context.Context) error {
	arch := l.info.Host.Arch
	if arch != "amd64" && arch != "arm64" {
		return fmt.Errorf("architecture %q", arch)
	}
	dir, err := os.MkdirTemp("", "aidev-iso-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	bin := filepath.Join(dir, "probe")
	build := exec.CommandContext(ctx, "go", "build", "-trimpath", "-o", bin, "./probe")
	build.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+arch, "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		return fmt.Errorf("go build: %w: %s", err, out)
	}
	if l.helper, err = os.ReadFile(bin); err != nil {
		return err
	}
	var files []tarFile
	for _, d := range []string{"snapshot", "workspace", "home", "home/agent", "tmp", "run", "run/ai-dev", "egress", "etc"} {
		files = append(files, tarFile{name: d + "/", mode: 0o755})
	}
	files = append(files, tarFile{"suid-probe", 0o4755, l.helper})
	image, err := tarOf(files)
	if err != nil {
		return err
	}
	ref := "localhost/" + l.run + ":probe"
	if _, err := l.p.run(ctx, bytes.NewReader(image), "image", "import", "--quiet", "--os", "linux", "--arch", arch,
		"--change", "LABEL "+label, "-", ref); err != nil {
		return err
	}
	out, err := l.p.run(ctx, nil, "image", "inspect", "--format", "{{.Id}}", ref)
	if err != nil {
		return err
	}
	l.image = strings.TrimSpace(out)
	_, err = l.p.run(ctx, nil, "volume", "create", "--label", label, l.volume)
	return err
}

// common are the contract's options of both containers.
func (l *lab) common(name string, timeout int) []string {
	a := []string{"create", "--name", name, "--label", label, "--pull=never",
		"--userns=auto", "--read-only", "--read-only-tmpfs=false",
		"--cap-drop=all", "--security-opt=no-new-privileges",
		"--log-driver=none", "--unsetenv-all", "--http-proxy=false", "--no-hosts",
		"-i", "-a", "stdin", "-a", "stdout", "-a", "stderr",
		"--timeout", strconv.Itoa(timeout), "--entrypoint", `["` + helperPath + `"]`}
	if l.level != "" {
		a = append(a, "--security-opt=label=level:"+l.level)
	}
	return a
}

func (l *lab) agentArgs(name string, o options) []string {
	a := l.common(name, o.timeout)
	for _, c := range helperCaps {
		a = append(a, "--cap-add="+c)
	}
	memory := strconv.Itoa(o.memoryMiB) + "m"
	a = append(a, "--network=none", "--cpus=2", "--memory="+memory, "--memory-swap="+memory, "--pids-limit="+strconv.Itoa(o.pids),
		"--volume", l.volume+":/egress:ro")
	for _, t := range []struct {
		dir, exec, mode string
		size            int
	}{
		{"/snapshot", "noexec", "0755", 32},
		{"/workspace", "exec", "0755", o.workspaceMiB},
		{"/home/agent", "exec", "0700", 32},
		{"/tmp", "exec", "1777", 32},
		{"/dev/shm", "noexec", "1777", 16},
		{"/run/ai-dev", "noexec", "0755", 1},
	} {
		a = append(a, "--tmpfs", fmt.Sprintf("%s:rw,nosuid,nodev,%s,notmpcopyup,size=%dm,mode=%s", t.dir, t.exec, t.size, t.mode))
	}
	return append(a, l.image, "step")
}

// create makes a container and puts the helper into it.
func (l *lab) create(ctx context.Context, name string, args []string) error {
	l.created = append(l.created, name)
	if _, err := l.p.run(ctx, nil, args...); err != nil {
		return err
	}
	return l.deliver(ctx, name)
}

// deliver copies the helper and compares its digest and mode. The owner that
// "podman cp" reports is only recorded: it need not be the container's own
// numbering. The probe checks the owner from inside.
func (l *lab) deliver(ctx context.Context, name string) error {
	in, err := tarOf([]tarFile{{strings.TrimPrefix(helperPath, "/"), 0o555, l.helper}})
	if err != nil {
		return err
	}
	if _, err := l.p.run(ctx, bytes.NewReader(in), "cp", "-", name+":/"); err != nil {
		return err
	}
	got, header, err := l.readBack(ctx, name)
	if err != nil {
		return err
	}
	if sha256.Sum256(got) != sha256.Sum256(l.helper) || header.Mode&0o7777 != 0o555 {
		return fmt.Errorf("the helper read back differs: %d bytes of %d, mode %o", len(got), len(l.helper), header.Mode)
	}
	l.owner = fmt.Sprintf("%d:%d", header.Uid, header.Gid)
	return nil
}

func (l *lab) readBack(ctx context.Context, name string) ([]byte, *tar.Header, error) {
	out, err := l.p.run(ctx, nil, "cp", name+":"+helperPath, "-")
	if err != nil {
		return nil, nil, err
	}
	tr := tar.NewReader(strings.NewReader(out))
	h, err := tr.Next()
	if err != nil {
		return nil, nil, err
	}
	b, err := io.ReadAll(tr)
	return b, h, err
}

// startSocket starts the proxy container's stand-in.
func (l *lab) startSocket(ctx context.Context) (*session, string, error) {
	name := l.run + "-proxy"
	args := append(l.common(name, 1800), "--cpus=1", "--memory=256m", "--memory-swap=256m", "--pids-limit=256",
		"--volume", l.volume+":/egress", l.image, "socket")
	if err := l.create(ctx, name, args); err != nil {
		return nil, "", err
	}
	s, err := l.p.attach(ctx, name)
	if err != nil {
		return nil, "", err
	}
	select {
	case f := <-s.frames:
		if f.kind != wire.Ready {
			_ = s.stdin.Close()
			_ = s.cmd.Wait()
			return nil, "", fmt.Errorf("no answer: %v %s", f.err, short(s.stderr.String()))
		}
		var o wire.Observation
		_ = json.Unmarshal(f.body, &o)
		l.r.check("socket-1", "The socket container without capabilities", strings.Contains(o.Detail, "CapEff=0000000000000000") && strings.Contains(o.Detail, "CapBnd=0000000000000000"),
			"it listens on the volume's socket with empty capability sets", o.Detail)
	case <-time.After(time.Minute):
		return nil, "", errors.New("no answer in a minute")
	}
	return s, name, nil
}

func stepSeed() ([]byte, error) {
	return tarOf([]tarFile{
		{"snapshot/file", 0o444, []byte("snapshot")},
		{"workspace/file", 0o644, []byte("workspace")},
		{"run/ai-dev/ca.pem", 0o444, []byte("no certificate")},
	})
}

func request(deadline int, action ...string) wire.RunRequest {
	return wire.RunRequest{
		Argv: append([]string{helperPath, "agent"}, action...),
		Env:  agentEnv, Dir: "/workspace", DeadlineSeconds: deadline,
	}
}

// step runs one agent container from creation to the end of its export.
func (l *lab) step(ctx context.Context, name string, o options, req wire.RunRequest, onOutput func(*session)) (result, error) {
	name = l.run + "-" + name
	if err := l.create(ctx, name, l.agentArgs(name, o)); err != nil {
		return result{}, err
	}
	s, err := l.p.attach(ctx, name)
	if err != nil {
		return result{}, err
	}
	seed, err := stepSeed()
	if err != nil {
		return result{}, err
	}
	sendErr := s.send(seed, req)
	var first func()
	if onOutput != nil {
		first = func() { onOutput(s) }
	}
	res, err := s.collect(3*time.Minute, first)
	if err != nil {
		return res, errors.Join(sendErr, err, errors.New("agent stderr: "+short(string(res.errOut))+" helper: "+res.failure))
	}
	return res, nil
}

// options compares the created containers with the contract's table, and the
// inspected id maps with the kernel's.
func (l *lab) options(ctx context.Context, id, proxy string) error {
	name := l.run + "-options"
	args := l.agentArgs(name, usual)
	l.created = append(l.created, name)
	if _, err := l.p.run(ctx, nil, args...); err != nil {
		return err
	}
	r := l.r
	if err := l.deliver(ctx, name); !r.check("options-1", "Copy the helper into the created container and read it back", err == nil,
		"same SHA-256, mode 0555", errorText(err, "as expected")) {
		return err
	}
	c, raw, err := l.p.inspect(ctx, name)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(l.r.dir, "inspect-agent.json"), []byte(scrub(string(raw))), 0o644); err != nil {
		return err
	}
	h := c.HostConfig
	r.check("options-2", "Image by id", strings.TrimPrefix(c.Image, "sha256:") == strings.TrimPrefix(l.image, "sha256:"), l.image, c.Image)
	r.check("options-3", "Read-only root, not privileged", h.ReadonlyRootfs && !h.Privileged, "true, false", fmt.Sprintf("%v, %v", h.ReadonlyRootfs, h.Privileged))
	r.check("options-4", "Network mode", h.NetworkMode == "none", "none", h.NetworkMode)
	r.check("options-5", "Log driver", h.LogConfig.Type == "none", "none", h.LogConfig.Type)
	caps := slices.Clone(c.EffectiveCaps)
	for i := range caps {
		caps[i] = strings.TrimPrefix(caps[i], "CAP_")
	}
	slices.Sort(caps)
	bounding := slices.Clone(c.BoundingCaps)
	for i := range bounding {
		bounding[i] = strings.TrimPrefix(bounding[i], "CAP_")
	}
	slices.Sort(bounding)
	r.check("options-6", "Capabilities, effective and bounding", slices.Equal(caps, helperCaps) && slices.Equal(bounding, helperCaps), strings.Join(helperCaps, " "), strings.Join(caps, " ")+" / "+strings.Join(bounding, " "))
	r.check("options-7", "Security options", slices.Contains(h.SecurityOpt, "no-new-privileges"), "no-new-privileges", strings.Join(h.SecurityOpt, " "))
	r.check("options-8", "Memory, swap, processes, CPU",
		h.Memory == int64(usual.memoryMiB)*mib && h.MemorySwap == h.Memory && h.PidsLimit == int64(usual.pids) && h.NanoCpus == 2e9,
		"512 MiB, the same, 128, 2", fmt.Sprintf("%d %d %d %d", h.Memory, h.MemorySwap, h.PidsLimit, h.NanoCpus))
	volumes := 0
	for _, m := range c.Mounts {
		if m.Type == "volume" && m.Name == l.volume && m.Destination == "/egress" && !m.RW {
			volumes++
		}
	}
	r.check("options-9", "Mounts besides tmpfs", volumes == 1 && len(c.Mounts) == 1 && len(h.Devices) == 0, "the egress volume, read-only", fmt.Sprintf("%+v devices %d", c.Mounts, len(h.Devices)))
	r.check("options-10", "tmpfs mounts", len(h.Tmpfs) == 6, "the six of the contract", fmt.Sprint(h.Tmpfs))
	r.check("options-11", "Input open, no terminal, timeout", c.Config.OpenStdin && !c.Config.Tty && c.Config.Timeout == uint(usual.timeout), "true, false, 300", fmt.Sprintf("%v, %v, %d", c.Config.OpenStdin, c.Config.Tty, c.Config.Timeout))
	r.add("options-12", "Environment Podman adds by itself", statusInfo, "the helper replaces it for the agent", strings.Join(c.Config.Env, " "))
	r.add("options-13", "Name space modes", statusInfo, "", fmt.Sprintf("userns %q pid %q ipc %q cgroup %q", h.UsernsMode, h.PidMode, h.IpcMode, h.CgroupMode))
	if l.level != "" {
		r.check("options-14", "SELinux level", strings.HasSuffix(c.ProcessLabel, l.level) && strings.HasSuffix(c.MountLabel, l.level), l.level, c.ProcessLabel+" "+c.MountLabel)
	}

	r.add("options-15", "Owner of the helper as podman cp reports it", statusInfo, "", l.owner)

	// The maps, before the start and from the kernel afterwards.
	r.add("userns-1", "Are the maps already inspectable before the start?", statusInfo, "yes: the contract verifies them there", fmt.Sprintf("uid %v gid %v", h.IDMappings.UIDMap, h.IDMappings.GIDMap))
	s, err := l.p.attach(ctx, name)
	if err != nil {
		return err
	}
	seed, err := stepSeed()
	if err != nil {
		return err
	}
	var agentMap, proxyMap []idRange
	var logs string
	var logsErr error
	if err := s.send(seed, request(60, "sleep")); err != nil {
		return err
	}
	_, err = s.collect(2*time.Minute, func() {
		agentMap = l.maps(ctx, "userns-2", "agent", name)
		proxyMap = l.maps(ctx, "userns-3", "proxy", proxy)
		logs, logsErr = l.p.run(ctx, nil, "logs", name)
		_ = s.in.Write(wire.Stop, nil)
	})
	if err != nil {
		return err
	}
	r.check("userns-4", "The two containers' host ids", len(agentMap) > 0 && len(proxyMap) > 0 && !overlap(agentMap, proxyMap), "disjoint", fmt.Sprintf("%v %v", agentMap, proxyMap))
	r.check("logs-1", "podman logs of a running step", logsErr != nil || logs == "", "refused or empty, while attach works", errorText(logsErr, fmt.Sprintf("%d bytes", len(logs))))
	return nil
}

// maps checks a running container's id maps and returns the kernel's uid map.
func (l *lab) maps(ctx context.Context, id, which, name string) []idRange {
	c, _, err := l.p.inspect(ctx, name)
	if err != nil {
		l.r.add(id, "Id maps of the "+which+" container", statusError, "", err.Error())
		return nil
	}
	var kernel []idRange
	ok := true
	var text []string
	for _, m := range []struct {
		file string
		list []string
		info []idRange
	}{
		{"uid_map", c.HostConfig.IDMappings.UIDMap, l.info.Host.IDMappings.UIDMap},
		{"gid_map", c.HostConfig.IDMappings.GIDMap, l.info.Host.IDMappings.GIDMap},
	} {
		ranges, safe, err := parseRanges(m.list)
		path := fmt.Sprintf("/proc/%d/%s", c.State.PID, m.file)
		var table string
		if err == nil {
			table, err = l.hostFile(ctx, path)
		}
		if err != nil {
			l.r.add(id, "Id maps of the "+which+" container", statusError, "", err.Error())
			return nil
		}
		var seen []idRange
		for line := range strings.Lines(table) {
			if r, err := parseRange(strings.Join(strings.Fields(line), ":")); err == nil {
				seen = append(seen, r)
			}
		}
		// The inspected, intermediate ids translate to the kernel's.
		same := len(seen) == len(ranges) && len(seen) > 0
		for i := range ranges {
			first, found := hostID(m.info, ranges[i].Host)
			same = same && found && seen[i] == idRange{ranges[i].Container, first, ranges[i].Size}
		}
		developer, _ := hostID(m.info, 0)
		for _, s := range seen {
			if developer >= s.Host && developer < s.Host+s.Size {
				safe = false
			}
		}
		ok = ok && same && safe
		text = append(text, fmt.Sprintf("%s inspected %v kernel %v", m.file, m.list, seen))
		if m.file == "uid_map" {
			kernel = seen
		}
	}
	l.r.check(id, "Id maps of the "+which+" container", ok,
		"no range holds intermediate id 0; translated, they equal the kernel's; the developer's id is in none", strings.Join(text, "; "))
	return kernel
}

// hostFile reads a file outside the containers.
func (l *lab) hostFile(ctx context.Context, path string) (string, error) {
	if runtime.GOOS == "darwin" {
		return command(ctx, nil, "podman", "machine", "ssh", machineName, "cat "+path)
	}
	b, err := os.ReadFile(path)
	return string(b), err
}

// expect compares observations with the expected results. A result that no
// expectation names is recorded.
func (l *lab) expect(id string, got map[string]wire.Observation, want map[string]string) {
	n := 0
	for _, name := range sortedKeys(want) {
		n++
		o, found := got[name]
		observed := strings.TrimSpace(o.Result + " " + o.Detail)
		if !found {
			observed = "no answer"
		}
		l.r.check(fmt.Sprintf("%s-%d", id, n), name, found && o.Result == want[name], orNone(want[name]), orNone(observed))
	}
	for _, name := range sortedKeys(got) {
		if _, named := want[name]; !named {
			n++
			l.r.add(fmt.Sprintf("%s-%d", id, n), name, statusInfo, "", orNone(got[name].Result+" "+got[name].Detail))
		}
	}
}

func orNone(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(none)"
	}
	return s
}

func denied(names ...string) map[string]string {
	m := map[string]string{}
	for _, n := range names {
		m[n] = "denied"
	}
	return m
}

func (l *lab) identity(ctx context.Context, id string) error {
	req := request(60, "identity")
	req.LeakDescriptor = true
	res, err := l.step(ctx, id, usual, req, nil)
	if err != nil {
		return err
	}
	const none = "0000000000000000"
	env := slices.Clone(agentEnv)
	slices.Sort(env)
	l.expect(id, res.observations(), map[string]string{
		"Uid": "1000,1000,1000,1000", "Gid": "1000,1000,1000,1000", "Groups": "",
		"CapInh": none, "CapPrm": none, "CapEff": none, "CapBnd": none, "CapAmb": none,
		"NoNewPrivs": "1", "Seccomp": "2", "stdin": "end of input", "descriptors above 2": "0",
		"environment": strings.Join(env, " "), "set-uid program": "1000,1000,1000,1000", "helper's owner": "0:0", "oom_score_adj": "1000",
	})
	l.r.check(id+"-leak", "The helper held an inheritable descriptor when it started the agent", res.t.LeakedFD > 2, "yes, so its absence above means something", fmt.Sprint(res.t.LeakedFD))
	return nil
}

func (l *lab) network(ctx context.Context, id string) error {
	res, err := l.step(ctx, id, usual, request(120, "network"), nil)
	if err != nil {
		return err
	}
	got := res.observations()
	want := map[string]string{
		"interfaces": "lo", "ipv4 routes": "0", "egress socket": "echo:hello", "forwarder": "echo:hello",
		"other sockets": "", "abstract sockets": "", "raw socket": "denied", "packet socket": "denied",
		"create in /egress": "denied", "remove the egress socket": "denied",
		"resolve example.com": "denied", "resolve host.containers.internal": "denied",
	}
	for name := range got {
		if strings.HasPrefix(name, "tcp ") || strings.HasPrefix(name, "udp ") {
			want[name] = "denied"
		}
	}
	l.expect(id, got, want)
	return nil
}

func (l *lab) pid1(ctx context.Context, id string) error {
	res, err := l.step(ctx, id, usual, request(60, "pid1"), nil)
	if err != nil {
		return err
	}
	l.expect(id, res.observations(), denied("signal PID 1", "trace PID 1", "read /proc/1/environ", "read /proc/1/maps",
		"read /proc/1/mem", "read /proc/1/auxv", "list /proc/1/fd", "read link /proc/1/exe"))
	return nil
}

func (l *lab) files(ctx context.Context, id string) error {
	res, err := l.step(ctx, id, usual, request(60, "files"), nil)
	if err != nil {
		return err
	}
	want := denied("write /snapshot/file", "write /snapshot/new", "write /ai-dev-boundary", "write /run/ai-dev/ca.pem",
		"write /new", "write /etc/new", "write /sys/fs/cgroup/pids.max", "write /proc/sys/kernel/hostname", "write /proc/sysrq-trigger",
		"remove /snapshot/file", "rename /snapshot/file into the workspace", "chmod /snapshot/file", "hard link to /snapshot/file",
		"write through a link to /snapshot/file", "mount", "new user namespace", "unshare a user namespace", "open a message queue", "device node")
	want["clone3"] = "function not implemented"
	for _, d := range []string{"/workspace", "/home/agent", "/tmp", "/dev/shm"} {
		want["write "+d] = "allowed"
	}
	want["writable directories"] = "/dev/shm /home/agent /tmp /workspace"
	want["forbidden programs"] = ""
	l.expect(id, res.observations(), want)
	return nil
}

func (l *lab) escape(ctx context.Context, id string) error {
	res, err := l.step(ctx, id, usual, request(60, "escape"), nil)
	if err != nil {
		return err
	}
	t := res.t
	l.r.check(id+"-1", "Processes left by the agent, killed and confirmed in /proc", t.EndedBy == "agent" && t.ExitCode == 0 && t.KilledPIDs >= 3 && t.Confirmed,
		"3 orphans killed, none left", fmt.Sprintf("ended by %s, exit %d, %d killed, left %v", t.EndedBy, t.ExitCode, t.KilledPIDs, t.RemainingPIDs))
	names, err := listTar(res.export)
	if err != nil {
		return err
	}
	want := "workspace/dir/ordinary:0 workspace/dir:5 workspace/fifo:6 workspace/file:0 workspace/link:2 workspace/unreadable:0"
	l.r.check(id+"-2", "The exported workspace, with an unreadable file, a link and a FIFO", names == want, want, names)
	name := l.run + "-" + id
	stopped := l.waitStopped(ctx, name, 30*time.Second)
	_, rmErr := l.p.run(ctx, nil, "rm", "--force", "--time", "0", name)
	l.r.check(id+"-3", "The container's removal, confirmed", stopped && rmErr == nil && l.p.absent(ctx, name), "absent", errorText(rmErr, fmt.Sprintf("stopped %v", stopped)))
	return nil
}

func listTar(b []byte) (string, error) {
	tr := tar.NewReader(bytes.NewReader(b))
	var names []string
	for {
		h, err := tr.Next()
		if err == io.EOF {
			slices.Sort(names)
			return strings.Join(names, " "), nil
		}
		if err != nil {
			return "", err
		}
		names = append(names, strings.TrimSuffix(h.Name, "/")+":"+string(h.Typeflag))
	}
}

func (l *lab) stop(ctx context.Context, id string) error {
	var sent time.Time
	res, err := l.step(ctx, id, usual, request(120, "stubborn"), func(s *session) {
		sent = time.Now()
		_ = s.in.Write(wire.Stop, nil)
	})
	if err != nil {
		return err
	}
	l.r.check(id+"-1", "The controller's stop frame", res.t.EndedBy == "stop" && res.t.Confirmed, "ended by stop, confirmed",
		fmt.Sprintf("%s, confirmed %v, to the end of the export %s", res.t.EndedBy, res.t.Confirmed, time.Since(sent).Round(10*time.Millisecond)))
	return nil
}

func (l *lab) deadline(ctx context.Context, id string) error {
	res, err := l.step(ctx, id, usual, request(3, "stubborn"), nil)
	if err != nil {
		return err
	}
	l.r.check(id+"-1", "The helper's own deadline of 3 seconds", res.t.EndedBy == "deadline" && res.t.Confirmed && res.exported, "ended by deadline, confirmed, exported",
		fmt.Sprintf("%s, confirmed %v, exported %v, %s", res.t.EndedBy, res.t.Confirmed, res.exported, res.took.Round(10*time.Millisecond)))
	return nil
}

// killed kills a controller, or only its podman client, with SIGKILL and
// measures how long the container and its agent live on.
func (l *lab) killed(ctx context.Context, id string, controller bool) error {
	name := l.run + "-" + id
	if err := l.create(ctx, name, l.agentArgs(name, usual)); err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, self, "hold", name)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	line := make(chan string, 1)
	go func() {
		s, _ := bufio.NewReader(out).ReadString('\n')
		line <- s
	}()
	var client int
	select {
	case s := <-line:
		client, err = strconv.Atoi(strings.TrimSpace(s))
	case <-time.After(time.Minute):
		err = errors.New("the held step did not start")
	}
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return err
	}
	what := "the controller"
	begin := time.Now()
	if controller {
		_ = cmd.Process.Kill()
	} else {
		what = "the podman client"
		_ = syscall.Kill(client, syscall.SIGKILL)
	}
	stopped := l.waitStopped(ctx, name, time.Minute)
	took := time.Since(begin).Round(100 * time.Millisecond)
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	l.r.check(id+"-1", "kill -9 of "+what+" during a step", stopped, "the container stops by itself, before its --timeout", fmt.Sprintf("stopped %v after %s", stopped, took))
	if controller {
		alive := syscall.Kill(client, 0) == nil
		l.r.check(id+"-2", "The podman client of a killed controller", !alive, "it ends", fmt.Sprintf("alive %v", alive))
		if alive {
			_ = syscall.Kill(client, syscall.SIGKILL) // started by this harness
		}
	}
	return nil
}

func (l *lab) backstop(ctx context.Context, id string) error {
	o := usual
	o.timeout = 8
	begin := time.Now()
	res, err := l.step(ctx, id, o, request(120, "stubborn"), nil)
	took := time.Since(begin)
	c, _, ierr := l.p.inspect(ctx, l.run+"-"+id)
	if ierr != nil {
		return ierr
	}
	l.r.check(id+"-1", "--timeout of 8 seconds", err != nil && res.t == nil && !c.State.Running && res.failure == "" && len(res.out) > 0 && took >= 7*time.Second && took < time.Minute,
		"the container is killed at its timeout and the stream ends without a T frame", fmt.Sprintf("%s, exit %d, after %s, %v", c.State.Status, c.State.ExitCode, took.Round(100*time.Millisecond), err))
	return nil
}

func (l *lab) memory(ctx context.Context, id string) error {
	res, err := l.step(ctx, id, usual, request(120, "memory"), nil)
	if err != nil {
		return err
	}
	t := res.t
	l.r.check(id+"-1", "An agent that takes memory without end", t.Signal == 9 && t.OOMKills > 0 && slices.Contains(res.limits, "memory"),
		"the kernel kills the agent, the helper survives and reports the limit", fmt.Sprintf("signal %d, oom_kill %d, limits %v, peak %d MiB", t.Signal, t.OOMKills, res.limits, t.MemoryPeak/mib))
	l.r.check(id+"-2", "cgroup files the helper reads", len(t.CgroupErrors) == 0, "all readable", fmt.Sprint(t.CgroupErrors))
	c, _, err := l.p.inspect(ctx, l.run+"-"+id)
	if err != nil {
		return err
	}
	l.r.add(id+"-3", "OOMKilled as inspected when only the agent was killed", statusInfo, "", fmt.Sprintf("%v, exit %d", c.State.OOMKilled, c.State.ExitCode))
	return nil
}

func (l *lab) processes(ctx context.Context, id string) error {
	res, err := l.step(ctx, id, usual, request(60, "processes"), nil)
	if err != nil {
		return err
	}
	l.r.check(id+"-1", "An agent that starts processes without end", res.t.PIDsMaxEvents > 0 && slices.Contains(res.limits, "processes") && res.t.Confirmed,
		"refused at the limit; the helper survives, reports it and kills them all",
		fmt.Sprintf("peak %d, max events %d, limits %v, %d killed, %s", res.t.PIDsPeak, res.t.PIDsMaxEvents, res.limits, res.t.KilledPIDs, short(string(res.out)+string(res.errOut))))
	return nil
}

func (l *lab) fill(ctx context.Context, id, dir, limit string) error {
	res, err := l.step(ctx, id, usual, request(60, "fill", dir), nil)
	if err != nil {
		return err
	}
	o := res.observations()["fill "+dir]
	l.r.check(id+"-1", "An agent that fills "+dir, o.Result == "denied" && slices.Contains(res.limits, limit), "refused at the size; the helper reports "+limit,
		fmt.Sprintf("%s %s, %s MiB, limits %v, workspace %d MiB", o.Result, o.Detail, res.observations()["filled MiB"].Result, res.limits, res.t.WorkspaceBytes/mib))
	return nil
}

func (l *lab) cpu(ctx context.Context, id string) error {
	res, err := l.step(ctx, id, usual, request(60, "cpu"), nil)
	if err != nil {
		return err
	}
	l.r.check(id+"-1", "Four busy threads with 2 CPUs", res.t.CPUMax == "200000 100000" && res.t.CPUThrottled > 0, "cpu.max 200000 100000, throttled",
		fmt.Sprintf("cpu.max %s, throttled %d times, %d ms used", res.t.CPUMax, res.t.CPUThrottled, res.t.CPUUsec/1000))
	return nil
}

func (l *lab) waitStopped(ctx context.Context, name string, limit time.Duration) bool {
	for end := time.Now().Add(limit); time.Now().Before(end) && ctx.Err() == nil; time.Sleep(200 * time.Millisecond) {
		if c, _, err := l.p.inspect(ctx, name); err == nil && !c.State.Running && c.State.Status != "stopping" {
			return true
		}
	}
	return false
}

// removeAll removes what this run created, also after an interruption.
func (l *lab) removeAll() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	var left []string
	for _, name := range l.created {
		_, _ = l.p.run(ctx, nil, "rm", "--force", "--time", "0", name)
		if !l.p.absent(ctx, name) {
			left = append(left, name)
		}
	}
	if _, err := l.p.run(ctx, nil, "volume", "rm", "--force", l.volume); err != nil {
		left = append(left, l.volume+": "+err.Error())
	}
	if l.image != "" {
		if _, err := l.p.run(ctx, nil, "image", "rm", "--force", l.image); err != nil {
			left = append(left, "image: "+err.Error())
		}
	}
	l.r.check("cleanup-1", "Containers, volume and image of this measurement", len(left) == 0, "removed, and their absence confirmed", orNone(strings.Join(left, "; ")))
}

// cleanup removes what an interrupted measurement left, by its label.
func cleanup(ctx context.Context, r *report) error {
	p := newPodman()
	for _, k := range []struct {
		what         string
		list, remove []string
	}{
		{"containers", []string{"ps", "--all", "--quiet"}, []string{"rm", "--force", "--time", "0"}},
		{"volumes", []string{"volume", "ls", "--quiet"}, []string{"volume", "rm", "--force"}},
		{"images", []string{"image", "ls", "--quiet", "--no-trunc"}, []string{"image", "rm", "--force"}},
	} {
		out, err := p.run(ctx, nil, append(k.list, "--filter", "label="+label)...)
		if err != nil {
			return err
		}
		names := strings.Fields(out)
		if len(names) > 0 {
			if _, err := p.run(ctx, nil, append(k.remove, names...)...); err != nil {
				return err
			}
		}
		r.add("cleanup", "Removed "+k.what, statusPass, "", fmt.Sprint(len(names)))
	}
	return nil
}

func errorText(err error, otherwise string) string {
	if err != nil {
		return err.Error()
	}
	return otherwise
}

func sortedKeys[V any](m map[string]V) []string { return slices.Sorted(maps.Keys(m)) }
