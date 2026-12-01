/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         CODE
//
// Description:  Ludwig compiler and interpreter.

package ludwig

import (
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

type parseState struct {
	compiler     *Compiler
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

		// Insert the error message into the span
		if terminal.LudwigMode == terminal.LudwigScreen {
			newFrame, ok := FrameEdit(frame, frameOf(ps.currentPoint.Line.Group.Frame).Span.Name)
			if !ok {
				return frame
			}
			frame = newFrame
			if frame.Marks[text.MarkEquals] != nil {
				frame.Marks[text.MarkEquals] = text.MarkDestroy(frame.Marks[text.MarkEquals])
			}
			eLine, _ := text.LinesCreate(1)

			str := text.NewBlankStr(text.MaxStrLen)
			i := ps.currentPoint.Col
			str.Set(i, '!')
			if i < text.MaxStrLen {
				i++
				str.Set(i, ' ')
			}
			for (i < text.MaxStrLen) && len(errText) > 0 {
				i++
				str.Set(i, errText[0])
				errText = errText[1:]
			}
			eLine.ChangeLength(i)
			// "i" can't be zero here, so e_line->str != nullptr
			eLine.Str.Copy(str, 1, i, 1)
			eLine.Used = str.TrimmedLen(' ', i)
			text.LinesInject(eLine, eLine, ps.currentPoint.Line)
			frame.Dot = text.MarkCreate(eLine, ps.currentPoint.Col, frame.Dot)
		}
	}
	return frame
}

func nextKey(ps *parseState) bool {
	ps.eoln = false
	if !ps.fromSpan {
		ps.key = terminal.GetKey()
		if TtControlC {
			return false
		}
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
			} else {
				ps.key = 0 // finished the span
			}
		}
	}
	return true
}

func nextNonBl(ps *parseState) bool {
	for {
		for {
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
		if ps.key != '!' {
			return true
		}
		if !ps.fromSpan {
			ps.status = MsgCommentsIllegal
			return false
		}
		ps.currentPoint.Col = ps.currentPoint.Line.Used + 1
	}
}

func generate(
	ps *parseState,
	irep LeadParam,
	icnt int,
	iop Commands,
	itpar *text.TPar,
	ilbl int,
	icode *CodeHeader,
) bool {
	ps.pc++
	if ps.codeBase+ps.pc > MaxCode {
		ps.status = MsgCompilerCodeOverflow
		return false
	}
	cc := ps.compiler.At(ps.codeBase + ps.pc)
	cc.Rep = irep
	cc.Cnt = icnt
	cc.Op = iop
	cc.Tpar = itpar
	cc.Lbl = ilbl
	cc.Code = icode
	return true
}

func poke(c *Compiler, codeBase, location, newLabel int) {
	c.At(codeBase + location).Lbl = newLabel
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
		if ps.key < 0 || ps.key > text.MaxSetRange || !text.IsPunctuation(rune(parDelim)) {
			return errorMsg(frame, ps, "Illegal parameter delimiter"), nil, false
		}

		var tpl *text.TPar
		for tci := 1; tci <= tc; tci++ {
			for {
				parLength := 0
				parString := *text.NewBlankStr(text.MaxStrLen)
				for {
					if !nextKey(ps) {
						return frame, nil, false
					}
					if ps.key == 0 {
						return errorMsg(frame, ps, "Missing trailing delimiter"), nil, false
					}
					parLength++
					parString.Set(parLength, byte(ps.key))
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
					Dlm: byte(parDelim),
					Str: &parString,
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
	frame, repSym, repCount, ok := scanLeadingParam(frame, ps)
	if !ok {
		return frame, false
	}

	if ps.key >= 0 && ps.key <= text.MaxSetRange {
		ps.key = int(text.ToUpper(byte(ps.key)))
	}

	command := CmdTable.Keys[ps.key].Command
	for command.IsPrefix() {
		if !nextKey(ps) {
			return frame, false
		}
		if ps.key < 0 {
			return errorMsg(frame, ps, "Command not valid"), false
		}
		i := CmdTable.ExpansionStart[command]
		j := CmdTable.ExpansionStart[command+1]
		for (i < j) && (int(text.ToUpper(byte(ps.key))) != int(CmdTable.Expansions[i].Extn)) {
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
	var lookupCode *CodeHeader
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

	if command == CmdVerify {
		ps.verifyCount++
		if ps.verifyCount > MaxVerify {
			return errorMsg(frame, ps, "Too many verify commands in span"), pc1, false
		}
		repCount = ps.verifyCount
	}

	lookupCode = CmdTable.Keys[ps.key].Code
	if CmdTable.Keys[ps.key].Tpar == nil {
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
		tparam = TparDuplicate(CmdTable.Keys[ps.key].Tpar)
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

// CodeCompile compiles a span into executable code
func CodeCompile(frame *Frame, c *Compiler, span *Span, fromSpan bool) (*Frame, bool) {
	var ps parseState
	ps.compiler = c
	ps.status = ""
	ps.eoln = false
	ps.fromSpan = fromSpan

	defer func() {
		if ps.status != "" {
			ExitAbort = true
			Screen.Message(ps.status)
		}
	}()

	if fromSpan {
		ps.startPoint = *span.MarkOne
		ps.endPoint = *span.MarkTwo
		ps.currentPoint = ps.startPoint
	}

	span.Code = c.Discard(span.Code)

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
	span.Code = &CodeHeader{
		Ref:   1,
		Code:  ps.codeBase + 1,
		Len:   ps.pc,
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

// CodeInterpret interprets compiled code
func CodeInterpret(
	frame *Frame,
	ed *Editor,
	rept LeadParam,
	count int,
	codeHead *CodeHeader,
	fromSpan bool,
) (*Frame, bool) {
	const maxLevel = 100
	labels := make([]nestLevel, maxLevel+1)

	request := text.TPar{
		Nxt: nil,
		Con: nil,
	}

	codeHead.Ref++
	defer func() { codeHead = ed.Compiler().Discard(codeHead) }()

	if rept == LeadParamPIndef {
		count = -1
	}

	const (
		success = iota
		failure
		failForever
	)
	interpStatus := success
	var verifyAlways VerifyArray

	for (count != 0) && (interpStatus == success) {
		count--
		level := 1
		labels[1].exitLabel = 0
		labels[1].failLabel = 0
		labels[1].count = 0
		pc := 1

		for pc != 0 {
			if pc > codeHead.Len {
				Screen.Message(DbgPcOutOfRange)
				return frame, false
			}

			interpStatus = success
			cc := ed.Compiler().At(codeHead.Code - 1 + pc)
			currLbl := cc.Lbl
			currOp := cc.Op
			currRep := cc.Rep
			currCnt := cc.Cnt
			currTpar := cc.Tpar
			currCode := cc.Code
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
						Screen.Message(DbgCodePtrIsNil)
						return frame, false
					}
					frame, _ = CodeInterpret(frame, ed, currRep, currCnt, currCode, true)

				case CmdVerify:
					if !verifyAlways[currCnt] {
						if terminal.LudwigMode == terminal.LudwigBatch {
							ExitAbort = true
							interpStatus = failForever
							pc = 0
						} else if TparGet1(frame, currTpar, CmdVerify, &request) == nil {
							if request.Len == 0 {
								request = frame.VerifyTpar
								if request.Len == 0 {
									Screen.Message(MsgNoDefaultStr)
									return frame, false
								}
							} else {
								frame.VerifyTpar = request
							}
							if request.Str.Get(1) == 'Y' {
								// do nothing
							} else if request.Str.Get(1) == 'A' {
								verifyAlways[currCnt] = true
							} else if request.Str.Get(1) == 'Q' {
								ExitAbort = true
								interpStatus = failForever
								pc = 0
							} else {
								interpStatus = failure
								pc = currLbl
							}
						}
					}

				case CmdNoop:
					Screen.Message(DbgIllegalInstruction)
					return frame, false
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

			if TtControlC {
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

	return frame, (interpStatus == success)
}
