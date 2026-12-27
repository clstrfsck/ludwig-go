package files

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// leftoverName matches the names of backups and of the files that output is
// written to before it is renamed.
var leftoverName = regexp.MustCompile(`(~|-lw)\d*$`)

// CompleteFileParam returns what the parameter of a file command could be
// completed to by one more component of its file name, in name order. The
// options and directory typed are kept as they are, and a directory's name
// ends with "/". Hidden files are left out unless the component starts with
// ".", and backups and unfinished output unless nothing else matches.
func CompleteFileParam(param string) []string {
	options, name, needsValue := splitFileParam(strings.TrimLeft(param, " "))
	if needsValue || name == "" && len(options) > 0 && !strings.HasSuffix(param, " ") {
		return nil
	}
	typed := strings.TrimSuffix(param, name)

	dir, base := filepath.Split(name)
	if name == "~" || base == ".." {
		return []string{param + "/"}
	}
	searched := dir
	if searched == "" {
		searched = "."
	}
	if !expandFilename(&searched) {
		return nil
	}
	entries, err := os.ReadDir(searched)
	if err != nil {
		return nil
	}

	optionsEnded := len(options) > 0 && options[len(options)-1] == "--"
	var matches, leftovers []string
	for _, entry := range entries {
		file := entry.Name()
		if !strings.HasPrefix(file, base) ||
			strings.HasPrefix(file, ".") && base == "" ||
			dir == "" && readOtherwise(file, optionsEnded) {
			continue
		}
		match := typed + dir + file
		switch {
		case isDir(searched, entry):
			matches = append(matches, match+"/")
		case strings.HasSuffix(file, " "):
			// Trailing spaces are not taken as part of a file name.
		case leftoverName.MatchString(file):
			leftovers = append(leftovers, match)
		default:
			matches = append(matches, match)
		}
	}
	if len(matches) == 0 {
		return leftovers
	}
	return matches
}

// readOtherwise reports whether file, given with no directory, would be read
// as something other than a file of that name.
func readOtherwise(file string, optionsEnded bool) bool {
	return strings.HasPrefix(file, " ") || strings.HasPrefix(file, "~") ||
		strings.HasPrefix(file, "-") && !optionsEnded
}

// isDir reports whether entry, in the directory dir, is a directory or a
// symbolic link to one.
func isDir(dir string, entry os.DirEntry) bool {
	if entry.Type()&os.ModeSymlink == 0 {
		return entry.IsDir()
	}
	info, err := os.Stat(filepath.Join(dir, entry.Name()))
	return err == nil && info.IsDir()
}
