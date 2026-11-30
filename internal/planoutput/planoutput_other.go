//go:build !((darwin && !ios) || (linux && !android))

package planoutput

// Write fails closed on unsupported platforms.
func Write(Request, []byte) (string, *Rejection) {
	return "", reject(ReasonPlatformUnsupported, "platform", "plan output requires macOS or Linux")
}
