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

func (h searchHit) moveDot(frame *Frame, backwards bool) {
	col, _ := h.ends(backwards)
	frame.Dot = text.MarkCreate(h.line, col, frame.Dot)
}

func (h searchHit) moveEquals(frame *Frame, backwards bool) {
	_, col := h.ends(backwards)
	frame.Marks[text.MarkEquals] = text.MarkCreate(h.line, col, frame.Marks[text.MarkEquals])
}

// search looks through a frame for the matches of a target, one at a time. It
// moves nothing in the frame.
type search struct {
	frame     *Frame
	target    searchTarget
	from      text.Mark
	backwards bool
	line      *text.Line // where to look next, or nil at the end of the frame
	column    int        // the first column of line to look in

	// For a target that is not a pattern, length is how many columns of line
	// to look in. size is the target's length, less any trailing space, which
	// tailSpace says there is.
	exactcase bool
	length    int
	size      int
	tailSpace bool

	// For a pattern:
	searched pattern.Line
	// pastPositionals says that an empty match was found at column.
	pastPositionals bool
}

// newSearch returns a search of frame for target, starting at from.
func newSearch(frame *Frame, target searchTarget, from text.Mark, backwards bool) *search {
	s := &search{
		frame:     frame,
		target:    target,
		from:      from,
		backwards: backwards,
		line:      from.Line,
		column:    1,
	}
	if !backwards {
		s.column = from.Col
	}
	if target.Dlm == text.TpdSmart {
		s.column = min(s.column, s.line.Used+1)
		return s
	}

	// Expanding and folding change the target in place, so work on a copy.
	s.target.Str = text.NewStrCopy(target.Str, 1, target.Len, target.Len)
	s.target.Str.ExpandTabs()
	s.exactcase = eqsgetrepExactcase(&s.target.TPar)
	s.size = target.Len
	s.tailSpace = s.size > 1 && s.target.Str.Get(s.size) == ' '
	if s.tailSpace {
		s.size--
	}
	if backwards {
		s.length = min(from.Col-1, s.line.Used)
	} else {
		s.length = max(s.line.Used+1-s.column, 0)
	}
	return s
}

// searchAfter returns a search forwards for the matches of target after hit.
func searchAfter(frame *Frame, target searchTarget, hit searchHit) *search {
	s := newSearch(frame, target, text.Mark{Line: hit.line, Col: hit.finish}, false)
	s.pass(hit.searchMatch)
	return s
}

// next returns the next match, if there is one before stopped, which is asked
// between lines, says to give up.
func (s *search) next(stopped func() bool) (searchHit, bool) {
	for s.line != nil && !stopped() {
		if hit, found := s.look(); found {
			return hit, true
		}
	}
	return searchHit{}, false
}

// look looks for a match in what is left of the line, and moves on past what
// it finds, or to the next line.
func (s *search) look() (searchHit, bool) {
	if s.target.Dlm == text.TpdSmart {
		return s.lookForPattern()
	}
	return s.lookForPlain()
}

func (s *search) nextLine() {
	if s.backwards {
		s.line = s.line.Prev()
	} else {
		s.line = s.line.Next()
	}
	s.column = 1
	s.pastPositionals = false
	if s.line != nil {
		s.length = s.line.Used
	}
}

func (s *search) lookForPlain() (searchHit, bool) {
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

// lookForPattern takes the matches on a line from left to right even in a
// backward search.
func (s *search) lookForPattern() (searchHit, bool) {
	line := s.line
	setPatternLine(&s.searched, s.frame, line)
	s.searched.DotCol = s.target.dotCol
	match, found := pattern.Recognize(s.target.table, &s.searched, s.column, s.pastPositionals)
	if !found || s.backwards && line == s.from.Line && match.Finish >= s.from.Col {
		s.nextLine()
		return searchHit{}, false
	}
	hit := searchHit{line, searchMatch{match.Start, match.Finish}}
	s.pass(hit.searchMatch)
	return hit, true
}

// pass moves on from m, a match on the line.
func (s *search) pass(m searchMatch) {
	s.column = m.finish
	s.pastPositionals = m.start == m.finish
	if s.column > s.line.Used {
		s.nextLine()
	}
}

// get finds the last of count matches, asking the user about it if ask, and
// moves Dot and Equals to its ends. If the user refuses it, the next is tried.
func (s *search) get(count int, ask bool) bool {
	if count == 0 {
		return true
	}
	for range text.Abs(count) - 1 {
		if _, found := s.next(terminal.Interrupted); !found {
			return false
		}
	}
	for {
		hit, found := s.next(terminal.Interrupted)
		if !found {
			return false
		}
		hit.moveDot(s.frame, s.backwards)
		if !ask || accepted(Screen.verify(s.frame, thisOne)) {
			hit.moveEquals(s.frame, s.backwards)
			return true
		}
		s.frame.Dot = text.MarkCreate(s.from.Line, s.from.Col, s.frame.Dot)
		if ExitAbort {
			return false
		}
	}
}

func accepted(reply verifyResponse) bool {
	return reply == verifyReplyYes || reply == verifyReplyAlways
}
