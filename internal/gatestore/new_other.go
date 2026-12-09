//go:build !((darwin && !ios) || (linux && !android) || windows)

package gatestore

import "github.com/germanmunozs/ai-dev/internal/gate"

func newPlatformStore(string) gate.Store { return unsupportedStore{} }
