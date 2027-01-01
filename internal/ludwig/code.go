// Ludwig compiler and interpreter.

package ludwig

import (
	"strings"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

type parseState struct {
	compiler     *compiler
	status       text.Error
	key          int
	eoln         bool
	pc           int
	codeBase     int
	currentPoint text.Mark
	startPoint   text.Mark
	endPoint     text.Mark
	verifyCount  int
	fromSpan     bool
	// line is the number of currentPoint's line, from 1 at the start of the span.
	line int
	// commentLine is the line of the last comment read, or 0.
	commentLine int
	// end is set once the end of the commands has been read.
	end commandsEnd
}

func isInterpCmd(cmd Commands) bool {
	switch cmd {
	case CmdPcJump,
		CmdExitTo,
		CmdFailTo,
		CmdIterate,
		CmdExitSuccess,
		CmdExitFail,
		CmdExitAbort,
		CmdExtended,
		CmdVerify,
		CmdNoop:
		return true
	}
	return false
}

func errorMsg(frame *Frame, ps *parseState, errText string) *Frame {
	ps.status = MsgSyntaxError
	if ps.fromSpan {
		// If possible, backup the current point one character
		if ps.currentPoint.Line != ps.startPoint.Line {
			if ps.currentPoint.Col > 1 {
				ps.currentPoint.Col--
			} else {
				ps.currentPoint.Line = ps.currentPoint.Line.Prev()
				ps.currentPoint.Col = ps.currentPoint.Line.Used + 1
				if ps.currentPoint.Col > 1 {
					ps.currentPoint.Col--
				}
				if ps.currentPoint.Line == ps.startPoint.Line {
					if ps.currentPoint.Col < ps.startPoint.Col {
						ps.currentPoint.Col = ps.startPoint.Col
					}
				}
			}
		} else if ps.currentPoint.Col > ps.startPoint.Col {
			ps.currentPoint.Col--
		}

		if holder := frameOf(ps.currentPoint.Line.Frame()); refusesEdits(holder) {
			ps.status = text.Error("Syntax error: " + errText + ".")
			return frame
		}

		// Insert the error message into the span
		if terminal.LudwigMode == terminal.LudwigScreen {
			newFrame, ok := FrameEdit(frame, frameOf(ps.currentPoint.Line.Frame()).Span.Name)
			if !ok {
				return frame
			}
			frame = newFrame
			if frame.Marks[text.MarkEquals] != nil {
				frame.Marks[text.MarkEquals] = text.MarkDestroy(frame.Marks[text.MarkEquals])
			}
			col := ps.currentPoint.Col
			message := []rune("! " + errText)
			message = message[:min(len(message), text.MaxStrLenP-col)]
			eLine := newTextLine(strings.Repeat(" ", col-1) + strings.TrimRight(string(message), " "))
			text.LinesInject([]*text.Line{eLine}, ps.currentPoint.Line)
			frame.Dot = text.MarkCreate(eLine, col, frame.Dot)
		}
	}
	return frame
}

func nextKey(ps *parseState) bool {
	ps.eoln = false
	if !ps.fromSpan {
		ps.key = terminal.GetPromptKey()
		for ps.key == terminal.PasteKey {
			// Within a command, a paste is the keys typing it would give,
			// so that it can supply a command's text.
			terminal.TypePaste()
			ps.key = terminal.GetPromptKey()
		}
		if terminal.Interrupted() {
			return false
		}
		recorder.keyRead(ps.key)
	} else {
		if (ps.currentPoint.Line == ps.endPoint.Line) &&
			(ps.currentPoint.Col == ps.endPoint.Col) {
			ps.key = 0 // finished span
		} else {
			if ps.currentPoint.Col <= ps.currentPoint.Line.Used {
				ps.key = int(ps.currentPoint.Line.Str.Get(ps.currentPoint.Col))
				ps.currentPoint.Col++
			} else if ps.currentPoint.Line != ps.endPoint.Line {
				ps.key = ' '
				ps.eoln = true
				ps.currentPoint.Line = ps.currentPoint.Line.Next()
				ps.currentPoint.Col = 1
				ps.line++
			} else {
				ps.key = 0 // finished the span
			}
		}
	}
	return true
}

func nextNonBl(ps *parseState) bool {
	for {
		var from int
		for {
			from = ps.currentPoint.Col
			if !nextKey(ps) {
				return false
			}
			if ps.fromSpan {
				pscp := &ps.currentPoint
				if ps.key == '<' && pscp.Col <= pscp.Line.Used && pscp.Line.Str.Get(pscp.Col) == '>' {
					ps.key = 0
				}
			}
			if ps.key != ' ' {
				break
			}
		}
		if ps.key == 0 {
			ps.end = commandsEnd{line: ps.line, col: from, inComment: ps.commentLine == ps.line}
		}
		if ps.key != '!' {
			return true
		}
		if !ps.fromSpan {
			ps.status = MsgCommentsIllegal
			return false
		}
		ps.currentPoint.Col = ps.currentPoint.Line.Used + 1
		ps.commentLine = ps.line
	}
}

func generate(
	ps *parseState,
	irep LeadParam,
	icnt int,
	iop Commands,
	itpar *text.TPar,
	ilbl int,
	icode *codeHeader,
) bool {
	ps.pc++
	if ps.codeBase+ps.pc > maxCode {
		ps.status = MsgCompilerCodeOverflow
		return false
	}
	*ps.compiler.at(ps.codeBase + ps.pc) = instruction{
		Rep:  irep,
		Cnt:  icnt,
		Op:   iop,
		Tpar: itpar,
		Lbl:  ilbl,
		Code: icode,
	}
	return true
}

func poke(c *compiler, codeBase, location, newLabel int) {
	c.at(codeBase + location).Lbl = newLabel
}

// getCount reads the leading repeat count, defaulting to 1 when the next key
// is not a digit.
func getCount(frame *Frame, ps *parseState) (*Frame, int, bool) {
	const maxRepCount = 65535

	if ps.key < '0' || ps.key > '9' {
		return frame, 1, true
	}
	repCount := 0
	for {
		digit := ps.key - '0'
		if repCount > (maxRepCount-digit)/10 {
			return errorMsg(frame, ps, "Count too large"), repCount, false
		}
		repCount = repCount*10 + digit
		if !nextKey(ps) {
			return frame, repCount, false
		}
		if ps.key < '0' || ps.key > '9' {
			return frame, repCount, true
		}
	}
}

// scanLeadingParam reads the leading parameter, returning its kind and count.
func scanLeadingParam(frame *Frame, ps *parseState) (*Frame, LeadParam, int, bool) {
	var repSym LeadParam
	var repCount int
	var ok bool
	switch ps.key {
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		repSym = LeadParamPInt
		frame, repCount, ok = getCount(frame, ps)
		return frame, repSym, repCount, ok

	case '+':
		if !nextKey(ps) {
			return frame, repSym, repCount, false
		}
		repSym = LeadParamPlus
		repCount = 1
		if ps.key >= '0' && ps.key <= '9' {
			repSym = LeadParamPInt
			frame, repCount, ok = getCount(frame, ps)
			return frame, repSym, repCount, ok
		}

	case '-':
		if !nextKey(ps) {
			return frame, repSym, repCount, false
		}
		repSym = LeadParamMinus
		repCount = -1
		if ps.key >= '0' && ps.key <= '9' {
			repSym = LeadParamNInt
			frame, repCount, ok = getCount(frame, ps)
			if !ok {
				return frame, repSym, repCount, false
			}
			repCount = -repCount
		}

	case '>', '.':
		if !nextKey(ps) {
			return frame, repSym, repCount, false
		}
		repSym = LeadParamPIndef
		repCount = 0

	case '<', ',':
		if !nextKey(ps) {
			return frame, repSym, repCount, false
		}
		repSym = LeadParamNIndef
		repCount = 0

	case '@':
		if !nextKey(ps) {
			return frame, repSym, repCount, false
		}
		repSym = LeadParamMarker
		if ps.key == '(' || ps.key == ')' {
			repCount = markOpeningBracket
			if ps.key == ')' {
				repCount = markClosingBracket
			}
			return frame, repSym, repCount, nextKey(ps)
		}
		frame, repCount, ok = getCount(frame, ps)
		if !ok {
			return frame, repSym, repCount, false
		}
		if (repCount <= 0) || (repCount > text.MaxUserMarkNumber) {
			return errorMsg(frame, ps, "Illegal mark number"), repSym, repCount, false
		}

	case '=':
		if !nextKey(ps) {
			return frame, repSym, repCount, false
		}
		repSym = LeadParamMarker
		repCount = text.MarkEquals

	case '%':
		if !nextKey(ps) {
			return frame, repSym, repCount, false
		}
		repSym = LeadParamMarker
		repCount = text.MarkModified

	default:
		repSym = LeadParamNone
		repCount = 1
	}
	return frame, repSym, repCount, true
}

func scanTrailingParam(frame *Frame, ps *parseState, command Commands, repSym LeadParam) (*Frame, *text.TPar, bool) {
	tc := CmdTable.Attributes[command].TpCount
	var result *text.TPar

	// Some commands only take trailing parameters when repcount is +ve
	if tc < 0 {
		if repSym == LeadParamMinus {
			tc = 0
		} else {
			tc = -tc
		}
	}

	if tc > 0 {
		if !nextKey(ps) {
			return frame, nil, false
		}
		parDelim := ps.key
		if ps.key < 0 || ps.key > text.MaxBindableChar || !text.IsDelimiter(rune(parDelim)) {
			return errorMsg(frame, ps, "Illegal parameter delimiter"), nil, false
		}

		var tpl *text.TPar
		for tci := 1; tci <= tc; tci++ {
			for {
				parLength := 0
				parString := text.EmptyStr()
				for {
					if !nextKey(ps) {
						return frame, nil, false
					}
					if ps.key == 0 {
						return errorMsg(frame, ps, "Missing trailing delimiter"), nil, false
					}
					parLength++
					parString.SetGrowing(parLength, rune(ps.key))
					if ps.eoln || ps.key == parDelim {
						break
					}
				}
				parLength--
				if ps.eoln && !CmdTable.Attributes[command].TparInfo[tci].MlAllowed {
					return errorMsg(frame, ps, "Missing trailing delimiter"), nil, false
				}

				tp := &text.TPar{
					Len: parLength,
					Dlm: rune(parDelim),
					Str: parString,
				}

				if result == nil {
					// 1st time through
					result = tp
					tpl = tp
				} else {
					if tpl != nil {
						tpl.Con = tp
						tpl = tp
					} else {
						result.Nxt = tp
						tpl = tp
					}
				}

				if ps.key == parDelim {
					break
				}
			}
			tpl = nil
		}
	}
	return frame, result, true
}

func scanCommand(frame *Frame, ps *parseState, fullScan bool) (*Frame, bool) {
	start, line := ps.currentPoint, ps.line
	start.Col-- // The command's first key has been read.
	if !ps.fromSpan {
		recorder.commandBegins()
	}
	frame, repSym, repCount, ok := scanLeadingParam(frame, ps)
	if !ok {
		return frame, false
	}

	ps.key = text.KeyToUpper(ps.key)
	if ps.key > text.MaxBindableChar && !terminal.IsSpecialKey(ps.key) {
		// Only characters up to U+00FF can be bound to commands.
		return errorMsg(frame, ps, "Command not valid"), false
	}

	bound := CmdTable.binding(ps.key)
	command := bound.Command
	if !ps.fromSpan {
		recorder.keyIsCommand(bound)
	}
	if bound.Rep != LeadParamNone {
		if repSym != LeadParamNone {
			return errorMsg(frame, ps, "Illegal leading parameter"), false
		}
		repSym, repCount = bound.Rep, bound.count()
	}
	for command.isPrefix() {
		if !nextKey(ps) {
			return frame, false
		}
		if ps.key < 0 {
			return errorMsg(frame, ps, "Command not valid"), false
		}
		i := CmdTable.ExpansionStart[command]
		j := CmdTable.ExpansionStart[command+1]
		for (i < j) && (text.KeyToUpper(ps.key) != int(CmdTable.Expansions[i].Extn)) {
			i++
		}
		if i < j {
			command = CmdTable.Expansions[i].Command
		} else {
			return errorMsg(frame, ps, "Command not valid"), false
		}
	}

	var pc1 int
	if ps.key == '(' {
		frame, pc1, ok = scanCompoundCommand(frame, ps, repSym, repCount)
		if !ok {
			return frame, false
		}
	} else if command != CmdNoop {
		frame, pc1, ok = scanSimpleCommand(frame, ps, command, repSym, repCount, fullScan)
		if !ok {
			return frame, false
		}
		if ps.fromSpan {
			ps.compiler.at(ps.codeBase + pc1).Source = sourceCommand{line, shownCommand(start, ps.currentPoint)}
		}
	} else {
		return errorMsg(frame, ps, "Command not valid"), false
	}

	if fullScan {
		return scanExitHandler(frame, ps, pc1, fullScan)
	}
	return frame, true
}

func scanExitHandler(frame *Frame, ps *parseState, pc1 int, fullScan bool) (*Frame, bool) {
	var pc4 int
	if !nextNonBl(ps) {
		return frame, false
	}
	if ps.key == '[' {
		if !nextNonBl(ps) {
			return frame, false
		}
		var ok bool
		for (ps.key != ':') && (ps.key != ']') {
			// Construct exit part
			frame, ok = scanCommand(frame, ps, fullScan)
			if !ok {
				return frame, false
			}
		}
		if ps.key == ':' {
			// Jump over fail handler
			if !generate(ps, LeadParamNone, 0, CmdPcJump, nil, 0, nil) {
				return frame, false
			}
			pc4 = ps.pc
			poke(ps.compiler, ps.codeBase, pc1, ps.pc+1) // Set fail label for command
			if !nextNonBl(ps) {
				return frame, false
			}
			for ps.key != ']' {
				// Construct fail part
				frame, ok = scanCommand(frame, ps, fullScan)
				if !ok {
					return frame, false
				}
			}
			poke(ps.compiler, ps.codeBase, pc4, ps.pc+1) // End of fail handler
		} else {
			poke(ps.compiler, ps.codeBase, pc1, ps.pc+1) // Set fail label
		}
		if !nextNonBl(ps) {
			return frame, false
		}
	}
	return frame, true
}

// scanCompoundCommand compiles a (...) group. It returns the code location
// of the group's first instruction, for the caller's exit handler.
func scanCompoundCommand(frame *Frame, ps *parseState, repSym LeadParam, repCount int) (*Frame, int, bool) {
	var pc1, pc2, pc3 int
	if repSym != LeadParamNone && repSym != LeadParamPlus && repSym != LeadParamPInt &&
		repSym != LeadParamPIndef {
		return errorMsg(frame, ps, "Illegal leading parameter"), pc1, false
	}
	if !generate(ps, LeadParamNone, 0, CmdExitTo, nil, 0, nil) {
		return frame, pc1, false
	}
	pc2 = ps.pc
	if !generate(ps, LeadParamNone, 0, CmdFailTo, nil, 0, nil) {
		return frame, pc1, false
	}
	pc1 = ps.pc
	pc3 = ps.pc + 1
	if repSym != LeadParamPIndef {
		if !generate(ps, LeadParamNone, repCount, CmdIterate, nil, 0, nil) {
			return frame, pc1, false
		}
	}
	if !nextNonBl(ps) {
		return frame, pc1, false
	}
	for ps.key != ')' {
		var ok bool
		frame, ok = scanCommand(frame, ps, true)
		if !ok {
			return frame, pc1, false
		}
	}
	if !generate(ps, LeadParamNone, 0, CmdPcJump, nil, pc3, nil) {
		return frame, pc1, false
	}
	poke(ps.compiler, ps.codeBase, pc2, ps.pc+1) // Fill in exit label
	return frame, pc1, true
}

// scanSimpleCommand compiles one command and its trailing parameters. It
// returns the code location of the generated instruction, for the caller's
// exit handler.
func scanSimpleCommand(
	frame *Frame,
	ps *parseState,
	command Commands,
	repSym LeadParam,
	repCount int,
	fullScan bool,
) (*Frame, int, bool) {
	var tparam *text.TPar
	var lookupCode *codeHeader
	var pc1 int
	// Check if leading parameter is allowed
	lpAllowed := CmdTable.Attributes[command].LpAllowed
	allowed := false
	// LpAllowed is a bitset stored as uint32
	if (lpAllowed & (1 << uint(repSym))) != 0 {
		allowed = true
	}
	if !allowed {
		return errorMsg(frame, ps, "Illegal leading parameter"), pc1, false
	}
	if command == CmdUserLearn && fullScan && !ps.fromSpan {
		ps.status = MsgNotInAProcedure // which brackets on a command line are
		return frame, pc1, false
	}

	if command == CmdVerify {
		ps.verifyCount++
		if ps.verifyCount > maxVerify {
			return errorMsg(frame, ps, "Too many verify commands in span"), pc1, false
		}
		repCount = ps.verifyCount
	}

	lookupCode = CmdTable.binding(ps.key).Code
	if CmdTable.binding(ps.key).Tpar == nil {
		if CmdTable.Attributes[command].TpCount != 0 {
			if fullScan {
				var found bool
				if frame, tparam, found = scanTrailingParam(frame, ps, command, repSym); !found {
					return frame, pc1, false
				}
			} else {
				tparam = &text.TPar{
					Str: text.EmptyStr(),
					Dlm: text.TpdPrompt,
				}
				tmpTp := tparam
				for i := 2; i <= CmdTable.Attributes[command].TpCount; i++ {
					tmpTp.Nxt = &text.TPar{
						Str: text.EmptyStr(),
						Dlm: text.TpdPrompt,
					}
					tmpTp = tmpTp.Nxt
				}
			}
		} else {
			tparam = nil
		}
	} else {
		tparam = tparDuplicate(CmdTable.binding(ps.key).Tpar)
	}

	if lookupCode != nil {
		lookupCode.Ref++
	}
	if !generate(ps, repSym, repCount, command, tparam, 0, lookupCode) {
		return frame, pc1, false
	}
	pc1 = ps.pc
	return frame, pc1, true
}

func (span *Span) hasCommands() bool {
	ps := parseState{
		fromSpan:     true,
		startPoint:   *span.MarkOne,
		currentPoint: *span.MarkOne,
		endPoint:     *span.MarkTwo,
	}
	return nextNonBl(&ps) && ps.key != 0
}

// codeCompile compiles a span into executable code
func codeCompile(frame *Frame, c *compiler, span *Span, fromSpan bool) (*Frame, bool) {
	var ps parseState
	ps.compiler = c
	ps.status = ""
	ps.eoln = false
	ps.fromSpan = fromSpan

	defer func() {
		if ps.status != "" {
			ExitAbort = true
			recorder.compileFailed()
			ShowMessage(ps.status)
		}
	}()

	if fromSpan {
		ps.startPoint = *span.MarkOne
		ps.endPoint = *span.MarkTwo
		ps.currentPoint = ps.startPoint
		ps.line = 1
	}

	span.Code = c.discard(span.Code)

	ps.codeBase = c.top
	ps.pc = 0
	ps.verifyCount = 0

	if !nextNonBl(&ps) {
		return frame, false
	}
	if ps.key == 0 {
		return errorMsg(frame, &ps, "Span contains no commands"), false
	}

	if fromSpan {
		for ps.key != 0 {
			var ok bool
			frame, ok = scanCommand(frame, &ps, true)
			if !ok {
				return frame, false
			}
		}
	} else {
		var ok bool
		frame, ok = scanCommand(frame, &ps, false)
		if !ok {
			return frame, false
		}
	}

	if !generate(&ps, LeadParamPInt, 1, CmdExitSuccess, nil, 0, nil) {
		return frame, false
	}

	// Fill in code header
	span.Code = &codeHeader{
		Ref:   1,
		Code:  ps.codeBase + 1,
		Len:   ps.pc,
		End:   ps.end,
		FLink: c.list.FLink,
		BLink: c.list,
	}
	c.list.FLink.BLink = span.Code
	c.list.FLink = span.Code
	c.top = ps.codeBase + ps.pc
	return frame, true
}

type nestLevel struct {
	exitLabel int
	failLabel int
	count     int
}

// codeInterpret interprets compiled code. It returns the frame that is current
// afterwards, whether it succeeded, and the last command run, which is where the
// code stopped if it failed.
func codeInterpret(
	frame *Frame,
	ed *Editor,
	rept LeadParam,
	count int,
	codeHead *codeHeader,
	fromSpan bool,
) (_ *Frame, ok bool, at sourceCommand) {
	const maxLevel = 100
	labels := make([]nestLevel, maxLevel+1)

	request := text.TPar{
		Nxt: nil,
		Con: nil,
	}

	codeHead.Ref++
	defer func() { codeHead = ed.codeStore().discard(codeHead) }()

	if rept == LeadParamPIndef {
		count = -1
	}

	const (
		success = iota
		failure
		failForever
	)
	interpStatus := success
	var verifyAlways verifyArray

	for (count != 0) && (interpStatus == success) {
		count--
		level := 1
		labels[1].exitLabel = 0
		labels[1].failLabel = 0
		labels[1].count = 0
		pc := 1

		for pc != 0 {
			if pc > codeHead.Len {
				ShowMessage(DbgPcOutOfRange)
				return frame, false, at
			}

			interpStatus = success
			cc := ed.codeStore().at(codeHead.Code - 1 + pc)
			currLbl := cc.Lbl
			currOp := cc.Op
			currRep := cc.Rep
			currCnt := cc.Cnt
			currTpar := cc.Tpar
			currCode := cc.Code
			if !ExitAbort {
				// A key's code that aborts is noticed only at the next command.
				at = cc.Source
			}
			ed.stopped = nil
			pc++

			if isInterpCmd(currOp) {
				switch currOp {
				case CmdPcJump:
					pc = currLbl

				case CmdExitTo:
					fromSpan = true
					level++
					labels[level].exitLabel = currLbl
					labels[level].failLabel = 0
					labels[level].count = 0

				case CmdFailTo:
					labels[level].failLabel = currLbl

				case CmdIterate:
					if labels[level].count == currCnt {
						pc = labels[level].exitLabel
						level--
					} else {
						labels[level].count++
					}

				case CmdExitSuccess:
					if currRep == LeadParamPIndef {
						currCnt = level
					}
					if currCnt > 0 {
						if currCnt >= level {
							level = 0
						} else {
							level -= currCnt
						}
					}
					pc = labels[level+1].exitLabel

				case CmdExitFail:
					interpStatus = failure
					if currRep == LeadParamPIndef {
						currCnt = level
					}
					if currCnt > 0 {
						if currCnt >= level {
							level = 0
						} else {
							level -= currCnt
						}
					}
					pc = labels[level+1].failLabel

				case CmdExitAbort:
					ExitAbort = true
					interpStatus = failForever
					pc = 0

				case CmdExtended:
					if currCode == nil {
						ShowMessage(DbgCodePtrIsNil)
						return frame, false, at
					}
					var ok bool
					frame, ok, _ = codeInterpret(frame, ed, currRep, currCnt, currCode, true)
					recorder.keyEnded(ok)

				case CmdVerify:
					if !verifyAlways[currCnt] {
						if terminal.LudwigMode == terminal.LudwigBatch {
							ExitAbort = true
							interpStatus = failForever
							pc = 0
						} else if tparGet1(frame, currTpar, CmdVerify, &request) == nil {
							if request.Len == 0 {
								request = frame.VerifyTpar
								if request.Len == 0 {
									ShowMessage(MsgNoDefaultStr)
									return frame, false, at
								}
							} else {
								frame.VerifyTpar = request
							}
							switch request.Str.Get(1) {
							case 'Y':
								// Nothing
							case 'A':
								verifyAlways[currCnt] = true
							case 'Q':
								ExitAbort = true
								interpStatus = failForever
								pc = 0
							default:
								interpStatus = failure
								pc = currLbl
							}
						}
					}

				case CmdNoop:
					ShowMessage(DbgIllegalInstruction)
					return frame, false, at
				}
			} else {
				// Call execute command
				var ok bool
				frame, ok = ed.Execute(frame, currOp, currRep, currCnt, currTpar, fromSpan)
				if !ok {
					interpStatus = failure
					pc = currLbl
				}
				if ExitAbort {
					interpStatus = failForever
					pc = 0
				}
			}

			if terminal.Interrupted() {
				interpStatus = failForever
				pc = 0
			}

			if interpStatus == failure {
				for pc == 0 && level >= 1 {
					pc = labels[level].failLabel
					level--
				}
			}
		}
	}

	return frame, (interpStatus == success), at
}
