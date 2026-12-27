package window

import (
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
)

// droppedFS is a file system whose entries know their full names.
type droppedFS struct{ fstest.MapFS }

type droppedEntry struct{ fs.DirEntry }

func (e droppedEntry) AbsPath() string { return "/somewhere/" + e.Name() }

func (d droppedFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := d.MapFS.ReadDir(name)
	for i := range entries {
		entries[i] = droppedEntry{entries[i]}
	}
	return entries, err
}

func TestDroppedNames(t *testing.T) {
	files := fstest.MapFS{"a b.txt": {}, "dir/c.txt": {}}
	assert.Equal(t, []string{"/somewhere/a b.txt", "/somewhere/dir"}, droppedNames(droppedFS{files}))
	assert.Empty(t, droppedNames(files), "a file with no full name cannot be edited")
}
