//go:build (darwin && !ios) || (linux && !android)

package adviseapply

// supported: apply runs on the platforms whose link, rename and directory
// sync semantics research R-09 relies on.
const supported = true
