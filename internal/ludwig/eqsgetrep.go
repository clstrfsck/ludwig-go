// The EQS, GET and REPLACE commands.

package ludwig

import (
	"ludwig-go/internal/pattern"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

const (
	thisOne        = "This one?"
	replaceThisOne = "Replace this one?"
)

// eqsgetrepExactcase reports whether target is to be matched in exact case,
// which a target in double quotes is. Any other target is folded for a
// case-blind match.
func eqsgetrepExactcase(target *text.TPar) bool {
	if target.Dlm != '"' {
		target.Str.ApplyN(text.FoldCase, target.Len, 1)
		return false
	}
	return true
}

func eqsgetrepSamePatternDef(pattern1 *pattern.Definition, pattern2 *pattern.Definition) bool {
	if pattern1.Length != 0 && pattern2.Length != 0 && pattern1.Length == pattern2.Length {
		for count := 1; count <= pattern1.Length; count++ {
			if pattern1.Strng.Get(count) != pattern2.Strng.Get(count) {
				return false
			}
		}
		return true
	}
	return false
}

// eqsgetrepPatternBuild compiles tpar into a DFA table, reusing table if it
// already holds the same pattern. It returns the table to use, which the
// caller should assign back, and whether compilation succeeded.
func eqsgetrepPatternBuild(frame *Frame, tpar text.TPar, table *pattern.Table) (*pattern.Table, bool) {
	// A pattern that fails to compile leaves ExitAbort set, which stops a
	// REPLACE loop in progress. A $span$ or &prompt& in it sees that too.
	ExitAbort = true
	table, err := compilePattern(patternDeref(frame), tpar, table, terminal.Interrupted)
	if err != nil {
		ShowMessage(err)
		return table, false
	}
	ExitAbort = false
	return table, true
}

// compilePattern is eqsgetrepPatternBuild for a pattern whose spans and
// prompts deref resolves. It fails if stopped says to give up.
func compilePattern(
	deref pattern.Dereference,
	tpar text.TPar,
	table *pattern.Table,
	stopped func() bool,
) (*pattern.Table, error) {
	patternDefinition := pattern.Definition{Strng: *text.NewBlankStr(text.MaxStrLen)}
	var nfaTable pattern.NFATable
	nfa, err := pattern.Parse(deref, &tpar, &nfaTable, &patternDefinition)
	if err != nil {
		return table, err
	}
	if table != nil && eqsgetrepSamePatternDef(&patternDefinition, &table.Definition) {
		return table, nil
	}
	table = pattern.NewTable(table, patternDefinition)
	return table, pattern.Convert(&nfaTable, table, nfa, stopped)
}

func eqsGetRepEqs(frame *Frame, rept LeadParam, tpar text.TPar) bool {
	success := false

	if tpar.Dlm == text.TpdSmart {
		var ok bool
		if frame.EqsPatternPtr, ok = eqsgetrepPatternBuild(frame, tpar, frame.EqsPatternPtr); !ok {
			return false
		}
		markFlag := false
		var dotLine pattern.Line
		setPatternLine(&dotLine, frame, frame.Dot.Line)
		match, found := pattern.Recognize(frame.EqsPatternPtr, &dotLine, frame.Dot.Col, &markFlag)
		startCol, endPos := match.Start, match.Finish
		switch rept {
		case LeadParamNone, LeadParamPlus:
			success = (frame.Dot.Col == startCol) && found
		case LeadParamMinus:
			success = !((frame.Dot.Col == startCol) && found)
		case LeadParamPIndef:
			success = (endPos <= frame.Dot.Line.Used) && found
		case LeadParamNIndef:
			success = (endPos >= frame.Dot.Line.Used) && found
		}
		if success && rept != LeadParamMinus {
			frame.Marks[text.MarkEquals] = text.MarkCreate(frame.Dot.Line, endPos, frame.Marks[text.MarkEquals])
		}
	} else {
		exactcase := eqsgetrepExactcase(&tpar)
		startCol := frame.Dot.Col
		var length int
		if startCol > frame.Dot.Line.Used {
			length = 0
			startCol = 1
		} else {
			length = frame.Dot.Line.Used + 1 - frame.Dot.Col
		}
		if length > tpar.Len {
			length = tpar.Len
		}

		result, nchIdent := text.CompareStr(
			tpar.Str,
			1,
			tpar.Len,
			&frame.Dot.Line.Str,
			startCol,
			length,
			exactcase,
		)
		switch rept {
		case LeadParamNone, LeadParamPlus:
			success = (result == 0)
		case LeadParamMinus:
			success = (result != 0)
		case LeadParamPIndef:
			success = (result <= 0)
		case LeadParamNIndef:
			success = (result >= 0)
		}
		if success && rept != LeadParamMinus {
			frame.Marks[text.MarkEquals] = text.MarkCreate(
				frame.Dot.Line,
				frame.Dot.Col+nchIdent,
				frame.Marks[text.MarkEquals],
			)
		}
	}
	return success
}

func eqsGetRepGet(frame *Frame, count int, tpar text.TPar, fromSpan bool) bool {
	if tpar.Dlm == text.TpdSmart {
		var ok bool
		if frame.GetPatternPtr, ok = eqsgetrepPatternBuild(frame, tpar, frame.GetPatternPtr); !ok {
			return count == 0
		}
	}
	target := searchTarget{tpar, frame.GetPatternPtr, frame.Dot.Col}
	Screen.searchStarting(frame, target)
	return newSearch(frame, target, *frame.Dot, count < 0).get(count, !fromSpan)
}

func eqsGetRepRep(
	frame *Frame,
	rept LeadParam,
	count int,
	tpar text.TPar,
	tpar2 text.TPar,
	fromSpan bool,
) bool {
	result := false

	var oldDot *text.Mark
	var oldEquals *text.Mark

	oldDot = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, oldDot)
	if frame.Marks[text.MarkEquals] != nil {
		oldEquals = text.MarkCreate(
			frame.Marks[text.MarkEquals].Line,
			frame.Marks[text.MarkEquals].Col,
			oldEquals,
		)
	}
	defer func() {
		oldDot = text.MarkDestroy(oldDot)
		oldEquals = text.MarkDestroy(oldEquals)
	}()

	if tpar.Dlm == text.TpdSmart {
		var ok bool
		if frame.RepPatternPtr, ok = eqsgetrepPatternBuild(frame, tpar, frame.RepPatternPtr); !ok {
			return result
		}
	}
	getcount := 1
	if rept == LeadParamMinus || rept == LeadParamNIndef || rept == LeadParamNInt {
		getcount = -1
	}
	if rept == LeadParamPIndef || rept == LeadParamNIndef {
		count = maxInt
	} else if count < 0 {
		count = -count
	}

outerLoop:
	for count > 0 {
		var okay bool
		for {
			okay = true
			if terminal.Interrupted() || ExitAbort {
				break outerLoop
			}
			target := searchTarget{tpar, frame.RepPatternPtr, frame.Dot.Col}
			if !newSearch(frame, target, *frame.Dot, getcount < 0).get(getcount, false) {
				break outerLoop
			}
			if terminal.Interrupted() || ExitAbort {
				break outerLoop
			}
			if !fromSpan {
				Screen.searchStarting(frame, target)
				reply := Screen.verify(frame, replaceThisOne)
				// The replacement edits the text that the matches are drawn on.
				Screen.hideSearch()
				switch reply {
				case verifyReplyAlways:
					fromSpan = true
				case verifyReplyYes:
					// accepted
				case verifyReplyQuit, verifyReplyNo:
					okay = false
				}
			}
			if okay {
				break
			}
		}

		length := frame.Marks[text.MarkEquals].Col - frame.Dot.Col
		if length < 0 {
			frame.Dot.Col = frame.Marks[text.MarkEquals].Col
			frame.Marks[text.MarkEquals].Col = frame.Dot.Col - length
			length = -length
		}
		if tpar2.Con == nil {
			startCol := frame.Dot.Col
			delta := length - tpar2.Len
			if delta > 0 {
				if frame.Dot.Col+delta > frame.Dot.Line.Used+1 {
					delta = frame.Dot.Line.Used + 1 - frame.Dot.Col
				}
				if delta > 0 {
					if !charcmdDelete(frame, LeadParamPInt, delta, true) {
						return result
					}
				}
			} else if delta < 0 {
				if !charcmdInsert(frame, LeadParamPInt, -delta, true) {
					return result
				}
				frame.Dot.Col = startCol
			}
			if !text.Overtype(true, 1, tpar2.Str, tpar2.Len, frame.Dot) {
				return result
			}
			if getcount > 0 {
				frame.Marks[text.MarkEquals] = text.MarkCreate(frame.Dot.Line, startCol, frame.Marks[text.MarkEquals])
			} else {
				frame.Marks[text.MarkEquals] = text.MarkCreate(frame.Dot.Line, startCol+tpar2.Len, frame.Marks[text.MarkEquals])
				frame.Dot.Col = startCol
			}
		} else {
			if !charcmdDelete(frame, LeadParamPInt, length, true) {
				return result
			}
			var err error
			if frame.Marks[text.MarkEquals], err = text.InsertTpar(&tpar2, frame.Dot, frame.Marks[text.MarkEquals]); err != nil {
				ShowMessage(err)
				return result
			}
		}
		oldDot = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, oldDot)
		oldEquals = text.MarkCreate(
			frame.Marks[text.MarkEquals].Line,
			frame.Marks[text.MarkEquals].Col,
			oldEquals,
		)
		frame.TextModified = true
		frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
		count--
	}

	// Restore dot and equals to their last-saved positions (typically the final replacement)
	frame.Dot = text.MarkCreate(oldDot.Line, oldDot.Col, frame.Dot)
	if oldEquals != nil {
		frame.Marks[text.MarkEquals] = text.MarkCreate(oldEquals.Line, oldEquals.Col, frame.Marks[text.MarkEquals])
	} else {
		frame.Marks[text.MarkEquals] = text.MarkDestroy(frame.Marks[text.MarkEquals])
	}
	result = (count == 0) || rept == LeadParamPIndef || rept == LeadParamNIndef
	return result
}

// setPatternLine describes line, in frame, for the pattern matcher. It
// reuses pl's text buffer, so that a search through a file does not
// allocate for every line.
func setPatternLine(pl *pattern.Line, frame *Frame, line *text.Line) {
	*pl = pattern.Line{
		Text:        line.Str.AppendRunes(pl.Text[:0], 1, line.Used),
		MarginLeft:  frame.MarginLeft,
		MarginRight: frame.MarginRight,
		DotCol:      frame.Dot.Col,
	}
	if len(line.Marks()) > 0 {
		for markNo, mark := range frame.Marks {
			if mark != nil && mark.Line == line {
				pl.MarkCols[markNo] = mark.Col
			}
		}
	}
}

// patternDeref resolves the spans and prompts in a pattern, in the context
// of frame.
func patternDeref(frame *Frame) pattern.Dereference {
	return func(tpar *text.TPar, kind pattern.DerefKind, result *text.TPar) error {
		return tparGet1(frame, tpar, derefCommand[kind], result)
	}
}

// derefCommand gives the command whose trailing-parameter attributes, such
// as its prompt, apply to each kind of dereference.
var derefCommand = [...]Commands{
	pattern.DerefSet:     CmdNoop,
	pattern.DerefPattern: CmdPatternDummyPattern,
	pattern.DerefText:    CmdPatternDummyText,
}
