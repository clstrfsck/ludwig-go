// Package config finds Ludwig's configuration directory, which holds the
// themes and grammars a user adds to those Ludwig ships, and the settings of
// ludwig-gui.
package config

import (
	"os"
	"path/filepath"
)

// Dir returns Ludwig's configuration directory: $XDG_CONFIG_HOME/ludwig,
// or ~/.config/ludwig where XDG_CONFIG_HOME is unset, empty or not an
// absolute path, as the XDG Base Directory specification asks. This holds
// on every platform, macOS included. It reports false when the home
// directory is unknown or not an absolute path either. The directory need
// not exist.
func Dir() (string, bool) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(xdg) {
		return filepath.Join(xdg, "ludwig"), true
	}
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return "", false
	}
	return filepath.Join(home, ".config", "ludwig"), true
}
