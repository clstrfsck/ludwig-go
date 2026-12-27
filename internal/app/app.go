// Package app runs a session of the editor, for the programs that give it a
// terminal to run on. It handles start-up and shutdown, organising the
// timing of the session and the other general details, and hands the editing
// itself to internal/ludwig.
package app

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

	// The terminal has already been freed by the time this runs, so nothing
	// may try to use it.
	terminal.LudwigMode = terminal.LudwigBatch
	ludwig.Screen.Frame = nil
	ludwig.Screen.TopLine = nil
	ludwig.Screen.BotLine = nil
	terminal.ClearInterrupt()
	ludwig.ExitAbort = false

	ludwig.QuitCloseFiles(ed.Files())
}

// discardFiles closes the files named on the command line without writing
// the output file, whose temporary file is removed.
func discardFiles(ed *ludwig.Editor) {
	for _, f := range ed.Files().Files {
		if f == nil {
			continue
		}
		action := 0
		if f.OutputFlag {
			action = 1
		}
		_ = files.Close(f, action, false)
	}
}

func startUp(ed *ludwig.Editor, argv []string, program Program) (*ludwig.Frame, bool) {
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
	if ludwig.FileData.ListThemes {
		for _, name := range highlight.ThemeNames() {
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

	// Try to get started on the terminal. Without one, carry on in batch
	// mode.
	terminal.LudwigMode = terminal.LudwigBatch
	var colorErr error
	opened, err := terminal.Init(&terminal.TerminalInfo)
	if err != nil {
		discardFiles(ed)
		fmt.Fprintln(os.Stderr, err)
		files.ExitFailure()
	}
	if opened {
		ludwig.Defaults.ScrWidth = terminal.TerminalInfo.Width
		ludwig.Defaults.ScrHeight = terminal.TerminalInfo.Height
		ludwig.Defaults.MarginRight = terminal.TerminalInfo.Width
		terminal.LudwigMode = terminal.LudwigScreen
		terminal.NewIntroducer(ludwig.CommandIntroducer)
		if ludwig.FileData.Highlighting {
			var colors *terminal.Colors
			colors, colorErr = terminal.InitColors(ludwig.FileData.Theme)
			if colors != nil {
				ludwig.SyntaxInit(colors.Theme, colors.StyleNr)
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
	oopsFrame.MakeSpecial()

	cmdFrame, cmdOk := ludwig.FrameEdit(nil, frameNameCmd)
	if !cmdOk {
		return nil, false
	}
	cmdFrame.MakeSpecial()

	heapFrame, heapOk := ludwig.FrameEdit(nil, frameNameHeap)
	if !heapOk {
		return nil, false
	}
	heapFrame.MakeSpecial()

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
		ludwig.SetMouseReporting(ludwig.FileData.Mouse)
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
		if program.Notices != nil {
			for _, notice := range program.Notices() {
				ludwig.ShowMessage(notice)
			}
		}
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

	if dir := ludwig.FileData.Directory; dir != "" {
		currentFrame, _ = ludwig.ListDirectory(currentFrame, dir, "")
	}

	// Set the Abort Flag now.  This will suppress spurious start-up messages
	ludwig.LudwigAborted = true
	return currentFrame, true
}

// Program is what sets one program that runs the editor apart from another.
type Program struct {
	Name string
	// Options are the start-up options that it takes besides the usual ones.
	Options []files.ProgramOption
	// Theme, if not empty, names the theme used unless -C names another.
	Theme string
	// Notices, if not nil, returns messages to show the user once the editor
	// has the screen.
	Notices func() []error
}

// Run runs the editor with the command line argv, on the terminal that
// terminal.Use installed, and exits the process when the session is over.
func Run(argv []string, program Program) {
	files.ProgramName, files.ProgramOptions = program.Name, program.Options
	ed := ludwig.NewEditor()
	defer func() {
		if r := recover(); r != nil {
			terminal.Free() // Try to get us back to a sane state on-screen
			progWindup(ed, false)
			panic(r) // Re-panic to show stack trace
		}
	}()
	ludwig.ValueInitializations()
	if program.Theme != "" {
		ludwig.FileData.Theme = program.Theme
	}
	if path := os.Getenv(keyLogEnv); path != "" {
		if err := startKeyLog(path); err != nil {
			fmt.Fprintln(os.Stderr, err)
			files.ExitFailure()
		}
	}
	// The signal may have interrupted a command part way, so the windup is
	// an abort: the frames are written to their temporary output files and
	// the originals are left alone.
	terminal.OnHangup(func(lostTerminal bool) {
		ludwig.LudwigAborted = true
		progWindup(ed, lostTerminal)
		files.ExitFailure()
	})
	// Parse command line, get files attached, etc.
	if currentFrame, ok := startUp(ed, argv, program); ok {
		ludwig.ExecuteImmed(currentFrame, ed)
	}
	if ludwig.LudwigAborted {
		files.ExitFailure()
	}
	files.ExitSuccess()
}
