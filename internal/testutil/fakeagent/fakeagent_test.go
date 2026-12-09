package fakeagent

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestModes(t *testing.T) {
	bin := Build(t)
	out, err := exec.Command(bin, "exit", "0", "a b", "$HOME").Output()
	if err != nil || !strings.Contains(string(out), "arg=a b\n") || !strings.Contains(string(out), "arg=$HOME\n") {
		t.Errorf("exit: %q, %v", out, err)
	}
	if err := exec.Command(bin, "exit", "7").Run(); err == nil {
		t.Error("exit 7 succeeded")
	}

	record := filepath.Join(t.TempDir(), "record.json")
	cmd := exec.Command(bin, "x & y", `"q"`, "%PATH%")
	cmd.Env = append(os.Environ(), "AI_DEV_FAKE_MODE=record", "AI_DEV_FAKE_RECORD="+record)
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	var got []string
	data, _ := os.ReadFile(record)
	if err := json.Unmarshal(data, &got); err != nil || strings.Join(got, "|") != `x & y|"q"|%PATH%` {
		t.Errorf("record: %q, %v", got, err)
	}

	nvim := Install(t, t.TempDir(), "nvim")
	cmd = exec.Command(nvim, "--version")
	cmd.Env = append(os.Environ(), "AI_DEV_FAKE_NVIM_VERSION=v0.11.7")
	if out, err := cmd.Output(); err != nil || !strings.HasPrefix(string(out), "NVIM v0.11.7\n") {
		t.Errorf("nvim: %q, %v", out, err)
	}
}
