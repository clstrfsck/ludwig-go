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
	handler := commandHandlers[command]
	if handler == nil {
		Screen.Message(DbgInternalLogicError)
	} else {
		s := &execState{
			ed:           ed,
			command:      command,
			rept:         rept,
			count:        count,
			tparam:       tparam,
			fromSpan:     fromSpan,
			theMark:      theMark,
			oldFrame:     oldFrame,
			currentFrame: currentFrame,
		}
		handler(s)
		currentFrame, cmdSuccess, cmdErr = s.currentFrame, s.cmdSuccess, s.cmdErr
		if s.returned {
			return
		}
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

func execAdvance(s *execState) {
	// Establish which line to advance to
	s.cmdSuccess = (s.rept == LeadParamPIndef || s.rept == LeadParamNIndef || s.rept == LeadParamMarker)
	newLine := s.currentFrame.Dot.Line
	switch s.rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		if s.count < 20 {
			for s.count > 0 {
				s.count--
				newLine = newLine.FLink
				if newLine == nil {
					s.returned = true
					return
				}
			}
		} else {
			lineNr := newLine.Number()
			newLine = s.currentFrame.LineFromNumber(lineNr + s.count)
			if newLine == nil {
				s.returned = true
				return
			}
		}
		// if flink is nil we are on eop-line, so fail
		if newLine.FLink == nil {
			s.returned = true
			return
		}
		s.cmdSuccess = true

	case LeadParamMinus, LeadParamNInt:
		s.count = -s.count
		if s.count < 20 {
			for s.count > 0 {
				s.count--
				newLine = newLine.BLink
				if newLine == nil {
					s.returned = true
					return
				}
			}
		} else {
			lineNr := newLine.Number()
			if s.count >= lineNr {
				s.returned = true
				return
			}
			newLine = s.currentFrame.LineFromNumber(lineNr - s.count)
			if newLine == nil {
				s.returned = true
				return
			}
		}
		s.cmdSuccess = true

	case LeadParamPIndef:
		newLine = s.currentFrame.LastGroup.LastLine

	case LeadParamNIndef:
		newLine = s.currentFrame.FirstGroup.FirstLine

	case LeadParamMarker:
		newLine = s.theMark.Line
	}

	s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkEquals])
	s.currentFrame.Dot = text.MarkCreate(newLine, 1, s.currentFrame.Dot)
}

func execBridge(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		s.cmdSuccess = NextbridgeCommand(s.currentFrame, s.count, &request, s.command == CmdBridge)
	}
}

func execCaseEdit(s *execState) {
	s.cmdSuccess = CaseDittoCommand(s.currentFrame, s.command, s.rept, s.count, s.fromSpan)
}

func execDeleteChar(s *execState) {
	if s.rept != LeadParamMarker {
		s.cmdSuccess = CharcmdDelete(s.currentFrame, s.rept, s.count, s.fromSpan)
	} else {
		theOtherMark := s.currentFrame.Dot
		lineNr := s.currentFrame.Dot.Line.Number()
		line2Nr := s.theMark.Line.Number()
		if lineNr > line2Nr || (lineNr == line2Nr && s.currentFrame.Dot.Col > s.theMark.Col) {
			// Reverse mark pointers to get theOtherMark first
			anotherMark := s.theMark
			s.theMark = theOtherMark
			theOtherMark = anotherMark
		}
		if s.currentFrame != s.ed.Oops() {
			// Make sure oops_span is okay
			s.ed.Oops().Span.MarkTwo = text.MarkCreate(s.ed.Oops().LastGroup.LastLine, 1, s.ed.Oops().Span.MarkTwo)
			s.ed.Oops().Marks[text.MarkEquals], s.ed.Oops().Dot, s.cmdErr = text.Move(
				false,                              // Don't copy, transfer
				1,                                  // One instance of
				theOtherMark,                       // starting pos
				s.theMark,                          // ending pos
				s.ed.Oops().Span.MarkTwo,           // destination
				s.ed.Oops().Marks[text.MarkEquals], // leave at start
				s.ed.Oops().Dot,                    // leave at end
			)
			s.cmdSuccess = s.cmdErr == nil
			s.ed.Oops().TextModified = true
			s.ed.Oops().Marks[text.MarkModified] = text.MarkCreate(
				s.ed.Oops().Dot.Line,
				s.ed.Oops().Dot.Col,
				s.ed.Oops().Marks[text.MarkModified],
			)
		} else {
			s.cmdSuccess = text.Remove(theOtherMark, s.theMark)
		}
		s.currentFrame.TextModified = true
		s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkModified])
	}
}

func execDeleteLine(s *execState) {
	// Establish which lines to kill, this is common to K and FW cmds
	firstLine, lastLine, ok := ExecComputeLineRange(s.currentFrame, s.rept, s.count)
	if !ok {
		s.returned = true
		return
	}
	if firstLine != nil {
		dotCol := s.currentFrame.Dot.Col
		if lastLine.FLink == nil {
			s.returned = true
			return
		}
		text.MarksSqueeze(firstLine, 1, lastLine.FLink, 1)
		text.LinesExtract(firstLine, lastLine)
		if s.currentFrame != s.ed.Oops() {
			text.LinesInject(firstLine, lastLine, s.ed.Oops().LastGroup.LastLine)
			s.ed.Oops().Marks[text.MarkEquals] = text.MarkCreate(firstLine, 1, s.ed.Oops().Marks[text.MarkEquals])
			s.ed.Oops().Dot = text.MarkCreate(s.ed.Oops().LastGroup.LastLine, 1, s.ed.Oops().Dot)
			s.ed.Oops().TextModified = true
			s.ed.Oops().Marks[text.MarkModified] = text.MarkCreate(
				s.ed.Oops().Dot.Line,
				s.ed.Oops().Dot.Col,
				s.ed.Oops().Marks[text.MarkModified],
			)
		}
		s.currentFrame.Dot.Col = dotCol
		s.currentFrame.TextModified = true
		s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkModified])
	}
	s.cmdSuccess = true
}

func execBacktab(s *execState) {
	if s.command == CmdReturn && EditMode == ModeInsert &&
		s.currentFrame.Options.Has(text.OptNewLine) {
		if s.currentFrame.Dot.Line.FLink == nil {
			s.currentFrame.Dot.Line.RealizeNull()
			s.cmdSuccess = ArrowCommand(s.currentFrame, s.command, s.rept, s.count, s.fromSpan)
		} else {
			s.currentFrame, s.cmdSuccess = Execute(
				s.currentFrame,
				s.ed,
				CmdSplitLine,
				s.rept,
				s.count,
				s.tparam,
				s.fromSpan,
			)
		}
	} else {
		s.cmdSuccess = ArrowCommand(s.currentFrame, s.command, s.rept, s.count, s.fromSpan)
	}
}

func execDump(s *execState) {
	// TODO: Implement this in a sensible way for golang
	s.cmdSuccess = false
}

func execEqualColumn(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		if j, _, err := TparToInt(&request, 1); err == nil {
			switch s.rept {
			case LeadParamNone, LeadParamPlus:
				s.cmdSuccess = (s.currentFrame.Dot.Col == j)
			case LeadParamMinus:
				s.cmdSuccess = (s.currentFrame.Dot.Col != j)
			case LeadParamPIndef:
				s.cmdSuccess = (s.currentFrame.Dot.Col >= j)
			case LeadParamNIndef:
				s.cmdSuccess = (s.currentFrame.Dot.Col <= j)
			}
		}
	}
}

func execEqualEol(s *execState) {
	switch s.rept {
	case LeadParamNone, LeadParamPlus:
		s.cmdSuccess = (s.currentFrame.Dot.Col == s.currentFrame.Dot.Line.Used+1)
	case LeadParamMinus:
		s.cmdSuccess = (s.currentFrame.Dot.Col != s.currentFrame.Dot.Line.Used+1)
	case LeadParamPIndef:
		s.cmdSuccess = (s.currentFrame.Dot.Col >= s.currentFrame.Dot.Line.Used+1)
	case LeadParamNIndef:
		s.cmdSuccess = (s.currentFrame.Dot.Col <= s.currentFrame.Dot.Line.Used+1)
	}
}

func execEqualEop(s *execState) {
	s.cmdSuccess = (s.currentFrame.Dot.Line.FLink == nil)
	if s.command == CmdEqualEof {
		if s.currentFrame.InputFile != 0 {
			if !s.currentFrame.InputFileObj().Eof {
				s.cmdSuccess = false
			}
		}
	}
	if s.rept == LeadParamMinus {
		s.cmdSuccess = !s.cmdSuccess
	}
}

func execEqualMark(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr != nil {
		s.returned = true
		return
	}
	var j int
	if j, s.cmdErr = TparToMark(&request); s.cmdErr != nil {
		s.returned = true
		return
	}
	if s.currentFrame.Marks[j] != nil {
		switch s.rept {
		case LeadParamNone, LeadParamPlus, LeadParamMinus:
			if s.currentFrame.Marks[j].Line == s.currentFrame.Dot.Line &&
				s.currentFrame.Marks[j].Col == s.currentFrame.Dot.Col {
				s.cmdSuccess = true
			}
			if s.rept == LeadParamMinus {
				s.cmdSuccess = !s.cmdSuccess
			}
		case LeadParamPIndef, LeadParamNIndef:
			if s.currentFrame.Marks[j].Line == s.currentFrame.Dot.Line {
				if s.rept == LeadParamPIndef {
					s.cmdSuccess = (s.currentFrame.Dot.Col >= s.currentFrame.Marks[j].Col)
				} else {
					s.cmdSuccess = (s.currentFrame.Dot.Col <= s.currentFrame.Marks[j].Col)
				}
			} else {
				lineNr := s.currentFrame.Dot.Line.Number()
				line2Nr := s.currentFrame.Marks[j].Line.Number()
				if s.rept == LeadParamPIndef {
					s.cmdSuccess = (lineNr >= line2Nr)
				} else {
					s.cmdSuccess = (lineNr <= line2Nr)
				}
			}
		}
	}
}

func execEqualString(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		if request.Len == 0 {
			// If didn't specify, use default
			request = s.currentFrame.EqsTpar
			if request.Len == 0 {
				Screen.Message(MsgNoDefaultStr)
				s.returned = true
				return
			}
		} else {
			s.currentFrame.EqsTpar = request // If did specify, save for next time
		}
	}
	s.cmdSuccess = EqsGetRepEqs(s.currentFrame, s.rept, request)
}

func execDoLastCommand(s *execState) {
	if s.currentFrame == s.ed.Cmd() {
		Screen.Message(MsgNotWhileEditingCmd)
		s.returned = true
		return
	}
	if s.command == CmdExecuteString {
		var request text.TPar
		if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr != nil {
			s.returned = true
			return
		}

		s.ed.Cmd().ReturnFrame = s.currentFrame
		s.currentFrame = s.ed.Cmd()

		// Zap frame COMMAND's current contents
		firstLine := s.ed.Cmd().FirstGroup.FirstLine
		lastLine := s.ed.Cmd().LastGroup.LastLine.BLink
		if lastLine != nil {
			text.MarksSqueeze(firstLine, 1, lastLine.FLink, 1)
			text.LinesExtract(firstLine, lastLine)
		}

		// Insert the new tpar into frame COMMAND
		if s.ed.Cmd().Marks[text.MarkEquals], s.cmdErr = text.InsertTpar(&request, s.ed.Cmd().Dot, s.ed.Cmd().Marks[text.MarkEquals]); s.cmdErr != nil {
			s.returned = true
			return
		}

		s.currentFrame = s.currentFrame.ReturnFrame
	}

	// Recompile and execute frame COMMAND
	if _, ok := Spans.Find(s.ed.Cmd().Span.Name); ok {
		var ok bool
		s.currentFrame, ok = CodeCompile(s.currentFrame, s.ed.Compiler(), s.ed.Cmd().Span, true)
		if !ok {
			s.returned = true
			return
		}
		s.currentFrame, s.cmdSuccess = CodeInterpret(
			s.currentFrame,
			s.ed,
			s.rept,
			s.count,
			s.ed.Cmd().Span.Code,
			true,
		)
	}
}

func execFileInput(s *execState) {
	s.cmdSuccess = s.ed.Files().Command(s.currentFrame, s.command, s.rept, s.count, s.tparam, s.fromSpan)
}

func execFileExecute(s *execState) {
	if s.currentFrame == s.ed.Cmd() {
		Screen.Message(MsgNotWhileEditingCmd)
		s.returned = true
		return
	}
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		newTparam := request
		s.ed.Cmd().ReturnFrame = s.currentFrame
		s.currentFrame = s.ed.Cmd()
		// Zap frame COMMAND's current contents
		firstLine := s.ed.Cmd().FirstGroup.FirstLine
		lastLine := s.ed.Cmd().LastGroup.LastLine.BLink
		if lastLine != nil {
			text.MarksSqueeze(firstLine, 1, lastLine.FLink, 1)
			text.LinesExtract(firstLine, lastLine)
		}
		if s.ed.Files().Command(s.currentFrame, CmdFileExecute, LeadParamNone, 0, &newTparam, false) {
			s.currentFrame = s.currentFrame.ReturnFrame
			// Recompile and execute frame COMMAND
			if _, ok := Spans.Find(s.ed.Cmd().Span.Name); ok {
				var ok bool
				s.currentFrame, ok = CodeCompile(s.currentFrame, s.ed.Compiler(), s.ed.Cmd().Span, true)
				if ok {
					s.currentFrame, s.cmdSuccess = CodeInterpret(
						s.currentFrame,
						s.ed,
						s.rept,
						s.count,
						s.ed.Cmd().Span.Code,
						true,
					)
				}
			}
		} else {
			s.currentFrame = s.currentFrame.ReturnFrame
		}
	}
}

func execFileTable(s *execState) {
	s.ed.Files().Table()
	s.cmdSuccess = true
}

func execFrameEdit(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		newName := request.Str.Slice(1, request.Len)
		if newFrame, ok := FrameEdit(s.currentFrame, newName); ok {
			s.currentFrame = newFrame
			s.cmdSuccess = true
		} else {
			s.cmdSuccess = false
		}
	}
}

func execFrameKill(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		newName := request.Str.Slice(1, request.Len)
		s.cmdErr = FrameKill(s.currentFrame, s.ed.Compiler(), newName)
		s.cmdSuccess = s.cmdErr == nil
	}
}

func execFrameParameters(s *execState) {
	s.cmdErr = s.currentFrame.Parameter(s.tparam)
	s.cmdSuccess = s.cmdErr == nil
}

func execFrameReturn(s *execState) {
	for i := 1; i <= s.count; i++ {
		if s.currentFrame.ReturnFrame == nil {
			s.currentFrame = s.oldFrame
			s.returned = true
			return
		}
		s.currentFrame = s.currentFrame.ReturnFrame
	}
	s.cmdSuccess = true
}

func execGet(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		if request.Len == 0 {
			// If didn't specify, use default
			request = s.currentFrame.GetTpar
			if request.Len == 0 {
				Screen.Message(MsgNoDefaultStr)
				s.returned = true
				return
			}
		} else {
			s.currentFrame.GetTpar = request // If did specify, save for next time
		}
		s.cmdSuccess = EqsGetRepGet(s.currentFrame, s.count, request, s.fromSpan)
	}
}

func execHelp(s *execState) {
	if terminal.LudwigMode == terminal.LudwigBatch {
		Screen.Message(MsgInteractiveModeOnly)
		s.returned = true
		return
	}
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		HelpHelp(string(request.Str.Slice(1, request.Len)))
		s.cmdSuccess = true // Never fails
	}
}

func execInsertChar(s *execState) {
	s.cmdSuccess = CharcmdInsert(s.currentFrame, s.rept, s.count, s.fromSpan)
}

func execInsertLine(s *execState) {
	if s.count != 0 {
		firstLine, lastLine := text.LinesCreate(iabs(s.count))
		text.LinesInject(firstLine, lastLine, s.currentFrame.Dot.Line)
		if s.count > 0 {
			s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkEquals])
			s.currentFrame.Dot = text.MarkCreate(firstLine, s.currentFrame.Dot.Col, s.currentFrame.Dot)
		} else {
			s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(firstLine, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkEquals])
		}
		s.currentFrame.TextModified = true
		s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkModified])
	} else {
		s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkEquals])
	}
	s.cmdSuccess = true
}

func execInsertMode(s *execState) {
	EditMode = ModeInsert
	s.cmdSuccess = true
}

func execInsertText(s *execState) {
	if FileData.OldCmds && !s.fromSpan {
		if s.rept == LeadParamNone {
			EditMode = ModeInsert
			s.cmdSuccess = true
		} else {
			Screen.Message(MsgSyntaxError)
		}
	} else {
		var request text.TPar
		if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
			if request.Con == nil {
				s.cmdSuccess = text.Insert(true, s.count, request.Str, request.Len, s.currentFrame.Dot)
				if s.cmdSuccess && (s.count*request.Len != 0) {
					s.currentFrame.TextModified = true
					s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkModified])
				}
			} else {
				for i := 1; i <= s.count; i++ {
					if s.currentFrame.Marks[text.MarkEquals], s.cmdErr = text.InsertTpar(&request, s.currentFrame.Dot, s.currentFrame.Marks[text.MarkEquals]); s.cmdErr != nil {
						s.returned = true
						return
					}
				}
				s.currentFrame.TextModified = true
				s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkModified])
				s.cmdSuccess = true
			}
		}
	}
}

func execInsertInvisible(s *execState) {
	if terminal.LudwigMode != terminal.LudwigScreen {
		s.returned = true
		return
	}
	var i int
	if s.currentFrame.Dot.Col > s.currentFrame.Dot.Line.Used {
		i = text.MaxStrLenP - s.currentFrame.Dot.Col
	} else {
		i = text.MaxStrLen - s.currentFrame.Dot.Line.Used
	}
	if s.rept == LeadParamPIndef {
		s.count = i
	}
	if s.count > i {
		s.returned = true
		return
	}
	newStr := BlankString.Clone()
	i = 0
	for i < s.count {
		key := terminal.GetKey()
		if TtControlC {
			s.returned = true
			return
		}
		if text.IsPrintable(rune(key)) {
			i++
			newStr.Set(i, byte(key))
		} else if key == 13 {
			if s.rept == LeadParamPIndef {
				s.count = i
			} else {
				i = s.count
			}
		} else {
			terminal.Beep()
		}
	}
	s.cmdSuccess = text.Insert(true, 1, newStr, s.count, s.currentFrame.Dot)
	if s.cmdSuccess && s.count != 0 {
		s.currentFrame.TextModified = true
		s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkModified])
	}
}

func execJump(s *execState) {
	switch s.rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		if s.currentFrame.Dot.Col+s.count > text.MaxStrLenP {
			s.returned = true
			return
		}
	case LeadParamMinus, LeadParamNInt:
		if s.currentFrame.Dot.Col <= -s.count {
			s.returned = true
			return
		}
	case LeadParamPIndef:
		if s.currentFrame.Dot.Col > s.currentFrame.Dot.Line.Used+1 {
			s.returned = true
			return
		}
		s.count = 1 + s.currentFrame.Dot.Line.Used - s.currentFrame.Dot.Col
	case LeadParamNIndef:
		s.count = 1 - s.currentFrame.Dot.Col
	case LeadParamMarker:
		s.currentFrame.Dot = text.MarkCreate(s.theMark.Line, s.theMark.Col, s.currentFrame.Dot)
		s.count = 0
	}
	s.currentFrame.Dot.Col += s.count
	s.cmdSuccess = true
}

func execLineCentre(s *execState) {
	s.cmdSuccess = WordCentre(s.currentFrame, s.rept, s.count)
}

func execLineFill(s *execState) {
	s.cmdErr = WordFill(s.currentFrame, s.rept, s.count)
	s.cmdSuccess = s.cmdErr == nil
}

func execLineJustify(s *execState) {
	s.cmdSuccess = WordJustify(s.currentFrame, s.rept, s.count)
}

func execLineSquash(s *execState) {
	s.cmdSuccess = WordSqueeze(s.currentFrame, s.rept, s.count)
}

func execLineLeft(s *execState) {
	s.cmdSuccess = WordLeft(s.currentFrame, s.rept, s.count)
}

func execLineRight(s *execState) {
	s.cmdSuccess = WordRight(s.currentFrame, s.rept, s.count)
}

func execWordAdvance(s *execState) {
	if FileData.OldCmds {
		s.cmdErr = WordAdvanceWord(s.currentFrame, s.rept, s.count)
		s.cmdSuccess = s.cmdErr == nil
	} else {
		s.cmdSuccess = NewwordAdvanceWord(s.currentFrame, s.rept, s.count)
	}
}

func execWordDelete(s *execState) {
	if FileData.OldCmds {
		s.cmdErr = WordDeleteWord(s.currentFrame, s.ed.Oops(), s.rept, s.count)
		s.cmdSuccess = s.cmdErr == nil
	} else {
		s.cmdErr = NewwordDeleteWord(s.currentFrame, s.ed.Oops(), s.rept, s.count)
		s.cmdSuccess = s.cmdErr == nil
	}
}

func execAdvanceParagraph(s *execState) {
	s.cmdSuccess = NewwordAdvanceParagraph(s.currentFrame, s.rept, s.count)
}

func execDeleteParagraph(s *execState) {
	s.cmdErr = NewwordDeleteParagraph(s.currentFrame, s.ed.Oops(), s.rept, s.count)
	s.cmdSuccess = s.cmdErr == nil
}

func execMark(s *execState) {
	s.cmdSuccess = true
	if s.count < 0 {
		s.currentFrame.Marks[-s.count] = text.MarkDestroy(s.currentFrame.Marks[-s.count])
	} else {
		s.currentFrame.Marks[s.count] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[s.count])
	}
}

func execNoop(*execState) {}

func execCommand(s *execState) {
	if s.rept == LeadParamMinus {
		if EditMode != ModeCommand {
			PreviousMode = EditMode
			EditMode = ModeCommand
		} else {
			s.returned = true
			return
		}
	} else {
		if EditMode == ModeCommand {
			EditMode = PreviousMode
		} else {
			if terminal.LudwigMode != terminal.LudwigScreen {
				Screen.Message(MsgScreenModeOnly)
				s.returned = true
				return
			}
			if s.cmdErr = UserCommandIntroducer(s.currentFrame); s.cmdErr != nil {
				s.returned = true
				return
			}
		}
	}
	s.cmdSuccess = true
}

func execOvertypeMode(s *execState) {
	EditMode = ModeOvertype
	s.cmdSuccess = true
}

func execOvertypeText(s *execState) {
	if FileData.OldCmds && !s.fromSpan {
		if s.rept == LeadParamNone {
			EditMode = ModeOvertype
			s.cmdSuccess = true
		} else {
			Screen.Message(MsgSyntaxError)
		}
	} else {
		var request text.TPar
		if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
			s.cmdSuccess = text.Overtype(true, s.count, request.Str, request.Len, s.currentFrame.Dot)
			if s.cmdSuccess && (s.count*request.Len != 0) {
				s.currentFrame.TextModified = true
				s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkModified])
			}
		}
	}
}

func execPage(s *execState) {
	if !s.fromSpan {
		Screen.Message(MsgPaging)
		if terminal.LudwigMode == terminal.LudwigScreen {
			terminal.Flush()
		}
	}
	s.cmdSuccess = s.ed.Files().Page(s.currentFrame)
	// Clean up the PAGING message
	if !s.fromSpan {
		Screen.ClearMsgs(false)
	}
}

func execOpSysCommand(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		var firstLine, lastLine *text.Line
		var ok bool
		if firstLine, lastLine, _, ok = files.Command(&request); !ok {
			s.returned = true
			return
		}
		if firstLine != nil {
			text.LinesInject(firstLine, lastLine, s.currentFrame.Dot.Line)
			s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(firstLine, 1, s.currentFrame.Marks[text.MarkEquals])
			s.currentFrame.TextModified = true
			s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(lastLine.FLink, 1, s.currentFrame.Marks[text.MarkModified])
			s.currentFrame.Dot = text.MarkCreate(lastLine.FLink, 1, s.currentFrame.Dot)
			s.cmdSuccess = true
		}
	}
}

func execPositionColumn(s *execState) {
	if s.count > text.MaxStrLen {
		s.returned = true
		return
	}
	s.currentFrame.Dot.Col = s.count
	s.cmdSuccess = true
}

func execPositionLine(s *execState) {
	newLine := s.currentFrame.LineFromNumber(s.count)
	if newLine == nil {
		s.returned = true
		return
	}
	s.cmdSuccess = true
	s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkEquals])
	s.currentFrame.Dot = text.MarkCreate(newLine, 1, s.currentFrame.Dot)
}

func execQuit(s *execState) {
	s.currentFrame, s.cmdSuccess = QuitCommand(s.currentFrame, s.ed.Files())
}

func execReplace(s *execState) {
	var request, request2 text.TPar
	if s.cmdErr = TparGet2(s.currentFrame, s.tparam, s.command, &request, &request2); s.cmdErr == nil {
		if request.Len == 0 { // If didn't specify, use default
			if s.currentFrame.Rep1Tpar.Len == 0 {
				Screen.Message(MsgNoDefaultStr)
				s.returned = true
				return
			}
		} else {
			s.currentFrame.Rep1Tpar = request // If did specify, save for next time
			s.currentFrame.Rep2Tpar = request2
			request2.Con = nil
		}
		s.cmdSuccess = EqsGetRepRep(
			s.currentFrame,
			s.rept,
			s.count,
			s.currentFrame.Rep1Tpar,
			s.currentFrame.Rep2Tpar,
			s.fromSpan,
		)
	}
}

func execRubout(s *execState) {
	s.cmdSuccess = CharcmdRubout(s.currentFrame, s.rept, s.count, s.fromSpan)
}

func execSetMarginLeft(s *execState) {
	if s.rept == LeadParamMinus {
		s.currentFrame.MarginLeft = Screen.Defaults.MarginLeft
	} else {
		if s.currentFrame.Dot.Col >= s.currentFrame.MarginRight {
			Screen.Message(MsgLeftMarginGeRight)
			s.returned = true
			return
		}
		s.currentFrame.MarginLeft = s.currentFrame.Dot.Col
	}
	s.cmdSuccess = true
}

func execSetMarginRight(s *execState) {
	if s.rept == LeadParamMinus {
		s.currentFrame.MarginRight = Screen.Defaults.MarginRight
	} else {
		if s.currentFrame.Dot.Col <= s.currentFrame.MarginLeft {
			Screen.Message(MsgLeftMarginGeRight)
			s.returned = true
			return
		}
		s.currentFrame.MarginRight = s.currentFrame.Dot.Col
	}
	s.cmdSuccess = true
}

func execSpanJump(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		newName := request.Str.Slice(1, request.Len)
		switch s.command {
		case CmdSpanDefine:
			if s.rept == LeadParamMinus {
				if newSpan, ok := Spans.Find(newName); ok {
					s.cmdErr = Spans.Destroy(s.ed.Compiler(), newSpan)
					s.cmdSuccess = s.cmdErr == nil
				} else {
					s.cmdErr = MsgNoSuchSpan
				}
			} else {
				s.cmdErr = Spans.Create(s.ed.Compiler(), newName, s.theMark, s.currentFrame.Dot)
				s.cmdSuccess = s.cmdErr == nil
			}

		case CmdSpanJump:
			if newSpan, ok := Spans.Find(newName); ok {
				var newCol int
				var newLine *text.Line
				if s.rept == LeadParamMinus {
					newCol = newSpan.MarkOne.Col
					newLine = newSpan.MarkOne.Line
				} else {
					newCol = newSpan.MarkTwo.Col
					newLine = newSpan.MarkTwo.Line
				}
				if frameOf(newLine.Group.Frame) == s.currentFrame {
					s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkEquals])
					s.currentFrame.Dot = text.MarkCreate(newLine, newCol, s.currentFrame.Dot)
					s.cmdSuccess = true
				} else {
					fr := frameOf(newLine.Group.Frame)

					if newFrame, ok := FrameEdit(s.currentFrame, fr.Span.Name); ok {
						s.currentFrame = newFrame
						if fr.Marks[text.MarkEquals] != nil {
							fr.Marks[text.MarkEquals] = text.MarkDestroy(fr.Marks[text.MarkEquals])
						}
						fr.Dot = text.MarkCreate(newLine, newCol, fr.Dot)
						s.cmdSuccess = true
					}
				}
			} else {
				Screen.Message(MsgNoSuchSpan)
			}

		case CmdSpanCopy, CmdSpanTransfer:
			if newSpan, ok := Spans.Find(newName); ok {
				s.currentFrame.Marks[text.MarkEquals], s.currentFrame.Dot, s.cmdErr = text.Move(
					s.command == CmdSpanCopy,
					s.count,
					newSpan.MarkOne,
					newSpan.MarkTwo,
					s.currentFrame.Dot,                    // Dest
					s.currentFrame.Marks[text.MarkEquals], // New_Start
					s.currentFrame.Dot,                    // New_End
				)
				s.cmdSuccess = s.cmdErr == nil
				if s.command == CmdSpanTransfer && newSpan.Frame == nil && s.cmdSuccess {
					newSpan.MarkOne = text.MarkCreate(
						s.currentFrame.Marks[text.MarkEquals].Line,
						s.currentFrame.Marks[text.MarkEquals].Col,
						newSpan.MarkOne,
					)
					newSpan.MarkTwo = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, newSpan.MarkTwo)
				}
			} else {
				Screen.Message(MsgNoSuchSpan)
			}

		case CmdSpanCompile, CmdSpanExecute, CmdSpanExecuteNoRecompile:
			if newSpan, ok := Spans.Find(newName); ok {
				if newSpan.Code == nil || s.command != CmdSpanExecuteNoRecompile {
					var ok bool
					s.currentFrame, ok = CodeCompile(s.currentFrame, s.ed.Compiler(), newSpan, true)
					if !ok {
						s.returned = true
						return
					}
				}
				if s.command == CmdSpanCompile {
					s.cmdSuccess = true
				} else {
					s.currentFrame, s.cmdSuccess = CodeInterpret(
						s.currentFrame,
						s.ed,
						s.rept,
						s.count,
						newSpan.Code,
						true,
					)
				}
			} else {
				Screen.Message(MsgNoSuchSpan)
			}
		}
	}
}

func execSpanIndex(s *execState) {
	s.cmdSuccess = SpanIndex(&Spans)
}

func execSpanAssign(s *execState) {
	var request, request2 text.TPar
	if s.cmdErr = TparGet2(s.currentFrame, s.tparam, s.command, &request, &request2); s.cmdErr != nil {
		s.returned = true
		return
	}
	if request.Len == 0 {
		s.returned = true
		return
	}
	newName := request.Str.Slice(1, request.Len)
	newSpan, found := Spans.Find(newName)
	if found {
		// Grunge the old one
		if newSpan == s.ed.Oops().Span {
			if !text.Remove(s.ed.Oops().Span.MarkOne, s.ed.Oops().Span.MarkTwo) {
				s.returned = true
				return
			}
		} else {
			// Make sure oops_span is okay
			s.ed.Oops().Span.MarkTwo = text.MarkCreate(s.ed.Oops().LastGroup.LastLine, 1, s.ed.Oops().Span.MarkTwo)
			if s.ed.Oops().Marks[text.MarkEquals], s.ed.Oops().Dot, s.cmdErr = text.Move(
				false, // Don't copy, transfer
				1,     // One instance of
				newSpan.MarkOne,
				newSpan.MarkTwo,
				s.ed.Oops().Span.MarkTwo,           // destination
				s.ed.Oops().Marks[text.MarkEquals], // leave at start
				s.ed.Oops().Dot,                    // leave at end
			); s.cmdErr != nil {
				s.returned = true
				return
			}
		}
	} else {
		// Create a span in frame "HEAP"
		s.ed.Heap().Span.MarkTwo = text.MarkCreate(s.ed.Heap().LastGroup.LastLine, 1, s.ed.Heap().Span.MarkTwo)
		if s.cmdErr = Spans.Create(s.ed.Compiler(), newName, s.ed.Heap().Span.MarkTwo, s.ed.Heap().Span.MarkTwo); s.cmdErr != nil {
			s.returned = true
			return
		}
		if newSpan, found = Spans.Find(newName); !found {
			s.returned = true
			return
		}
	}
	// Now copy the tpar into the span
	if newSpan.MarkOne, s.cmdErr = text.InsertTpar(&request2, newSpan.MarkTwo, newSpan.MarkOne); s.cmdErr != nil {
		s.returned = true
		return
	}
	fr := frameOf(newSpan.MarkTwo.Line.Group.Frame)
	fr.TextModified = true
	fr.Marks[text.MarkModified] = text.MarkCreate(newSpan.MarkTwo.Line, newSpan.MarkTwo.Col, fr.Marks[text.MarkModified])
	s.cmdSuccess = true
}

func execSplitLine(s *execState) {
	if s.currentFrame.Dot.Line.FLink == nil {
		s.currentFrame.Dot.Line.RealizeNull()
	}
	s.currentFrame.Marks[text.MarkEquals], s.cmdErr = text.SplitLine(s.currentFrame.Dot, 0, s.currentFrame.Marks[text.MarkEquals])
	s.cmdSuccess = s.cmdErr == nil
}

func execSwapLine(s *execState) {
	s.cmdErr = SwapLine(s.currentFrame, s.rept, s.count)
	s.cmdSuccess = s.cmdErr == nil
}

func execUserCommandIntroducer(s *execState) {
	if terminal.LudwigMode != terminal.LudwigScreen {
		Screen.Message(MsgScreenModeOnly)
		s.returned = true
		return
	}
	s.cmdErr = UserCommandIntroducer(s.currentFrame)
	s.cmdSuccess = s.cmdErr == nil
}

func execUserKey(s *execState) {
	if terminal.LudwigMode != terminal.LudwigScreen {
		Screen.Message(MsgScreenModeOnly)
		s.returned = true
		return
	}
	var request, request2 text.TPar
	if s.cmdErr = TparGet2(s.currentFrame, s.tparam, s.command, &request, &request2); s.cmdErr == nil {
		if request.Len == 0 {
			s.cmdSuccess = false
		} else {
			s.currentFrame, s.cmdErr = UserKey(s.currentFrame, s.ed.Compiler(), s.ed.Heap(), &request, &request2)
			s.cmdSuccess = s.cmdErr == nil
		}
	}
}

func execUserParent(s *execState) {
	if terminal.LudwigMode == terminal.LudwigBatch {
		Screen.Message(MsgInteractiveModeOnly)
		s.returned = true
		return
	}
	s.cmdSuccess = UserParent()
}

func execUserSubprocess(s *execState) {
	if terminal.LudwigMode == terminal.LudwigBatch {
		Screen.Message(MsgInteractiveModeOnly)
		s.returned = true
		return
	}
	s.cmdSuccess = UserSubprocess()
}

func execUserUndo(s *execState) {
	s.cmdErr = UserUndo()
	s.cmdSuccess = s.cmdErr == nil
}

func execWindowBackward(s *execState) {
	s.cmdSuccess = WindowCommand(s.currentFrame, s.command, s.rept, s.count, s.fromSpan)
}

func execResizeWindow(s *execState) {
	Screen.Resize(s.currentFrame)
	s.cmdSuccess = true
}

func execValidate(s *execState) {
	s.cmdErr = ValidateCommand(s.currentFrame, s.ed)
	s.cmdSuccess = s.cmdErr == nil
}

func execBlockDefine(s *execState) {
	Screen.Message(MsgNotImplemented)
}

// commandHandlers maps each command to the function that runs it.
var commandHandlers [CmdNoSuch + 1]func(*execState)

func init() {
	commandHandlers = [CmdNoSuch + 1]func(*execState){
		CmdAdvance:                execAdvance,
		CmdBridge:                 execBridge,
		CmdNext:                   execBridge,
		CmdCaseEdit:               execCaseEdit,
		CmdCaseLow:                execCaseEdit,
		CmdCaseUp:                 execCaseEdit,
		CmdDittoDown:              execCaseEdit,
		CmdDittoUp:                execCaseEdit,
		CmdDeleteChar:             execDeleteChar,
		CmdDeleteLine:             execDeleteLine,
		CmdBacktab:                execBacktab,
		CmdDown:                   execBacktab,
		CmdHome:                   execBacktab,
		CmdLeft:                   execBacktab,
		CmdReturn:                 execBacktab,
		CmdRight:                  execBacktab,
		CmdTab:                    execBacktab,
		CmdUp:                     execBacktab,
		CmdDump:                   execDump,
		CmdEqualColumn:            execEqualColumn,
		CmdEqualEol:               execEqualEol,
		CmdEqualEop:               execEqualEop,
		CmdEqualEof:               execEqualEop,
		CmdEqualMark:              execEqualMark,
		CmdEqualString:            execEqualString,
		CmdDoLastCommand:          execDoLastCommand,
		CmdExecuteString:          execDoLastCommand,
		CmdFileInput:              execFileInput,
		CmdFileOutput:             execFileInput,
		CmdFileEdit:               execFileInput,
		CmdFileRead:               execFileInput,
		CmdFileWrite:              execFileInput,
		CmdFileRewind:             execFileInput,
		CmdFileKill:               execFileInput,
		CmdFileSave:               execFileInput,
		CmdFileGlobalInput:        execFileInput,
		CmdFileGlobalOutput:       execFileInput,
		CmdFileGlobalRewind:       execFileInput,
		CmdFileGlobalKill:         execFileInput,
		CmdFileExecute:            execFileExecute,
		CmdFileTable:              execFileTable,
		CmdFrameEdit:              execFrameEdit,
		CmdFrameKill:              execFrameKill,
		CmdFrameParameters:        execFrameParameters,
		CmdFrameReturn:            execFrameReturn,
		CmdGet:                    execGet,
		CmdHelp:                   execHelp,
		CmdInsertChar:             execInsertChar,
		CmdInsertLine:             execInsertLine,
		CmdInsertMode:             execInsertMode,
		CmdInsertText:             execInsertText,
		CmdInsertInvisible:        execInsertInvisible,
		CmdJump:                   execJump,
		CmdLineCentre:             execLineCentre,
		CmdLineFill:               execLineFill,
		CmdLineJustify:            execLineJustify,
		CmdLineSquash:             execLineSquash,
		CmdLineLeft:               execLineLeft,
		CmdLineRight:              execLineRight,
		CmdWordAdvance:            execWordAdvance,
		CmdWordDelete:             execWordDelete,
		CmdAdvanceParagraph:       execAdvanceParagraph,
		CmdDeleteParagraph:        execDeleteParagraph,
		CmdMark:                   execMark,
		CmdNoop:                   execNoop,
		CmdCommand:                execCommand,
		CmdOvertypeMode:           execOvertypeMode,
		CmdOvertypeText:           execOvertypeText,
		CmdPage:                   execPage,
		CmdOpSysCommand:           execOpSysCommand,
		CmdPositionColumn:         execPositionColumn,
		CmdPositionLine:           execPositionLine,
		CmdQuit:                   execQuit,
		CmdReplace:                execReplace,
		CmdRubout:                 execRubout,
		CmdSetMarginLeft:          execSetMarginLeft,
		CmdSetMarginRight:         execSetMarginRight,
		CmdSpanJump:               execSpanJump,
		CmdSpanCompile:            execSpanJump,
		CmdSpanCopy:               execSpanJump,
		CmdSpanDefine:             execSpanJump,
		CmdSpanExecute:            execSpanJump,
		CmdSpanExecuteNoRecompile: execSpanJump,
		CmdSpanTransfer:           execSpanJump,
		CmdSpanIndex:              execSpanIndex,
		CmdSpanAssign:             execSpanAssign,
		CmdSplitLine:              execSplitLine,
		CmdSwapLine:               execSwapLine,
		CmdUserCommandIntroducer:  execUserCommandIntroducer,
		CmdUserKey:                execUserKey,
		CmdUserParent:             execUserParent,
		CmdUserSubprocess:         execUserSubprocess,
		CmdUserUndo:               execUserUndo,
		CmdWindowBackward:         execWindowBackward,
		CmdWindowEnd:              execWindowBackward,
		CmdWindowForward:          execWindowBackward,
		CmdWindowLeft:             execWindowBackward,
		CmdWindowMiddle:           execWindowBackward,
		CmdWindowNew:              execWindowBackward,
		CmdWindowRight:            execWindowBackward,
		CmdWindowScroll:           execWindowBackward,
		CmdWindowSetHeight:        execWindowBackward,
		CmdWindowTop:              execWindowBackward,
		CmdWindowUpdate:           execWindowBackward,
		CmdResizeWindow:           execResizeWindow,
		CmdValidate:               execValidate,
		CmdBlockDefine:            execBlockDefine,
		CmdBlockTransfer:          execBlockDefine,
		CmdBlockCopy:              execBlockDefine,
	}
}
