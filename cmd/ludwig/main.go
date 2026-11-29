/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         LUDWIG
//
// Description:  LUDWIG startup and shutdown.   Organize the timing of
//               the session, and the other general details.

package main

import (
	"os"

	. "ludwig-go/internal/ludwig"
)

func progWindup(setHangup bool) {
	Hangup = setHangup

	// DISABLE EVERYTHING TO DO WITH VDU'S AND INTERACTIVE USERS.
	// THIS IS BECAUSE VDU_FREE MUST HAVE BEEN INVOKED BEFORE
	// THIS EXIT HANDLER WAS, HENCE THE VDU IS NO LONGER AVAIL.

	LudwigMode = LudwigBatch
	Screen.Frame = nil
	Screen.TopLine = nil
	Screen.BotLine = nil
	TtControlC = false
	ExitAbort = false

	// WIND OUT EVERYTHING FOR THE USER -- Gee that's nice of us!

	QuitCloseFiles()
}

func startUp(argv []string) (*FrameObject, *Editor, bool) {
	const frameNameCmd = "COMMAND"
	const frameNameHeap = "HEAP"
	const frameNameOops = "OOPS"

	ed := NewEditor()

	for _, arg := range argv {
		if len(arg) > FileNameLen {
			Screen.Message(MsgParameterTooLong)
			return nil, nil, false
		}
	}

	// Open the files.
	var ok bool
	if FileSlots.Files[1], FileSlots.Files[2], ok = FileCreateOpen(argv[1:], ParseCommand, FileSlots.Files[1], FileSlots.Files[2]); !ok {
		return nil, nil, false
	}
	Screen.Defaults.SetRegularTabStops(FileData.TabWidth)

	CmdTable.LoadKeysAndNames(FileData.OldCmds)

	// Try to get started on the terminal.  If this fails assume carry on
	// in BATCH mode.
	LudwigMode = LudwigBatch
	if colors, ok := VduInit(&TerminalInfo); ok {
		Screen.Defaults.ScrWidth = TerminalInfo.Width
		Screen.Defaults.ScrHeight = TerminalInfo.Height
		Screen.Defaults.MarginRight = TerminalInfo.Width
		//        if (trmflags_v_hard & tt_capabilities) {
		//            ludwig_mode = ludwig_mode_type::ludwig_hardcopy;
		//        } else
		{
			LudwigMode = LudwigScreen
			VduNewIntroducer(CommandIntroducer)
		}
		if colors != nil {
			SyntaxInit(colors)
		}
	}
	// Set the scr_msg_row as one more than the terminal height (which may
	// be zero). This avoids any need for special checks about Ludwig being
	// in Screen mode before clearing messages.

	Screen.MsgRow = TerminalInfo.Height + 1

	// Create the automatically defined frames: COMMAND, HEAP, OOPS and LUDWIG.
	// Save pointers to frames for use in later frame routines.

	oopsFrame, oopsOk := FrameEdit(nil, frameNameOops)
	if !oopsOk {
		return nil, nil, false
	}
	if !FrameSetHeight(oopsFrame, Screen.Defaults.ScrHeight, true) {
		return nil, nil, false
	}
	oopsFrame.SpaceLimit = MaxSpace     // Big !
	oopsFrame.SpaceLeft = MaxSpace - 50 // Big ! - space for <eop> line !!
	oopsFrame.Options.Set(OptSpecialFrame)

	cmdFrame, cmdOk := FrameEdit(nil, frameNameCmd)
	if !cmdOk {
		return nil, nil, false
	}
	cmdFrame.Options.Set(OptSpecialFrame)

	heapFrame, heapOk := FrameEdit(nil, frameNameHeap)
	if !heapOk {
		return nil, nil, false
	}
	heapFrame.Options.Set(OptSpecialFrame)

	currentFrame, currentFrameOk := FrameEdit(nil, DefaultFrameName)
	if !currentFrameOk {
		return nil, nil, false
	}

	if LudwigMode == LudwigScreen {
		Screen.Fixup(currentFrame)
	}

	// Load the key definitions.

	if LudwigMode == LudwigScreen {
		UserKeyInitialize()
	}

	// Hook our input and output files into the current frame.
	if FileSlots.Files[1] != nil {
		currentFrame.InputFile = 1
		FileSlots.Frames[1] = currentFrame
	}
	if FileSlots.Files[2] != nil {
		currentFrame.OutputFile = 2
		FileSlots.Frames[2] = currentFrame
	}

	// Load the input file.

	if LudwigMode != LudwigBatch {
		Screen.Message(MsgCopyrightAndLoadingFile)
		if LudwigMode == LudwigScreen {
			VduFlush()
		}
	}
	if !FilePage(currentFrame) {
		return nil, nil, false
	}
	if LudwigMode != LudwigBatch {
		Screen.ClearMsgs(false)
	}
	if LudwigMode == LudwigScreen {
		Screen.Fixup(currentFrame)
	}

	// Execute the user's initialization string.
	ed.SetFrames(cmdFrame, heapFrame, oopsFrame)
	if FileData.Initial != "" {
		if LudwigMode == LudwigScreen {
			VduFlush()
		}
		tparam := &TParObject{
			Len: len(FileData.Initial),
			Dlm: TpdExact,
			Str: NewStrObjectFrom(FileData.Initial),
		}
		var ok bool
		if currentFrame, ok = Execute(
			currentFrame,
			ed,
			CmdFileExecute,
			LeadParamNone,
			1,
			tparam,
			true,
		); !ok {
			if ExitAbort {
				// something is wrong, but let the user continue anyway!
				if LudwigMode != LudwigBatch {
					ScreenBeep()
				}
				ExitAbort = false
			}
		}
	}

	// Set the Abort Flag now.  This will suppress spurious start-up messages
	LudwigAborted = true
	return currentFrame, ed, true
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			VduFree() // Try to get us back to a sane state on-screen
			progWindup(false)
			panic(r) // Re-panic to show stack trace
		}
	}()
	SysInitSig()
	ValueInitializations()
	// Parse command line, get files attached, etc.
	if currentFrame, ed, ok := startUp(os.Args); ok {
		ExecuteImmed(currentFrame, ed)
		SysExitSuccess()
	}
	if LudwigAborted {
		SysExitFailure()
	}
	SysExitSuccess()
}
