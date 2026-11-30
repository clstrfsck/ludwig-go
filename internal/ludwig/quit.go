/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         QUIT
//
// Description:  Quit Ludwig

package ludwig

import (
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

const (
	MsgAbort      text.Error = "Aborted. Output Files may be CORRUPTED"
	MsgQuitting   text.Error = "Quitting."
	MsgNotRenamed text.Error = "Output Files have '-lw*' appended to filename"

	noOutputFileMsg = "This frame has no output file--are you sure you want to QUIT? "
)

// QuitCommand handles the quit command
func QuitCommand(frame *Frame, fs *FileState) (*Frame, bool) {
	if terminal.LudwigMode != terminal.LudwigBatch {
	spanLoop:
		for span := range Spans.Frames() {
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
			switch Screen.Verify(modified, noOutputFileMsg) {
			case VerifyReplyAlways:
				break spanLoop
			case VerifyReplyNo, VerifyReplyQuit:
				ExitAbort = true
				return modified, false
			}
		}
	}
	Screen.Unload()
	if terminal.LudwigMode != terminal.LudwigBatch {
		Screen.Message(MsgQuitting)
	}
	if terminal.LudwigMode == terminal.LudwigScreen {
		terminal.Flush()
	}
	LudwigAborted = false
	QuitCloseFiles(fs)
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
	if !fs.Windthru(f, true) {
		return false
	}
	if f.InputFile != 0 {
		if fs.Files[f.InputFile] != nil {
			var ok bool
			if fs.Files[f.InputFile], ok = FileCloseDelete(fs.Files[f.InputFile], false, true); !ok {
				return false
			}
			f.DetachInput()
		}
	}
	// Close the output file
	result := true
	if !LudwigAborted {
		fs.Files[f.OutputFile], result = FileCloseDelete(fs.Files[f.OutputFile], !f.TextModified, f.TextModified)
	}
	f.DetachOutput()
	return result
}

func closeAllFiles(fs *FileState) {
	for span := range Spans.Frames() {
		if !doFrame(fs, span.Frame) {
			return
		}
	}

	// Close all remaining files
	if !LudwigAborted {
		for fileIndex := 1; fileIndex <= MaxFiles; fileIndex++ {
			if fs.Files[fileIndex] != nil {
				var ok bool
				if fs.Files[fileIndex], ok = FileCloseDelete(fs.Files[fileIndex], false, true); !ok {
					return
				}
			}
		}
	}
}

// QuitCloseFiles closes all files during quit
// THIS ROUTINE DOES BOTH THE NORMAL "Q" COMMAND, AND ALSO IS CALLED AS PART
// OF THE LUDWIG "PROG_WINDUP" SEQUENCE. THUS BY TYPING "^Y EXIT" USERS MAY
// SAFELY ABORT LUDWIG AND NOT LOSE ANY FILES.
func QuitCloseFiles(fs *FileState) {
	closeAllFiles(fs)

	// Now free up the VDU, thus re-setting anything we have changed
	if !VduFreeFlag { // Has it been called already?
		terminal.Free()
		VduFreeFlag = true // Well it has now
		terminal.LudwigMode = terminal.LudwigBatch
	}
	if LudwigAborted {
		Screen.Message(MsgNotRenamed)
		Screen.Message(MsgAbort)
	}
}
