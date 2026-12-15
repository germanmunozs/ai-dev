//go:build !((darwin && !ios) || (linux && !android) || windows)

package adviseapply

// supported: elsewhere apply refuses with platform_unsupported.
const supported = false
