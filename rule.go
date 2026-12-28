package types

// Rule represents a single file or directory rule within a profile.
type Rule struct {
	// Source is the file/directory path within the dotfiles repository.
	Source string `yaml:"source,omitempty"`

	// Target is the destination path where this rule's source is linked/copied.
	Target string `yaml:"target,omitempty"`

	// Link determines whether to symlink (true) or copy (false).
	Link bool `yaml:"link,omitempty"`

	// Type is "copy" or "link" and, when set, overrides Link. Empty means
	// Link decides.
	Type string `yaml:"type,omitempty"`

	// Mode is the chmod permission applied to copied targets, written in
	// YAML as octal (0755, "0755", or 755). Zero leaves the copied
	// permissions unchanged. Ignored for symlinks, because chmod would change
	// the source file.
	Mode Mode `yaml:"mode,omitempty"`

	// Commands are post-link shell commands executed for this rule.
	Commands []string `yaml:"commands,omitempty"`

	// Backup, when true, saves the original target to `<target>.bak`.
	Backup bool `yaml:"backup,omitempty"`

	// Template, when true, processes Source as a Go template using Vars,
	// rendering the content before copying to Target. Only applies to copy rules.
	Template bool `yaml:"template,omitempty"`

	// Vars holds rule-specific template variables merged with global vars
	// when Template is true.
	Vars map[string]any `yaml:"vars,omitempty"`

	// Watch, when true, monitors the source for changes and updates the
	// target automatically on modification.
	Watch bool `yaml:"watch,omitempty"`
}

// IsLink reports whether the rule installs a symlink. Type takes precedence
// over the Link flag when set.
func (r Rule) IsLink() bool {
	switch r.Type {
	case "link":
		return true
	case "copy":
		return false
	}
	return r.Link
}
