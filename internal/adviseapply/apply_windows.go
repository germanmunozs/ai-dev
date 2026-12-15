package adviseapply

// supported: on Windows (Feature 020, F020-FR-016) a created file is linked
// into place with a hard link, which NTFS has and which fails if the target
// appeared; an addition is renamed over the target with MoveFileEx; and a
// link or junction in a path is refused by inspect. A directory cannot be
// synced there, which syncDir already tolerates.
const supported = true
