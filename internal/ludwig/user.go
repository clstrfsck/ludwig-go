// The user commands (UC, UK, UP, US, and UU).

package ludwig

import (
	"unicode"

	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// Frame names
const blankFrameName = ""

// keyNameList maps key names to key codes, filled in by UserKeyInitialize.
var keyNameList []terminal.KeyNameRecord

// takesTextOnlyInSpans reports whether command uses its text only when run
// from a span: typed, the old command set's I and O switch modes instead. A
// key bound to one runs it as a span, so that the key puts the text in.
func takesTextOnlyInSpans(command Commands) bool {
	return command == CmdInsertText || command == CmdOvertypeText
}

// specialCommand checks if a command is a special command
func specialCommand(cmd Commands) bool {
	return cmd == CmdVerify || cmd == CmdExitAbort ||
		cmd == CmdExitFail || cmd == CmdExitSuccess
}

// userKeyCodeToName converts a key code to its name
func userKeyCodeToName(keyCode int) (string, bool) {
	for _, key := range keyNameList {
		if key.KeyCode == keyCode {
			return key.KeyName, true
		}
	}
	return "", false
}

// userKeyNameToCode converts a key name to its code
func userKeyNameToCode(keyName string) (int, bool) {
	for _, key := range keyNameList {
		if key.KeyName == keyName {
			return key.KeyCode, true
		}
	}
	return -1, false
}

// suspendsEditor reports whether the terminal's suspend character, if key,
// suspends the editor while a command runs: unless it is bound to a command
// other than the one that suspends, it does what it would do typed later.
func suspendsEditor(key int) bool {
	command := CmdTable.binding(key).Command
	return command == CmdNoop || command == CmdUserParent
}

var defaultKeyCommands = map[string]Commands{
	"UP-ARROW":            CmdUp,
	"DOWN-ARROW":          CmdDown,
	"RIGHT-ARROW":         CmdRight,
	"LEFT-ARROW":          CmdLeft,
	"HOME":                CmdHome,
	"BACK-TAB":            CmdBacktab,
	"INSERT-CHAR":         CmdInsertChar,
	"DELETE-CHAR":         CmdDeleteChar,
	"HELP":                CmdHelp,
	"PAGE-UP":             CmdWindowBackward,
	"PAGE-DOWN":           CmdWindowForward,
	"WINDOW-RESIZE-EVENT": CmdResizeWindow,
	"MOUSE":               CmdMouse,
}

// UserKeyInitialize initializes terminal-defined key map table
func UserKeyInitialize() {
	keyNameList = terminal.KeyboardInit(keyIntroducers)
	terminal.SetKeyBound(func(key int) bool { return CmdTable.binding(key).Command != CmdNoop })
	terminal.SetKeySuspends(suspendsEditor)

	for name, command := range defaultKeyCommands {
		keyCode, found := userKeyNameToCode(name)
		if !found {
			continue
		}
		binding := CmdTable.binding(keyCode)
		binding.Command = command
		if command == CmdHelp {
			binding.Tpar = &text.TPar{Str: text.EmptyStr(), Dlm: text.TpdPrompt}
		}
	}
}

// userCommandIntroducer enters command introducer into text in correct keyboard mode
func userCommandIntroducer(frame *Frame) error {
	if !unicode.IsPrint(rune(CommandIntroducer)) {
		return MsgNonprintableIntroducer
	}

	temp := text.NewStrFrom(string(rune(CommandIntroducer)))
	cmdSuccess := true
	padding := text.PaddingAt(frame.Dot)

	switch editMode {
	case modeInsert:
		cmdSuccess = text.Insert(true, 1, temp, 1, frame.Dot)
	case modeCommand:
		if previousMode == modeInsert {
			cmdSuccess = text.Insert(true, 1, temp, 1, frame.Dot)
		} else {
			cmdSuccess = text.Overtype(true, 1, temp, 1, frame.Dot)
		}
	case modeOvertype:
		cmdSuccess = text.Overtype(true, 1, temp, 1, frame.Dot)
	}

	if cmdSuccess {
		padding.Indent(frame.Dot.Line)
		frame.TextModified = true
		frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
	}
	if !cmdSuccess {
		return text.ErrQuiet
	}
	return nil
}

// userKey assigns a key to a command string.
// Note that frameHeap must not be nil.
func userKey(frame *Frame, c *compiler, frameHeap *Frame, key *text.TPar, strng *text.TPar) (*Frame, error) {
	var keyCode int

	if key.Len == 1 {
		keyCode = int(key.Str.Get(1))
	} else {
		keyName := key.Str.Slice(1, key.Len)
		var found bool
		if keyCode, found = userKeyNameToCode(keyName); !found {
			return frame, MsgUnrecognizedKeyName
		}
	}

	// Create a span in frame "HEAP"
	frameHeap.Span.MarkTwo = text.MarkCreate(frameHeap.LastLine(), 1, frameHeap.Span.MarkTwo)
	if err := spans.create(c, blankFrameName, frameHeap.Span.MarkTwo, frameHeap.Span.MarkTwo); err != nil {
		return frame, err
	}

	keySpan, found := spans.find(blankFrameName)
	if !found {
		return frame, text.ErrQuiet
	}
	defer spans.destroy(c, keySpan)

	var err error
	if keySpan.MarkOne, err = text.InsertTpar(strng, keySpan.MarkTwo, keySpan.MarkOne); err != nil {
		return frame, err
	}
	// CodeCompile reports its own errors.
	var ok bool
	if frame, ok = codeCompile(frame, c, keySpan, true); !ok {
		return frame, text.ErrQuiet
	}
	// discard code_ptr, if it exists, NOW!
	CmdTable.binding(keyCode).Code = c.discard(CmdTable.binding(keyCode).Code)
	CmdTable.binding(keyCode).Tpar = nil
	CmdTable.binding(keyCode).Rep = LeadParamNone

	code := keySpan.Code
	if (code.Len == 2) && (c.at(code.Code).Rep == LeadParamNone) &&
		!specialCommand(c.at(code.Code).Op) && !takesTextOnlyInSpans(c.at(code.Code).Op) {
		// simple command, put directly into lookup table
		CmdTable.binding(keyCode).Command = c.at(code.Code).Op
		CmdTable.binding(keyCode).Tpar = c.at(code.Code).Tpar
		c.at(code.Code).Tpar = nil
	} else {
		CmdTable.binding(keyCode).Command = CmdExtended
		CmdTable.binding(keyCode).Code = code
		keySpan.Code = nil
	}
	return frame, nil
}

// userParent suspends Ludwig and returns to the parent shell, then redraws,
// since the shell has used the screen in the meantime.
func userParent() bool {
	ok := terminal.Suspend()
	Screen.redraw()
	terminal.Flush()
	return ok
}

// userSubprocess runs an interactive shell, then redraws, since whatever
// ran in the shell has left its own output on the screen. An error is shown
// after that, as redrawing clears the messages.
func userSubprocess() bool {
	err := files.Shell()
	if terminal.LudwigMode == terminal.LudwigScreen {
		Screen.redraw()
		terminal.Flush()
	}
	ShowMessage(err)
	return err == nil
}

// warnOfLostSteps tells the user of changes just made that were too large for
// their frame's history to hold, as nothing else shows that they, and the
// changes before them, cannot be undone. frame is the current one.
func warnOfLostSteps(frame *Frame) {
	lost := false
	for span := range spans.frames() {
		lost = span.Frame.History.TakeStepLost() || lost
	}
	if !lost {
		return
	}
	// So large a change often leaves Dot outside the window, and moving the
	// window with a message on the screen asks for RETURN first.
	if Screen.MsgRow > terminal.TerminalInfo.Height {
		Screen.Fixup(frame)
	}
	ShowMessage(MsgTooLargeToUndo)
}

// userUndo undoes count steps of frame's history, or with a negative count
// redoes as many of the steps undone, or with > or < all of them. It fails,
// doing nothing, if there are fewer steps than count.
func userUndo(frame *Frame, rept LeadParam, count int) bool {
	step, steps := frame.Undo, frame.History.Steps()
	switch rept {
	case LeadParamMinus, LeadParamNInt, LeadParamNIndef:
		step, steps = frame.Redo, frame.History.RedoSteps()
		count = -count
	}
	switch rept {
	case LeadParamPIndef, LeadParamNIndef:
		count = steps
	}
	if count > steps {
		return false
	}
	for range count {
		step()
	}
	if err := frame.noteSettingsToSave(); err != nil {
		ShowMessage(err)
	}
	return true
}
