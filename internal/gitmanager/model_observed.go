package gitmanager

import (
	"bytes"
	"unicode/utf8"
)

type GitToolIdentity struct {
	InvocationMode            InvocationMode
	InvocationPath            string
	InvocationPathDigest      ContentDigest
	InvocationDevice          string
	InvocationInode           string
	EffectiveExecutablePath   string
	EffectiveExecutableDigest ContentDigest
	Version                   string
	ExecPath                  string
	capabilities              []string
	environmentSelectors      map[string]string
}

type GitToolIdentityInput struct {
	InvocationMode            InvocationMode
	InvocationPath            string
	InvocationPathDigest      ContentDigest
	InvocationDevice          string
	InvocationInode           string
	EffectiveExecutablePath   string
	EffectiveExecutableDigest ContentDigest
	Version                   string
	ExecPath                  string
	Capabilities              []string
	EnvironmentSelectors      map[string]string
}

func NewGitToolIdentity(in GitToolIdentityInput) (GitToolIdentity, error) {
	v := GitToolIdentity{
		InvocationMode:            in.InvocationMode,
		InvocationPath:            in.InvocationPath,
		InvocationPathDigest:      in.InvocationPathDigest,
		InvocationDevice:          in.InvocationDevice,
		InvocationInode:           in.InvocationInode,
		EffectiveExecutablePath:   in.EffectiveExecutablePath,
		EffectiveExecutableDigest: in.EffectiveExecutableDigest,
		Version:                   in.Version,
		ExecPath:                  in.ExecPath,
		capabilities:              cloneSlice(in.Capabilities),
		environmentSelectors:      cloneMap(in.EnvironmentSelectors),
	}
	return v, v.Validate()
}

func (v GitToolIdentity) Validate() error {
	if !v.InvocationMode.Valid() || v.InvocationPath == "" || v.EffectiveExecutablePath == "" || v.Version == "" || v.ExecPath == "" {
		return invalid("Git tool identity fields")
	}
	if len(v.capabilities) == 0 {
		return invalid("Git capabilities")
	}
	return firstError(
		v.InvocationPathDigest.Validate(),
		v.EffectiveExecutableDigest.Validate(),
		ValidateDecimalIdentity(v.InvocationDevice),
		ValidateDecimalIdentity(v.InvocationInode),
		validateLabels("Git capability", v.capabilities),
	)
}

func (v GitToolIdentity) Capabilities() []string { return cloneSlice(v.capabilities) }
func (v GitToolIdentity) EnvironmentSelectors() map[string]string {
	return cloneMap(v.environmentSelectors)
}

// ObservationState distinguishes a successful empty observation from
// absence, non-applicability, lack of observation, and observation failure.
type ObservationState string

const (
	ObservationNotApplicable ObservationState = "not_applicable"
	ObservationNotObserved   ObservationState = "not_observed"
	ObservationObservedEmpty ObservationState = "observed_empty"
	ObservationObserved      ObservationState = "observed"
	ObservationAbsent        ObservationState = "absent"
	ObservationError         ObservationState = "error"
)

func (v ObservationState) Valid() bool {
	switch v {
	case ObservationNotApplicable, ObservationNotObserved, ObservationObservedEmpty,
		ObservationObserved, ObservationAbsent, ObservationError:
		return true
	default:
		return false
	}
}

// unreliable reports the states that planning cannot rely on and that must
// therefore be explained by a warning or incompatibility.
func (v ObservationState) unreliable() bool {
	return v == ObservationNotObserved || v == ObservationError
}

// validateObservedGroup enforces that a collection and its companion state
// agree: only an observed group carries entries.
func validateObservedGroup(name string, state ObservationState, entries int) error {
	if !state.Valid() || (state == ObservationObserved) != (entries > 0) {
		return invalid(name + " observation state")
	}
	return nil
}

// validateReversible checks one exact-bytes value: the display member is
// present exactly when the bytes are valid UTF-8 and then equals them.
func validateReversible(name, encoded, display string) ([]byte, error) {
	raw, err := DecodeReversiblePath(encoded)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, invalid(name)
	}
	if utf8.Valid(raw) {
		if display != string(raw) {
			return nil, invalid(name + " display")
		}
	} else if display != "" {
		return nil, invalid("non-UTF-8 " + name + " display")
	}
	return raw, nil
}

// ObservedPath preserves exact path bytes. The display value is present
// exactly when the bytes are valid UTF-8 and then equals them unnormalized.
type ObservedPath struct {
	ReversiblePathBytesBase64URL string
	DisplayPathUTF8              string
}

func NewObservedPath(path []byte) ObservedPath {
	v := ObservedPath{ReversiblePathBytesBase64URL: EncodeReversiblePath(path)}
	if utf8.Valid(path) {
		v.DisplayPathUTF8 = string(path)
	}
	return v
}

// IsZero reports whether v is the unset path used for optional members.
func (v ObservedPath) IsZero() bool { return v == ObservedPath{} }

func (v ObservedPath) Validate() error {
	raw, err := validateReversible("observed path", v.ReversiblePathBytesBase64URL, v.DisplayPathUTF8)
	if err != nil {
		return err
	}
	return CheckPathBytes(raw)
}

// Bytes returns the exact path bytes; it is meaningful only for a valid value.
func (v ObservedPath) Bytes() []byte {
	raw, _ := DecodeReversiblePath(v.ReversiblePathBytesBase64URL)
	return raw
}

func validateOptionalPath(v ObservedPath) error {
	if v.IsZero() {
		return nil
	}
	return v.Validate()
}

// ObservedRef preserves the exact bytes of a full reference name below
// refs/. It has the same encoding as ObservedPath but is a distinct type.
type ObservedRef struct {
	ReversibleBytesBase64URL string
	DisplayUTF8              string
}

func NewObservedRef(name []byte) ObservedRef {
	v := ObservedRef{ReversibleBytesBase64URL: EncodeReversiblePath(name)}
	if utf8.Valid(name) {
		v.DisplayUTF8 = string(name)
	}
	return v
}

func (v ObservedRef) IsZero() bool { return v == ObservedRef{} }

func (v ObservedRef) Validate() error {
	raw, err := validateReversible("observed ref", v.ReversibleBytesBase64URL, v.DisplayUTF8)
	if err != nil {
		return err
	}
	if !bytes.HasPrefix(raw, []byte("refs/")) || len(raw) == len("refs/") || bytes.IndexByte(raw, 0) >= 0 {
		return invalid("observed ref name")
	}
	return nil
}

func (v ObservedRef) Bytes() []byte {
	raw, _ := DecodeReversiblePath(v.ReversibleBytesBase64URL)
	return raw
}
