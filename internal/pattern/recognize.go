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
	pastEnd   bool
	gap       int // what nextGap last returned
}

// next moves on to the next element, and reports whether there is one. The last
// is the space past the end of the line, which a pattern can match one of.
func (in *patternInput) next() bool {
	if in.pastEnd {
		return false
	}
	if in.endOfLine {
		in.pastEnd = true
		in.column = in.length + 1
		in.ch = ' '
		in.markFlag = false
		return true
	}

	if in.length == 0 {
		in.ch = patternSpace // not 100% correct but OK
		in.set.Clear()
		in.set.Add(patternBegLine)
		in.set.Add(patternEndLine)
		in.markFlag = true
		in.endOfLine = true
		return true
	}

	if in.markFlag || in.column < in.nextGap() {
		in.markFlag = false
		in.ch = in.line.charAt(in.column)
		if in.column <= in.length {
			in.column++
		}
		return true
	}

	in.markFlag = true
	in.endOfLine = in.column > in.length
	in.set.Clear()
	if in.column == 1 {
		in.set.Add(patternBegLine)
	}
	if in.endOfLine {
		in.set.Add(patternEndLine)
	}
	if in.column == in.line.MarginLeft {
		in.set.Add(patternLeftMargin)
	}
	if in.column == in.line.MarginRight {
		in.set.Add(patternRightMargin)
	}
	if in.column == in.line.DotCol {
		in.set.Add(patternDotColumn)
	}
	for markNo, col := range in.line.MarkCols {
		if col != 0 && col == in.column {
			in.set.Add(markNo + patternMarksStart)
		}
	}
	return true
}

// nextGap returns the first column from in's on that has positionals. The end of
// the line always does.
func (in *patternInput) nextGap() int {
	if in.gap >= in.column {
		return in.gap
	}
	in.gap = in.length + 1
	for _, col := range [...]int{1, in.line.MarginLeft, in.line.MarginRight, in.line.DotCol} {
		in.gapAt(col)
	}
	for _, col := range in.line.MarkCols {
		in.gapAt(col)
	}
	return in.gap
}

func (in *patternInput) gapAt(col int) {
	if col >= in.column && col < in.gap {
		in.gap = col
	}
}

// skipTo moves on to the next column that has positionals or one of chars.
func (in *patternInput) skipTo(chars *charSet) {
	if in.markFlag {
		return
	}
	gap := in.nextGap()
	column := in.column
	for ; column < gap; column++ {
		ch := in.line.Text[column-1]
		// Has is too big to be inlined, and most characters are skipped here.
		if ch <= lowLimit && chars.low[ch/64]&(1<<(ch%64)) == 0 {
			continue
		}
		if chars.Has(int(ch)) {
			break
		}
	}
	in.column = column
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
	if !in.markFlag && in.ch <= lowLimit {
		a.state = table.States[a.state].after(in.ch)
		return a.state != patternDFAKill
	}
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

// after returns the state that ch, which is at most lowLimit, leads to from s.
func (s *dfaState) after(ch rune) int {
	if s.next == nil {
		s.next = new([lowLimit + 1]int16)
		for t := s.Transitions; t != nil; t = t.NextTransition {
			for elt := range s.next {
				if t.TransitionAcceptSet.Has(elt) {
					s.next[elt] = int16(t.AcceptNextState)
				}
			}
		}
	}
	return int(s.next[ch])
}

func (in *patternInput) accepted(set charSet) bool {
	if in.markFlag {
		return set.Intersects(in.set)
	}
	return set.Has(int(in.ch))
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

// skip moves in on to where a match could start, if the only attempt is one that
// starts here.
func (as *attempts) skip(starts *charSet, in *patternInput) {
	if as.going[0].start == in.column {
		in.skipTo(starts)
		as.going[0].start = in.column
	}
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

// Recognize looks for the first match of the pattern in line from startCol on,
// and reports whether there is one. Of the matches that start there, it takes the
// one with the shortest left context, and then the longest middle context.
// pastPositionals says that the positionals at startCol have already been
// matched, and an empty match found there, so only its character is left. The
// table keeps working space, so only one goroutine can use it at a time.
func Recognize(table *Table, line *Line, startCol int, pastPositionals bool) (Match, bool) {
	in := patternInput{
		line:     line,
		length:   len(line.Text),
		column:   startCol,
		markFlag: pastPositionals,
	}
	if table.contexts != nil {
		return table.contexts.recognize(&in, &table.starts)
	}

	as := &table.attempts
	as.start(len(table.States), startCol)
	for len(as.going) > 0 {
		as.skip(&table.starts, &in)
		if !in.next() {
			break
		}
		as.step(table, &in)
	}
	return as.best, as.found
}
