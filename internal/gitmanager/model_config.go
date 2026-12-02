package gitmanager

import (
	"strings"
	"unicode/utf8"
)

type ConfigScope string

const (
	ConfigScopeSystem   ConfigScope = "system"
	ConfigScopeXDG      ConfigScope = "xdg"
	ConfigScopeGlobal   ConfigScope = "global"
	ConfigScopeLocal    ConfigScope = "local"
	ConfigScopeWorktree ConfigScope = "worktree"
	ConfigScopeCommand  ConfigScope = "command"
)

func (v ConfigScope) Valid() bool {
	switch v {
	case ConfigScopeSystem, ConfigScopeXDG, ConfigScopeGlobal, ConfigScopeLocal, ConfigScopeWorktree, ConfigScopeCommand:
		return true
	default:
		return false
	}
}

// ConfigEntry is one safely parsed configuration entry in Git resolution
// order. Its value is redacted by the same rules as remote URLs.
type ConfigEntry struct {
	Ordinal        uint64
	Key            string
	ValuePresent   bool
	ValueRedacted  string
	ValueRedaction RedactionState
	Scope          ConfigScope
	Origin         ObservedPath
	SourceDigest   ContentDigest
}

func (v ConfigEntry) Validate() error {
	if !v.ValueRedaction.Valid() || !v.Scope.Valid() {
		return invalid("config entry")
	}
	if err := validateConfigKey(v.Key); err != nil {
		return err
	}
	if !v.ValuePresent && (v.ValueRedacted != "" || v.ValueRedaction != RedactionNotNeeded) {
		return invalid("config entry without value")
	}
	if !utf8.ValidString(v.ValueRedacted) || strings.ContainsRune(v.ValueRedacted, 0) {
		return invalid("config entry value")
	}
	if (v.ValueRedaction == RedactionOpaque) != (v.ValueRedacted == OpaqueMarker) {
		return invalid("opaque config value marker")
	}
	// Only command-line overrides lack a file origin.
	if v.Scope == ConfigScopeCommand {
		if !v.Origin.IsZero() || v.SourceDigest != "" {
			return invalid("command config origin")
		}
		return nil
	}
	return firstError(v.Origin.Validate(), v.SourceDigest.Validate())
}

// ValidateConfigKey reports whether key is a canonical Git configuration
// key: section[.subsection].name with lowercase section and name, where the
// subsection keeps its exact bytes.
func ValidateConfigKey(key string) error { return validateConfigKey(key) }

func validateConfigKey(key string) error {
	first, last := strings.IndexByte(key, '.'), strings.LastIndexByte(key, '.')
	if first <= 0 || last == len(key)-1 || !utf8.ValidString(key) {
		return invalid("config key")
	}
	if !configNamePart(key[:first], false) || !configNamePart(key[last+1:], true) {
		return invalid("config key")
	}
	for _, r := range key[first+1 : last+1] {
		if r == 0 || r == '\n' {
			return invalid("config subsection")
		}
	}
	return nil
}

// configNamePart reports whether s is a lowercase Git section or variable
// name; a variable name must begin with a letter.
func configNamePart(s string, letterFirst bool) bool {
	if s == "" {
		return false
	}
	for i, c := range s {
		letter := c >= 'a' && c <= 'z'
		if !letter && c != '-' && !(c >= '0' && c <= '9') {
			return false
		}
		if letterFirst && i == 0 && !letter {
			return false
		}
	}
	return true
}

type ProjectConfigState string

const (
	ProjectConfigAbsent     ProjectConfigState = "absent"
	ProjectConfigValid      ProjectConfigState = "valid"
	ProjectConfigInvalid    ProjectConfigState = "invalid"
	ProjectConfigUnreadable ProjectConfigState = "unreadable"
)

func (v ProjectConfigState) Valid() bool {
	return v == ProjectConfigAbsent || v == ProjectConfigValid || v == ProjectConfigInvalid || v == ProjectConfigUnreadable
}

// ProjectConfigObservation decides between a verified no-op and a conflict
// for the planned .ai-dev/config.json write.
type ProjectConfigObservation struct {
	State         ProjectConfigState
	Path          ObservedPath
	Identity      FileIdentity
	ContentDigest ContentDigest
	ProjectID     ProjectID
}

func (v ProjectConfigObservation) Validate() error {
	if !v.State.Valid() {
		return invalid("project config state")
	}
	if err := v.Path.Validate(); err != nil {
		return err
	}
	present := v.State == ProjectConfigValid || v.State == ProjectConfigInvalid
	if !present {
		if v.Identity != (FileIdentity{}) || v.ContentDigest != "" || v.ProjectID != "" {
			return invalid(string(v.State) + " project config")
		}
		return nil
	}
	if err := firstError(v.Identity.Validate(), v.ContentDigest.Validate()); err != nil {
		return err
	}
	if v.State == ProjectConfigValid {
		return v.ProjectID.Validate()
	}
	if v.ProjectID != "" {
		return invalid("invalid project config project ID")
	}
	return nil
}
