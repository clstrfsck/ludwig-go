// Telling the terminal what is being edited.

package ludwig

import (
	"path/filepath"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// showDocument tells the terminal which file frame edits, for a window's
// title. If typing is set, text is being typed into the frame.
func showDocument(frame *Frame, typing bool) {
	name := ""
	if f := frame.outputFileObj(); f != nil {
		name = filepath.Base(f.Filename)
	} else if f := frame.inputFileObj(); f != nil {
		name = filepath.Base(f.Filename)
	}
	typing = typing && !frame.Options.Has(text.OptSpecialFrame)
	terminal.SetDocument(name, typing || hasUnsavedEdits(frame))
}
