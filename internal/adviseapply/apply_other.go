//go:build !((darwin && !ios) || (linux && !android))

package adviseapply

// supported: elsewhere apply refuses with platform_unsupported.
const supported = false
