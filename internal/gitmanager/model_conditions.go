package gitmanager

import (
	"strings"
	"unicode/utf8"
)

type ConditionKind string

const (
	ConditionRepositoryAbsent ConditionKind = "repository_absent"
	ConditionRepositoryKind   ConditionKind = "repository_kind"
	ConditionHeadState        ConditionKind = "head_state"
	ConditionHeadSymbolicRef  ConditionKind = "head_symbolic_ref"
	ConditionRefAbsent        ConditionKind = "ref_absent"
	ConditionRefTarget        ConditionKind = "ref_target"
	ConditionReflogAbsent     ConditionKind = "reflog_absent"
	ConditionObjectType       ConditionKind = "object_type"
	ConditionPathAbsent       ConditionKind = "path_absent"
	ConditionPathIdentity     ConditionKind = "path_identity"
	ConditionPathContent      ConditionKind = "path_content"
	ConditionPathMode         ConditionKind = "path_mode"
	ConditionIndexAbsent      ConditionKind = "index_absent"
	ConditionIndexEmpty       ConditionKind = "index_empty"
	ConditionIndexTree        ConditionKind = "index_tree"
	ConditionLockFileAbsent   ConditionKind = "index_lock_absent"
	ConditionConfigAbsent     ConditionKind = "config_absent"
	ConditionConfigValue      ConditionKind = "config_value"
	ConditionPathStatusClean  ConditionKind = "path_status_clean"
)

type conditionSubject uint8

const (
	subjectNone conditionSubject = iota
	subjectPath
	subjectRef
	subjectOID
	subjectConfigKey
)

type conditionExpected uint8

const (
	expectedNone conditionExpected = iota
	expectedRepositoryKind
	expectedHeadState
	expectedOID
	expectedObjectType
	expectedDigest
	expectedIdentity
	expectedMode
	expectedConfigValue
)

// conditionShapes is the closed condition catalogue of SCHEMA-103B-09.
var conditionShapes = map[ConditionKind]struct {
	subject  conditionSubject
	expected conditionExpected
}{
	ConditionRepositoryAbsent: {subjectNone, expectedNone},
	ConditionRepositoryKind:   {subjectNone, expectedRepositoryKind},
	ConditionHeadState:        {subjectNone, expectedHeadState},
	ConditionHeadSymbolicRef:  {subjectRef, expectedNone},
	ConditionRefAbsent:        {subjectRef, expectedNone},
	ConditionRefTarget:        {subjectRef, expectedOID},
	ConditionReflogAbsent:     {subjectRef, expectedNone},
	ConditionObjectType:       {subjectOID, expectedObjectType},
	ConditionPathAbsent:       {subjectPath, expectedNone},
	ConditionPathIdentity:     {subjectPath, expectedIdentity},
	ConditionPathContent:      {subjectPath, expectedDigest},
	ConditionPathMode:         {subjectPath, expectedMode},
	ConditionIndexAbsent:      {subjectNone, expectedNone},
	ConditionIndexEmpty:       {subjectNone, expectedNone},
	ConditionIndexTree:        {subjectNone, expectedOID},
	ConditionLockFileAbsent:   {subjectNone, expectedNone},
	ConditionConfigAbsent:     {subjectConfigKey, expectedNone},
	ConditionConfigValue:      {subjectConfigKey, expectedConfigValue},
	ConditionPathStatusClean:  {subjectPath, expectedNone},
}

func (v ConditionKind) Valid() bool { _, ok := conditionShapes[v]; return ok }

// Condition is one typed precondition, expected effect, or postcondition.
// Paths and refs in Subject are unpadded base64url of their exact bytes.
type Condition struct {
	Kind     ConditionKind
	Subject  string
	Expected string
}

func (v Condition) Validate() error {
	shape, ok := conditionShapes[v.Kind]
	if !ok {
		return invalid("condition kind")
	}
	if err := validateConditionSubject(shape.subject, v.Subject); err != nil {
		return err
	}
	return validateConditionExpected(shape.expected, v.Expected)
}

func validateConditionSubject(kind conditionSubject, subject string) error {
	switch kind {
	case subjectPath:
		raw, err := DecodeReversiblePath(subject)
		if err != nil {
			return err
		}
		return NewObservedPath(raw).Validate()
	case subjectRef:
		raw, err := DecodeReversiblePath(subject)
		if err != nil {
			return err
		}
		return NewObservedRef(raw).Validate()
	case subjectOID:
		return ObjectOID(subject).Validate()
	case subjectConfigKey:
		return validateConfigKey(subject)
	}
	if subject != "" {
		return invalid("condition subject")
	}
	return nil
}

func validateConditionExpected(kind conditionExpected, expected string) error {
	switch kind {
	case expectedRepositoryKind:
		if !RepositoryKind(expected).Valid() {
			return invalid("condition repository kind")
		}
	case expectedHeadState:
		if !HeadState(expected).Valid() {
			return invalid("condition HEAD state")
		}
	case expectedOID:
		return ObjectOID(expected).Validate()
	case expectedObjectType:
		if expected != "blob" && expected != "tree" && expected != "commit" {
			return invalid("condition object type")
		}
	case expectedDigest:
		return ContentDigest(expected).Validate()
	case expectedIdentity:
		device, inode, found := strings.Cut(expected, ":")
		if !found {
			return invalid("condition identity")
		}
		return firstError(ValidateDecimalIdentity(device), ValidateDecimalIdentity(inode))
	case expectedMode:
		if len(expected) == 0 || len(expected) > 6 || strings.Trim(expected, "01234567") != "" {
			return invalid("condition mode")
		}
	case expectedConfigValue:
		if expected == "" || !utf8.ValidString(expected) || strings.ContainsRune(expected, 0) {
			return invalid("condition config value")
		}
	default:
		if expected != "" {
			return invalid("condition expected value")
		}
	}
	return nil
}
