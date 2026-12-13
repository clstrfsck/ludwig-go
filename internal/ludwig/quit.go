// Quit Ludwig

package ludwig

import (
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// Messages shown while quitting.
const (
	MsgAbort      text.Error = "Aborted. Output Files may be CORRUPTED"
	MsgQuitting   text.Error = "Quitting."
	MsgNotRenamed text.Error = "Output Files have '-lw*' appended to filename"

	noOutputFileMsg = "This frame has no output file--are you sure you want to QUIT? "
)

// quitCommand handles the quit command
func quitCommand(frame *Frame, fs *FileState) (*Frame, bool) {
	if terminal.LudwigMode != terminal.LudwigBatch {
	spanLoop:
		for span := range spans.frames() {
			modified := span.Frame
			if !modified.TextModified || modified.OutputFile != 0 || modified.InputFile == 0 {
				continue
			}
			// Show the user the unsaved frame, and leave them in it if they
			// decline to quit.
			modified.Dot = text.MarkCreate(
				modified.Marks[text.MarkModified].Line,
				modified.Marks[text.MarkModified].Col,
				modified.Dot,
			)
			if terminal.LudwigMode == terminal.LudwigScreen {
				Screen.Fixup(modified)
			}
			ScreenBeep()
			switch Screen.verify(modified, noOutputFileMsg) {
			case verifyReplyAlways:
				break spanLoop
			case verifyReplyNo, verifyReplyQuit:
				ExitAbort = true
				return modified, false
			}
		}
	}
	if unwritable, err := findUnwritableText(fs); err != nil {
		// Quitting would leave the file unwritten and lose the changes, so
		// stay, with Dot on the character, for the user to deal with.
		ShowMessage(err)
		if terminal.LudwigMode == terminal.LudwigScreen {
			Screen.Fixup(unwritable)
		}
		ExitAbort = true
		return unwritable, false
	}
	Screen.unload()
	if terminal.LudwigMode != terminal.LudwigBatch {
		ShowMessage(MsgQuitting)
	}
	if terminal.LudwigMode == terminal.LudwigScreen {
		terminal.Flush()
	}
	LudwigAborted = false
	if !QuitCloseFiles(fs) {
		files.ExitFailure()
	}
	files.ExitSuccess()
	return frame, true // Given the exit above, this shouldn't happen
}

// findUnwritableText checks that the text of every modified frame can be
// written in its output file's encoding. If one cannot, it moves that
// frame's Dot to the first character that cannot be written and returns the
// frame and the error to report.
func findUnwritableText(fs *FileState) (*Frame, error) {
	for span := range spans.frames() {
		f := span.Frame
		if !f.TextModified || f.OutputFile == 0 || fs.Files[f.OutputFile] == nil {
			continue
		}
		out := fs.Files[f.OutputFile]
		for line := range f.Lines() {
			if line.Next() == nil {
				break
			}
			if col := files.UnencodableColumn(out, line.Str, line.Used); col > 0 {
				f.Dot = text.MarkCreate(line, col, f.Dot)
				return f, files.CheckEncodable(out, line.Str, line.Used)
			}
		}
	}
	return nil, nil
}

// doFrame handles closing files for a single frame
func doFrame(fs *FileState, f *Frame) bool {
	if f.OutputFile == 0 {
		return true
	}
	if fs.Files[f.OutputFile] == nil {
		return true
	}
	// Wind out and close the associated input file
	if !fs.windthru(f, true) {
		return false
	}
	if f.InputFile != 0 {
		if fs.Files[f.InputFile] != nil {
			var ok bool
			if fs.Files[f.InputFile], ok = fileCloseDelete(fs.Files[f.InputFile], false, true); !ok {
				return false
			}
			f.detachInput()
		}
	}
	// Close the output file
	result := true
	if !LudwigAborted {
		fs.Files[f.OutputFile], result = fileCloseDelete(fs.Files[f.OutputFile], !f.TextModified, f.TextModified)
	}
	f.detachOutput()
	return result
}

func closeAllFiles(fs *FileState) bool {
	for span := range spans.frames() {
		if !doFrame(fs, span.Frame) {
			return false
		}
	}

	// Close all remaining files
	if !LudwigAborted {
		for fileIndex := 1; fileIndex <= maxFiles; fileIndex++ {
			if fs.Files[fileIndex] != nil {
				var ok bool
				if fs.Files[fileIndex], ok = fileCloseDelete(fs.Files[fileIndex], false, true); !ok {
					return false
				}
			}
		}
	}
	return true
}

// QuitCloseFiles closes all files during quit
// THIS ROUTINE DOES BOTH THE NORMAL "Q" COMMAND, AND ALSO IS CALLED AS PART
// OF THE LUDWIG "PROG_WINDUP" SEQUENCE. THUS BY TYPING "^Y EXIT" USERS MAY
// SAFELY ABORT LUDWIG AND NOT LOSE ANY FILES.
//
// It reports whether every file was written and closed.
func QuitCloseFiles(fs *FileState) bool {
	closed := closeAllFiles(fs)

	// Now free up the VDU, thus re-setting anything we have changed
	if !vduFreeFlag { // Has it been called already?
		terminal.Free()
		vduFreeFlag = true // Well it has now
		terminal.LudwigMode = terminal.LudwigBatch
	}
	if LudwigAborted {
		ShowMessage(MsgNotRenamed)
		ShowMessage(MsgAbort)
	}
	return closed
}
