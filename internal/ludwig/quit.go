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
	var result bool
	if LudwigAborted {
		fs.Files[f.OutputFile], result = fileAbandon(fs.Files[f.OutputFile])
	} else {
		fs.Files[f.OutputFile], result = fileCloseDelete(fs.Files[f.OutputFile], !f.TextModified, f.TextModified)
	}
	f.detachOutput()
	return result
}

// fileAbandon closes fp as files.Abandon does, keeping what was written to an
// output file under its temporary name.
func fileAbandon(fp *files.File) (*files.File, bool) {
	if err := files.Abandon(fp); err != nil {
		ShowMessage(err)
		return fp, false
	}
	return nil, true
}

// closeAllFiles closes every file, writing out the frames that have output
// files. A normal quit stops at the first file that cannot be closed, so
// that the user can deal with it; an abort carries on, to save as much as
// it can.
func closeAllFiles(fs *FileState) bool {
	closed := true
	for span := range spans.frames() {
		if !doFrame(fs, span.Frame) {
			if !LudwigAborted {
				return false
			}
			closed = false
		}
	}

	for fileIndex := 1; fileIndex <= maxFiles; fileIndex++ {
		if fs.Files[fileIndex] == nil {
			continue
		}
		var ok bool
		if LudwigAborted {
			fs.Files[fileIndex], ok = fileAbandon(fs.Files[fileIndex])
		} else if fs.Files[fileIndex], ok = fileCloseDelete(fs.Files[fileIndex], false, true); !ok {
			return false
		}
		closed = closed && ok
	}
	return closed
}

// QuitCloseFiles closes all files, for the Q command and also when the
// editor winds up after a failure, so that no file is lost either way. It
// reports whether every file was written and closed.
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
