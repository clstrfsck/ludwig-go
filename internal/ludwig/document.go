// Telling the terminal what is being edited.

package ludwig

import (
	"path/filepath"

	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// editedFileObj returns the file that frame is said to edit: the one it is
// written to, or else the one it is read from, or nil if it has neither.
func editedFileObj(frame *Frame) *files.File {
	if f := frame.outputFileObj(); f != nil {
		return f
	}
	return frame.inputFileObj()
}

// showDocument tells the terminal which file frame edits, for a window's
// title. If typing is set, text is being typed into the frame.
func showDocument(frame *Frame, typing bool) {
	name := ""
	if f := editedFileObj(frame); f != nil {
		name = filepath.Base(f.Filename)
	}
	typing = typing && !frame.Options.Has(text.OptSpecialFrame)
	terminal.SetDocument(name, typing || hasUnsavedEdits(frame))
}
