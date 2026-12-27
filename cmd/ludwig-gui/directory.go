package main

import (
	"os"
	"path/filepath"
	"strings"
)

// inApplication reports whether the program is in a macOS application, such as
// Ludwig.app.
func inApplication() bool {
	program, err := os.Executable()
	return err == nil && strings.Contains(program, ".app/Contents/MacOS/")
}

// restoreDirectory undoes what Ebitengine does before main in a macOS
// application, which is to move into the application's own Resources
// directory, where file names would be looked for and new files written.
func restoreDirectory() {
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
