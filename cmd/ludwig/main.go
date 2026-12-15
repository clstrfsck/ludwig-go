// Command ludwig is the Ludwig text editor. It handles start-up and
// shutdown, organising the timing of the session and the other general
// details, and hands the editing itself to internal/ludwig.
package main

import (
	"fmt"
	"os"

	"ludwig-go/internal/files"
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/ludwig"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func progWindup(ed *ludwig.Editor, setHangup bool) {
	ludwig.Hangup = setHangup

	// DISABLE EVERYTHING TO DO WITH VDU'S AND INTERACTIVE USERS.
	// THIS IS BECAUSE VDU_FREE MUST HAVE BEEN INVOKED BEFORE
	// THIS EXIT HANDLER WAS, HENCE THE VDU IS NO LONGER AVAIL.

	terminal.LudwigMode = terminal.LudwigBatch
	ludwig.Screen.Frame = nil
	ludwig.Screen.TopLine = nil
	ludwig.Screen.BotLine = nil
	terminal.ClearInterrupt()
	ludwig.ExitAbort = false

	// WIND OUT EVERYTHING FOR THE USER -- Gee that's nice of us!

	ludwig.QuitCloseFiles(ed.Files())
}

func startUp(ed *ludwig.Editor, argv []string) (*ludwig.Frame, bool) {
	const frameNameCmd = "COMMAND"
	const frameNameHeap = "HEAP"
	const frameNameOops = "OOPS"

	for _, arg := range argv {
		if len(arg) > files.FileNameLen {
			ludwig.ShowMessage(ludwig.MsgParameterTooLong)
			return nil, false
		}
	}

	// Open the files.
	var err error
	if ed.Files().Files[1], ed.Files().Files[2], err = ludwig.FileCreateOpen(argv[1:], files.ParseCommand, ed.Files().Files[1], ed.Files().Files[2]); err != nil {
		ludwig.ShowMessage(err)
		return nil, false
	}
	if ludwig.FileData.ListColorSchemes {
		for _, name := range highlight.SchemeNames() {
			fmt.Println(name)
		}
		return nil, false
	}
	if ludwig.FileData.ListLanguages {
		for _, name := range ludwig.SyntaxLanguages() {
			fmt.Println(name)
		}
		return nil, false
	}
	ludwig.Defaults.SetRegularTabStops(ludwig.FileData.TabWidth)

	ludwig.CmdTable.LoadKeysAndNames(ludwig.FileData.OldCmds)

	// Try to get started on the terminal.  If this fails assume carry on
	// in BATCH mode.
	terminal.LudwigMode = terminal.LudwigBatch
	var colorErr error
	if terminal.Init(&terminal.TerminalInfo) {
		ludwig.Defaults.ScrWidth = terminal.TerminalInfo.Width
		ludwig.Defaults.ScrHeight = terminal.TerminalInfo.Height
		ludwig.Defaults.MarginRight = terminal.TerminalInfo.Width
		//        if (trmflags_v_hard & tt_capabilities) {
		//            ludwig_mode = ludwig_mode_type::ludwig_hardcopy;
		//        } else
		{
			terminal.LudwigMode = terminal.LudwigScreen
			terminal.NewIntroducer(ludwig.CommandIntroducer)
		}
		if ludwig.FileData.Highlighting {
			var styles map[string]int
			styles, colorErr = terminal.InitColors(ludwig.FileData.ColorScheme)
			if styles != nil {
				ludwig.SyntaxInit(styles)
			}
		}
	}
	// Set the scr_msg_row as one more than the terminal height (which may
	// be zero). This avoids any need for special checks about Ludwig being
	// in Screen mode before clearing messages.

	ludwig.Screen.MsgRow = terminal.TerminalInfo.Height + 1

	// Create the automatically defined frames: COMMAND, HEAP, OOPS and LUDWIG.
	// Save pointers to frames for use in later frame routines.

	oopsFrame, oopsOk := ludwig.FrameEdit(nil, frameNameOops)
	if !oopsOk {
		return nil, false
	}
	if err := oopsFrame.SetHeight(ludwig.Defaults.ScrHeight, true); err != nil {
		ludwig.ShowMessage(err)
		return nil, false
	}
	oopsFrame.SpaceLimit = ludwig.MaxSpace     // Big !
	oopsFrame.SpaceLeft = ludwig.MaxSpace - 50 // Big ! - space for <eop> line !!
	oopsFrame.Options.Set(text.OptSpecialFrame)

	cmdFrame, cmdOk := ludwig.FrameEdit(nil, frameNameCmd)
	if !cmdOk {
		return nil, false
	}
	cmdFrame.Options.Set(text.OptSpecialFrame)

	heapFrame, heapOk := ludwig.FrameEdit(nil, frameNameHeap)
	if !heapOk {
		return nil, false
	}
	heapFrame.Options.Set(text.OptSpecialFrame)

	currentFrame, currentFrameOk := ludwig.FrameEdit(nil, ludwig.DefaultFrameName)
	if !currentFrameOk {
		return nil, false
	}

	if terminal.LudwigMode == terminal.LudwigScreen {
		ludwig.Screen.Fixup(currentFrame)
	}

	// Load the key definitions.

	if terminal.LudwigMode == terminal.LudwigScreen {
		ludwig.UserKeyInitialize()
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
		ludwig.ShowMessage(ludwig.MsgCopyrightAndLoadingFile)
		if terminal.LudwigMode == terminal.LudwigScreen {
			terminal.Flush()
		}
	}
	if !ed.Files().Page(currentFrame) {
		return nil, false
	}
	if terminal.LudwigMode != terminal.LudwigBatch {
		ludwig.Screen.ClearMsgs(false)
	}
	if terminal.LudwigMode == terminal.LudwigScreen {
		ludwig.Screen.Fixup(currentFrame)
		// Shown only now, as loading the file clears the messages before.
		ludwig.ShowMessage(colorErr)
	}

	// Execute the user's initialization string.
	ed.SetFrames(cmdFrame, heapFrame, oopsFrame)
	if ludwig.FileData.Initial != "" {
		if terminal.LudwigMode == terminal.LudwigScreen {
			terminal.Flush()
		}
		tparam := &text.TPar{
			Len: len(ludwig.FileData.Initial),
			Dlm: text.TpdExact,
			Str: text.NewStrFrom(ludwig.FileData.Initial),
		}
		var ok bool
		if currentFrame, ok = ludwig.Execute(
			currentFrame,
			ed,
			ludwig.CmdFileExecute,
			ludwig.LeadParamNone,
			1,
			tparam,
			true,
		); !ok {
			if ludwig.ExitAbort {
				// something is wrong, but let the user continue anyway!
				if terminal.LudwigMode != terminal.LudwigBatch {
					ludwig.ScreenBeep()
				}
				ludwig.ExitAbort = false
			}
		}
	}

	// Set the Abort Flag now.  This will suppress spurious start-up messages
	ludwig.LudwigAborted = true
	return currentFrame, true
}

func main() {
	ed := ludwig.NewEditor()
	defer func() {
		if r := recover(); r != nil {
			terminal.Free() // Try to get us back to a sane state on-screen
			progWindup(ed, false)
			panic(r) // Re-panic to show stack trace
		}
	}()
	ludwig.ValueInitializations()
	if path := os.Getenv(keyLogEnv); path != "" {
		if err := startKeyLog(path); err != nil {
			fmt.Fprintln(os.Stderr, err)
			files.ExitFailure()
		}
	}
	// Parse command line, get files attached, etc.
	if currentFrame, ok := startUp(ed, os.Args); ok {
		ludwig.ExecuteImmed(currentFrame, ed)
		files.ExitSuccess()
	}
	if ludwig.LudwigAborted {
		files.ExitFailure()
	}
	files.ExitSuccess()
}
