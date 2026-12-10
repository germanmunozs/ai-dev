package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/germanmunozs/ai-dev/internal/testutil/exe"
)

// The Windows counterpart of the PTY tests (Feature 020, research R-12,
// T061–T063): ai-dev runs attached to a pseudo-console (ConPTY), and the
// tests read the screen it draws. ConPTY re-renders the output, so they
// assert on a screen model, not on the bytes ai-dev wrote.

// buildBinary builds ai-dev once per test.
func buildBinary(t *testing.T) string {
	t.Helper()
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), exe.Name("ai-dev"))
	build := exec.Command("go", "build", "-o", bin, "./cmd/ai-dev")
	build.Dir = repoRoot
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build ai-dev: %v\n%s", err, output)
	}
	return bin
}

// conpty is one process on a pseudo-console.
type conpty struct {
	t       *testing.T
	console windows.Handle
	input   *os.File // what the process reads, as typed keys
	output  *os.File // what the console draws
	process windows.Handle
	mu      sync.Mutex
	screen  *vtScreen
	drained chan struct{}
	exited  chan struct{}
	code    uint32
	closed  bool
}

// startConPTY starts argv in dir on a cols×rows pseudo-console, with the
// test's environment.
func startConPTY(t *testing.T, cols, rows int, dir string, argv ...string) *conpty {
	t.Helper()
	var inRead, inWrite, outRead, outWrite windows.Handle
	if err := windows.CreatePipe(&inRead, &inWrite, nil, 0); err != nil {
		t.Fatal(err)
	}
	if err := windows.CreatePipe(&outRead, &outWrite, nil, 0); err != nil {
		t.Fatal(err)
	}
	var console windows.Handle
	if err := windows.CreatePseudoConsole(windows.Coord{X: int16(cols), Y: int16(rows)}, inRead, outWrite, 0, &console); err != nil {
		t.Fatalf("CreatePseudoConsole: %v", err)
	}
	// The pseudo-console holds its own copies.
	windows.CloseHandle(inRead)
	windows.CloseHandle(outWrite)

	attributes, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		t.Fatal(err)
	}
	defer attributes.Delete()
	// The attribute's value is the console handle itself.
	if err := attributes.Update(windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, *(*unsafe.Pointer)(unsafe.Pointer(&console)), unsafe.Sizeof(console)); err != nil {
		t.Fatal(err)
	}
	startup := windows.StartupInfoEx{ProcThreadAttributeList: attributes.List()}
	startup.Cb = uint32(unsafe.Sizeof(startup))
	// Null standard handles: without STARTF_USESTDHANDLES the child would
	// inherit go test's redirected ones instead of the pseudo-console's.
	startup.Flags = windows.STARTF_USESTDHANDLES
	commandLine, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(argv))
	if err != nil {
		t.Fatal(err)
	}
	workdir, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		t.Fatal(err)
	}
	var info windows.ProcessInformation
	if err := windows.CreateProcess(nil, commandLine, nil, nil, false, windows.EXTENDED_STARTUPINFO_PRESENT, nil, workdir, &startup.StartupInfo, &info); err != nil {
		t.Fatalf("CreateProcess %v: %v", argv, err)
	}
	windows.CloseHandle(info.Thread)

	c := &conpty{t: t, console: console, input: os.NewFile(uintptr(inWrite), "conin"), output: os.NewFile(uintptr(outRead), "conout"),
		process: info.Process, screen: newVTScreen(cols, rows), drained: make(chan struct{}), exited: make(chan struct{})}
	go func() {
		defer close(c.drained)
		buffer := make([]byte, 8192)
		for {
			n, err := c.output.Read(buffer)
			c.mu.Lock()
			c.screen.write(buffer[:n])
			c.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	go func() {
		defer close(c.exited)
		windows.WaitForSingleObject(c.process, windows.INFINITE)
		windows.GetExitCodeProcess(c.process, &c.code)
	}()
	t.Cleanup(func() {
		select {
		case <-c.exited:
		default:
			windows.TerminateProcess(c.process, 1)
			<-c.exited
		}
		c.close()
		windows.CloseHandle(c.process)
	})
	return c
}

// close closes the pseudo-console, as closing the console window does, and
// waits for its output to drain.
func (c *conpty) close() {
	if c.closed {
		return
	}
	c.closed = true
	c.input.Close()
	done := make(chan struct{})
	go func() {
		windows.ClosePseudoConsole(c.console)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		c.t.Error("ClosePseudoConsole did not return")
	}
	c.output.Close()
	<-c.drained
}

func (c *conpty) text() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.screen.text()
}

// waitFor waits until the screen shows want.
func (c *conpty) waitFor(want string) {
	c.t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(c.text(), want) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	c.t.Fatalf("the screen never showed %q:\n%s", want, c.text())
}

// send types text, one burst at a time, as a person does.
func (c *conpty) send(text string) {
	c.t.Helper()
	if _, err := c.input.WriteString(text); err != nil {
		c.t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
}

func (c *conpty) resize(cols, rows int) {
	c.t.Helper()
	if err := windows.ResizePseudoConsole(c.console, windows.Coord{X: int16(cols), Y: int16(rows)}); err != nil {
		c.t.Fatal(err)
	}
	c.mu.Lock()
	c.screen.resize(cols, rows)
	c.mu.Unlock()
}

// wait waits for the process to exit and returns its exit code.
func (c *conpty) wait() int {
	c.t.Helper()
	select {
	case <-c.exited:
		return int(c.code)
	case <-time.After(30 * time.Second):
		c.t.Fatalf("the process did not exit; screen:\n%s", c.text())
		return -1
	}
}
