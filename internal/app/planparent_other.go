//go:build !windows

package app

import "github.com/germanmunozs/ai-dev/internal/gitmanager"

// planOutputParentCheck is Git Management's production-filesystem check.
func planOutputParentCheck(observe func(string) (gitmanager.FilesystemObservation, error)) func(string) error {
	return gitmanager.ProductionParentCheck(observe)
}

// planOutputNameCheck: the name rules apply on Windows only.
func planOutputNameCheck(string) error { return nil }
