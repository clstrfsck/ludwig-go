package files

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"ludwig-go/internal/text"
)

// leftoverName matches the names of backups and of the files that output is
// written to before it is renamed.
var leftoverName = regexp.MustCompile(`(~|-lw)\d*$`)

// unfinishedName matches the names of the files that output is written to
// before it is renamed.
var unfinishedName = regexp.MustCompile(`-lw\d*$`)

// FileNames completes the file name in the parameter of a file command. It
// remembers the directories it has read, by their names as typed, so that what
// matches can be shown as more is typed without reading them again, which may
// be slow.
type FileNames struct {
	// Languages gives the names that -L takes, if the command takes -L.
	Languages func() []string
	// DirectoriesOnly is for a parameter that names a directory, and has no
	// options.
	DirectoriesOnly bool

	read map[string][]os.DirEntry
}

// partialName is the parameter of a file command, split so that its file
// name's last component can be completed.
type partialName struct {
	options      string // as typed, with the spaces after them
	dir          string // as typed, with its last "/"
	base         string
	optionsEnded bool
}

// splitPartialName splits param, and reports whether it has come to a file
// name rather than being still in the options.
func (n *FileNames) splitPartialName(param string) (partialName, bool) {
	if n.DirectoriesOnly {
		name := strings.TrimLeft(param, " ")
		dir, base := filepath.Split(name)
		return partialName{options: strings.TrimSuffix(param, name), dir: dir, base: base, optionsEnded: true}, true
	}
	split := splitFileParam(strings.TrimLeft(param, " "))
	if split.needsValue || split.name == "" && len(split.options) > 0 && !strings.HasSuffix(param, " ") {
		return partialName{}, false
	}
	dir, base := filepath.Split(split.name)
	last := len(split.options) - 1
	return partialName{
		options:      strings.TrimSuffix(param, split.name),
		dir:          dir,
		base:         base,
		optionsEnded: last >= 0 && split.options[last] == "--" && split.valueFor == 0,
	}, true
}

// Complete returns what param could be completed to by the value of -L, or by
// one more component of its file name, in name order, reading the directory.
// The options and directory typed are kept as they are, and a directory's name
// ends with "/".
// Hidden files are left out unless the component starts with ".", and backups
// and unfinished output unless nothing else matches.
func (n *FileNames) Complete(param string) []string {
	if partial, ok := n.splitPartialName(param); ok {
		if partial.dir == "" && partial.base == "~" || partial.base == ".." {
			return []string{param + "/"}
		}
		n.readDir(partial.dir)
	}
	prefix, names, _ := n.Known(param)
	var matches []string
	for _, name := range names {
		matches = append(matches, prefix+name)
	}
	return matches
}

// readDir reads the directory dir, given as it was typed.
func (n *FileNames) readDir(dir string) {
	delete(n.read, dir)
	searched, ok := searchedDir(dir)
	if !ok {
		return
	}
	entries, err := os.ReadDir(searched)
	if err != nil {
		return
	}
	if n.read == nil {
		n.read = map[string][]os.DirEntry{}
	}
	n.read[dir] = entries
}

// searchedDir returns the full name of dir, given as it was typed.
func searchedDir(dir string) (string, bool) {
	if dir == "" {
		dir = "."
	}
	ok := expandFilename(&dir)
	return dir, ok
}

// Known returns what Complete would, without reading any directory but the
// current one, and that only once: the part that all the matches start with,
// and then the rest of each. It reports whether it knows, which it does if
// Complete has read the directory.
func (n *FileNames) Known(param string) (prefix string, names []string, known bool) {
	partial, ok := n.splitPartialName(param)
	if !ok {
		return n.knownLanguages(param)
	}
	entries, isRead := n.read[partial.dir]
	if !isRead && partial.dir == "" {
		n.readDir("")
		entries, isRead = n.read[""]
	}
	if !isRead {
		return "", nil, false
	}
	searched, _ := searchedDir(partial.dir)
	var leftovers []string
	if n.DirectoriesOnly && (partial.base == "." || partial.base == ".." || partial.dir == "" && partial.base == "~") {
		names = append(names, partial.base+"/")
	}
	for _, entry := range entries {
		file := entry.Name()
		if !strings.HasPrefix(file, partial.base) ||
			strings.HasPrefix(file, ".") && partial.base == "" ||
			partial.dir == "" && readOtherwise(file, partial.optionsEnded) {
			continue
		}
		switch {
		case isDir(searched, entry):
			names = append(names, file+"/")
		case n.DirectoriesOnly:
		case strings.HasSuffix(file, " "):
			// Trailing spaces are not taken as part of a file name.
		case leftoverName.MatchString(file):
			leftovers = append(leftovers, file)
		default:
			names = append(names, file)
		}
	}
	if len(names) == 0 {
		names = leftovers
	}
	return partial.options + partial.dir, names, true
}

// knownLanguages is Known for a parameter that has come to the value of -L.
func (n *FileNames) knownLanguages(param string) (prefix string, names []string, known bool) {
	split := splitFileParam(strings.TrimLeft(param, " "))
	if n.Languages == nil || split.valueFor != 'L' || split.needsValue && !strings.HasSuffix(param, " ") {
		return "", nil, false
	}
	value := ""
	if !split.needsValue {
		value = split.options[len(split.options)-1]
	}
	for _, name := range n.Languages() {
		// An option's value is one word.
		if strings.HasPrefix(strings.ToLower(name), strings.ToLower(value)) && !strings.Contains(name, " ") {
			names = append(names, name)
		}
	}
	return strings.TrimSuffix(param, value), names, true
}

// NamesExistingFile reports whether the parameter of a file command names a
// file that exists, and that is not a directory.
func NamesExistingFile(param string) bool {
	name, _ := namedFile(param)
	info, err := os.Stat(name)
	return err == nil && !info.IsDir()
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

// CheckFileToRead returns what is wrong with the file that the parameter of a
// file command names to be read, or nothing if it can be read or none is
// named.
func CheckFileToRead(param string) string {
	name, problem := namedFile(param)
	if name == "" {
		return problem
	}
	info, err := os.Stat(name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "No such file" + text.Suggestion(filepath.Base(name), namesIn(filepath.Dir(name)))
	case err != nil:
		return "That file cannot be read"
	case info.IsDir():
		return "That is a directory"
	case !info.Mode().IsRegular():
		// Opening a pipe would wait for something to write to it.
		return ""
	}
	file, err := os.Open(name)
	if err != nil {
		return "That file cannot be read"
	}
	file.Close()
	return ""
}

// CheckFileToWrite returns what is wrong with the file that the parameter of
// a file command names to be written, or nothing if it can be written or none
// is named. A directory may be all right, as a command that also has an input
// file writes one of the same name there.
func CheckFileToWrite(param string) string {
	name, problem := namedFile(param)
	if name == "" {
		return problem
	}
	if info, err := os.Stat(filepath.Dir(name)); err != nil || !info.IsDir() {
		return "No such directory"
	}
	if info, err := os.Stat(name); err == nil && info.Mode().IsRegular() && !fileWriteable(name) {
		return "That file cannot be written"
	}
	return ""
}

// namedFile returns the full name of the file that the parameter of a file
// command names. If it names none, or a home directory that is not known, it
// returns no name and, for the latter, what is wrong.
func namedFile(param string) (name, problem string) {
	name = splitFileParam(strings.TrimSpace(param)).name
	if name != "" && !expandFilename(&name) {
		return "", noSuchHome
	}
	return name, ""
}

// namesIn returns the names of what is in dir, without the leftovers of
// saving files.
func namesIn(dir string) []string {
	entries, _ := os.ReadDir(dir)
	var names []string
	for _, entry := range entries {
		if !leftoverName.MatchString(entry.Name()) {
			names = append(names, entry.Name())
		}
	}
	return names
}
