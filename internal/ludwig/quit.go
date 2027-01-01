// Quit Ludwig

package ludwig

import (
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// Messages shown while quitting.
const (
	MsgQuitting text.Error = "Quitting."

	MsgStoppedEditsKept   text.Error = "Ludwig stopped without quitting. The original files are unchanged;"
	MsgEditsKeptIn        text.Error = "the edits have been kept in:"
	MsgCommandInterrupted text.Error = "An interrupted command may be incomplete."
	MsgStoppedNoneToKeep  text.Error = "Ludwig stopped without quitting; there were no edited files to keep."

	noOutputFileMsg = "This frame has no output file--are you sure you want to QUIT? "
)

// losesEditsToKeep reports whether quitting would lose edits that the user may
// have meant to keep, as the frame has no output file. Text in a frame that never
// had a file is not meant to be kept, except in LUDWIG, which the user may be in
// only because Ludwig was started with no file.
func (frame *Frame) losesEditsToKeep() bool {
	switch {
	case !frame.TextModified || frame.OutputFile != 0:
		return false
	case frame.Options.Has(text.OptSpecialFrame):
		// COMMAND has a file only while FX reads it.
		return frame.InputFile != 0
	case frame.hadFile:
		return true
	}
	return frame.Span.Name == DefaultFrameName && !frame.isEmpty()
}

// quitCommand handles the quit command
func quitCommand(frame *Frame, fs *FileState) (*Frame, bool) {
	if terminal.LudwigMode != terminal.LudwigBatch {
	spanLoop:
		for span := range spans.frames() {
			modified := span.Frame
			if !modified.losesEditsToKeep() {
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

// keptFiles collects, as an abort closes the files, the temporary files it
// keeps the edits in and the files it could not keep. They are reported once
// the terminal is free, as a message shown on the screen before then would
// vanish with it.
type keptFiles struct {
	names    []string
	failures []error
}

// abandon closes fp as files.Abandon does, keeping what was written to an
// output file under its temporary name.
func (k *keptFiles) abandon(fp *files.File) (*files.File, bool) {
	kept, err := files.Abandon(fp)
	if err != nil {
		k.failures = append(k.failures, err)
		return fp, false
	}
	if kept {
		k.names = append(k.names, fp.Tnm)
	}
	return nil, true
}

// report tells the user where the edits are, giving each temporary file a
// line of its own, as their names can be long.
func (k *keptFiles) report() {
	if len(k.names) == 0 && len(k.failures) == 0 {
		ShowMessage(MsgStoppedNoneToKeep)
		return
	}
	ShowMessage(MsgStoppedEditsKept)
	if len(k.names) > 0 {
		ShowMessage(MsgEditsKeptIn)
		for _, name := range k.names {
			showMessageText("  " + files.DisplayPath(name))
		}
	}
	for _, err := range k.failures {
		ShowMessage(err)
	}
	ShowMessage(MsgCommandInterrupted)
}

// doFrame handles closing files for a single frame
func doFrame(fs *FileState, f *Frame, kept *keptFiles) bool {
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
			if fs.Files[f.InputFile], ok = fileCloseDelete(fs.Files[f.InputFile], false, !LudwigAborted); !ok {
				return false
			}
			f.detachInput()
		}
	}
	// Close the output file
	var result bool
	if LudwigAborted {
		fs.Files[f.OutputFile], result = kept.abandon(fs.Files[f.OutputFile])
	} else {
		fs.Files[f.OutputFile], result = fileCloseDelete(fs.Files[f.OutputFile], !f.TextModified, f.TextModified)
	}
	f.detachOutput()
	return result
}

// closeAllFiles closes every file, writing out the frames that have output
// files. A normal quit stops at the first file that cannot be closed, so
// that the user can deal with it; an abort carries on, to save as much as
// it can, and returns what it kept.
func closeAllFiles(fs *FileState) (bool, *keptFiles) {
	kept := &keptFiles{}
	closed := true
	for span := range spans.frames() {
		if !doFrame(fs, span.Frame, kept) {
			if !LudwigAborted {
				return false, kept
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
			fs.Files[fileIndex], ok = kept.abandon(fs.Files[fileIndex])
		} else if fs.Files[fileIndex], ok = fileCloseDelete(fs.Files[fileIndex], false, true); !ok {
			return false, kept
		}
		closed = closed && ok
	}
	return closed, kept
}

// QuitCloseFiles closes all files, for the Q command and also when the
// editor winds up after a failure, so that no file is lost either way. It
// reports whether every file was written and closed.
func QuitCloseFiles(fs *FileState) bool {
	closed, kept := closeAllFiles(fs)

	// Now free up the VDU, thus re-setting anything we have changed
	if !vduFreeFlag { // Has it been called already?
		terminal.Free()
		vduFreeFlag = true // Well it has now
		terminal.LudwigMode = terminal.LudwigBatch
	}
	if LudwigAborted {
		kept.report()
	}
	return closed
}
