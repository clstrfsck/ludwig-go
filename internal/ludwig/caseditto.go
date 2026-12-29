// The Case change and Ditto commands.

package ludwig

import (
	"unicode"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// MsgNotAllowedInInsertMode is shown when a command cannot run in insert mode.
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

// changeCase changes the case of the first count characters of str as command,
// a case change, does. before is the character that comes before them.
func changeCase(command Commands, str *text.Str, count int, before rune) {
	switch command {
	case CmdCaseUp:
		str.ApplyN(unicode.ToUpper, count, 1)

	case CmdCaseLow:
		str.ApplyN(unicode.ToLower, count, 1)

	case CmdCaseEdit:
		ch := before
		str.ApplyN(func(r rune) rune {
			if unicode.IsLetter(ch) {
				ch = unicode.ToLower(r)
			} else {
				ch = unicode.ToUpper(r)
			}
			return ch
		}, count, 1)
	}
}

// charBefore returns the character before column col of line, which is a space
// at the start of the line and past its end.
func charBefore(line *text.Line, col int) rune {
	if col <= 1 || col > line.Used {
		return ' '
	}
	return line.Str.Get(col - 1)
}

// changeCaseToMark changes the case of the text between Dot and mark. It
// leaves Dot at the mark and the Equals mark where Dot was, as a count does.
func changeCaseToMark(frame *Frame, command Commands, mark *text.Mark) bool {
	// The mark may be the Equals or the Modified mark, which are about to move.
	from, to := *frame.Dot, *mark
	first, last := inOrder(&from, &to)
	changed := false
	for line := first.Line; line != nil; line = line.Next() {
		firstCol, endCol := 1, line.Used+1
		if line == first.Line {
			firstCol = first.Col
		}
		if line == last.Line {
			endCol = min(endCol, last.Col)
		}
		if count := endCol - firstCol; count > 0 {
			str := text.NewStrCopy(&line.Str, firstCol, count, count)
			changeCase(command, str, count, charBefore(line, firstCol))
			frame.Dot = text.MarkCreate(line, firstCol, frame.Dot)
			if !text.Overtype(true, 1, str, count, frame.Dot) {
				return false
			}
			changed = true
		}
		if line == last.Line {
			break
		}
	}
	frame.Dot = text.MarkCreate(to.Line, to.Col, frame.Dot)
	frame.Marks[text.MarkEquals] = text.MarkCreate(from.Line, from.Col, frame.Marks[text.MarkEquals])
	if changed {
		frame.TextModified = true
		frame.Marks[text.MarkModified] = text.MarkCreate(to.Line, to.Col, frame.Marks[text.MarkModified])
	}
	return true
}

// caseDittoCommand handles case change and ditto commands
func caseDittoCommand(frame *Frame, command Commands, rept LeadParam, count int, fromSpan bool) bool {
	cmdStatus := false
	insert := (command == CmdDittoUp || command == CmdDittoDown) &&
		((editMode == modeInsert) ||
			((editMode == modeCommand) && (previousMode == modeInsert)))

	oldDotCol := frame.Dot.Col
	var saved *savedLine
	if !fromSpan && !insert {
		saved = saveDotLine(frame)
	}

	kind := commandKindOf(command)
	var otherLine *text.Line
	switch command {
	case CmdCaseUp, CmdCaseLow, CmdCaseEdit:
		otherLine = frame.Dot.Line
	case CmdDittoUp, CmdDittoDown:
		if insert && (rept == LeadParamMinus || rept == LeadParamNInt ||
			rept == LeadParamNIndef) {
			ShowMessage(MsgNotAllowedInInsertMode)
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
			var newStr *text.Str
			if kind == caseCommand {
				// The text goes back over itself, so it can start or end
				// inside a tab, which TextFrom would make spaces of.
				newStr = text.NewStrCopy(&otherLine.Str, firstCol, otherLine.Used+1-firstCol, count)
				changeCase(command, newStr, count, charBefore(otherLine, firstCol))
			} else {
				newStr = otherLine.TextFrom(firstCol, count)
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
		if terminal.Interrupted() {
			if insert {
				removeInserted(frame, oldDotCol, frame.Dot.Col-oldDotCol)
			} else {
				saved.restore(frame)
			}
			cmdStatus = false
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
			command = CmdTable.binding(keyUp).Command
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

	if cmdStatus {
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
