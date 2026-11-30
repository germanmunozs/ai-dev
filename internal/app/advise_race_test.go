//go:build race

package app

import "time"

// The race detector slows the report several times (plan.md Performance).
const adviseTimeLimit = 3 * time.Second
