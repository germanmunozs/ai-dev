package update

// Reason is the code of a refused or failed update (research R-12).
type Reason string

const (
	NotARelease         Reason = "not_a_release"
	PlatformUnsupported Reason = "platform_unsupported"
	NotWritable         Reason = "not_writable"
	ReleaseUnknown      Reason = "release_unknown"
	NetworkFailed       Reason = "network_failed"
	DownloadFailed      Reason = "download_failed"
	ChecksumMissing     Reason = "checksum_missing"
	ChecksumMismatch    Reason = "checksum_mismatch"
	AttestationFailed   Reason = "attestation_failed"
	ArchiveInvalid      Reason = "archive_invalid"
	VersionMismatch     Reason = "version_mismatch"
	ReplaceFailed       Reason = "replace_failed"
	Interrupted         Reason = "interrupted"
)

// Error is a refusal or failure with its reason and a one-line detail. The
// detail never repeats a response body.
type Error struct {
	Reason Reason
	Detail string
}

func (e *Error) Error() string { return string(e.Reason) + ": " + e.Detail }

// Refused reports whether the reason is a refusal, decided before any
// change, rather than a failure.
func (e *Error) Refused() bool {
	switch e.Reason {
	case NotARelease, PlatformUnsupported, NotWritable:
		return true
	}
	return false
}

// Clean keeps an error text that may quote a response to printable ASCII
// and at most 200 bytes, so nothing from the network reaches a terminal as
// an instruction (F019-FR-019).
func Clean(s string) string {
	out := make([]byte, 0, min(len(s), 200))
	for i := 0; i < len(s) && len(out) < 200; i++ {
		if c := s[i]; c >= 0x20 && c <= 0x7e {
			out = append(out, c)
		}
	}
	return string(out)
}
