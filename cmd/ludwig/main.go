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

	"ludwig-go/internal/files"
	. "ludwig-go/internal/ludwig"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func progWindup(ed *Editor, setHangup bool) {
	Hangup = setHangup

	// DISABLE EVERYTHING TO DO WITH VDU'S AND INTERACTIVE USERS.
	// THIS IS BECAUSE VDU_FREE MUST HAVE BEEN INVOKED BEFORE
	// THIS EXIT HANDLER WAS, HENCE THE VDU IS NO LONGER AVAIL.

	terminal.LudwigMode = terminal.LudwigBatch
	Screen.Frame = nil
	Screen.TopLine = nil
	Screen.BotLine = nil
	TtControlC = false
	ExitAbort = false

	// WIND OUT EVERYTHING FOR THE USER -- Gee that's nice of us!

	QuitCloseFiles(ed.Files())
}

func startUp(ed *Editor, argv []string) (*Frame, bool) {
	const frameNameCmd = "COMMAND"
	const frameNameHeap = "HEAP"
	const frameNameOops = "OOPS"

	for _, arg := range argv {
		if len(arg) > files.FileNameLen {
			Screen.Message(MsgParameterTooLong)
			return nil, false
		}
	}

	// Open the files.
	var err error
	if ed.Files().Files[1], ed.Files().Files[2], err = FileCreateOpen(argv[1:], files.ParseCommand, ed.Files().Files[1], ed.Files().Files[2]); err != nil {
		Screen.Message(err)
		return nil, false
	}
	Screen.Defaults.SetRegularTabStops(FileData.TabWidth)

	CmdTable.LoadKeysAndNames(FileData.OldCmds)

	// Try to get started on the terminal.  If this fails assume carry on
	// in BATCH mode.
	terminal.LudwigMode = terminal.LudwigBatch
	if colors, ok := terminal.Init(&terminal.TerminalInfo, FileData.Highlighting); ok {
		Screen.Defaults.ScrWidth = terminal.TerminalInfo.Width
		Screen.Defaults.ScrHeight = terminal.TerminalInfo.Height
		Screen.Defaults.MarginRight = terminal.TerminalInfo.Width
		//        if (trmflags_v_hard & tt_capabilities) {
		//            ludwig_mode = ludwig_mode_type::ludwig_hardcopy;
		//        } else
		{
			terminal.LudwigMode = terminal.LudwigScreen
			terminal.NewIntroducer(CommandIntroducer)
		}
		if colors != nil {
			SyntaxInit(colors)
		}
	}
	// Set the scr_msg_row as one more than the terminal height (which may
	// be zero). This avoids any need for special checks about Ludwig being
	// in Screen mode before clearing messages.

	Screen.MsgRow = terminal.TerminalInfo.Height + 1

	// Create the automatically defined frames: COMMAND, HEAP, OOPS and LUDWIG.
	// Save pointers to frames for use in later frame routines.

	oopsFrame, oopsOk := FrameEdit(nil, frameNameOops)
	if !oopsOk {
		return nil, false
	}
	if err := oopsFrame.SetHeight(Screen.Defaults.ScrHeight, true); err != nil {
		Screen.Message(err)
		return nil, false
	}
	oopsFrame.SpaceLimit = MaxSpace     // Big !
	oopsFrame.SpaceLeft = MaxSpace - 50 // Big ! - space for <eop> line !!
	oopsFrame.Options.Set(text.OptSpecialFrame)

	cmdFrame, cmdOk := FrameEdit(nil, frameNameCmd)
	if !cmdOk {
		return nil, false
	}
	cmdFrame.Options.Set(text.OptSpecialFrame)

	heapFrame, heapOk := FrameEdit(nil, frameNameHeap)
	if !heapOk {
		return nil, false
	}
	heapFrame.Options.Set(text.OptSpecialFrame)

	currentFrame, currentFrameOk := FrameEdit(nil, DefaultFrameName)
	if !currentFrameOk {
		return nil, false
	}

	if terminal.LudwigMode == terminal.LudwigScreen {
		Screen.Fixup(currentFrame)
	}

	// Load the key definitions.

	if terminal.LudwigMode == terminal.LudwigScreen {
		UserKeyInitialize()
	}

	// Hook our input and output files into the current frame.
	if ed.Files().Files[1] != nil {
		ed.Files().Attach(1, currentFrame)
	}
	if ed.Files().Files[2] != nil {
		ed.Files().Attach(2, currentFrame)
	}

	// Load the input file.

	if terminal.LudwigMode != terminal.LudwigBatch {
		Screen.Message(MsgCopyrightAndLoadingFile)
		if terminal.LudwigMode == terminal.LudwigScreen {
			terminal.Flush()
		}
	}
	if !ed.Files().Page(currentFrame) {
		return nil, false
	}
	if terminal.LudwigMode != terminal.LudwigBatch {
		Screen.ClearMsgs(false)
	}
	if terminal.LudwigMode == terminal.LudwigScreen {
		Screen.Fixup(currentFrame)
	}

	// Execute the user's initialization string.
	ed.SetFrames(cmdFrame, heapFrame, oopsFrame)
	if FileData.Initial != "" {
		if terminal.LudwigMode == terminal.LudwigScreen {
			terminal.Flush()
		}
		tparam := &text.TPar{
			Len: len(FileData.Initial),
			Dlm: text.TpdExact,
			Str: text.NewStrFrom(FileData.Initial),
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
				if terminal.LudwigMode != terminal.LudwigBatch {
					ScreenBeep()
				}
				ExitAbort = false
			}
		}
	}

	// Set the Abort Flag now.  This will suppress spurious start-up messages
	LudwigAborted = true
	return currentFrame, true
}

func main() {
	ed := NewEditor()
	defer func() {
		if r := recover(); r != nil {
			terminal.Free() // Try to get us back to a sane state on-screen
			progWindup(ed, false)
			panic(r) // Re-panic to show stack trace
		}
	}()
	files.InitSig()
	ValueInitializations()
	// Parse command line, get files attached, etc.
	if currentFrame, ok := startUp(ed, os.Args); ok {
		ExecuteImmed(currentFrame, ed)
		files.ExitSuccess()
	}
	if LudwigAborted {
		files.ExitFailure()
	}
	files.ExitSuccess()
}
