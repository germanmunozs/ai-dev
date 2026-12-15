//go:build !((darwin && !ios) || (linux && !android) || windows)

package planoutput

// Write fails closed on unsupported platforms.
func Write(Request, []byte) (string, *Rejection) {
	return "", reject(ReasonPlatformUnsupported, "platform", "plan output requires macOS, Linux or Windows")
}
