//go:build !windows

package main

import "os/exec"

// prepareScript: scripts run this way on Windows only.
func prepareScript(*exec.Cmd) func() { return func() {} }
