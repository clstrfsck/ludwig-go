/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         EXEC
//
// Description:  The primitive LUDWIG commands.

package ludwig

import (
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
	"math"
)

const MaxExecRecursion = 100

const (
	MsgCommandRecursionLimit text.Error = "Command recursion limit exceeded."
	MsgEqualsNotSet          text.Error = "The Equals mark is not defined."
	MsgMarkNotDefined        text.Error = "Mark Not Defined."
	MsgNotWhileEditingCmd    text.Error = "Operation not allowed while editing frame COMMAND."
	MsgPaging                text.Error = "Paging."
)

func iabs(n int) int {
	if n < 0 {
		if n == math.MinInt {
			// Going to assume this is close enough
			return math.MaxInt
		}
		return -n
	}
	return n
}

// ExecComputeLineRange returns the range of lines specified by the REPT/COUNT pair.
// The final result is false if the range does not exist.
// firstLine is nil if the range is empty.
// The range returned WILL NOT include the null line.
// It is assumed that the mark (if any) has been checked for validity.
func ExecComputeLineRange(
	frame *Frame,
	rept LeadParam,
	count int,
) (firstLine, lastLine *text.Line, ok bool) {
	firstLine = frame.Dot.Line
	lastLine = frame.Dot.Line

	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		if count == 0 {
			firstLine = nil
		} else if count <= 20 { // TRY TO OPTIMIZE COMMON CASE
			for lineNr := 1; lineNr < count; lineNr++ {
				lastLine = lastLine.FLink
				if lastLine == nil {
					return nil, nil, false
				}
			}
			if lastLine.FLink == nil {
				return nil, nil, false
			}
		} else {
			lineNr := firstLine.Number()
			lastLine = frame.LineFromNumber(lineNr + count - 1)
			if lastLine == nil {
				return nil, nil, false
			}
			if lastLine.FLink == nil {
				return nil, nil, false
			}
		}

	case LeadParamMinus, LeadParamNInt:
		count = -count
		lastLine = frame.Dot.Line.BLink
		if lastLine == nil {
			return nil, nil, false
		}
		if count <= 20 {
			for lineNr := 1; lineNr <= count; lineNr++ {
				firstLine = firstLine.BLink
				if firstLine == nil {
					return nil, nil, false
				}
			}
		} else {
			lineNr := lastLine.Number()
			if count > lineNr {
				return nil, nil, false
			}
			lineNr = lineNr - count + 1
			firstLine = frame.LineFromNumber(lineNr)
		}

	case LeadParamPIndef:
		if frame.Dot.Line.FLink == nil {
			firstLine = nil
		} else {
			lastLine = frame.LastGroup.LastLine.BLink
		}

	case LeadParamNIndef:
		lastLine = frame.Dot.Line.BLink
		if lastLine == nil {
			firstLine = nil
		} else {
			firstLine = frame.FirstGroup.FirstLine
		}

	case LeadParamMarker:
		markLine := frame.Marks[count].Line
		if markLine == firstLine { // TRY TO OPTIMIZE MOST COMMON CASES
			firstLine = nil
		} else if markLine.FLink == firstLine {
			firstLine = markLine
			lastLine = markLine
		} else if markLine.BLink == firstLine {
			lastLine = firstLine
		} else { // DO IT THE HARD WAY!
			markLineNr := markLine.Number()
			lineNr := frame.Dot.Line.Number()
			if markLineNr < lineNr {
				firstLine = markLine
				lastLine = lastLine.BLink
			} else {
				lastLine = markLine.BLink
			}
		}
	}

	return firstLine, lastLine, true
}

// Execute executes a command with the specified parameters
func Execute(
	frame *Frame,
	ed *Editor,
	command Commands,
	rept LeadParam,
	count int,
	tparam *text.TPar,
	fromSpan bool,
) (currentFrame *Frame, cmdSuccess bool) {
	currentFrame = frame
	// cmdErr is the error from a command that returns one. It is shown here,
	// at the command boundary, rather than where it was detected.
	var cmdErr error
	ExecLevel++
	defer func() {
		Screen.Message(cmdErr)
		ExecLevel--
	}()

	if TtControlC {
		return
	}
	if ExecLevel == MaxExecRecursion {
		Screen.Message(MsgCommandRecursionLimit)
		return
	}

	// Fix commands which use marks without using @ in the syntax
	switch command {
	case CmdMark:
		if count == 0 || iabs(count) > text.MaxUserMarkNumber {
			Screen.Message(MsgIllegalMarkNumber)
			return
		}
	case CmdSpanDefine:
		if rept == LeadParamNone || rept == LeadParamPInt {
			if count == 0 || count > text.MaxUserMarkNumber {
				Screen.Message(MsgIllegalMarkNumber)
				return
			}
			rept = LeadParamMarker
		}
	}

	// Check the mark, assign theMark to the mark
	var theMark *text.Mark
	if rept == LeadParamMarker {
		theMark = currentFrame.Marks[count]
		if theMark == nil {
			Screen.Message(MsgMarkNotDefined)
			return
		}
	}

	// Save the current value of DOT and current frame for use by equals
	oldDot := *currentFrame.Dot
	oldFrame := currentFrame

	// Execute the command
	switch command {
	case CmdAdvance:
		// Establish which line to advance to
		cmdSuccess = (rept == LeadParamPIndef || rept == LeadParamNIndef || rept == LeadParamMarker)
		newLine := currentFrame.Dot.Line
		switch rept {
		case LeadParamNone, LeadParamPlus, LeadParamPInt:
			if count < 20 {
				for count > 0 {
					count--
					newLine = newLine.FLink
					if newLine == nil {
						return
					}
				}
			} else {
				lineNr := newLine.Number()
				newLine = currentFrame.LineFromNumber(lineNr + count)
				if newLine == nil {
					return
				}
			}
			// if flink is nil we are on eop-line, so fail
			if newLine.FLink == nil {
				return
			}
			cmdSuccess = true

		case LeadParamMinus, LeadParamNInt:
			count = -count
			if count < 20 {
				for count > 0 {
					count--
					newLine = newLine.BLink
					if newLine == nil {
						return
					}
				}
			} else {
				lineNr := newLine.Number()
				if count >= lineNr {
					return
				}
				newLine = currentFrame.LineFromNumber(lineNr - count)
				if newLine == nil {
					return
				}
			}
			cmdSuccess = true

		case LeadParamPIndef:
			newLine = currentFrame.LastGroup.LastLine

		case LeadParamNIndef:
			newLine = currentFrame.FirstGroup.FirstLine

		case LeadParamMarker:
			newLine = theMark.Line
		}

		currentFrame.Marks[text.MarkEquals] = text.MarkCreate(currentFrame.Dot.Line, currentFrame.Dot.Col, currentFrame.Marks[text.MarkEquals])
		currentFrame.Dot = text.MarkCreate(newLine, 1, currentFrame.Dot)

	case CmdBridge, CmdNext:
		var request text.TPar
		if cmdErr = TparGet1(currentFrame, tparam, command, &request); cmdErr == nil {
			cmdSuccess = NextbridgeCommand(currentFrame, count, &request, command == CmdBridge)
		}

	case CmdCaseEdit, CmdCaseLow, CmdCaseUp, CmdDittoDown, CmdDittoUp:
		cmdSuccess = CaseDittoCommand(currentFrame, command, rept, count, fromSpan)

	case CmdDeleteChar:
		if rept != LeadParamMarker {
			cmdSuccess = CharcmdDelete(currentFrame, rept, count, fromSpan)
		} else {
			theOtherMark := currentFrame.Dot
			lineNr := currentFrame.Dot.Line.Number()
			line2Nr := theMark.Line.Number()
			if lineNr > line2Nr || (lineNr == line2Nr && currentFrame.Dot.Col > theMark.Col) {
				// Reverse mark pointers to get theOtherMark first
				anotherMark := theMark
				theMark = theOtherMark
				theOtherMark = anotherMark
			}
			if currentFrame != ed.Oops() {
				// Make sure oops_span is okay
				ed.Oops().Span.MarkTwo = text.MarkCreate(ed.Oops().LastGroup.LastLine, 1, ed.Oops().Span.MarkTwo)
				ed.Oops().Marks[text.MarkEquals], ed.Oops().Dot, cmdErr = text.Move(
					false,                            // Don't copy, transfer
					1,                                // One instance of
					theOtherMark,                     // starting pos
					theMark,                          // ending pos
					ed.Oops().Span.MarkTwo,           // destination
					ed.Oops().Marks[text.MarkEquals], // leave at start
					ed.Oops().Dot,                    // leave at end
				)
				cmdSuccess = cmdErr == nil
				ed.Oops().TextModified = true
				ed.Oops().Marks[text.MarkModified] = text.MarkCreate(
					ed.Oops().Dot.Line,
					ed.Oops().Dot.Col,
					ed.Oops().Marks[text.MarkModified],
				)
			} else {
				cmdSuccess = text.Remove(theOtherMark, theMark)
			}
			currentFrame.TextModified = true
			currentFrame.Marks[text.MarkModified] = text.MarkCreate(currentFrame.Dot.Line, currentFrame.Dot.Col, currentFrame.Marks[text.MarkModified])
		}

	case CmdDeleteLine:
		// Establish which lines to kill, this is common to K and FW cmds
		firstLine, lastLine, ok := ExecComputeLineRange(currentFrame, rept, count)
		if !ok {
			return
		}
		if firstLine != nil {
			dotCol := currentFrame.Dot.Col
			if lastLine.FLink == nil {
				return
			}
			text.MarksSqueeze(firstLine, 1, lastLine.FLink, 1)
			text.LinesExtract(firstLine, lastLine)
			if currentFrame != ed.Oops() {
				text.LinesInject(firstLine, lastLine, ed.Oops().LastGroup.LastLine)
				ed.Oops().Marks[text.MarkEquals] = text.MarkCreate(firstLine, 1, ed.Oops().Marks[text.MarkEquals])
				ed.Oops().Dot = text.MarkCreate(ed.Oops().LastGroup.LastLine, 1, ed.Oops().Dot)
				ed.Oops().TextModified = true
				ed.Oops().Marks[text.MarkModified] = text.MarkCreate(
					ed.Oops().Dot.Line,
					ed.Oops().Dot.Col,
					ed.Oops().Marks[text.MarkModified],
				)
			}
			currentFrame.Dot.Col = dotCol
			currentFrame.TextModified = true
			currentFrame.Marks[text.MarkModified] = text.MarkCreate(currentFrame.Dot.Line, currentFrame.Dot.Col, currentFrame.Marks[text.MarkModified])
		}
		cmdSuccess = true

	case CmdBacktab, CmdDown, CmdHome, CmdLeft, CmdReturn, CmdRight, CmdTab, CmdUp:
		if command == CmdReturn && EditMode == ModeInsert &&
			currentFrame.Options.Has(text.OptNewLine) {
			if currentFrame.Dot.Line.FLink == nil {
				currentFrame.Dot.Line.RealizeNull()
				cmdSuccess = ArrowCommand(currentFrame, command, rept, count, fromSpan)
			} else {
				currentFrame, cmdSuccess = Execute(
					currentFrame,
					ed,
					CmdSplitLine,
					rept,
					count,
					tparam,
					fromSpan,
				)
			}
		} else {
			cmdSuccess = ArrowCommand(currentFrame, command, rept, count, fromSpan)
		}

	case CmdDump:
		// TODO: Implement this in a sensible way for golang
		cmdSuccess = false

	case CmdEqualColumn:
		var request text.TPar
		if cmdErr = TparGet1(currentFrame, tparam, command, &request); cmdErr == nil {
			if j, _, err := TparToInt(&request, 1); err == nil {
				switch rept {
				case LeadParamNone, LeadParamPlus:
					cmdSuccess = (currentFrame.Dot.Col == j)
				case LeadParamMinus:
					cmdSuccess = (currentFrame.Dot.Col != j)
				case LeadParamPIndef:
					cmdSuccess = (currentFrame.Dot.Col >= j)
				case LeadParamNIndef:
					cmdSuccess = (currentFrame.Dot.Col <= j)
				}
			}
		}

	case CmdEqualEol:
		switch rept {
		case LeadParamNone, LeadParamPlus:
			cmdSuccess = (currentFrame.Dot.Col == currentFrame.Dot.Line.Used+1)
		case LeadParamMinus:
			cmdSuccess = (currentFrame.Dot.Col != currentFrame.Dot.Line.Used+1)
		case LeadParamPIndef:
			cmdSuccess = (currentFrame.Dot.Col >= currentFrame.Dot.Line.Used+1)
		case LeadParamNIndef:
			cmdSuccess = (currentFrame.Dot.Col <= currentFrame.Dot.Line.Used+1)
		}

	case CmdEqualEop, CmdEqualEof:
		cmdSuccess = (currentFrame.Dot.Line.FLink == nil)
		if command == CmdEqualEof {
			if currentFrame.InputFile != 0 {
				if !currentFrame.InputFileObj().Eof {
					cmdSuccess = false
				}
			}
		}
		if rept == LeadParamMinus {
			cmdSuccess = !cmdSuccess
		}

	case CmdEqualMark:
		var request text.TPar
		if cmdErr = TparGet1(currentFrame, tparam, command, &request); cmdErr != nil {
			return
		}
		var j int
		if j, cmdErr = TparToMark(&request); cmdErr != nil {
			return
		}
		if currentFrame.Marks[j] != nil {
			switch rept {
			case LeadParamNone, LeadParamPlus, LeadParamMinus:
				if currentFrame.Marks[j].Line == currentFrame.Dot.Line &&
					currentFrame.Marks[j].Col == currentFrame.Dot.Col {
					cmdSuccess = true
				}
				if rept == LeadParamMinus {
					cmdSuccess = !cmdSuccess
				}
			case LeadParamPIndef, LeadParamNIndef:
				if currentFrame.Marks[j].Line == currentFrame.Dot.Line {
					if rept == LeadParamPIndef {
						cmdSuccess = (currentFrame.Dot.Col >= currentFrame.Marks[j].Col)
					} else {
						cmdSuccess = (currentFrame.Dot.Col <= currentFrame.Marks[j].Col)
					}
				} else {
					lineNr := currentFrame.Dot.Line.Number()
					line2Nr := currentFrame.Marks[j].Line.Number()
					if rept == LeadParamPIndef {
						cmdSuccess = (lineNr >= line2Nr)
					} else {
						cmdSuccess = (lineNr <= line2Nr)
					}
				}
			}
		}

	case CmdEqualString:
		var request text.TPar
		if cmdErr = TparGet1(currentFrame, tparam, command, &request); cmdErr == nil {
			if request.Len == 0 {
				// If didn't specify, use default
				request = currentFrame.EqsTpar
				if request.Len == 0 {
					Screen.Message(MsgNoDefaultStr)
					return
				}
			} else {
				currentFrame.EqsTpar = request // If did specify, save for next time
			}
		}
		cmdSuccess = EqsGetRepEqs(currentFrame, rept, request)

	case CmdDoLastCommand, CmdExecuteString:
		if currentFrame == ed.Cmd() {
			Screen.Message(MsgNotWhileEditingCmd)
			return
		}
		if command == CmdExecuteString {
			var request text.TPar
			if cmdErr = TparGet1(currentFrame, tparam, command, &request); cmdErr != nil {
				return
			}

			ed.Cmd().ReturnFrame = currentFrame
			currentFrame = ed.Cmd()

			// Zap frame COMMAND's current contents
			firstLine := ed.Cmd().FirstGroup.FirstLine
			lastLine := ed.Cmd().LastGroup.LastLine.BLink
			if lastLine != nil {
				text.MarksSqueeze(firstLine, 1, lastLine.FLink, 1)
				text.LinesExtract(firstLine, lastLine)
			}

			// Insert the new tpar into frame COMMAND
			if ed.Cmd().Marks[text.MarkEquals], cmdErr = text.InsertTpar(&request, ed.Cmd().Dot, ed.Cmd().Marks[text.MarkEquals]); cmdErr != nil {
				return
			}

			currentFrame = currentFrame.ReturnFrame
		}

		// Recompile and execute frame COMMAND
		if _, ok := Spans.Find(ed.Cmd().Span.Name); ok {
			var ok bool
			currentFrame, ok = CodeCompile(currentFrame, ed.Compiler(), ed.Cmd().Span, true)
			if !ok {
				return
			}
			currentFrame, cmdSuccess = CodeInterpret(
				currentFrame,
				ed,
				rept,
				count,
				ed.Cmd().Span.Code,
				true,
			)
		}

	case CmdFileInput, CmdFileOutput, CmdFileEdit, CmdFileRead, CmdFileWrite,
		CmdFileRewind, CmdFileKill, CmdFileSave,
		CmdFileGlobalInput, CmdFileGlobalOutput, CmdFileGlobalRewind, CmdFileGlobalKill:
		cmdSuccess = ed.Files().Command(currentFrame, command, rept, count, tparam, fromSpan)

	case CmdFileExecute:
		if currentFrame == ed.Cmd() {
			Screen.Message(MsgNotWhileEditingCmd)
			return
		}
		var request text.TPar
		if cmdErr = TparGet1(currentFrame, tparam, command, &request); cmdErr == nil {
			newTparam := request
			ed.Cmd().ReturnFrame = currentFrame
			currentFrame = ed.Cmd()
			// Zap frame COMMAND's current contents
			firstLine := ed.Cmd().FirstGroup.FirstLine
			lastLine := ed.Cmd().LastGroup.LastLine.BLink
			if lastLine != nil {
				text.MarksSqueeze(firstLine, 1, lastLine.FLink, 1)
				text.LinesExtract(firstLine, lastLine)
			}
			if ed.Files().Command(currentFrame, CmdFileExecute, LeadParamNone, 0, &newTparam, false) {
				currentFrame = currentFrame.ReturnFrame
				// Recompile and execute frame COMMAND
				if _, ok := Spans.Find(ed.Cmd().Span.Name); ok {
					var ok bool
					currentFrame, ok = CodeCompile(currentFrame, ed.Compiler(), ed.Cmd().Span, true)
					if ok {
						currentFrame, cmdSuccess = CodeInterpret(
							currentFrame,
							ed,
							rept,
							count,
							ed.Cmd().Span.Code,
							true,
						)
					}
				}
			} else {
				currentFrame = currentFrame.ReturnFrame
			}
		}

	case CmdFileTable:
		ed.Files().Table()
		cmdSuccess = true

	case CmdFrameEdit:
		var request text.TPar
		if cmdErr = TparGet1(currentFrame, tparam, command, &request); cmdErr == nil {
			newName := request.Str.Slice(1, request.Len)
			if newFrame, ok := FrameEdit(currentFrame, newName); ok {
				currentFrame = newFrame
				cmdSuccess = true
			} else {
				cmdSuccess = false
			}
		}

	case CmdFrameKill:
		var request text.TPar
		if cmdErr = TparGet1(currentFrame, tparam, command, &request); cmdErr == nil {
			newName := request.Str.Slice(1, request.Len)
			cmdErr = FrameKill(currentFrame, ed.Compiler(), newName)
			cmdSuccess = cmdErr == nil
		}

	case CmdFrameParameters:
		cmdErr = currentFrame.Parameter(tparam)
		cmdSuccess = cmdErr == nil

	case CmdFrameReturn:
		for i := 1; i <= count; i++ {
			if currentFrame.ReturnFrame == nil {
				currentFrame = oldFrame
				return
			}
			currentFrame = currentFrame.ReturnFrame
		}
		cmdSuccess = true

	case CmdGet:
		var request text.TPar
		if cmdErr = TparGet1(currentFrame, tparam, command, &request); cmdErr == nil {
			if request.Len == 0 {
				// If didn't specify, use default
				request = currentFrame.GetTpar
				if request.Len == 0 {
					Screen.Message(MsgNoDefaultStr)
					return
				}
			} else {
				currentFrame.GetTpar = request // If did specify, save for next time
			}
			cmdSuccess = EqsGetRepGet(currentFrame, count, request, fromSpan)
		}

	case CmdHelp:
		if terminal.LudwigMode == terminal.LudwigBatch {
			Screen.Message(MsgInteractiveModeOnly)
			return
		}
		var request text.TPar
		if cmdErr = TparGet1(currentFrame, tparam, command, &request); cmdErr == nil {
			HelpHelp(string(request.Str.Slice(1, request.Len)))
			cmdSuccess = true // Never fails
		}

	case CmdInsertChar:
		cmdSuccess = CharcmdInsert(currentFrame, rept, count, fromSpan)

	case CmdInsertLine:
		if count != 0 {
			firstLine, lastLine := text.LinesCreate(iabs(count))
			text.LinesInject(firstLine, lastLine, currentFrame.Dot.Line)
			if count > 0 {
				currentFrame.Marks[text.MarkEquals] = text.MarkCreate(currentFrame.Dot.Line, currentFrame.Dot.Col, currentFrame.Marks[text.MarkEquals])
				currentFrame.Dot = text.MarkCreate(firstLine, currentFrame.Dot.Col, currentFrame.Dot)
			} else {
				currentFrame.Marks[text.MarkEquals] = text.MarkCreate(firstLine, currentFrame.Dot.Col, currentFrame.Marks[text.MarkEquals])
			}
			currentFrame.TextModified = true
			currentFrame.Marks[text.MarkModified] = text.MarkCreate(currentFrame.Dot.Line, currentFrame.Dot.Col, currentFrame.Marks[text.MarkModified])
		} else {
			currentFrame.Marks[text.MarkEquals] = text.MarkCreate(currentFrame.Dot.Line, currentFrame.Dot.Col, currentFrame.Marks[text.MarkEquals])
		}
		cmdSuccess = true

	case CmdInsertMode:
		EditMode = ModeInsert
		cmdSuccess = true

	case CmdInsertText:
		if FileData.OldCmds && !fromSpan {
			if rept == LeadParamNone {
				EditMode = ModeInsert
				cmdSuccess = true
			} else {
				Screen.Message(MsgSyntaxError)
			}
		} else {
			var request text.TPar
			if cmdErr = TparGet1(currentFrame, tparam, command, &request); cmdErr == nil {
				if request.Con == nil {
					cmdSuccess = text.Insert(true, count, request.Str, request.Len, currentFrame.Dot)
					if cmdSuccess && (count*request.Len != 0) {
						currentFrame.TextModified = true
						currentFrame.Marks[text.MarkModified] = text.MarkCreate(currentFrame.Dot.Line, currentFrame.Dot.Col, currentFrame.Marks[text.MarkModified])
					}
				} else {
					for i := 1; i <= count; i++ {
						if currentFrame.Marks[text.MarkEquals], cmdErr = text.InsertTpar(&request, currentFrame.Dot, currentFrame.Marks[text.MarkEquals]); cmdErr != nil {
							return
						}
					}
					currentFrame.TextModified = true
					currentFrame.Marks[text.MarkModified] = text.MarkCreate(currentFrame.Dot.Line, currentFrame.Dot.Col, currentFrame.Marks[text.MarkModified])
					cmdSuccess = true
				}
			}
		}

	case CmdInsertInvisible:
		if terminal.LudwigMode != terminal.LudwigScreen {
			return
		}
		var i int
		if currentFrame.Dot.Col > currentFrame.Dot.Line.Used {
			i = text.MaxStrLenP - currentFrame.Dot.Col
		} else {
			i = text.MaxStrLen - currentFrame.Dot.Line.Used
		}
		if rept == LeadParamPIndef {
			count = i
		}
		if count > i {
			return
		}
		newStr := BlankString.Clone()
		i = 0
		for i < count {
			key := terminal.GetKey()
			if TtControlC {
				return
			}
			if text.IsPrintable(rune(key)) {
				i++
				newStr.Set(i, byte(key))
			} else if key == 13 {
				if rept == LeadParamPIndef {
					count = i
				} else {
					i = count
				}
			} else {
				terminal.Beep()
			}
		}
		cmdSuccess = text.Insert(true, 1, newStr, count, currentFrame.Dot)
		if cmdSuccess && count != 0 {
			currentFrame.TextModified = true
			currentFrame.Marks[text.MarkModified] = text.MarkCreate(currentFrame.Dot.Line, currentFrame.Dot.Col, currentFrame.Marks[text.MarkModified])
		}

	case CmdJump:
		switch rept {
		case LeadParamNone, LeadParamPlus, LeadParamPInt:
			if currentFrame.Dot.Col+count > text.MaxStrLenP {
				return
			}
		case LeadParamMinus, LeadParamNInt:
			if currentFrame.Dot.Col <= -count {
				return
			}
		case LeadParamPIndef:
			if currentFrame.Dot.Col > currentFrame.Dot.Line.Used+1 {
				return
			}
			count = 1 + currentFrame.Dot.Line.Used - currentFrame.Dot.Col
		case LeadParamNIndef:
			count = 1 - currentFrame.Dot.Col
		case LeadParamMarker:
			currentFrame.Dot = text.MarkCreate(theMark.Line, theMark.Col, currentFrame.Dot)
			count = 0
		}
		currentFrame.Dot.Col += count
		cmdSuccess = true

	case CmdLineCentre:
		cmdSuccess = WordCentre(currentFrame, rept, count)

	case CmdLineFill:
		cmdErr = WordFill(currentFrame, rept, count)
		cmdSuccess = cmdErr == nil

	case CmdLineJustify:
		cmdSuccess = WordJustify(currentFrame, rept, count)

	case CmdLineSquash:
		cmdSuccess = WordSqueeze(currentFrame, rept, count)

	case CmdLineLeft:
		cmdSuccess = WordLeft(currentFrame, rept, count)

	case CmdLineRight:
		cmdSuccess = WordRight(currentFrame, rept, count)

	case CmdWordAdvance:
		if FileData.OldCmds {
			cmdErr = WordAdvanceWord(currentFrame, rept, count)
			cmdSuccess = cmdErr == nil
		} else {
			cmdSuccess = NewwordAdvanceWord(currentFrame, rept, count)
		}

	case CmdWordDelete:
		if FileData.OldCmds {
			cmdErr = WordDeleteWord(currentFrame, ed.Oops(), rept, count)
			cmdSuccess = cmdErr == nil
		} else {
			cmdErr = NewwordDeleteWord(currentFrame, ed.Oops(), rept, count)
			cmdSuccess = cmdErr == nil
		}

	case CmdAdvanceParagraph:
		cmdSuccess = NewwordAdvanceParagraph(currentFrame, rept, count)

	case CmdDeleteParagraph:
		cmdErr = NewwordDeleteParagraph(currentFrame, ed.Oops(), rept, count)
		cmdSuccess = cmdErr == nil

	case CmdMark:
		cmdSuccess = true
		if count < 0 {
			currentFrame.Marks[-count] = text.MarkDestroy(currentFrame.Marks[-count])
		} else {
			currentFrame.Marks[count] = text.MarkCreate(currentFrame.Dot.Line, currentFrame.Dot.Col, currentFrame.Marks[count])
		}

	case CmdNoop:
		// Nothing to do, as one might expect

	case CmdCommand:
		if rept == LeadParamMinus {
			if EditMode != ModeCommand {
				PreviousMode = EditMode
				EditMode = ModeCommand
			} else {
				return
			}
		} else {
			if EditMode == ModeCommand {
				EditMode = PreviousMode
			} else {
				if terminal.LudwigMode != terminal.LudwigScreen {
					Screen.Message(MsgScreenModeOnly)
					return
				}
				if cmdErr = UserCommandIntroducer(currentFrame); cmdErr != nil {
					return
				}
			}
		}
		cmdSuccess = true

	case CmdOvertypeMode:
		EditMode = ModeOvertype
		cmdSuccess = true

	case CmdOvertypeText:
		if FileData.OldCmds && !fromSpan {
			if rept == LeadParamNone {
				EditMode = ModeOvertype
				cmdSuccess = true
			} else {
				Screen.Message(MsgSyntaxError)
			}
		} else {
			var request text.TPar
			if cmdErr = TparGet1(currentFrame, tparam, command, &request); cmdErr == nil {
				cmdSuccess = text.Overtype(true, count, request.Str, request.Len, currentFrame.Dot)
				if cmdSuccess && (count*request.Len != 0) {
					currentFrame.TextModified = true
					currentFrame.Marks[text.MarkModified] = text.MarkCreate(currentFrame.Dot.Line, currentFrame.Dot.Col, currentFrame.Marks[text.MarkModified])
				}
			}
		}

	case CmdPage:
		if !fromSpan {
			Screen.Message(MsgPaging)
			if terminal.LudwigMode == terminal.LudwigScreen {
				terminal.Flush()
			}
		}
		cmdSuccess = ed.Files().Page(currentFrame)
		// Clean up the PAGING message
		if !fromSpan {
			Screen.ClearMsgs(false)
		}

	case CmdOpSysCommand:
		var request text.TPar
		if cmdErr = TparGet1(currentFrame, tparam, command, &request); cmdErr == nil {
			var firstLine, lastLine *text.Line
			var ok bool
			if firstLine, lastLine, _, ok = files.Command(&request); !ok {
				return
			}
			if firstLine != nil {
				text.LinesInject(firstLine, lastLine, currentFrame.Dot.Line)
				currentFrame.Marks[text.MarkEquals] = text.MarkCreate(firstLine, 1, currentFrame.Marks[text.MarkEquals])
				currentFrame.TextModified = true
				currentFrame.Marks[text.MarkModified] = text.MarkCreate(lastLine.FLink, 1, currentFrame.Marks[text.MarkModified])
				currentFrame.Dot = text.MarkCreate(lastLine.FLink, 1, currentFrame.Dot)
				cmdSuccess = true
			}
		}

	case CmdPositionColumn:
		if count > text.MaxStrLen {
			return
		}
		currentFrame.Dot.Col = count
		cmdSuccess = true

	case CmdPositionLine:
		newLine := currentFrame.LineFromNumber(count)
		if newLine == nil {
			return
		}
		cmdSuccess = true
		currentFrame.Marks[text.MarkEquals] = text.MarkCreate(currentFrame.Dot.Line, currentFrame.Dot.Col, currentFrame.Marks[text.MarkEquals])
		currentFrame.Dot = text.MarkCreate(newLine, 1, currentFrame.Dot)

	case CmdQuit:
		currentFrame, cmdSuccess = QuitCommand(currentFrame, ed.Files())

	case CmdReplace:
		var request, request2 text.TPar
		if cmdErr = TparGet2(currentFrame, tparam, command, &request, &request2); cmdErr == nil {
			if request.Len == 0 { // If didn't specify, use default
				if currentFrame.Rep1Tpar.Len == 0 {
					Screen.Message(MsgNoDefaultStr)
					return
				}
			} else {
				currentFrame.Rep1Tpar = request // If did specify, save for next time
				currentFrame.Rep2Tpar = request2
				request2.Con = nil
			}
			cmdSuccess = EqsGetRepRep(
				currentFrame,
				rept,
				count,
				currentFrame.Rep1Tpar,
				currentFrame.Rep2Tpar,
				fromSpan,
			)
		}

	case CmdRubout:
		cmdSuccess = CharcmdRubout(currentFrame, rept, count, fromSpan)

	case CmdSetMarginLeft:
		if rept == LeadParamMinus {
			currentFrame.MarginLeft = Screen.Defaults.MarginLeft
		} else {
			if currentFrame.Dot.Col >= currentFrame.MarginRight {
				Screen.Message(MsgLeftMarginGeRight)
				return
			}
			currentFrame.MarginLeft = currentFrame.Dot.Col
		}
		cmdSuccess = true

	case CmdSetMarginRight:
		if rept == LeadParamMinus {
			currentFrame.MarginRight = Screen.Defaults.MarginRight
		} else {
			if currentFrame.Dot.Col <= currentFrame.MarginLeft {
				Screen.Message(MsgLeftMarginGeRight)
				return
			}
			currentFrame.MarginRight = currentFrame.Dot.Col
		}
		cmdSuccess = true

	case CmdSpanJump, CmdSpanCompile, CmdSpanCopy, CmdSpanDefine,
		CmdSpanExecute, CmdSpanExecuteNoRecompile, CmdSpanTransfer:
		var request text.TPar
		if cmdErr = TparGet1(currentFrame, tparam, command, &request); cmdErr == nil {
			newName := request.Str.Slice(1, request.Len)
			switch command {
			case CmdSpanDefine:
				if rept == LeadParamMinus {
					if newSpan, ok := Spans.Find(newName); ok {
						cmdErr = Spans.Destroy(ed.Compiler(), newSpan)
						cmdSuccess = cmdErr == nil
					} else {
						cmdErr = MsgNoSuchSpan
					}
				} else {
					cmdErr = Spans.Create(ed.Compiler(), newName, theMark, currentFrame.Dot)
					cmdSuccess = cmdErr == nil
				}

			case CmdSpanJump:
				if newSpan, ok := Spans.Find(newName); ok {
					var newCol int
					var newLine *text.Line
					if rept == LeadParamMinus {
						newCol = newSpan.MarkOne.Col
						newLine = newSpan.MarkOne.Line
					} else {
						newCol = newSpan.MarkTwo.Col
						newLine = newSpan.MarkTwo.Line
					}
					if frameOf(newLine.Group.Frame) == currentFrame {
						currentFrame.Marks[text.MarkEquals] = text.MarkCreate(currentFrame.Dot.Line, currentFrame.Dot.Col, currentFrame.Marks[text.MarkEquals])
						currentFrame.Dot = text.MarkCreate(newLine, newCol, currentFrame.Dot)
						cmdSuccess = true
					} else {
						fr := frameOf(newLine.Group.Frame)

						if newFrame, ok := FrameEdit(currentFrame, fr.Span.Name); ok {
							currentFrame = newFrame
							if fr.Marks[text.MarkEquals] != nil {
								fr.Marks[text.MarkEquals] = text.MarkDestroy(fr.Marks[text.MarkEquals])
							}
							fr.Dot = text.MarkCreate(newLine, newCol, fr.Dot)
							cmdSuccess = true
						}
					}
				} else {
					Screen.Message(MsgNoSuchSpan)
				}

			case CmdSpanCopy, CmdSpanTransfer:
				if newSpan, ok := Spans.Find(newName); ok {
					currentFrame.Marks[text.MarkEquals], currentFrame.Dot, cmdErr = text.Move(
						command == CmdSpanCopy,
						count,
						newSpan.MarkOne,
						newSpan.MarkTwo,
						currentFrame.Dot,                    // Dest
						currentFrame.Marks[text.MarkEquals], // New_Start
						currentFrame.Dot,                    // New_End
					)
					cmdSuccess = cmdErr == nil
					if command == CmdSpanTransfer && newSpan.Frame == nil && cmdSuccess {
						newSpan.MarkOne = text.MarkCreate(
							currentFrame.Marks[text.MarkEquals].Line,
							currentFrame.Marks[text.MarkEquals].Col,
							newSpan.MarkOne,
						)
						newSpan.MarkTwo = text.MarkCreate(currentFrame.Dot.Line, currentFrame.Dot.Col, newSpan.MarkTwo)
					}
				} else {
					Screen.Message(MsgNoSuchSpan)
				}

			case CmdSpanCompile, CmdSpanExecute, CmdSpanExecuteNoRecompile:
				if newSpan, ok := Spans.Find(newName); ok {
					if newSpan.Code == nil || command != CmdSpanExecuteNoRecompile {
						var ok bool
						currentFrame, ok = CodeCompile(currentFrame, ed.Compiler(), newSpan, true)
						if !ok {
							return
						}
					}
					if command == CmdSpanCompile {
						cmdSuccess = true
					} else {
						currentFrame, cmdSuccess = CodeInterpret(
							currentFrame,
							ed,
							rept,
							count,
							newSpan.Code,
							true,
						)
					}
				} else {
					Screen.Message(MsgNoSuchSpan)
				}
			}
		}

	case CmdSpanIndex:
		cmdSuccess = SpanIndex(&Spans)

	case CmdSpanAssign:
		var request, request2 text.TPar
		if cmdErr = TparGet2(currentFrame, tparam, command, &request, &request2); cmdErr != nil {
			return
		}
		if request.Len == 0 {
			return
		}
		newName := request.Str.Slice(1, request.Len)
		newSpan, found := Spans.Find(newName)
		if found {
			// Grunge the old one
			if newSpan == ed.Oops().Span {
				if !text.Remove(ed.Oops().Span.MarkOne, ed.Oops().Span.MarkTwo) {
					return
				}
			} else {
				// Make sure oops_span is okay
				ed.Oops().Span.MarkTwo = text.MarkCreate(ed.Oops().LastGroup.LastLine, 1, ed.Oops().Span.MarkTwo)
				if ed.Oops().Marks[text.MarkEquals], ed.Oops().Dot, cmdErr = text.Move(
					false, // Don't copy, transfer
					1,     // One instance of
					newSpan.MarkOne,
					newSpan.MarkTwo,
					ed.Oops().Span.MarkTwo,           // destination
					ed.Oops().Marks[text.MarkEquals], // leave at start
					ed.Oops().Dot,                    // leave at end
				); cmdErr != nil {
					return
				}
			}
		} else {
			// Create a span in frame "HEAP"
			ed.Heap().Span.MarkTwo = text.MarkCreate(ed.Heap().LastGroup.LastLine, 1, ed.Heap().Span.MarkTwo)
			if cmdErr = Spans.Create(ed.Compiler(), newName, ed.Heap().Span.MarkTwo, ed.Heap().Span.MarkTwo); cmdErr != nil {
				return
			}
			if newSpan, found = Spans.Find(newName); !found {
				return
			}
		}
		// Now copy the tpar into the span
		if newSpan.MarkOne, cmdErr = text.InsertTpar(&request2, newSpan.MarkTwo, newSpan.MarkOne); cmdErr != nil {
			return
		}
		fr := frameOf(newSpan.MarkTwo.Line.Group.Frame)
		fr.TextModified = true
		fr.Marks[text.MarkModified] = text.MarkCreate(newSpan.MarkTwo.Line, newSpan.MarkTwo.Col, fr.Marks[text.MarkModified])
		cmdSuccess = true

	case CmdSplitLine:
		if currentFrame.Dot.Line.FLink == nil {
			currentFrame.Dot.Line.RealizeNull()
		}
		currentFrame.Marks[text.MarkEquals], cmdErr = text.SplitLine(currentFrame.Dot, 0, currentFrame.Marks[text.MarkEquals])
		cmdSuccess = cmdErr == nil

	case CmdSwapLine:
		cmdErr = SwapLine(currentFrame, rept, count)
		cmdSuccess = cmdErr == nil

	case CmdUserCommandIntroducer:
		if terminal.LudwigMode != terminal.LudwigScreen {
			Screen.Message(MsgScreenModeOnly)
			return
		}
		cmdErr = UserCommandIntroducer(currentFrame)
		cmdSuccess = cmdErr == nil

	case CmdUserKey:
		if terminal.LudwigMode != terminal.LudwigScreen {
			Screen.Message(MsgScreenModeOnly)
			return
		}
		var request, request2 text.TPar
		if cmdErr = TparGet2(currentFrame, tparam, command, &request, &request2); cmdErr == nil {
			if request.Len == 0 {
				cmdSuccess = false
			} else {
				currentFrame, cmdErr = UserKey(currentFrame, ed.Compiler(), ed.Heap(), &request, &request2)
				cmdSuccess = cmdErr == nil
			}
		}

	case CmdUserParent:
		if terminal.LudwigMode == terminal.LudwigBatch {
			Screen.Message(MsgInteractiveModeOnly)
			return
		}
		cmdSuccess = UserParent()

	case CmdUserSubprocess:
		if terminal.LudwigMode == terminal.LudwigBatch {
			Screen.Message(MsgInteractiveModeOnly)
			return
		}
		cmdSuccess = UserSubprocess()

	case CmdUserUndo:
		cmdErr = UserUndo()
		cmdSuccess = cmdErr == nil

	case CmdWindowBackward, CmdWindowEnd, CmdWindowForward, CmdWindowLeft,
		CmdWindowMiddle, CmdWindowNew, CmdWindowRight, CmdWindowScroll,
		CmdWindowSetHeight, CmdWindowTop, CmdWindowUpdate:
		cmdSuccess = WindowCommand(currentFrame, command, rept, count, fromSpan)

	case CmdResizeWindow:
		Screen.Resize(currentFrame)
		cmdSuccess = true

	case CmdValidate:
		cmdErr = ValidateCommand(currentFrame, ed)
		cmdSuccess = cmdErr == nil

	case CmdBlockDefine, CmdBlockTransfer, CmdBlockCopy:
		Screen.Message(MsgNotImplemented)

	default:
		Screen.Message(DbgInternalLogicError)
	}

	if cmdSuccess {
		eqSet := false
		switch CmdTable.Attributes[command].EqAction {
		case EqOld:
			eqSet = true
			oldFrame.Marks[text.MarkEquals] = text.MarkCreate(oldDot.Line, oldDot.Col, oldFrame.Marks[text.MarkEquals])
		case EqDel:
			eqSet = true
			oldFrame.Marks[text.MarkEquals] = text.MarkDestroy(oldFrame.Marks[text.MarkEquals])
		case EqNil:
			eqSet = true
		}
		if !eqSet {
			Screen.Message(MsgEqualsNotSet)
		}
	}
	return
}
