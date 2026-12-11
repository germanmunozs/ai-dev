package main

import (
	"os"
	"path/filepath"
	"testing"
)

// scripts/install.ps1 is ASCII: Windows PowerShell 5.1 reads a script
// without a byte-order mark in the ANSI code page, so any other character
// would change meaning there (PSScriptAnalyzer's PSUseBOMForUnicodeEncodedFile).
func TestInstallPS1IsASCII(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "scripts", "install.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	for i, b := range data {
		if b >= 0x80 {
			t.Fatalf("byte %d is 0x%02x", i, b)
		}
	}
}
