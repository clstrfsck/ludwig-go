package main

import (
	"os"
	"path/filepath"
	"strings"
)

// restoreDirectory undoes what Ebitengine does before main in a macOS
// application, which is to move into the application's own Resources
// directory, where file names would be looked for and new files written.
func restoreDirectory() {
	program, err := os.Executable()
	if err != nil || !strings.Contains(program, ".app/Contents/MacOS/") {
		return
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = "/"
	}
	if os.Chdir(startDirectory(os.Getenv("PWD"), home)) != nil {
		_ = os.Chdir(home)
	}
}

// startDirectory returns the directory to work in. A shell gives its own in
// pwd; the Dock and Finder give none, or "/".
func startDirectory(pwd, home string) string {
	if filepath.IsAbs(pwd) && filepath.Clean(pwd) != "/" {
		return pwd
	}
	return home
}
