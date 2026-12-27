// Frames whose text commands may not change.

package ludwig

import (
	"fmt"

	"ludwig-go/internal/text"
)

// editsWhen reports whether a command, run in frame with the leading parameter
// rept, changes the frame's text or gives it a file. fromSpan is as for
// Execute.
type editsWhen func(frame *Frame, rept LeadParam, fromSpan bool) bool

func always(*Frame, LeadParam, bool) bool { return true }

// unlessMinus is for the file commands that open a file, and that "-" makes
// close one.
func unlessMinus(_ *Frame, rept LeadParam, _ bool) bool { return rept != LeadParamMinus }

// textEdits is for I and O, which in the old command set only switch modes
// when typed.
func textEdits(_ *Frame, _ LeadParam, fromSpan bool) bool {
	return !FileData.OldCmds || fromSpan
}

// returnEdits is for RETURN where it splits the line. arrowCommand refuses it
// where it would add a line at the end.
func returnEdits(frame *Frame, _ LeadParam, _ bool) bool {
	return editMode == modeInsert && frame.Options.Has(text.OptNewLine)
}

// commandModeEdits is for the command that switches command mode, which types
// the command introducer unless it has a mode to switch.
func commandModeEdits(_ *Frame, rept LeadParam, _ bool) bool {
	return rept != LeadParamMinus && editMode != modeCommand
}

// editsFrame reports whether command would change the text of frame, the one
// it is run in. A command that changes another frame's text as well, such as
// ST, or that only sometimes comes to change it, such as EP, checks that
// itself.
func editsFrame(frame *Frame, command Commands, rept LeadParam, fromSpan bool) bool {
	edits := commandEdits[command]
	return edits != nil && edits(frame, rept, fromSpan)
}

// refusesEdits reports whether commands may not change frame's text. The
// editor itself still can.
func refusesEdits(frame *Frame) bool {
	return frame.Options.Has(text.OptReadOnly)
}

// checkEditable returns the error for an edit to frame if it refuses them.
func checkEditable(frame *Frame) error {
	if refusesEdits(frame) {
		return readOnlyError(frame)
	}
	return nil
}

func readOnlyError(frame *Frame) error {
	return text.Error(fmt.Sprintf("Frame %s is read-only.", frame.Span.Name))
}
