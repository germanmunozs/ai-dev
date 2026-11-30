//go:build (darwin && !ios) || (linux && !android)

package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/stack"
)

// TestNewWizardInPTY drives the real binary in a terminal through Java 25,
// Spring Boot 4.2.0 and Gradle (SC-001, US1 Independent Test): the fake
// spring receives exactly the catalog's arguments, and nothing exists
// before the digest is typed. Only the fake generators are on PATH.
func TestNewWizardInPTY(t *testing.T) {
	bin := buildSetupBinary(t)
	fakes, log := newFakes(t)
	target := filepath.Join(physicalDir(t), "shop")
	digest := digestOf(t, stack.Request{Target: target, Choice: stack.Choice{
		Language: "java", LanguageVersion: "25", Framework: "spring-boot", FrameworkVersion: "4.2.0", Build: "gradle",
	}})

	master, slave := openPTY(t)
	cmd := exec.Command(bin, "new", "--project-dir", target)
	cmd.Env = []string{"HOME=" + t.TempDir(), "TERM=xterm", "PATH=" + fakes + ":/usr/bin:/bin", "AI_DEV_FAKE_LOG=" + log}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	slave.Close()
	s := &setupTerminal{t: t, cmd: cmd, master: master}
	go func() {
		buffer := make([]byte, 4096)
		for {
			n, err := master.Read(buffer)
			s.mu.Lock()
			s.output.Write(buffer[:n])
			s.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		master.Close()
	})

	for _, step := range [][2]string{
		{"Language:", "java"}, {"Language version:", "25"}, {"Framework:", "spring-boot"}, {"Framework version:", ""},
		{"Build tool:", "gradle"}, {"Project name [shop]", ""}, {"Project group [com.example]", ""},
		{"Project artifact [shop]", ""}, {"Project package [com.example.shop]", ""}, {"Dependencies:", ""},
		{"Harness components:", "none"},
	} {
		s.waitFor(step[0])
		s.send(step[1] + "\n")
	}
	s.waitFor("Type the plan digest to create the project:")
	if _, err := os.Lstat(target); err == nil {
		t.Fatal("the target exists before the digest was typed")
	}
	if calls, _ := os.ReadFile(log); strings.Contains(string(calls), "spring") {
		t.Fatalf("spring ran before the digest:\n%s", calls)
	}
	s.send(digest + "\n")
	s.waitFor("Created")
	if code := s.exitCode(); code != 0 {
		t.Fatalf("exit %d\n%s", code, s.output.String())
	}
	calls, _ := os.ReadFile(log)
	want := "spring [init] [--boot-version=4.2.0] [--java-version=25] [--language=java] [--type=gradle-project-kotlin]" +
		" [--group-id=com.example] [--artifact-id=shop] [--name=shop] [--package-name=com.example.shop] [--extract] [project]\n"
	if !strings.Contains(string(calls), want) {
		t.Errorf("calls:\n%s", calls)
	}
	var got []string
	filepath.WalkDir(target, func(p string, d os.DirEntry, err error) error {
		rel, _ := filepath.Rel(target, p)
		got = append(got, rel)
		return nil
	})
	wantTree := []string{".", "build.gradle.kts", "src", "src/main", "src/main/java", "src/main/java/App.java", "src/test", "src/test/java", "src/test/java/AppTests.java"}
	if strings.Join(got, " ") != strings.Join(wantTree, " ") {
		t.Errorf("target tree %v", got)
	}
}
