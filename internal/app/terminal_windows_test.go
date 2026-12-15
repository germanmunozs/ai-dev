package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// F020-FR-011, research R-12.
func TestIsTerminalWindows(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	file, err := os.Create(filepath.Join(t.TempDir(), "f"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	for name, f := range map[string]*os.File{"pipe": reader, "file": file, "NUL": null} {
		if isTerminal(f) {
			t.Errorf("%s is a terminal", name)
		}
	}
	if isTerminal(strings.NewReader("")) {
		t.Error("a strings.Reader is a terminal")
	}

	// The process's console input is one; a process started without a
	// console gets one first.
	conin, err := os.OpenFile("CONIN$", os.O_RDWR, 0)
	if err != nil {
		kernel32 := windows.NewLazySystemDLL("kernel32.dll")
		if r, _, err := kernel32.NewProc("AllocConsole").Call(); r == 0 {
			t.Fatalf("AllocConsole: %v", err)
		}
		defer kernel32.NewProc("FreeConsole").Call()
		if conin, err = os.OpenFile("CONIN$", os.O_RDWR, 0); err != nil {
			t.Fatal(err)
		}
	}
	defer conin.Close()
	if !isTerminal(conin) {
		t.Error("CONIN$ is not a terminal")
	}
}
