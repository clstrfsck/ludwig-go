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
	for i := 1; i < len(keyNameList); i++ {
		if keyNameList[i].KeyCode == keyCode {
			return keyNameList[i].KeyName, true
		}
	}
	return "", false
}

// userKeyNameToCode converts a key name to its code
func userKeyNameToCode(keyName string) (int, bool) {
	for i := 1; i < len(keyNameList); i++ {
		if keyNameList[i].KeyName == keyName {
			return keyNameList[i].KeyCode, true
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

// UserKeyInitialize initializes terminal-defined key map table
func UserKeyInitialize() {
	keyNameList = terminal.KeyboardInit(keyIntroducers)
	terminal.SetKeyBound(func(key int) bool { return CmdTable.binding(key).Command != CmdNoop })
	terminal.SetKeySuspends(suspendsEditor)

	if keyCode, found := userKeyNameToCode("UP-ARROW"); found {
		CmdTable.binding(keyCode).Command = CmdUp
	}
	if keyCode, found := userKeyNameToCode("DOWN-ARROW"); found {
		CmdTable.binding(keyCode).Command = CmdDown
	}
	if keyCode, found := userKeyNameToCode("RIGHT-ARROW"); found {
		CmdTable.binding(keyCode).Command = CmdRight
	}
	if keyCode, found := userKeyNameToCode("LEFT-ARROW"); found {
		CmdTable.binding(keyCode).Command = CmdLeft
	}
	if keyCode, found := userKeyNameToCode("HOME"); found {
		CmdTable.binding(keyCode).Command = CmdHome
	}
	if keyCode, found := userKeyNameToCode("BACK-TAB"); found {
		CmdTable.binding(keyCode).Command = CmdBacktab
	}
	if keyCode, found := userKeyNameToCode("INSERT-CHAR"); found {
		CmdTable.binding(keyCode).Command = CmdInsertChar
	}
	if keyCode, found := userKeyNameToCode("DELETE-CHAR"); found {
		CmdTable.binding(keyCode).Command = CmdDeleteChar
	}
	if keyCode, found := userKeyNameToCode("INSERT-LINE"); found {
		CmdTable.binding(keyCode).Command = CmdInsertLine
	}
	if keyCode, found := userKeyNameToCode("DELETE-LINE"); found {
		CmdTable.binding(keyCode).Command = CmdDeleteLine
	}
	if keyCode, found := userKeyNameToCode("HELP"); found {
		CmdTable.binding(keyCode).Command = CmdHelp
		tpar := &text.TPar{
			Str: text.EmptyStr(),
			Dlm: text.TpdPrompt,
		}
		CmdTable.binding(keyCode).Tpar = tpar
	}
	if keyCode, found := userKeyNameToCode("FIND"); found {
		CmdTable.binding(keyCode).Command = CmdGet
		tpar := &text.TPar{
			Str: text.EmptyStr(),
			Dlm: text.TpdPrompt,
		}
		CmdTable.binding(keyCode).Tpar = tpar
	}
	if keyCode, found := userKeyNameToCode("PREV-SCREEN"); found {
		CmdTable.binding(keyCode).Command = CmdWindowBackward
	}
	if keyCode, found := userKeyNameToCode("NEXT-SCREEN"); found {
		CmdTable.binding(keyCode).Command = CmdWindowForward
	}
	if keyCode, found := userKeyNameToCode("PAGE-UP"); found {
		CmdTable.binding(keyCode).Command = CmdWindowBackward
	}
	if keyCode, found := userKeyNameToCode("PAGE-DOWN"); found {
		CmdTable.binding(keyCode).Command = CmdWindowForward
	}
	if keyCode, found := userKeyNameToCode("WINDOW-RESIZE-EVENT"); found {
		CmdTable.binding(keyCode).Command = CmdResizeWindow
	}
	if keyCode, found := userKeyNameToCode("MOUSE"); found {
		CmdTable.binding(keyCode).Command = CmdMouse
	}
}

// userCommandIntroducer enters command introducer into text in correct keyboard mode
func userCommandIntroducer(frame *Frame) error {
	if !unicode.IsPrint(rune(CommandIntroducer)) {
		return MsgNonprintableIntroducer
	}

	temp := text.NewBlankStr(text.MaxStrLen)
	temp.Set(1, rune(CommandIntroducer))
	cmdSuccess := true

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
	return true
}
