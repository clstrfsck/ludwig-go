// The pattern matcher for EQS, GET and REPLACE.

package pattern

import "ludwig-go/internal/text"

// Line is what the pattern matcher sees of a line: its text, and the
// columns of the positionals that patterns can test for.
type Line struct {
	Text        []rune // the used part of the line; column 1 is Text[0]
	MarginLeft  int
	MarginRight int
	DotCol      int
	// MarkCols holds, for each mark number with a mark on this line, the
	// mark's column, or 0 where that mark is elsewhere or unset.
	MarkCols [text.MaxMarkNumber + 1]int
}

// charAt returns the character at a 1-based column, a space past the end.
func (l *Line) charAt(col int) rune {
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
	line      *Line
	length    int
	column    int
	ch        rune
	set       charSet
	markFlag  bool
	endOfLine bool
}

func (in *patternInput) next() {
	in.set.Clear()

	if in.length == 0 {
		in.ch = patternSpace // not 100% correct but OK
		in.set.Add(patternBegLine)
		in.set.Add(patternEndLine)
		in.markFlag = true
		in.endOfLine = true
		return
	}

	markFound := false
	if !in.markFlag {
		if in.column == 1 {
			in.set.Add(patternBegLine)
			markFound = true
		}
		if in.column > in.length {
			in.set.Add(patternEndLine)
			in.endOfLine = true
			markFound = true
		}
		if in.column == in.line.MarginLeft {
			in.set.Add(patternLeftMargin)
			markFound = true
		}
		if in.column == in.line.MarginRight {
			in.set.Add(patternRightMargin)
			markFound = true
		}
		if in.column == in.line.DotCol {
			in.set.Add(patternDotColumn)
			markFound = true
		}
		for markNo, col := range in.line.MarkCols {
			if col != 0 && col == in.column {
				in.set.Add(markNo + patternMarksStart)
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

// Match is the span a pattern matched: Start and Finish are the
// columns either side of the middle context, where Dot and Equals go.
type Match struct {
	Start  int
	Finish int
}

// attempt is a match being tried from one column. The attempts for all columns
// go through the line together, so that it is read only once.
type attempt struct {
	state int
	start int
}

// step moves a on by the element that in is at, and reports whether it can still
// match. Positionals that the pattern does not test for are passed over.
func (a *attempt) step(table *Table, in *patternInput) bool {
	for t := table.States[a.state].Transitions; t != nil; t = t.NextTransition {
		if in.accepted(t.TransitionAcceptSet) {
			if t.AcceptNextState == patternDFAKill {
				break
			}
			a.state = t.AcceptNextState
			return true
		}
	}
	return in.markFlag
}

func (in *patternInput) accepted(set charSet) bool {
	if in.markFlag {
		return set.Intersects(in.set)
	}
	return set.Has(int(in.ch))
}

// pushSpace moves on to the space past the end of the line, which a pattern can
// match one of.
func (in *patternInput) pushSpace() {
	in.column = in.length + 1
	in.ch = ' '
	in.markFlag = false
}

// attempts holds the attempts still going, those from earlier columns first. No
// two are in the same state, as they would go on to match the same text. A table
// keeps its attempts from line to line, so that searching does not allocate for
// each.
type attempts struct {
	going []attempt
	// lastSeen holds, for each state, the last step that left an attempt in it.
	lastSeen []int
	steps    int

	found bool
	best  Match
}

func (as *attempts) start(states, column int) {
	if as.lastSeen == nil {
		as.lastSeen = make([]int, states)
	}
	as.going = append(as.going[:0], attempt{patternDFAStart, column})
	as.best, as.found = Match{}, false
}

// step moves every attempt on by the element that in is at, and starts one from
// the next column if that was a character. An attempt that has matched is better
// than those from later columns, so they are dropped, but it goes on as it may
// match more, and so do those from earlier columns.
func (as *attempts) step(table *Table, in *patternInput) {
	going := as.going
	as.going = as.going[:0]
	as.steps++
	for _, a := range going {
		if a.step(table, in) && as.keep(table, a, in.column) {
			return
		}
	}
	if !as.found && !in.markFlag {
		as.keep(table, attempt{patternDFAStart, in.column}, in.column)
	}
}

// keep adds a to those going, unless one from an earlier column is in the same
// state, and reports whether it has matched.
func (as *attempts) keep(table *Table, a attempt, column int) bool {
	if as.lastSeen[a.state] == as.steps {
		return false
	}
	as.lastSeen[a.state] = as.steps
	as.going = append(as.going, a)
	if !table.States[a.state].FinalAccept {
		return false
	}
	as.best, as.found = Match{a.start, column}, true
	return true
}

// startSettled reports whether the match that has been found starts before any
// other that could be.
func (as *attempts) startSettled() bool {
	return as.found && (len(as.going) == 0 || as.going[0].start == as.best.Start)
}

// Recognize looks for the first match of the pattern in line from startCol on,
// and reports whether there is one. Of the matches that start there, it takes the
// one with the shortest left context, and then the longest middle context.
// pastPositionals says that the positionals at startCol have already been
// matched, and an empty match found there, so only its character is left.
func Recognize(table *Table, line *Line, startCol int, pastPositionals bool) (Match, bool) {
	in := patternInput{
		line:     line,
		length:   len(line.Text),
		column:   startCol,
		markFlag: pastPositionals,
	}
	afterStart := in
	as := &table.attempts
	as.start(len(table.States), startCol)
	hasContexts := table.contexts != nil
	for len(as.going) > 0 && !in.endOfLine && !(hasContexts && as.startSettled()) {
		in.next()
		as.step(table, &in)
	}
	if in.endOfLine {
		in.pushSpace()
		as.step(table, &in)
	}
	if !as.found || !hasContexts {
		return as.best, as.found
	}

	if !pastPositionals {
		in = patternInput{line: line, length: len(line.Text), column: as.best.Start}
		return table.contexts.middle(&in, 0)
	}
	if match, found := table.contexts.middle(&afterStart, startCol); found {
		return match, true
	}
	return Recognize(table, line, startCol+1, false)
}
