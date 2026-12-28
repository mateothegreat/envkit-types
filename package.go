package types

import (
	"path"
	"strings"
)

// Package represents a single tool entry under the `packages` list in
// packages.yaml.
//
// A package declares how to install a tool: which provider (brew, npm, go, etc.),
// what version to install, where to put it, and what commands to run afterward.
// Packages can depend on other packages being installed first. Fields like Name,
// Executable, Provider, and URL are required or validated in [Config.Validate].
//
// Role and lifecycle: decoded from YAML via [Load], validated via
// [Config.Validate], and passed to [Manager] and [Provider] methods for
// installation, upgrade, uninstall, status checks, and version lookups.
// Safe to copy; slice fields (Args, Tags, Dependencies, Commands) share
// backing arrays on shallow copy. Used as both a value type and edited in
// place through [AddPackage], [UpsertPackage], [RemovePackage], and related
// functions.
//
// Zero value: structurally valid but fails [Config.Validate] because
// [Package.Label] is empty. The zero value does not represent a real tool.
//
// Field invariants (enforced by [Config.Validate]):
//   - At least one of Name or Executable must be non-empty.
//   - URL is required by go, curl, github, git, and helm; optional for asdf,
//     uvx, and pip; forbidden for brew, npm, pnpm, and macports.
//   - Interpreter is valid only for curl packages; Args requires Interpreter.
//   - Save is valid only for git packages; Cask and Tap are valid only for brew.
//   - Tags entries cannot be empty or whitespace-only.
//
// Concurrency: not safe for concurrent modification; callers must serialize
// writes. Reads are safe.
type Package struct {
	// Name is the primary human-readable identifier used on the CLI (for
	// example `envkit packages install <name>`). When empty, [Package.Label]
	// falls back to Executable. Used by install, upgrade, uninstall, and browse.
	Name string `yaml:"name,omitempty"`
	// Executable is the binary name placed on PATH by the package (for example
	// `rg` for `ripgrep`). Used by PATH-based status checks, [Manager.Inspect],
	// and providers that locate installed binaries on disk. Defaults to the last
	// path segment of URL for go, github, curl, git, and helm.
	Executable string `yaml:"executable,omitempty"`
	// Provider names the package manager responsible for this entry (built-in:
	// "asdf", "brew", "go", "npm", "pnpm", "curl", "github", "git", "helm",
	// "macports", "pip", "uvx"). An empty provider causes [Manager] actions to
	// skip the entry rather than fail. Required for validation unless [Label]
	// falls through to Executable only.
	Provider string `yaml:"provider,omitempty"`
	// URL is the provider-specific installation source: a Go module path without
	// scheme for go; an HTTP(S) binary or script URL for curl; an owner/repo
	// slug or GitHub URL for github; a git clone URL for git; a plugin URL for
	// helm; an optional plugin repo URL for asdf; an optional git+/http(s):// URL
	// for uvx/pip. Human-facing documentation links belong in Docs instead.
	URL string `yaml:"url,omitempty"`
	// Version pins a specific release (for example "0.27.0"). When empty,
	// [Package.VersionOrLatest] defaults to "latest", so the provider installs
	// the latest available version.
	Version string `yaml:"version,omitempty"`
	// Package overrides the package identifier passed to the provider when it
	// differs from Name (for example a Homebrew tap formula such as
	// "robscott/tap/kube-capacity" or a scoped npm package "@babel/core").
	Package string `yaml:"package,omitempty"`
	// Tap specifies a Homebrew tap (for example "robscott/tap") that brew
	// ensures is tapped before installing or upgrading the formula. Only valid
	// for brew. Ignored by other providers.
	Tap string `yaml:"tap,omitempty"`
	// Cask, when true on a brew package, passes --cask to Homebrew install,
	// upgrade, uninstall, and status commands, treating the entry as a GUI
	// application or binary cask instead of a formula. Only valid for brew;
	// ignored by other providers.
	Cask bool `yaml:"cask,omitempty"`
	// Target overrides the destination directory for github, curl, and git
	// providers, taking precedence over [Config.InstallPath] (for example
	// "/usr/local/bin"). A leading "~" is expanded to the user's home directory.
	// Ignored by other providers.
	Target string `yaml:"target,omitempty"`
	// Interpreter, when set on a curl package, causes the downloaded URL to be
	// executed via `<interpreter> <downloaded-script>` instead of being saved
	// directly as an executable binary. Common interpreters: "bash", "sh",
	// "python". Only valid for curl. Requires Args to be non-empty.
	Interpreter string `yaml:"interpreter,omitempty"`
	// Args lists arguments passed to the installer script of a curl package that
	// sets Interpreter, as `<interpreter> <script> <args...>`. Use it to make
	// installers non-interactive (for example "--yes", "-n", "--skip-ci"), because
	// envkit cannot answer prompts an installer reads from the terminal.
	Args []string `yaml:"args,omitempty"`
	// Save, when true on a git package, keeps the cloned repository at Target or
	// `<InstallPath>/<label>`. When false (default), git clones into a temporary
	// directory, runs any post-install Commands inside that checkout, and deletes
	// the temporary directory afterward. Only valid for git; ignored by others.
	Save bool `yaml:"save,omitempty"`
	// Sudo, when true, executes post-install Commands (and curl installer
	// scripts) through `sudo`, useful when installing to system directories
	// requires privilege elevation.
	Sudo bool `yaml:"sudo,omitempty"`
	// Docs holds an informational URL (homepage, repository, or documentation)
	// for humans; providers never execute or download from Docs. Displayed by
	// browse and list commands but ignored by install and upgrade.
	Docs string `yaml:"docs,omitempty"`
	// Description is a short human-readable summary of what the tool does,
	// displayed by browse and list commands to help users understand what each
	// package provides.
	Description string `yaml:"description,omitempty"`
	// Tags holds optional user-defined labels for grouping and filtering packages
	// (for example "k8s", "git", "network", "devtool"). Case-sensitive. Used by
	// browse and list commands to filter packages. Empty strings and whitespace-only
	// tags are forbidden by [Config.Validate].
	Tags []string `yaml:"tags,omitempty"`
	// Dependencies lists other packages in packages.yaml that must be installed
	// before this package. Circular dependencies are not detected; [Manager.Install]
	// will deadlock if circular deps are present. Each entry contains a [Dependency]
	// with a Name field (the target package's [Package.Label]).
	Dependencies []Dependency `yaml:"dependencies,omitempty"`
	// Commands lists post-install shell commands executed via `sh -c` after
	// installing this package. Use for initialization, configuration, or registration.
	// Commands are executed in order, in the directory the package was installed to,
	// unless overridden by the provider. Stdout and stderr are shown to the user.
	Commands []string `yaml:"commands,omitempty"`
}

// // A Package describes a Go package.
// type Package struct {
// 	path      string
// 	name      string
// 	scope     *Scope
// 	imports   []*Package
// 	complete  bool
// 	fake      bool   // scope lookup errors are silently dropped if package is fake (internal use only)
// 	cgo       bool   // uses of this package will be rewritten into uses of declarations from _cgo_gotypes.go
// 	goVersion string // minimum Go version required for package (by Config.GoVersion, typically from go.mod)
// }

// Label returns the canonical identifier for p.
//
// p.Name is returned when non-empty; otherwise p.Executable; otherwise "" (empty).
// The label is used as a unique key for the package in commands, dependencies,
// and manifest editing. When both are empty, the package is invalid and fails
// [Config.Validate].
//
// Returns the canonical identifier: p.Name, or p.Executable, or "".
//
// Examples:
//
//	Package{Name: "jq", Executable: "jq"}.Label()           // "jq"
//	Package{Name: "", Executable: "rg"}.Label()             // "rg"
//	Package{Name: "my-tool", Executable: "my-binary"}.Label() // "my-tool"
//	Package{Name: "", Executable: ""}.Label()                // ""
//
// References:
//   - [PkgName]: uses Label as a default when Package is empty.
//   - [Manager.Inspect]: reports status keyed by Label.
//   - [AddPackage, UpsertPackage, RemovePackage]: use Label to identify packages.
//   - [Config.Validate]: requires Label to be non-empty.
func (p Package) Label() string {
	if p.Name != "" {
		return p.Name
	}
	return p.Executable
}

// VersionOrLatest returns the version the package should be installed as.
//
// p.Version is returned when non-empty; otherwise "latest". Used by providers
// to determine which release to install. The string "latest" itself is not
// interpreted by envkit; providers translate it to their own "latest" or
// "newest" semantics.
//
// Returns p.Version if non-empty, otherwise "latest".
//
// Examples:
//
//	Package{Version: "1.2.3"}.VersionOrLatest()   // "1.2.3"
//	Package{Version: ""}.VersionOrLatest()        // "latest"
//	Package{Version: "v1.0"}.VersionOrLatest()    // "v1.0"
//
// References:
//   - [Manager.Install]: passes VersionOrLatest to providers.
//   - [Manager.Upgrade]: uses VersionOrLatest to determine the target version.
//   - [Manager.InstalledVersions]: returns the installed version, not VersionOrLatest.
func (p Package) VersionOrLatest() string {
	if p.Version == "" {
		return "latest"
	}
	return p.Version
}

// PkgName returns the package identifier passed to provider commands.
//
// p.Package is returned when non-empty (used for scoped packages like @babel/core
// or tap formulas like robscott/tap/kube-capacity). Otherwise [Package.Label]
// is returned. This allows packages.yaml to declare Name and Executable for
// human-facing display while passing a different identifier to the provider.
//
// Returns p.Package if non-empty, otherwise [Package.Label].
//
// Examples:
//
//	Package{Name: "babel-core", Package: "@babel/core"}.PkgName()  // "@babel/core"
//	Package{Name: "kubectl", Package: ""}.PkgName()                // "kubectl"
//	Package{Name: "", Executable: "rg", Package: ""}.PkgName()     // "rg"
//
// References:
//   - [Manager.Install]: passes PkgName to providers.
//   - [Manager.Upgrade]: uses PkgName to query versions.
func (p Package) PkgName() string {
	if p.Package != "" {
		return p.Package
	}
	return p.Label()
}

// BinName returns the executable filename for p.
//
// p.Executable is returned when non-empty. Otherwise the last path segment
// of p.URL before any "@version" suffix is extracted and returned (matching
// go install naming: "github.com/user/tool@v1.0" → "tool"). When both
// Executable and URL are empty, [path.Base] returns ".", which is not a valid
// filename. This method does not validate that the result is a real binary on
// the system; it only extracts or derives a name.
//
// Returns p.Executable if non-empty, otherwise the basename of p.URL.
//
// Examples:
//
//	Package{Executable: "rg", URL: "BurntSushi/ripgrep"}.BinName()       // "rg"
//	Package{Executable: "", URL: "github.com/user/tool@v1.0"}.BinName()  // "tool"
//	Package{Executable: "", URL: "github.com/user/tool"}.BinName()       // "tool"
//	Package{Executable: "", URL: ""}.BinName()                           // "."
//
// References:
//   - [Manager.Install]: uses BinName for binary detection on PATH.
//   - [Manager.Inspect]: reports BinName in output.
func (p Package) BinName() string {
	if p.Executable != "" {
		return p.Executable
	}
	return path.Base(strings.SplitN(p.URL, "@", 2)[0])
}

// HasAnyTag reports whether p declares at least one tag matching any trimmed,
// non-empty entry in tags (case-insensitive). Returns true when tags is empty
// or contains only whitespace-only strings.
func (p *Package) HasAnyTag(tags []string) bool {
	if len(tags) == 0 {
		return true
	}
	want := make(map[string]bool, len(tags))
	for _, t := range tags {
		t = strings.ToLower(strings.TrimSpace(t))
		if t != "" {
			want[t] = true
		}
	}
	if len(want) == 0 {
		return true
	}
	for _, pt := range p.Tags {
		if want[strings.ToLower(strings.TrimSpace(pt))] {
			return true
		}
	}
	return false
}

// MatchesQuery reports whether trimmed query matches p (case-insensitive):
// substring match against Name, Executable, Provider, URL, Version, Package,
// Tap, Target, Interpreter, Docs, Description, Tags, Dependencies names, or
// Commands, or exact match against "save", "sudo", or "cask" when the
// corresponding boolean field is true (Args is not searched). Returns true
// when trimmed query is empty.
func (p Package) MatchesQuery(query string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	fields := []string{
		p.Name,
		p.Executable,
		p.Provider,
		p.URL,
		p.Version,
		p.Package,
		p.Tap,
		p.Target,
		p.Interpreter,
		p.Docs,
		p.Description,
	}
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), q) {
			return true
		}
	}
	for _, t := range p.Tags {
		if strings.Contains(strings.ToLower(t), q) {
			return true
		}
	}
	for _, d := range p.Dependencies {
		if strings.Contains(strings.ToLower(d.Name), q) {
			return true
		}
	}
	for _, c := range p.Commands {
		if strings.Contains(strings.ToLower(c), q) {
			return true
		}
	}
	if p.Save && q == "save" {
		return true
	}
	if p.Sudo && q == "sudo" {
		return true
	}
	if p.Cask && q == "cask" {
		return true
	}
	return false
}
