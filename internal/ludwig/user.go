/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         USER
//
// Description:  The user commands (UC, UK, UP, US, and UU).

package ludwig

import (
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// Frame names
const BlankFrameName = ""

// KeyNameList maps key names to key codes, filled in by UserKeyInitialize.
var KeyNameList []terminal.KeyNameRecord

// specialCommand checks if a command is a special command
func specialCommand(cmd Commands) bool {
	return cmd == CmdVerify || cmd == CmdExitAbort ||
		cmd == CmdExitFail || cmd == CmdExitSuccess
}

// UserKeyCodeToName converts a key code to its name
func UserKeyCodeToName(keyCode int) (string, bool) {
	for i := 1; i < len(KeyNameList); i++ {
		if KeyNameList[i].KeyCode == keyCode {
			return KeyNameList[i].KeyName, true
		}
	}
	return "", false
}

// UserKeyNameToCode converts a key name to its code
func UserKeyNameToCode(keyName string) (int, bool) {
	for i := 1; i < len(KeyNameList); i++ {
		if KeyNameList[i].KeyName == keyName {
			return KeyNameList[i].KeyCode, true
		}
	}
	return -1, false
}

// UserKeyInitialize initializes terminal-defined key map table
func UserKeyInitialize() {
	KeyNameList = terminal.KeyboardInit(KeyIntroducers)

	if keyCode, found := UserKeyNameToCode("UP-ARROW"); found {
		CmdTable.Keys[keyCode].Command = CmdUp
	}
	if keyCode, found := UserKeyNameToCode("DOWN-ARROW"); found {
		CmdTable.Keys[keyCode].Command = CmdDown
	}
	if keyCode, found := UserKeyNameToCode("RIGHT-ARROW"); found {
		CmdTable.Keys[keyCode].Command = CmdRight
	}
	if keyCode, found := UserKeyNameToCode("LEFT-ARROW"); found {
		CmdTable.Keys[keyCode].Command = CmdLeft
	}
	if keyCode, found := UserKeyNameToCode("HOME"); found {
		CmdTable.Keys[keyCode].Command = CmdHome
	}
	if keyCode, found := UserKeyNameToCode("BACK-TAB"); found {
		CmdTable.Keys[keyCode].Command = CmdBacktab
	}
	if keyCode, found := UserKeyNameToCode("INSERT-CHAR"); found {
		CmdTable.Keys[keyCode].Command = CmdInsertChar
	}
	if keyCode, found := UserKeyNameToCode("DELETE-CHAR"); found {
		CmdTable.Keys[keyCode].Command = CmdDeleteChar
	}
	if keyCode, found := UserKeyNameToCode("INSERT-LINE"); found {
		CmdTable.Keys[keyCode].Command = CmdInsertLine
	}
	if keyCode, found := UserKeyNameToCode("DELETE-LINE"); found {
		CmdTable.Keys[keyCode].Command = CmdDeleteLine
	}
	if keyCode, found := UserKeyNameToCode("HELP"); found {
		CmdTable.Keys[keyCode].Command = CmdHelp
		tpar := &text.TPar{
			Str: text.EmptyStr(),
			Dlm: text.TpdPrompt,
		}
		CmdTable.Keys[keyCode].Tpar = tpar
	}
	if keyCode, found := UserKeyNameToCode("FIND"); found {
		CmdTable.Keys[keyCode].Command = CmdGet
		tpar := &text.TPar{
			Str: text.EmptyStr(),
			Dlm: text.TpdPrompt,
		}
		CmdTable.Keys[keyCode].Tpar = tpar
	}
	if keyCode, found := UserKeyNameToCode("PREV-SCREEN"); found {
		CmdTable.Keys[keyCode].Command = CmdWindowBackward
	}
	if keyCode, found := UserKeyNameToCode("NEXT-SCREEN"); found {
		CmdTable.Keys[keyCode].Command = CmdWindowForward
	}
	if keyCode, found := UserKeyNameToCode("PAGE-UP"); found {
		CmdTable.Keys[keyCode].Command = CmdWindowBackward
	}
	if keyCode, found := UserKeyNameToCode("PAGE-DOWN"); found {
		CmdTable.Keys[keyCode].Command = CmdWindowForward
	}
	if keyCode, found := UserKeyNameToCode("WINDOW-RESIZE-EVENT"); found {
		CmdTable.Keys[keyCode].Command = CmdResizeWindow
	}
}

// UserCommandIntroducer enters command introducer into text in correct keyboard mode
func UserCommandIntroducer(frame *Frame) error {
	if !text.IsPrintable(rune(CommandIntroducer)) {
		return MsgNonprintableIntroducer
	}

	temp := text.NewBlankStr(text.MaxStrLen)
	temp.Set(1, byte(CommandIntroducer))
	cmdSuccess := true

	switch EditMode {
	case ModeInsert:
		cmdSuccess = text.Insert(true, 1, temp, 1, frame.Dot)
	case ModeCommand:
		if PreviousMode == ModeInsert {
			cmdSuccess = text.Insert(true, 1, temp, 1, frame.Dot)
		} else {
			cmdSuccess = text.Overtype(true, 1, temp, 1, frame.Dot)
		}
	case ModeOvertype:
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

// UserKey assigns a key to a command string.
// Note that frameHeap must not be nil.
func UserKey(frame *Frame, c *Compiler, frameHeap *Frame, key *text.TPar, strng *text.TPar) (*Frame, error) {
	var keyCode int

	if key.Len == 1 {
		keyCode = int(key.Str.Get(1))
	} else {
		keyName := key.Str.Slice(1, key.Len)
		var found bool
		if keyCode, found = UserKeyNameToCode(keyName); !found {
			return frame, MsgUnrecognizedKeyName
		}
	}

	// Create a span in frame "HEAP"
	frameHeap.Span.MarkTwo = text.MarkCreate(frameHeap.LastGroup.LastLine, 1, frameHeap.Span.MarkTwo)
	if err := Spans.Create(c, BlankFrameName, frameHeap.Span.MarkTwo, frameHeap.Span.MarkTwo); err != nil {
		return frame, err
	}

	keySpan, found := Spans.Find(BlankFrameName)
	if !found {
		return frame, text.ErrQuiet
	}
	defer Spans.Destroy(c, keySpan)

	var err error
	if keySpan.MarkOne, err = text.InsertTpar(strng, keySpan.MarkTwo, keySpan.MarkOne); err != nil {
		return frame, err
	}
	// CodeCompile reports its own errors.
	var ok bool
	if frame, ok = CodeCompile(frame, c, keySpan, true); !ok {
		return frame, text.ErrQuiet
	}
	// discard code_ptr, if it exists, NOW!
	CmdTable.Keys[keyCode].Code = c.Discard(CmdTable.Keys[keyCode].Code)
	CmdTable.Keys[keyCode].Tpar = nil

	code := keySpan.Code
	if (code.Len == 2) && (c.At(code.Code).Rep == LeadParamNone) &&
		!specialCommand(c.At(code.Code).Op) {
		// simple command, put directly into lookup table
		CmdTable.Keys[keyCode].Command = c.At(code.Code).Op
		CmdTable.Keys[keyCode].Tpar = c.At(code.Code).Tpar
		c.At(code.Code).Tpar = nil
	} else {
		CmdTable.Keys[keyCode].Command = CmdExtended
		CmdTable.Keys[keyCode].Code = code
		keySpan.Code = nil
	}
	return frame, nil
}

// UserParent suspends Ludwig and returns to parent shell
func UserParent() bool {
	return files.Suspend()
}

// UserSubprocess spawns a subshell
func UserSubprocess() bool {
	return files.Shell()
}

// UserUndo performs undo operation (not implemented)
func UserUndo() error {
	return MsgNotImplemented
}
