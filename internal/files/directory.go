package files

import (
	"cmp"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"ludwig-go/internal/text"
)

// DirEntry is a file or directory in a directory. Known is false if nothing
// but its name could be found out, as for a link to nothing.
type DirEntry struct {
	Name    string
	Target  string // what a link leads to, as the link gives it
	IsDir   bool
	Known   bool
	Regular bool
	Size    int64
	ModTime time.Time
}

// ReadDirectory returns what is in the directory dir, in the order of
// CompareNames. Unless hidden is set it leaves out what IsLeftOut says to. A
// link is described by what it leads to, if that exists.
func ReadDirectory(dir string, hidden bool) ([]DirEntry, error) {
	read, err := os.ReadDir(dir)
	if err != nil {
		return nil, text.Error(directoryProblem(dir, err) + ".")
	}
	var entries []DirEntry
	for _, r := range read {
		if !hidden && IsLeftOut(r.Name()) {
			continue
		}
		entry := DirEntry{Name: r.Name(), IsDir: r.IsDir()}
		path := filepath.Join(dir, r.Name())
		if r.Type()&os.ModeSymlink != 0 {
			entry.Target, _ = os.Readlink(path)
		}
		if info, err := os.Stat(path); err == nil {
			entry.IsDir, entry.Known, entry.Regular = info.IsDir(), true, info.Mode().IsRegular()
			entry.Size, entry.ModTime = info.Size(), info.ModTime()
		}
		entries = append(entries, entry)
	}
	slices.SortFunc(entries, func(a, b DirEntry) int { return CompareNames(a.Name, b.Name) })
	return entries, nil
}

// CompareNames orders file names without regard to case, except that names
// differing only in case are in the order of their characters.
func CompareNames(a, b string) int {
	return cmp.Or(strings.Compare(strings.ToLower(a), strings.ToLower(b)), strings.Compare(a, b))
}

// IsLeftOut reports whether name is left out of a listing that does not show
// hidden files: whether it is hidden, or the unfinished output of a file being
// edited.
func IsLeftOut(name string) bool { return IsHidden(name) || unfinishedName.MatchString(name) }

// IsHidden reports whether name is that of a hidden file.
func IsHidden(name string) bool { return strings.HasPrefix(name, ".") && name != ".." }

// IsLeftover reports whether name is that of a backup or of unfinished output.
func IsLeftover(name string) bool { return leftoverName.MatchString(name) }

// DirectoryNamed returns the full name of the directory that param names,
// which may start with ~ for a home directory.
func DirectoryNamed(param string) (string, error) {
	name := strings.TrimSpace(param)
	if !expandFilename(&name) {
		return "", text.Error(noSuchHome + ".")
	}
	return name, nil
}

// directoryGiven returns the full name of the directory that name gives, or
// false if it is not a directory.
func directoryGiven(name string) (string, bool) {
	if name == "" || !expandFilename(&name) {
		return "", false
	}
	info, err := os.Stat(name)
	return name, err == nil && info.IsDir()
}

// NameIn returns the full name of the file that name gives, which is in the
// directory dir unless name is itself a full name or starts with ~. It fails if
// there is no such home directory.
func NameIn(dir, name string) (string, error) {
	name = strings.TrimSpace(name)
	if !filepath.IsAbs(name) && !strings.HasPrefix(name, "~") {
		name = filepath.Join(dir, name)
	}
	if !expandFilename(&name) {
		return "", text.Error(noSuchHome + ".")
	}
	return name, nil
}

// CheckNameIn returns what is wrong with name as that of a file to open or
// create, or nothing. It is taken as NameIn takes it.
func CheckNameIn(dir, name string) string {
	full, err := NameIn(dir, name)
	if err != nil {
		return noSuchHome
	}
	if _, err := os.Stat(full); err == nil {
		return ""
	}
	parent, err := os.Stat(filepath.Dir(full))
	if err != nil || !parent.IsDir() || strings.HasSuffix(strings.TrimSpace(name), "/") {
		return "No such directory"
	}
	return ""
}

// CheckDirectory returns what is wrong with the directory that param names, or
// nothing if it can be read or none is named.
func CheckDirectory(param string) string {
	name := strings.TrimSpace(param)
	if name == "" {
		return ""
	}
	if !expandFilename(&name) {
		return noSuchHome
	}
	dir, err := os.Open(name)
	if err != nil {
		return directoryProblem(name, err)
	}
	defer dir.Close()
	if info, err := dir.Stat(); err == nil && !info.IsDir() {
		return notADirectory
	}
	return ""
}

const (
	noSuchHome    = "No such home directory"
	notADirectory = "That is not a directory"
)

// directoryProblem says why the directory name could not be read, given the
// error from trying to.
func directoryProblem(name string, err error) string {
	if errors.Is(err, fs.ErrNotExist) {
		return "No such directory" + text.Suggestion(filepath.Base(name), directoriesIn(filepath.Dir(name)))
	}
	if info, statErr := os.Stat(name); statErr == nil && !info.IsDir() {
		return notADirectory
	}
	return "That directory cannot be read"
}

func directoriesIn(dir string) []string {
	entries, _ := os.ReadDir(dir)
	var names []string
	for _, entry := range entries {
		if isDir(dir, entry) {
			names = append(names, entry.Name())
		}
	}
	return names
}
