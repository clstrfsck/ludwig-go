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

const (
	noOutputFileMsg = "This frame has no output file--are you sure you want to QUIT? "
)

// QuitCommand handles the quit command
func QuitCommand(frame *FrameObject) (*FrameObject, bool) {
	if LudwigMode != LudwigBatch {
	spanLoop:
		for span := range Spans.Frames() {
			modified := span.Frame
			if !modified.TextModified || modified.OutputFile != 0 || modified.InputFile == 0 {
				continue
			}
			// Show the user the unsaved frame, and leave them in it if they
			// decline to quit.
			modified.Dot = MarkCreate(
				modified.Marks[MarkModified].Line,
				modified.Marks[MarkModified].Col,
				modified.Dot,
			)
			if LudwigMode == LudwigScreen {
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
	if LudwigMode != LudwigBatch {
		Screen.Message(MsgQuitting)
	}
	if LudwigMode == LudwigScreen {
		VduFlush()
	}
	LudwigAborted = false
	QuitCloseFiles()
	SysExitSuccess()
	return frame, true // Given the exit above, this shouldn't happen
}

// doFrame handles closing files for a single frame
func doFrame(f *FrameObject) bool {
	if f.OutputFile == 0 {
		return true
	}
	if FileSlots.Files[f.OutputFile] == nil {
		return true
	}
	// Wind out and close the associated input file
	if !FileWindthru(f, true) {
		return false
	}
	if f.InputFile != 0 {
		if FileSlots.Files[f.InputFile] != nil {
			var ok bool
			if FileSlots.Files[f.InputFile], ok = FileCloseDelete(FileSlots.Files[f.InputFile], false, true); !ok {
				return false
			}
			f.DetachInput()
		}
	}
	// Close the output file
	result := true
	if !LudwigAborted {
		FileSlots.Files[f.OutputFile], result = FileCloseDelete(FileSlots.Files[f.OutputFile], !f.TextModified, f.TextModified)
	}
	f.DetachOutput()
	return result
}

func closeAllFiles() {
	for span := range Spans.Frames() {
		if !doFrame(span.Frame) {
			return
		}
	}

	// Close all remaining files
	if !LudwigAborted {
		for fileIndex := 1; fileIndex <= MaxFiles; fileIndex++ {
			if FileSlots.Files[fileIndex] != nil {
				var ok bool
				if FileSlots.Files[fileIndex], ok = FileCloseDelete(FileSlots.Files[fileIndex], false, true); !ok {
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
func QuitCloseFiles() {
	closeAllFiles()

	// Now free up the VDU, thus re-setting anything we have changed
	if !VduFreeFlag { // Has it been called already?
		VduFree()
		VduFreeFlag = true // Well it has now
		LudwigMode = LudwigBatch
	}
	if LudwigAborted {
		Screen.Message(MsgNotRenamed)
		Screen.Message(MsgAbort)
	}
}
