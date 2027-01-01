// Closing the window the editor is in.

package ludwig

import (
	"fmt"
	"path/filepath"
	"strings"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// MsgNotAllSaved is shown when closing the window stops at a file that could
// not be saved.
const MsgNotAllSaved text.Error = "Not everything could be saved, so the window has been left open."

// closeCommand quits, as the user has asked for the window to be closed,
// unless settleEdits stops it.
func closeCommand(frame *Frame, fs *FileState) (*Frame, bool) {
	shown, settled, err := settleEdits(frame, fs)
	recorder.broughtTo(frame, shown, recordedPlaceOf(shown.Dot))
	if !settled {
		ShowMessage(err)
		return shown, err == nil
	}
	return quitCommand(shown, fs)
}

// settleEdits asks what to do with any unsaved edits, and saves them or marks
// them as not wanted. It reports whether that is done, rather than cancelled
// or, with an error, stopped by a file that cannot be saved. The frame it
// returns is the one the user was last shown.
func settleEdits(frame *Frame, fs *FileState) (shown *Frame, settled bool, err error) {
	var savable, discarded []*Frame
	for span := range spans.frames() {
		switch f := span.Frame; {
		case !hasUnsavedEdits(f):
		case f.OutputFile != 0:
			savable = append(savable, f)
		default:
			frame = f
			question := fmt.Sprintf("%s has no output file. D(iscard) its edits,C(ancel)", span.Name)
			if askOnClose(f, question, "D") == 0 {
				return frame, false, nil
			}
			discarded = append(discarded, f)
		}
	}
	if len(savable) > 0 {
		what := fmt.Sprintf("%d files", len(savable))
		if len(savable) == 1 {
			what = filepath.Base(savable[0].outputFileObj().Filename)
		}
		switch askOnClose(frame, fmt.Sprintf("Save changes to %s? S(ave),D(iscard),C(ancel)", what), "SD") {
		case 0:
			return frame, false, nil
		case 'D':
			discarded = append(discarded, savable...)
		case 'S':
			for _, f := range savable {
				if !fs.command(f, CmdFileSave, LeadParamNone, 1, nil, nil, true) {
					return frame, false, MsgNotAllSaved
				}
			}
		}
	}
	for _, f := range discarded {
		f.TextModified = false
	}
	return frame, true, nil
}

// hasUnsavedEdits reports whether closing the window would lose text typed in
// frame. A frame with no file counts, unless it is empty, as what is in it is
// kept nowhere else. The editor's own frames do not.
func hasUnsavedEdits(frame *Frame) bool {
	if !frame.TextModified || frame.Options.Has(text.OptSpecialFrame) {
		return false
	}
	return frame.InputFile != 0 || frame.OutputFile != 0 || frame.FirstLine().Next() != nil
}

// askOnClose shows frame and asks question until it is answered with one of
// the letters in answers, which it returns, or cancelled, when it returns 0.
// Asking for a file to be opened cancels it.
func askOnClose(frame *Frame, question, answers string) rune {
	ScreenBeep()
	for {
		Screen.Fixup(frame)
		Screen.messageText(question)
		terminal.MoveCurs(dotScreenCol(frame), frame.Dot.Line.ScrRowNr())
		key := terminal.GetKey()
		Screen.ClearMsgs(false)
		if terminal.Interrupted() {
			return 0
		}
		switch upper := text.KeyToUpper(key); {
		case key == terminal.OpenKey:
			terminal.TakeBackKey(key)
			return 0
		case upper == 'C', key == terminal.ESC:
			return 0
		case !terminal.IsSpecialKey(key) && strings.ContainsRune(answers, rune(upper)):
			return rune(upper)
		case !terminal.IsSpecialKey(key):
			ScreenBeep()
		}
	}
}
