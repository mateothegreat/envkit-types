package types

// Dotfile represents a single configuration file or directory entry under the
// `dotfiles` list in packages.yaml.
//
// Role and lifecycle: decoded from YAML via [Load], validated via
// [Config.Validate], and passed to [DotfilesManager] for linking/unlinking.
//
// Field invariants (enforced by [Config.Validate]):
//   - Name is required and must be unique within [Config.Dotfiles].
//   - At least one of Source or URL must be non-empty.
//   - If URL is set, Provider must be "git" or "github".
//   - Link must be true or false (determines symlink vs copy).
//   - Provider when set must be one of: "local", "git", "github", "curl".
type Dotfile struct {
	// Name is the primary human-readable identifier used on the CLI
	// (for example `envkit dotfiles install <name>`).
	Name string `yaml:"name,omitempty"`

	// Source is the current/local path to the dotfile or repository.
	// A leading "~" is expanded to the user's home directory.
	// When URL is set, Source defaults to Target if empty.
	Source string `yaml:"source,omitempty"`

	// Target is the destination path where the dotfile/symlink lives.
	// A leading "~" is expanded to the user's home directory.
	// Required for all dotfiles.
	Target string `yaml:"target,omitempty"`

	// Link determines whether to symlink (true) or copy (false) the dotfile.
	// Defaults to true (symlink). Copied files do not update when source changes.
	Link bool `yaml:"link,omitempty"`

	// Provider specifies the source location type: "local" (filesystem),
	// "git" (clone on first link), "github" (shorthand for git), or "curl".
	// Defaults to "local" if Source is a filesystem path.
	Provider string `yaml:"provider,omitempty"`

	// URL is the remote repository or file location (git clone URL or HTTP URL).
	// Required if Provider is "git", "github", or "curl".
	URL string `yaml:"url,omitempty"`

	// Version specifies a git ref (branch, tag, commit) for "git"/"github"
	// providers. Defaults to "main" for git/github providers.
	Version string `yaml:"version,omitempty"`

	// Description is a short human-readable summary of this dotfile.
	Description string `yaml:"description,omitempty"`

	// Tags holds optional user-defined labels for grouping and filtering
	// dotfiles (for example "editor", "shell", "git").
	Tags []string `yaml:"tags,omitempty"`

	// Dependencies lists [Package.Label] entries that must be installed
	// before this dotfile is linked. Allows dotfiles to depend on packages.
	Dependencies []Dependency `yaml:"dependencies,omitempty"`

	// Commands lists post-link shell commands executed via `sh -c` after
	// linking this dotfile (for example validation or reload commands).
	Commands []string `yaml:"commands,omitempty"`

	// Backup, when true, saves the original target to `<target>.bak` before
	// linking/copying (useful for preserving user edits).
	Backup bool `yaml:"backup,omitempty"`

	// Sudo, when true, executes post-link commands through `sudo`.
	Sudo bool `yaml:"sudo,omitempty"`

	// Profiles groups profiles with their own rules.
	// Each profile can have different rules for different environments.
	// Example: "dev" profile with dev-specific rules, "prod" for production.
	Profiles map[string]*Profile `yaml:"profiles,omitempty"`

	// Watch, when true, monitors the source directory for changes and
	// updates the target automatically on modification.
	Watch bool `yaml:"watch,omitempty"`
}

// Label returns the canonical identifier for d (always d.Name).
func (d Dotfile) Label() string {
	return d.Name
}

// VersionOrLatest returns d.Version when non-empty, or the default for the
// provider ("main" for git/github, "" for local/curl).
func (d Dotfile) VersionOrLatest() string {
	if d.Version != "" {
		return d.Version
	}
	switch d.Provider {
	case "git", "github":
		return "main"
	}
	return ""
}

// SourceOrTarget returns the expanded-later source path for d. When Source is
// empty it returns Target, because a URL-backed entry such as
// `url: ...` + `target: ~/.dotfiles` keeps its clone at Target.
func (d Dotfile) SourceOrTarget() string {
	if d.Source != "" {
		return d.Source
	}
	return d.Target
}

// ProviderOrDefault returns d.Provider when non-empty, or "local" if Source is
// a filesystem path and no Provider is set.
func (d Dotfile) ProviderOrDefault() string {
	if d.Provider != "" {
		return d.Provider
	}
	// If Source looks like a local path and no URL, treat as local provider
	if d.URL == "" && d.Source != "" {
		return "local"
	}
	return "local"
}

// DotfileStatus represents the current state of a dotfile on disk.
type DotfileStatus string

const (
	// DotfileLinked means the target is a symlink pointing to Source.
	DotfileLinked DotfileStatus = "linked"

	// DotfileCopied means the target is a regular file (copied from Source).
	DotfileCopied DotfileStatus = "copied"

	// DotfileDrift means the target exists but differs from Source
	// (symlink target mismatch, file content differs, etc.).
	DotfileDrift DotfileStatus = "drift"

	// DotfileUnlinked means the target does not exist.
	DotfileUnlinked DotfileStatus = "unlinked"

	// DotfileMissing means the Source does not exist.
	DotfileMissing DotfileStatus = "missing"

	// DotfileError indicates an error checking status.
	DotfileError DotfileStatus = "error"
)

// DotfileCheckResult holds the status and metadata of a dotfile check.
type DotfileCheckResult struct {
	// Dotfile is the original [Dotfile] entry.
	Dotfile Dotfile

	// Status is the current state.
	Status DotfileStatus

	// Details holds additional information (error messages, source/target
	// paths after expansion, symlink target, etc.).
	Details map[string]any

	// Error, if non-nil, indicates a problem checking status or accessing files.
	Error error
}
