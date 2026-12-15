package winfs

// Error is a refusal with a reason code the caller maps to its own outcome.
type Error struct {
	Code string // too_open, foreign_owner, filesystem_unsupported, invalid_name, reparse_point
	Path string
	Err  error
}

func (e *Error) Error() string {
	msg := e.Code + ": " + e.Path
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return msg
}

// Reason is the error's reason code.
func (e *Error) Reason() string { return e.Code }

func (e *Error) Unwrap() error { return e.Err }
