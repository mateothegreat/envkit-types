package types

// Profile represents a collection of rules for a specific environment or profile.
type Profile struct {
	// Rules are file/directory rules specific to this profile.
	Rules []*Rule `yaml:"rules,omitempty"`
}
