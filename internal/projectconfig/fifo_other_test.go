//go:build !unix

package projectconfig

import "errors"

func mkfifo(string) error { return errors.New("FIFOs are a Unix file type") }
