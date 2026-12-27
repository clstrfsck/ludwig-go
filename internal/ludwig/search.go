package ludwig

import (
	"ludwig-go/internal/pattern"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// searchHit is a match of a search: the columns of line it covers.
type searchHit struct {
	line *text.Line
	searchMatch
}

// ends returns the column that G leaves Dot at after finding the match, and
// the one it leaves Equals at.
func (h searchHit) ends(backwards bool) (dot, equals int) {
	if backwards {
		return h.start, h.finish
	}
	return h.finish, h.start
}

// search looks through a frame for the matches of a target, from Dot on, one
// at a time. It moves nothing in the frame.
type search struct {
	frame     *Frame
	backwards bool
	// stopped is asked between lines whether to give up.
	stopped func() bool
	line    *text.Line // where to look next, or nil at the end of the frame
	column  int        // the first column of line to look in

	// For a target that is not a pattern, length is how many columns of line
	// to look in. size is the target's length, less any trailing space, which
	// tailSpace says there is.
	target    text.TPar
	exactcase bool
	length    int
	size      int
	tailSpace bool

	// For a pattern:
	table    *pattern.Table
	searched pattern.Line
	markFlag bool
	dot      text.Mark
}

// newSearch returns a search of frame from Dot for target, or for the pattern
// compiled in table if target is one.
func newSearch(frame *Frame, target text.TPar, table *pattern.Table, backwards bool) *search {
	s := &search{
		frame:     frame,
		backwards: backwards,
		stopped:   terminal.Interrupted,
		line:      frame.Dot.Line,
		column:    1,
		dot:       *frame.Dot,
	}
	if !backwards {
		s.column = frame.Dot.Col
	}
	if target.Dlm == text.TpdSmart {
		s.table = table
		s.column = min(s.column, s.line.Used+1)
		return s
	}

	// Folding changes the target in place, so fold a copy.
	target.Str = text.NewStrCopy(target.Str, 1, target.Len, target.Len)
	s.exactcase = eqsgetrepExactcase(&target)
	s.target = target
	s.size = target.Len
	s.tailSpace = s.size > 1 && target.Str.Get(s.size) == ' '
	if s.tailSpace {
		s.size--
	}
	if backwards {
		s.length = min(frame.Dot.Col-1, s.line.Used)
	} else {
		s.length = max(s.line.Used+1-s.column, 0)
	}
	return s
}

// next returns the next match, if there is one and the search is not stopped.
func (s *search) next() (searchHit, bool) {
	for s.line != nil && !s.stopped() {
		var hit searchHit
		var found bool
		if s.table != nil {
			hit, found = s.nextPattern()
		} else {
			hit, found = s.nextPlain()
		}
		if found {
			return hit, true
		}
	}
	return searchHit{}, false
}

func (s *search) nextLine() {
	if s.backwards {
		s.line = s.line.Prev()
	} else {
		s.line = s.line.Next()
	}
	s.column = 1
	s.markFlag = false
	if s.line != nil {
		s.length = s.line.Used
	}
}

// nextPlain looks for a target that is not a pattern in what is left of the
// line, and moves on past what it finds, or to the next line.
func (s *search) nextPlain() (searchHit, bool) {
	line := s.line
	offset, found := 0, false
	if s.length > 0 {
		offset, found = text.SearchStr(s.target.Str, 1, s.size, &line.Str, s.column, s.length, s.exactcase, s.backwards)
	}
	if !found {
		s.nextLine()
		return searchHit{}, false
	}
	start := s.column + offset
	matched := !s.tailSpace || spaceAt(line, start+s.size)
	switch {
	case s.backwards && matched:
		s.length = start - 1
	case s.backwards:
		s.length = start + s.size - 2
	case matched:
		s.column = start + s.target.Len
		s.length = max(line.Used+1-s.column, 0)
	default:
		s.column = start + 1
		s.length = max(line.Used+1-s.column, 0)
	}
	return searchHit{line, searchMatch{start, start + s.target.Len}}, matched
}

// nextPattern is nextPlain for a pattern. A backward search still takes the
// matches on a line from left to right.
func (s *search) nextPattern() (searchHit, bool) {
	line := s.line
	setPatternLine(&s.searched, s.frame, line)
	match, found := pattern.Recognize(s.table, &s.searched, s.column, &s.markFlag)
	if !found || s.backwards && line == s.dot.Line && match.Finish >= s.dot.Col {
		s.nextLine()
		return searchHit{}, false
	}
	s.column = match.Finish
	if match.Finish == match.Start {
		s.markFlag = true
	}
	if s.column > line.Used {
		s.nextLine()
	}
	return searchHit{line, searchMatch{match.Start, match.Finish}}, true
}

// get finds the last of count matches, asking the user about it if ask, and
// moves Dot and Equals to its ends. If the user refuses it, the next is tried.
func (s *search) get(count int, ask bool) bool {
	if count == 0 {
		return true
	}
	frame := s.frame
	for count = text.Abs(count); ; count-- {
		hit, found := s.next()
		if !found {
			return false
		}
		if count > 1 {
			continue
		}
		dotCol, equalsCol := hit.ends(s.backwards)
		frame.Dot = text.MarkCreate(hit.line, dotCol, frame.Dot)
		if ask {
			switch Screen.verify(frame, thisOne) {
			case verifyReplyAlways, verifyReplyYes:
				// accepted
			case verifyReplyQuit, verifyReplyNo:
				frame.Dot = text.MarkCreate(s.dot.Line, s.dot.Col, frame.Dot)
				if ExitAbort {
					return false
				}
				count = 2
				continue
			}
		}
		frame.Marks[text.MarkEquals] = text.MarkCreate(hit.line, equalsCol, frame.Marks[text.MarkEquals])
		return true
	}
}
