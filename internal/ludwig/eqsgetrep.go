/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         EQSGETREP
//
// Description:  The EQS, GET and REPLACE commands.

package ludwig

import (
	"ludwig-go/internal/pattern"
	"ludwig-go/internal/text"
)

const (
	thisOne        = "This one?"
	replaceThisOne = "Replace this one?"
)

// eqsgetrepExactcase converts a target to exact case
func eqsgetrepExactcase(target *text.TPar) bool {
	if target.Dlm != '"' {
		target.Str.ApplyN(text.ToUpper, target.Len, 1)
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
	// REPLACE loop in progress.
	ExitAbort = true
	patternDefinition := pattern.Definition{Strng: *text.NewBlankStr(text.MaxStrLen)}
	var nfaTable pattern.NFATable
	nfa, err := pattern.Parse(patternDeref(frame), &tpar, &nfaTable, &patternDefinition)
	if err != nil {
		Screen.Message(err)
		return table, false
	}
	ExitAbort = false
	if table != nil && eqsgetrepSamePatternDef(&patternDefinition, &table.Definition) {
		return table, true
	}
	table = pattern.NewTable(table, patternDefinition)
	ExitAbort = true
	if err := pattern.Convert(&nfaTable, table, nfa, func() bool { return TtControlC }); err != nil {
		Screen.Message(err)
		return table, false
	}
	ExitAbort = false
	return table, true
}

func EqsGetRepEqs(frame *Frame, rept LeadParam, tpar text.TPar) bool {
	success := false

	if tpar.Dlm == text.TpdSmart {
		var ok bool
		if frame.EqsPatternPtr, ok = eqsgetrepPatternBuild(frame, tpar, frame.EqsPatternPtr); !ok {
			return false
		}
		markFlag := false
		match, found := pattern.Recognize(frame.EqsPatternPtr, patternLineOf(frame, frame.Dot.Line), frame.Dot.Col, &markFlag)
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
			frame.Dot.Line.Str,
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

func eqsgetrepDumbGet(frame *Frame, count int, tpar text.TPar, fromSpan bool) bool {
	result := (count == 0)

	dotLine := frame.Dot.Line
	dotCol := frame.Dot.Col
	exactcase := eqsgetrepExactcase(&tpar)
	line := dotLine
	newlen := tpar.Len
	var tailSpace bool
	if newlen > 1 && tpar.Str.Get(newlen) == ' ' {
		tailSpace = true
		newlen--
	} else {
		tailSpace = false
	}
	newstr := text.NewBlankStr(text.MaxStrLen)
	var backwards bool
	var startCol int
	var length int
	if count < 0 {
		count = -count
		text.ReverseStr(tpar.Str, newstr, newlen)
		backwards = true
		startCol = 1
		length = min(frame.Dot.Col-1, line.Used)
	} else {
		newstr = tpar.Str
		backwards = false
		startCol = frame.Dot.Col
		if startCol > line.Used {
			length = 0
		} else {
			length = line.Used + 1 - startCol
		}
	}

outerLoop:
	for count > 0 && !TtControlC {
		var found bool
		var offset int
		if length == 0 {
			found = false
		} else {
			offset, found = text.SearchStr(
				newstr,
				1,
				newlen,
				line.Str,
				startCol,
				length,
				exactcase,
				backwards,
			)
		}
		if found {
			processMatch := true
			if tailSpace {
				var tailChar byte
				if startCol+offset+newlen <= line.Used {
					tailChar = line.Str.Get(startCol + offset + newlen)
				} else if startCol+offset+newlen == line.Used+1 {
					if line.Used+1 == text.MaxStrLenP {
						tailChar = 0
					} else {
						tailChar = ' '
					}
				} else {
					tailChar = 0
				}
				if tailChar != ' ' {
					if backwards {
						startCol = startCol + offset + newlen - 1
					} else {
						startCol++
					}
					processMatch = false
				}
			}
			if processMatch {
				startCol += offset
				if !backwards {
					startCol += tpar.Len
				}
				count--
				if count == 0 {
					frame.Dot = text.MarkCreate(line, startCol, frame.Dot)
					verified := true
					if !fromSpan {
						switch Screen.Verify(frame, thisOne) {
						case VerifyReplyAlways, VerifyReplyYes:
							// accepted
						case VerifyReplyQuit, VerifyReplyNo:
							count = 1
							frame.Dot = text.MarkCreate(dotLine, dotCol, frame.Dot)
							verified = false
							if ExitAbort {
								break outerLoop
							}
						}
					}
					if verified {
						if backwards {
							frame.Marks[text.MarkEquals] = text.MarkCreate(line, startCol+tpar.Len, frame.Marks[text.MarkEquals])
						} else {
							frame.Marks[text.MarkEquals] = text.MarkCreate(line, startCol-tpar.Len, frame.Marks[text.MarkEquals])
						}
						result = true
						break outerLoop
					}
				}
			}
			// Update startCol/length for next search
			if backwards {
				length = startCol - 1
				startCol = 1
			} else if startCol > line.Used {
				length = 0
			} else {
				length = line.Used + 1 - startCol
			}
		} else {
			if backwards {
				line = line.Prev()
			} else {
				line = line.Next()
			}
			if line == nil {
				break
			}
			startCol = 1
			length = line.Used
		}
	}
	return result
}

func eqsgetrepPatternGet(
	frame *Frame,
	count int,
	tpar text.TPar,
	fromSpan bool,
	replaceFlag bool,
) bool {
	result := (count == 0)

	var patternPtr *pattern.Table
	if !replaceFlag {
		var ok bool
		if frame.GetPatternPtr, ok = eqsgetrepPatternBuild(frame, tpar, frame.GetPatternPtr); !ok {
			return result
		}
		patternPtr = frame.GetPatternPtr
	} else {
		patternPtr = frame.RepPatternPtr
	}

	dotLine := frame.Dot.Line
	dotCol := frame.Dot.Col
	line := dotLine
	markFlag := false
	backwards := count < 0
	var startCol int
	if backwards {
		startCol = 1
	} else {
		startCol = dotCol
	}
	count = text.Abs(count)
	if startCol > line.Used {
		startCol = line.Used + 1
	}

outerLoop:
	for count > 0 && !TtControlC {
		if match, found := pattern.Recognize(patternPtr, patternLineOf(frame, line), startCol, &markFlag); found {
			matchedStartCol, matchedFinishCol := match.Start, match.Finish
			if !((line == dotLine) && (matchedFinishCol >= dotCol) && backwards) {
				count--
				if count == 0 {
					if backwards {
						frame.Dot = text.MarkCreate(line, matchedStartCol, frame.Dot)
					} else {
						frame.Dot = text.MarkCreate(line, matchedFinishCol, frame.Dot)
					}
					verified := true
					if !fromSpan {
						switch Screen.Verify(frame, thisOne) {
						case VerifyReplyAlways, VerifyReplyYes:
							// accepted
						case VerifyReplyQuit, VerifyReplyNo:
							count = 1
							frame.Dot = text.MarkCreate(dotLine, dotCol, frame.Dot)
							verified = false
							if ExitAbort {
								break outerLoop
							}
						}
					}
					if verified {
						if backwards {
							frame.Marks[text.MarkEquals] = text.MarkCreate(line, matchedFinishCol, frame.Marks[text.MarkEquals])
						} else {
							frame.Marks[text.MarkEquals] = text.MarkCreate(line, matchedStartCol, frame.Marks[text.MarkEquals])
						}
						result = true
						break outerLoop
					}
				}
				startCol = matchedFinishCol
				if startCol == matchedStartCol {
					markFlag = true
				}
				if startCol > line.Used {
					if backwards {
						line = line.Prev()
					} else {
						line = line.Next()
					}
					if line == nil {
						break
					}
					markFlag = false
					startCol = 1
				}
			} else {
				line = line.Prev()
				if line == nil {
					break
				}
				markFlag = false
				startCol = 1
			}
		} else {
			if backwards {
				line = line.Prev()
			} else {
				line = line.Next()
			}
			if line == nil {
				break
			}
			markFlag = false
			startCol = 1
		}
	}
	return result
}

func EqsGetRepGet(frame *Frame, count int, tpar text.TPar, fromSpan bool) bool {
	if tpar.Dlm == text.TpdSmart {
		return eqsgetrepPatternGet(frame, count, tpar, fromSpan, false)
	}
	return eqsgetrepDumbGet(frame, count, tpar, fromSpan)
}

func EqsGetRepRep(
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
		count = MaxInt
	} else if count < 0 {
		count = -count
	}

outerLoop:
	for count > 0 {
		var okay bool
		for {
			okay = true
			if TtControlC || ExitAbort {
				break outerLoop
			}
			if tpar.Dlm == text.TpdSmart {
				if !eqsgetrepPatternGet(frame, getcount, tpar, true, true) {
					break outerLoop
				}
			} else if !eqsgetrepDumbGet(frame, getcount, tpar, true) {
				break outerLoop
			}
			if TtControlC || ExitAbort {
				break outerLoop
			}
			if !fromSpan {
				switch Screen.Verify(frame, replaceThisOne) {
				case VerifyReplyAlways:
					fromSpan = true
				case VerifyReplyYes:
					// accepted
				case VerifyReplyQuit, VerifyReplyNo:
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
					if !CharcmdDelete(frame, LeadParamPInt, delta, true) {
						return result
					}
				}
			} else if delta < 0 {
				if !CharcmdInsert(frame, LeadParamPInt, -delta, true) {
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
			if !CharcmdDelete(frame, LeadParamPInt, length, true) {
				return result
			}
			var err error
			if frame.Marks[text.MarkEquals], err = text.InsertTpar(&tpar2, frame.Dot, frame.Marks[text.MarkEquals]); err != nil {
				Screen.Message(err)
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

// patternLineOf describes line, in frame, for the pattern matcher.
func patternLineOf(frame *Frame, line *text.Line) *pattern.Line {
	pl := &pattern.Line{
		Text:        line.Str.Slice(1, line.Used),
		MarginLeft:  frame.MarginLeft,
		MarginRight: frame.MarginRight,
		DotCol:      frame.Dot.Col,
	}
	if len(line.Marks) > 0 {
		for markNo, mark := range frame.Marks {
			if mark != nil && mark.Line == line {
				pl.MarkCols[markNo] = mark.Col
			}
		}
	}
	return pl
}

// patternDeref resolves the spans and prompts in a pattern, in the context
// of frame.
func patternDeref(frame *Frame) pattern.Dereference {
	return func(tpar *text.TPar, kind pattern.DerefKind, result *text.TPar) error {
		return TparGet1(frame, tpar, derefCommand[kind], result)
	}
}

// derefCommand gives the command whose trailing-parameter attributes, such
// as its prompt, apply to each kind of dereference.
var derefCommand = [...]Commands{
	pattern.DerefSet:     CmdNoop,
	pattern.DerefPattern: CmdPatternDummyPattern,
	pattern.DerefText:    CmdPatternDummyText,
}
