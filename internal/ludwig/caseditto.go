/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         CASEDITTO
//
// Description:  The Case change and Ditto commands.

package ludwig

import (
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

const MsgNotAllowedInInsertMode text.Error = "Command not allowed in insert mode."

type commandKind int

const (
	caseCommand commandKind = iota
	dittoCommand
	unknownCommand
)

func commandKindOf(command Commands) commandKind {
	switch command {
	case CmdCaseUp, CmdCaseLow, CmdCaseEdit:
		return caseCommand
	case CmdDittoUp, CmdDittoDown:
		return dittoCommand
	default:
		return unknownCommand
	}
}

// CaseDittoCommand handles case change and ditto commands
func CaseDittoCommand(frame *Frame, command Commands, rept LeadParam, count int, fromSpan bool) bool {
	cmdStatus := false
	insert := (command == CmdDittoUp || command == CmdDittoDown) &&
		((EditMode == ModeInsert) ||
			((EditMode == ModeCommand) && (PreviousMode == ModeInsert)))

	// Remember current line
	oldDotCol := frame.Dot.Col

	oldStr := text.NewStrCopy(
		frame.Dot.Line.Str,
		1,
		frame.Dot.Line.Used,
		frame.Dot.Line.Used,
	)

	kind := commandKindOf(command)
	var otherLine *text.Line
	switch command {
	case CmdCaseUp, CmdCaseLow, CmdCaseEdit:
		otherLine = frame.Dot.Line
	case CmdDittoUp, CmdDittoDown:
		if insert && (rept == LeadParamMinus || rept == LeadParamNInt ||
			rept == LeadParamNIndef) {
			Screen.Message(MsgNotAllowedInInsertMode)
			return false
		}
	}

	for {
		switch command {
		case CmdDittoUp:
			otherLine = frame.Dot.Line.Prev()
		case CmdDittoDown:
			otherLine = frame.Dot.Line.Next()
		}

		cmdValid := true
		var firstCol int
		var newCol int
		if otherLine != nil {
			switch rept {
			case LeadParamNone, LeadParamPlus, LeadParamPInt:
				if (count != 0) && (frame.Dot.Col+count > otherLine.Used+1) {
					cmdValid = false
				}
				firstCol = frame.Dot.Col
				newCol = frame.Dot.Col + count

			case LeadParamPIndef:
				count = otherLine.Used + 1 - frame.Dot.Col
				if count < 0 {
					cmdValid = false
				}
				firstCol = frame.Dot.Col
				newCol = otherLine.Used + 1

			case LeadParamMinus, LeadParamNInt:
				count = -count
				if count >= frame.Dot.Col {
					cmdValid = false
				} else {
					firstCol = frame.Dot.Col - count
				}
				newCol = firstCol

			case LeadParamNIndef:
				count = frame.Dot.Col - 1
				firstCol = 1
				newCol = 1
			}
		} else {
			cmdValid = false
		}

		// Carry out the command
		if cmdValid {
			i := otherLine.Used + 1 - firstCol
			var newStr *text.Str
			if i > 0 {
				newStr = text.NewStrCopy(otherLine.Str, firstCol, i, count)
			} else {
				newStr = text.NewBlankStr(count)
			}

			switch command {
			case CmdCaseUp:
				newStr.ApplyN(text.ToUpper, count, 1)

			case CmdCaseLow:
				newStr.ApplyN(text.ToLower, count, 1)

			case CmdCaseEdit:
				var ch byte
				if (1 < firstCol) && (firstCol <= otherLine.Used) {
					ch = otherLine.Str.Get(firstCol - 1)
				} else {
					ch = ' '
				}
				for j := 1; j <= count; j++ {
					if text.IsLetter(rune(ch)) {
						ch = text.ToLower(newStr.Get(j))
					} else {
						ch = text.ToUpper(newStr.Get(j))
					}
					newStr.Set(j, ch)
				}

			case CmdDittoUp, CmdDittoDown:
				// No massaging required
			}

			frame.Dot.Col = firstCol
			if insert {
				if !text.Insert(true, 1, newStr, count, frame.Dot) {
					break
				}
			} else {
				if !text.Overtype(true, 1, newStr, count, frame.Dot) {
					break
				}
			}
			// Reposition dot
			frame.Dot.Col = newCol
			cmdStatus = true
		}

		if fromSpan {
			break
		}
		if cmdValid {
			Screen.Fixup(frame)
		} else {
			terminal.Beep()
		}
		key := terminal.GetKey()
		if TtControlC {
			break
		}

		keyUp := text.KeyToUpper(key)

		switch rept {
		case LeadParamNone, LeadParamPlus, LeadParamPInt, LeadParamPIndef:
			rept = LeadParamPlus
			count = +1
		case LeadParamMinus, LeadParamNInt, LeadParamNIndef:
			rept = LeadParamMinus
			count = -1
		}

		if command == CmdDittoUp || command == CmdDittoDown {
			command = CmdTable.Keys[keyUp].Command
		} else if keyUp == 'E' {
			command = CmdCaseEdit
		} else if keyUp == 'L' {
			command = CmdCaseLow
		} else if keyUp == 'U' {
			command = CmdCaseUp
		} else {
			command = CmdNoop
		}

		if kind == unknownCommand || kind != commandKindOf(command) {
			terminal.TakeBackKey(key)
			break
		}
	}

	if TtControlC {
		cmdStatus = false
		frame.Dot.Col = 1
		text.Overtype(false, 1, oldStr, oldStr.Len(), frame.Dot)
		frame.Dot.Col = oldDotCol
	} else if cmdStatus {
		frame.TextModified = true
		frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
		frame.Marks[text.MarkEquals] = text.MarkCreate(
			frame.Dot.Line,
			oldDotCol,
			frame.Marks[text.MarkEquals],
		)
	}
	return cmdStatus || !fromSpan
}
