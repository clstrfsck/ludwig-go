package ludwig

import (
	"ludwig-go/internal/pattern"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// searchMatch is the columns a match of a search covers: from start up to,
// but not including, finish, where G leaves Dot after a forward match. A
// plain target that ends in a space can match the space just past the end
// of the line, so finish can be past line.Used+1.
type searchMatch struct {
	start, finish int
}

// searchTarget is what a search looks for: a target, and if that is a pattern,
// the table it is compiled in and the column it is to take Dot to be in.
type searchTarget struct {
	text.TPar
	table  *pattern.Table
	dotCol int
}

// matchesOn returns the target's matches on line, which is in frame, from
// column 1, in order and without overlapping, as G with each count from
// column 1 would find them. A pattern can match no text at all.
func (t searchTarget) matchesOn(frame *Frame, line *text.Line) []searchMatch {
	if t.Len == 0 || t.Str == nil || t.Dlm == text.TpdSmart && t.table == nil {
		return nil
	}
	var matches []searchMatch
	s := newSearch(frame, t, text.Mark{Line: line, Col: 1}, false)
	for s.line == line {
		if hit, found := s.look(); found {
			matches = append(matches, hit.searchMatch)
		}
	}
	return matches
}

// spaceAt reports whether a target's trailing space matches column col of
// line: a space, or the end of the line unless the line is full.
func spaceAt(line *text.Line, col int) bool {
	switch {
	case col <= line.Used:
		return line.Str.Get(col) == ' '
	case col == line.Used+1:
		return line.Used+1 != text.MaxStrLenP
	}
	return false
}

// searchStarting shows target, which G or R is looking for in frame, so that
// a "This one?" prompt shows the other matches too, if frame shows matches
// with option G and the editor is in screen mode.
func (ss *ScreenState) searchStarting(frame *Frame, target searchTarget) {
	if terminal.LudwigMode == terminal.LudwigScreen && frame.Options.Has(text.OptSearchMatches) {
		ss.showSearch(frame, target)
	}
}

// keepsSearchShown reports whether command leaves the matches of a shown G
// target on the screen: another G, which shows its own, and the commands
// that only move the window or follow the mouse, so that the other matches
// can be looked over and gone to.
func keepsSearchShown(command Commands) bool {
	switch command {
	case CmdGet, CmdMouse,
		CmdWindowForward, CmdWindowBackward, CmdWindowLeft, CmdWindowRight,
		CmdWindowScroll, CmdWindowTop, CmdWindowEnd, CmdWindowNew,
		CmdWindowMiddle, CmdWindowSetHeight, CmdWindowUpdate:
		return true
	}
	return false
}

// showSearch shows target wherever it matches in frame on the screen, and on
// each line drawn until hideSearch, in place of any target shown before. Only
// the lines drawn are searched, so showing the matches never costs more than
// drawing them.
func (ss *ScreenState) showSearch(frame *Frame, target searchTarget) {
	ss.setSearch(frame, target, searchHit{})
}

// hideSearch stops showing the matches of a target.
func (ss *ScreenState) hideSearch() {
	ss.setSearch(nil, searchTarget{}, searchHit{})
}

// setSearch makes frame, or none if it is nil, the frame target is shown in,
// with the match current standing out from the others if its line is not nil,
// and draws the screen's lines again if that changes what they show. Nothing
// edits the text while matches are shown, since any command but G and the
// window commands hides them first, so the screen's lines are all that can
// show them.
func (ss *ScreenState) setSearch(frame *Frame, target searchTarget, current searchHit) {
	old := ss.searchFrame
	if old == nil && frame == nil {
		return
	}
	ss.searchFrame, ss.searchTarget, ss.searchCurrent = frame, target, current
	if ss.Frame == nil || ss.TopLine == nil || (old != ss.Frame && frame != ss.Frame) {
		return
	}
	for line := range text.LinesBetween(ss.TopLine, ss.BotLine) {
		if ss.isShown(line) {
			ss.drawLine(line)
		}
	}
}

// drawSearchMatches draws the matches of the shown target on line over
// their places, which drawLine has just drawn, where they are in view.
func (ss *ScreenState) drawSearchMatches(line *text.Line) {
	if ss.searchFrame == nil || ss.searchFrame != ss.Frame {
		return
	}
	for _, m := range ss.searchTarget.matchesOn(ss.Frame, line) {
		if m.start < m.finish {
			ss.drawMarked(line, m.start, m.finish-1, false)
		}
	}
	if current := ss.searchCurrent; current.line == line {
		ss.drawMarked(line, current.start, current.finish-1, true)
	}
}
