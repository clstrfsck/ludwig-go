package window

import (
	"io/fs"

	"github.com/hajimehoshi/ebiten/v2"
)

// droppedNames returns the full names of the files dropped on the window, which
// Ebitengine gives as the root of a file system.
func droppedNames(dropped fs.FS) []string {
	// What it could read is still worth opening after an error.
	entries, _ := fs.ReadDir(dropped, ".")
	var names []string
	for _, entry := range entries {
		if file, ok := entry.(ebiten.AbsPather); ok {
			names = append(names, file.AbsPath())
		}
	}
	return names
}
