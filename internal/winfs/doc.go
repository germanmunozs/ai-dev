// Package winfs holds the Windows file-system primitives that several
// packages share (Feature 020, research R-02): owner-only directories,
// volume checks, name and reparse-point rules, and replacement that
// tolerates files other programs hold open. It is empty on other platforms.
package winfs
