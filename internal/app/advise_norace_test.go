//go:build !race

package app

import "time"

// The report over this repository must finish within 1 s (plan.md
// Performance).
const adviseTimeLimit = time.Second
