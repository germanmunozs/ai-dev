// Package instruction validates and resolves the supported instruction sources.
package instruction

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
)

var (
	ErrInstructionRequired  = errors.New("instruction required")
	ErrAmbiguousInstruction = errors.New("ambiguous instruction source")
	ErrInterrupted          = errors.New("instruction read interrupted")
)

// Resolve returns the instruction from exactly one meaningful source. It uses
// trimming only for validation and otherwise preserves the selected input.
// Non-interactive stdin is read through end-of-input, which a pipe that is
// never closed does not reach; a cancelled ctx ends the wait with
// ErrInterrupted (002 FR-025).
func Resolve(ctx context.Context, arg string, hasArg bool, stdin io.Reader, stdinIsInteractive bool) (string, error) {
	argPresent := hasArg && strings.TrimSpace(arg) != ""

	if stdinIsInteractive {
		if argPresent {
			return arg, nil
		}
		return "", ErrInstructionRequired
	}

	stdinBytes, err := readAll(ctx, stdin)
	if err != nil {
		return "", fmt.Errorf("read instruction from stdin: %w", err)
	}
	stdinInstruction := string(stdinBytes)
	stdinPresent := strings.TrimSpace(stdinInstruction) != ""

	if argPresent && stdinPresent {
		return "", ErrAmbiguousInstruction
	}
	if argPresent {
		return arg, nil
	}
	if stdinPresent {
		return stdinInstruction, nil
	}
	return "", ErrInstructionRequired
}

// readAll is io.ReadAll that returns ErrInterrupted once ctx is done. A read
// blocked in the kernel cannot be withdrawn, so on cancellation the reading
// goroutine is left behind; the process is about to exit.
func readAll(ctx context.Context, r io.Reader) ([]byte, error) {
	type result struct {
		data []byte
		err  error
	}
	done := make(chan result, 1)
	go func() {
		data, err := io.ReadAll(r)
		done <- result{data, err}
	}()
	select {
	case res := <-done:
		return res.data, res.err
	case <-ctx.Done():
		return nil, ErrInterrupted
	}
}
