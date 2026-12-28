package types

import (
	"fmt"
	"io/fs"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// UpdateConfig adds the Dotfiles field to the Config struct so YAML unmarshaling
// can populate it. This is added to envkit/config.go.
//
// The Config struct should be updated with:
//   type Config struct {
//       InstallPath string     `yaml:"install_path,omitempty"`
//       Plugins     []Package  `yaml:"plugins"`
//       Dotfiles    []Dotfile  `yaml:"dotfiles"`
//   }

// Mode is a Unix permission (chmod) value in the range 0000-0777.
//
// YAML scalars are read as their raw text and parsed as octal, so the quoted
// and unquoted forms all mean the same permission: `0755`, `"0755"`, and
// `755`. Values above 0777 are rejected at load time.
type Mode fs.FileMode

// UnmarshalYAML parses a permission from the raw scalar text in octal.
func (m *Mode) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode {
		return fmt.Errorf("line %d: mode must be an octal permission such as 0755", node.Line)
	}
	text := strings.TrimSpace(node.Value)
	text = strings.TrimPrefix(strings.TrimPrefix(text, "0o"), "0O")
	n, err := strconv.ParseUint(text, 8, 32)
	if err != nil || n > 0o777 {
		return fmt.Errorf(
			"line %d: invalid mode %q: want an octal permission between 0000 and 0777",
			node.Line,
			node.Value,
		)
	}
	*m = Mode(n)
	return nil
}

// Perm returns the mode as an [fs.FileMode] for use with os.Chmod.
func (m Mode) Perm() fs.FileMode {
	return fs.FileMode(m)
}

// String formats the mode as four octal digits, for example "0755".
func (m Mode) String() string {
	return fmt.Sprintf("%04o", uint32(m))
}
