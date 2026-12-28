package types

// Dependency references another package in the same [Config] (by its
// [Package.Label]) that must be installed before the declaring package.
//
// Zero value has an empty Name and fails [Config.Validate].
//
// Arguments:
//   - Name (string): the [Package.Label] of the required package in packages.yaml.
type Dependency struct {
	// Name is the [Package.Label] of the required package in packages.yaml.
	Name string `yaml:"name"`
}
