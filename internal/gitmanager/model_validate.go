package gitmanager

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// pathKindLess orders entries by raw path bytes, then kind.
func pathKindLess(aPath ObservedPath, aKind string, bPath ObservedPath, bKind string) bool {
	if c := bytes.Compare(aPath.Bytes(), bPath.Bytes()); c != 0 {
		return c < 0
	}
	return aKind < bKind
}

func validateOpaque(name, value string) error {
	if value == "" || strings.TrimSpace(value) != value || !utf8.ValidString(value) {
		return invalid(name)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return invalid(name)
		}
	}
	return nil
}

// validateLabels applies validateOpaque to every element of a list.
func validateLabels(name string, values []string) error {
	for _, value := range values {
		if err := validateOpaque(name, value); err != nil {
			return err
		}
	}
	return nil
}

func validateEach[T interface{ Validate() error }](values []T) error {
	for _, value := range values {
		if err := value.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func containsValue[T comparable](values []T, want T) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func validateSHA256(name, value string) error {
	if len(value) != len("sha256:")+64 || !strings.HasPrefix(value, "sha256:") || !lowerHex(value[len("sha256:"):]) {
		return invalid(name)
	}
	return nil
}

func validateOID(name, value string) error {
	if (len(value) != 40 && len(value) != 64) || !lowerHex(value) {
		return invalid(name)
	}
	return nil
}

func validateOIDFor(name, value string, format ObjectFormat) error {
	want := 40
	if format == ObjectFormatSHA256 {
		want = 64
	}
	if !format.Valid() || len(value) != want {
		return invalid(name + " object format")
	}
	return validateOID(name, value)
}

func validateUUIDv4(name, value string) error {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' || value[14] != '4' || (value[19] != '8' && value[19] != '9' && value[19] != 'a' && value[19] != 'b') {
		return invalid(name)
	}
	for i, c := range value {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			continue
		}
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return invalid(name)
		}
	}
	return nil
}

func lowerHex(value string) bool {
	if value == "" {
		return false
	}
	for _, c := range value {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func invalid(field string) error { return fmt.Errorf("%w: %s", errInvalidModel, field) }

func cloneSlice[T any](value []T) []T { return append([]T(nil), value...) }

func cloneMap(value map[string]string) map[string]string {
	if value == nil {
		return nil
	}
	result := make(map[string]string, len(value))
	for key, item := range value {
		result[key] = item
	}
	return result
}
