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

// patternGetInputElt gets the next input element for pattern matching
func patternGetInputElt(
	frame *Frame,
	line *Line,
	ch *byte,
	inputSet *CharSet,
	column *int,
	length int,
	markFlag *bool,
	endOfLine *bool,
) {
	inputSet.Clear()

	if length == 0 {
		*ch = PatternSpace // not 100% correct but OK
		inputSet.Add(PatternBegLine)
		inputSet.Add(PatternEndLine)
		*markFlag = true
		*endOfLine = true
	} else {
		markFound := false
		if !*markFlag { // the last time through was not a mark so look for them this time
			if *column == 1 {
				inputSet.Add(PatternBegLine)
				markFound = true
			}
			if *column > length {
				inputSet.Add(PatternEndLine)
				*endOfLine = true
				markFound = true
			}
			if *column == frame.MarginLeft {
				inputSet.Add(PatternLeftMargin)
				markFound = true
			}
			if *column == frame.MarginRight {
				inputSet.Add(PatternRightMargin)
				markFound = true
			}
			if *column == frame.Dot.Col {
				inputSet.Add(PatternDotColumn)
				markFound = true
			}
			if len(line.Marks) > 0 { // if any marks on this line
				for markNo := 0; markNo <= MaxMarkNumber; markNo++ {
					// run through user accessible ones
					if frame.Marks[markNo] != nil {
						if (frame.Marks[markNo].Line == line) &&
							(frame.Marks[markNo].Col == *column) {
							inputSet.Add(markNo + PatternMarksStart)
							markFound = true
						}
					}
				}
			}
			// markFound is true if there is a user mark on this column
			*markFlag = markFound // will not test for a mark next time through
		}

		if !markFound {
			// if there is not a mark or we have already processed it, then get the char
			*markFlag = false // will test for a mark next time through
			*ch = line.Str.Get(*column)
			if *column <= length {
				(*column)++
			}
		}
	}
}

// patternNextState determines the next state in the DFA
func patternNextState(
	dfaTablePointer *DFATable,
	ch byte,
	inputSet CharSet,
	markFlag bool,
	state *int,
	started *bool,
) bool {
	found := false
	transitionPointer := dfaTablePointer.States[*state].Transitions
	if markFlag { // look for transitions on positionals only
		auxState := PatternDFAKill
		for transitionPointer != nil && !found {
			if transitionPointer.TransitionAcceptSet.Intersects(inputSet) {
				found = true
				if transitionPointer.StartFlag && !*started {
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
			*state = auxState
		}
	} else {
		// look for transitions on characters
		for transitionPointer != nil && !found {
			if transitionPointer.TransitionAcceptSet.Has(int(ch)) {
				found = true
				if transitionPointer.StartFlag && !*started {
					*state = PatternDFAKill
				} else {
					*state = transitionPointer.AcceptNextState
				}
			} else {
				transitionPointer = transitionPointer.NextTransition
			}
		}
	}
	*started = (*started && dfaTablePointer.States[*state].PatternStart) ||
		(*state == PatternDFAFail) || (*state == PatternDFAKill)
	return found
}

// PatternRecognize performs pattern matching on a line
func PatternRecognize(
	frame *Frame,
	dfaTablePointer *DFATable,
	line *Line,
	startCol int,
	markFlag *bool,
	startPos *int,
	finishPos *int,
) bool {
	lineCounter := startCol
	*startPos = startCol
	*finishPos = startCol
	state := PatternDFAStart
	found := false
	fail := false
	started := true
	endOfLine := false
	leftFlag := false
	var positionalSet CharSet
	var ch byte

	for {
		for {
			patternGetInputElt(
				frame, line, &ch, &positionalSet, &lineCounter, line.Used, markFlag, &endOfLine,
			)
			if patternNextState(
				dfaTablePointer, ch, positionalSet, *markFlag, &state, &started,
			) {
				if state == PatternDFAKill {
					state = PatternDFAStart
				} else if state == PatternDFAFail {
					fail = true
					startCol++
					lineCounter = startCol + 1
					state = PatternDFAStart
				}
				if dfaTablePointer.States[state].LeftTransition {
					*startPos = lineCounter
				} else if dfaTablePointer.States[state].LeftContextCheck {
					if leftFlag {
						*startPos = lineCounter - 1
					} else {
						leftFlag = true
					}
				}
				if dfaTablePointer.States[state].RightTransition {
					*finishPos = lineCounter
				}
			}
			if dfaTablePointer.States[state].FinalAccept || endOfLine {
				break
			}
		}

		if !endOfLine {
			for {
				patternGetInputElt(
					frame, line, &ch, &positionalSet, &lineCounter, line.Used, markFlag, &endOfLine,
				)
				if patternNextState(
					dfaTablePointer, ch, positionalSet, *markFlag, &state, &started,
				) {
					if state == PatternDFAKill {
						found = true
					} else if state == PatternDFAFail {
						fail = true
						startCol++
						lineCounter = startCol + 1
						state = PatternDFAStart
					}
					if dfaTablePointer.States[state].RightTransition {
						*finishPos = lineCounter
					}
				}
				if found || fail || endOfLine {
					break
				}
			}
		}

		if found || endOfLine {
			break
		}
	}

	if !found { // must also be end of line push through the white space at end of line
		flag := dfaTablePointer.States[state].FinalAccept
		if patternNextState(dfaTablePointer, ' ', CharSet{}, false, &state, &started) {
			// note end of line positional will already have been processed
			if (state == PatternDFAKill) && flag {
				found = true
			}
			if dfaTablePointer.States[state].RightTransition {
				*finishPos = line.Used + 1
			}
			if dfaTablePointer.States[state].LeftTransition {
				*startPos = line.Used + 1
			}
			if dfaTablePointer.States[state].FinalAccept {
				// does not need to be pushed to the kill state
				// as there is no more input, so there is no
				// possibility of a fail being generated
				found = true
			}
		}
	}
	return found
}
