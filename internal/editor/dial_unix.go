//go:build !windows

package editor

import (
	"net"
	"time"
)

// dialEndpoint connects to the Unix socket CheckEndpoint accepted.
func dialEndpoint(endpoint string, timeout time.Duration) (stream, error) {
	return net.DialTimeout("unix", endpoint, timeout)
}
