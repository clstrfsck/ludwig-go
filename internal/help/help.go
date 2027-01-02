// Package help reads the help on Ludwig's commands and lays it out in pages.
package help

import (
	_ "embed"
	"maps"
	"os"
	"slices"
	"strings"
)

//go:embed ludwighlp.md
var oldHelp string

//go:embed ludwignewhlp.md
var newHelp string

//go:embed sharedhlp.md
var sharedHelp string

const (
	oldHelpEnv = "LUD_HELPFILE"
	newHelpEnv = "LUD_NEWHELPFILE"
)

// Contents is the key of the entry that lists the sections of the help.
const Contents = "0"

// File is the help on one of the command sets.
type File struct {
	entries map[string]*Entry
}

var oldFile, newFile *File

// Open returns the help on the old command set or the new one. It is read only
// once. A help file named by the environment is used instead of Ludwig's own,
// unless there is no such file. It is an error if the file has no entries.
func Open(oldCommands bool) (*File, error) {
	file, env, own := &newFile, newHelpEnv, newHelp
	if oldCommands {
		file, env, own = &oldFile, oldHelpEnv, oldHelp
	}
	if *file != nil {
		return *file, nil
	}
	sources := []string{own, sharedHelp}
	if path := os.Getenv(env); path != "" {
		if data, err := os.ReadFile(path); err == nil {
			sources = []string{string(data)}
		}
	}
	entries, err := parse(sources...)
	if err != nil {
		return nil, err
	}
	*file = &File{entries: entries}
	return *file, nil
}

// Entry returns the entry for key, which is in upper case, or nil if there is
// none.
func (f *File) Entry(key string) *Entry {
	return f.entries[key]
}

// Entries returns the entries in order of their keys.
func (f *File) Entries() []*Entry {
	return slices.SortedFunc(maps.Values(f.entries), func(a, b *Entry) int {
		return strings.Compare(a.Key, b.Key)
	})
}
