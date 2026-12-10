// Command fakeagent stands in for coding agents, tools and Neovim in tests
// on every platform (Feature 020, research R-20). The mode comes from
// AI_DEV_FAKE_MODE, else from the executable's name ("nvim"), else from
// the first argument. With AI_DEV_FAKE_MARKER set, it first creates that
// file, whatever the mode:
//
//	exit <code> [args…]         print cwd= and arg= lines, "fixture-stderr" on stderr, exit code
//	stdin                       read one line and print stdin=<line>
//	stream <release> <pid> [c]  print markers, publish its pid, wait for <release>, exit c (130 on interrupt);
//	                            AI_DEV_FAKE_RELEASE and AI_DEV_FAKE_PID replace the arguments when set,
//	                            for a fake agent whose arguments are the ones ai-dev passes
//	spawn <release> <pid>       start a "stream" child first (pid in <pid>.child), then behave as stream;
//	                            the same variables replace the arguments;
//	                            with AI_DEV_FAKE_IGNORE_INTERRUPT=1, both ignore interrupts
//	detach <pid>                start a "stream" child that never ends (pid in <pid>.child) and exit 0
//	record                      write its arguments as JSON to $AI_DEV_FAKE_RECORD
//	log                         append [its name, its arguments…] as one JSON line to $AI_DEV_FAKE_LOG
//	env                         print its environment, one entry per line
//	nvim                        print "NVIM $AI_DEV_FAKE_NVIM_VERSION" as nvim --version does
//	tool                        a fake tool: as git, create $AI_DEV_TEST_MARKER and print "true"; otherwise nothing
//	echo                        print "FAKE:<its name>" and one "ARG:<argument>" line each; exit $FAKE_EXIT
//	print <text> [fail]         print text without a newline; exit 7 with "fail"
//	marker                      create $AI_DEV_MARKER_DIR/<its name>.ran
//	calls                       append CALL, each argument and END, each followed by a NUL byte, to
//	                            $FAKE_AGENT_LOG; as sh, create $AI_DEV_SH_MARKER and exit 99 instead
//
// Installed as calc, it only creates $AI_DEV_FAKE_SENTINEL. With
// $AI_DEV_FAKE_SH set and a script <itself without .exe>.sh beside it
// (fakeagent.InstallScript), it runs that script with $AI_DEV_FAKE_SH and
// its arguments, whatever the mode, as one process tree that ends with it.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/germanmunozs/ai-dev/internal/system"
)

func main() {
	if marker := os.Getenv("AI_DEV_FAKE_MARKER"); marker != "" {
		_ = os.WriteFile(marker, nil, 0o600) // proves the program ran
	}
	if script := besideScript(); script != "" {
		runScript(script, os.Args[1:])
	}
	mode, args := os.Getenv("AI_DEV_FAKE_MODE"), os.Args[1:]
	switch strings.TrimSuffix(strings.ToLower(filepath.Base(os.Args[0])), ".exe") {
	case "nvim":
		if mode == "" {
			mode = "nvim"
		}
	case "calc":
		// A sentinel: installed as calc, it proves a command injected
		// through cmd.exe ran.
		_ = os.WriteFile(os.Getenv("AI_DEV_FAKE_SENTINEL"), nil, 0o600)
		return
	}
	if mode == "" && len(args) > 0 {
		mode, args = args[0], args[1:]
	}
	switch mode {
	case "exit":
		exitMode(args)
	case "stdin":
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		fmt.Printf("stdin=%s\n", strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"))
	case "stream":
		stream(args)
	case "spawn":
		spawn(args)
	case "detach":
		detach(args)
	case "record":
		data, _ := json.Marshal(args)
		if err := os.WriteFile(os.Getenv("AI_DEV_FAKE_RECORD"), data, 0o600); err != nil {
			fail(err)
		}
	case "log":
		name := strings.TrimSuffix(strings.ToLower(filepath.Base(os.Args[0])), ".exe")
		data, _ := json.Marshal(append([]string{name}, args...))
		file, err := os.OpenFile(os.Getenv("AI_DEV_FAKE_LOG"), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
		if err != nil {
			fail(err)
		}
		_, err = file.Write(append(data, '\n'))
		file.Close()
		if err != nil {
			fail(err)
		}
	case "env":
		for _, entry := range os.Environ() {
			fmt.Println(entry)
		}
	case "nvim":
		fmt.Printf("NVIM %s\nBuild type: Release\n", os.Getenv("AI_DEV_FAKE_NVIM_VERSION"))
	case "tool":
		if name() == "git" {
			if marker := os.Getenv("AI_DEV_TEST_MARKER"); marker != "" {
				_ = os.WriteFile(marker, []byte("marker"), 0o600)
			}
			fmt.Println("true")
		}
	case "echo":
		fmt.Println("FAKE:" + name())
		for _, a := range args {
			fmt.Println("ARG:" + a)
		}
		code, _ := strconv.Atoi(os.Getenv("FAKE_EXIT"))
		os.Exit(code)
	case "calls":
		if name() == "sh" {
			_ = os.WriteFile(os.Getenv("AI_DEV_SH_MARKER"), nil, 0o600)
			os.Exit(99)
		}
		record := "CALL\x00" + strings.Join(append(args, "END"), "\x00") + "\x00"
		file, err := os.OpenFile(os.Getenv("FAKE_AGENT_LOG"), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
		if err != nil {
			fail(err)
		}
		_, err = file.WriteString(record) // one write, so concurrent calls append whole records
		file.Close()
		if err != nil {
			fail(err)
		}
	case "marker":
		_ = os.WriteFile(filepath.Join(os.Getenv("AI_DEV_MARKER_DIR"), name()+".ran"), nil, 0o600)
	case "print":
		if len(args) > 0 {
			fmt.Print(args[0])
		}
		if len(args) > 1 && args[1] == "fail" {
			os.Exit(7)
		}
	default:
		fail(fmt.Errorf("unknown mode %q", mode))
	}
}

func exitMode(args []string) {
	if len(args) == 0 {
		fail(fmt.Errorf("exit: missing code"))
	}
	code, err := strconv.Atoi(args[0])
	if err != nil {
		fail(err)
	}
	cwd, _ := os.Getwd()
	fmt.Printf("cwd=%s\n", cwd)
	for _, a := range args[1:] {
		fmt.Printf("arg=%s\n", a)
	}
	fmt.Fprintln(os.Stderr, "fixture-stderr")
	os.Exit(code)
}

// stream prints both markers, then publishes its pid atomically: tests
// interrupt the process as soon as the pid file appears.
func stream(args []string) {
	if release, pid := os.Getenv("AI_DEV_FAKE_RELEASE"), os.Getenv("AI_DEV_FAKE_PID"); release != "" && pid != "" {
		args = []string{release, pid}
	}
	if len(args) < 2 {
		fail(fmt.Errorf("stream: want <release> <pid> [code]"))
	}
	code := 0
	if len(args) > 2 {
		code, _ = strconv.Atoi(args[2])
	}
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, os.Interrupt, syscall.SIGTERM)
	if os.Getenv("AI_DEV_FAKE_IGNORE_INTERRUPT") == "1" {
		// Handled and dropped: on Windows, signal.Ignore leaves CTRL_BREAK
		// to the default handler, which ends the process.
		ignored := interrupted
		interrupted = make(chan os.Signal)
		go func() {
			for range ignored {
			}
		}()
	}
	fmt.Println("stdout-before-exit")
	fmt.Fprintln(os.Stderr, "stderr-before-exit")
	publish(args[1], strconv.Itoa(os.Getpid()))
	for {
		select {
		case <-interrupted:
			os.Exit(130)
		case <-time.After(10 * time.Millisecond):
		}
		if _, err := os.Stat(args[0]); err == nil {
			os.Exit(code)
		}
	}
}

// spawn starts a child that would outlive an interrupted parent, so tests
// can prove the whole tree is stopped.
func spawn(args []string) {
	if release, pid := os.Getenv("AI_DEV_FAKE_RELEASE"), os.Getenv("AI_DEV_FAKE_PID"); release != "" && pid != "" {
		args = []string{release, pid}
	}
	if len(args) < 2 {
		fail(fmt.Errorf("spawn: want <release> <pid>"))
	}
	child := exec.Command(os.Args[0], "stream", args[0], args[1]+".child")
	child.Env = append(os.Environ(), "AI_DEV_FAKE_MODE=", "AI_DEV_FAKE_RELEASE=", "AI_DEV_FAKE_PID=")
	if err := child.Start(); err != nil {
		fail(err)
	}
	for {
		if _, err := os.Stat(args[1] + ".child"); err == nil {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	stream(args[:2])
}

// detach leaves a running child behind, as a tool starting a server does.
func detach(args []string) {
	if len(args) < 1 {
		fail(fmt.Errorf("detach: want <pid>"))
	}
	child := exec.Command(os.Args[0], "stream", args[0]+".never", args[0]+".child")
	child.Env = append(os.Environ(), "AI_DEV_FAKE_MODE=", "AI_DEV_FAKE_RELEASE=", "AI_DEV_FAKE_PID=")
	if err := child.Start(); err != nil {
		fail(err)
	}
	for {
		if _, err := os.Stat(args[0] + ".child"); err == nil {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// besideScript returns the script fakeagent.InstallScript put beside this
// executable, when $AI_DEV_FAKE_SH says how to run it; otherwise "".
func besideScript() string {
	if os.Getenv("AI_DEV_FAKE_SH") == "" {
		return ""
	}
	self, err := os.Executable()
	if err != nil {
		return ""
	}
	script := strings.TrimSuffix(self, filepath.Ext(self)) + ".sh"
	if _, err := os.Stat(script); err != nil {
		return ""
	}
	return script
}

// runScript runs script with Git for Windows' sh and exits with its code.
// The arguments reach sh as they are, never through cmd.exe; MSYS=noglob
// keeps sh from expanding them, and winsymlinks makes ln -s create a real
// link. ProcessGroup puts sh and its children in a Job Object that is
// killed when this process ends, so a stopped fake leaves no script
// running.
func runScript(script string, args []string) {
	sh := os.Getenv("AI_DEV_FAKE_SH")
	handle, err := system.OSLauncher{}.Launch(context.Background(), system.Spec{
		Name:         sh,
		Args:         append([]string{script}, args...),
		Stdin:        os.Stdin,
		Stdout:       os.Stdout,
		Stderr:       os.Stderr,
		Env:          []string{"MSYS=noglob winsymlinks:nativestrict", "PATH=" + filepath.Dir(sh) + string(os.PathListSeparator) + os.Getenv("PATH")},
		ProcessGroup: true,
	})
	if err != nil {
		fail(err)
	}
	status, err := handle.Wait()
	if err != nil && !status.Exited {
		fail(err)
	}
	os.Exit(status.ExitCode)
}

// name is the executable's name without ".exe".
func name() string {
	return strings.TrimSuffix(strings.ToLower(filepath.Base(os.Args[0])), ".exe")
}

func publish(path, content string) {
	if err := os.WriteFile(path+".tmp", []byte(content+"\n"), 0o600); err != nil {
		fail(err)
	}
	if err := os.Rename(path+".tmp", path); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "fakeagent:", err)
	os.Exit(2)
}
