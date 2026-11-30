/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         RECOGNIZE
//
// Description:  The pattern matcher for EQS, GET and REPLACE.

package ludwig

import "ludwig-go/internal/text"

// PatternLine is what the pattern matcher sees of a line: its text, and the
// columns of the positionals that patterns can test for.
type PatternLine struct {
	Text        string // the used part of the line; column 1 is Text[0]
	MarginLeft  int
	MarginRight int
	DotCol      int
	// MarkCols holds, for each mark number with a mark on this line, the
	// mark's column, or 0 where that mark is elsewhere or unset.
	MarkCols [text.MaxMarkNumber + 1]int
}

// charAt returns the character at a 1-based column, a space past the end.
func (l *PatternLine) charAt(col int) byte {
	if col >= 1 && col <= len(l.Text) {
		return l.Text[col-1]
	}
	return ' '
}

// patternInput walks a line one element at a time. An element is either a
// character or the positionals in the gap to its left, so markFlag records
// whether the gap at the current column has already been reported and the
// character is next.
type patternInput struct {
	line      *PatternLine
	length    int
	column    int
	ch        byte
	set       CharSet
	markFlag  bool
	endOfLine bool
}

func (in *patternInput) next() {
	in.set.Clear()

	if in.length == 0 {
		in.ch = PatternSpace // not 100% correct but OK
		in.set.Add(PatternBegLine)
		in.set.Add(PatternEndLine)
		in.markFlag = true
		in.endOfLine = true
		return
	}

	markFound := false
	if !in.markFlag {
		if in.column == 1 {
			in.set.Add(PatternBegLine)
			markFound = true
		}
		if in.column > in.length {
			in.set.Add(PatternEndLine)
			in.endOfLine = true
			markFound = true
		}
		if in.column == in.line.MarginLeft {
			in.set.Add(PatternLeftMargin)
			markFound = true
		}
		if in.column == in.line.MarginRight {
			in.set.Add(PatternRightMargin)
			markFound = true
		}
		if in.column == in.line.DotCol {
			in.set.Add(PatternDotColumn)
			markFound = true
		}
		for markNo, col := range in.line.MarkCols {
			if col != 0 && col == in.column {
				in.set.Add(markNo + PatternMarksStart)
				markFound = true
			}
		}
		in.markFlag = markFound
	}

	if !markFound {
		in.markFlag = false
		in.ch = in.line.charAt(in.column)
		if in.column <= in.length {
			in.column++
		}
	}
}

// patternCursor is the position in the DFA. started is false once the match
// has moved past a state that may start a pattern, which suppresses
// transitions that may only be taken from the start.
type patternCursor struct {
	state   int
	started bool
}

func (c *patternCursor) advance(dfaTablePointer *DFATable, ch byte, inputSet CharSet, markFlag bool) bool {
	found := false
	transitionPointer := dfaTablePointer.States[c.state].Transitions
	if markFlag { // look for transitions on positionals only
		auxState := PatternDFAKill
		for transitionPointer != nil && !found {
			if transitionPointer.TransitionAcceptSet.Intersects(inputSet) {
				found = true
				if transitionPointer.StartFlag && !c.started {
					auxState = PatternDFAKill
				} else {
					auxState = transitionPointer.AcceptNextState
				}
			} else {
				transitionPointer = transitionPointer.NextTransition
			}
		}
		if auxState == PatternDFAKill {
			found = false
		} else {
			c.state = auxState
		}
	} else {
		for transitionPointer != nil && !found {
			if transitionPointer.TransitionAcceptSet.Has(int(ch)) {
				found = true
				if transitionPointer.StartFlag && !c.started {
					c.state = PatternDFAKill
				} else {
					c.state = transitionPointer.AcceptNextState
				}
			} else {
				transitionPointer = transitionPointer.NextTransition
			}
		}
	}
	c.started = (c.started && dfaTablePointer.States[c.state].PatternStart) ||
		(c.state == PatternDFAFail) || (c.state == PatternDFAKill)
	return found
}

// PatternMatch is the span a pattern matched: Start and Finish are the
// columns either side of the middle context, where Dot and Equals go.
type PatternMatch struct {
	Start  int
	Finish int
}

// PatternRecognize looks for a match of the pattern in line, starting at
// startCol, and reports whether one was found. markFlag carries between
// calls on the same line whether the positionals at the current column have
// already been consumed.
func PatternRecognize(
	dfaTablePointer *DFATable,
	line *PatternLine,
	startCol int,
	markFlag *bool,
) (PatternMatch, bool) {
	input := patternInput{
		line:     line,
		length:   len(line.Text),
		column:   startCol,
		markFlag: *markFlag,
	}

	match := PatternMatch{Start: startCol, Finish: startCol}
	cursor := patternCursor{state: PatternDFAStart, started: true}
	found := false
	fail := false
	leftFlag := false

	for {
		for {
			input.next()
			if cursor.advance(dfaTablePointer, input.ch, input.set, input.markFlag) {
				if cursor.state == PatternDFAKill {
					cursor.state = PatternDFAStart
				} else if cursor.state == PatternDFAFail {
					fail = true
					startCol++
					input.column = startCol + 1
					cursor.state = PatternDFAStart
				}
				dfaState := &dfaTablePointer.States[cursor.state]
				if dfaState.LeftTransition {
					match.Start = input.column
				} else if dfaState.LeftContextCheck {
					if leftFlag {
						match.Start = input.column - 1
					} else {
						leftFlag = true
					}
				}
				if dfaState.RightTransition {
					match.Finish = input.column
				}
			}
			if dfaTablePointer.States[cursor.state].FinalAccept || input.endOfLine {
				break
			}
		}

		if !input.endOfLine {
			for {
				input.next()
				if cursor.advance(dfaTablePointer, input.ch, input.set, input.markFlag) {
					if cursor.state == PatternDFAKill {
						found = true
					} else if cursor.state == PatternDFAFail {
						fail = true
						startCol++
						input.column = startCol + 1
						cursor.state = PatternDFAStart
					}
					if dfaTablePointer.States[cursor.state].RightTransition {
						match.Finish = input.column
					}
				}
				if found || fail || input.endOfLine {
					break
				}
			}
		}

		if found || input.endOfLine {
			break
		}
	}

	if !found { // must also be end of line push through the white space at end of line
		flag := dfaTablePointer.States[cursor.state].FinalAccept
		if cursor.advance(dfaTablePointer, ' ', CharSet{}, false) {
			// note end of line positional will already have been processed
			if (cursor.state == PatternDFAKill) && flag {
				found = true
			}
			dfaState := &dfaTablePointer.States[cursor.state]
			if dfaState.RightTransition {
				match.Finish = len(line.Text) + 1
			}
			if dfaState.LeftTransition {
				match.Start = len(line.Text) + 1
			}
			if dfaState.FinalAccept {
				// does not need to be pushed to the kill state
				// as there is no more input, so there is no
				// possibility of a fail being generated
				found = true
			}
		}
	}
	*markFlag = input.markFlag
	return match, found
}
