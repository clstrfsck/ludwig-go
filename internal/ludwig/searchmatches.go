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
// the table it is compiled in.
type searchTarget struct {
	text.TPar
	table *pattern.Table
}

// lastTarget returns the target of frame's last G.
func lastTarget(frame *Frame) searchTarget {
	return searchTarget{frame.GetTpar, frame.GetPatternPtr}
}

// matchesOn returns the target's matches on line, which is in frame, from
// column 1, in order and without overlapping, as G with each count from
// column 1 would find them.
func (t searchTarget) matchesOn(frame *Frame, line *text.Line) []searchMatch {
	if t.Len == 0 || t.Str == nil {
		return nil
	}
	if t.Dlm == text.TpdSmart {
		return patternMatches(frame, line, t.table)
	}
	return plainMatches(line, t.TPar)
}

// plainMatches returns the matches of a target that is not a pattern on
// line, matched as search matches it.
func plainMatches(line *text.Line, target text.TPar) []searchMatch {
	// eqsgetrepExactcase folds the target in place, so fold a copy and
	// leave the frame's target as G stored it.
	target.Str = target.Str.Clone()
	exactcase := eqsgetrepExactcase(&target)
	n := target.Len
	tailSpace := n > 1 && target.Str.Get(n) == ' '
	if tailSpace {
		n--
	}
	var matches []searchMatch
	col := 1
	for col <= line.Used {
		offset, found := text.SearchStr(target.Str, 1, n, &line.Str, col, line.Used+1-col, exactcase, false)
		if !found {
			break
		}
		start := col + offset
		if tailSpace && !spaceAt(line, start+n) {
			col = start + 1
			continue
		}
		matches = append(matches, searchMatch{start, start + target.Len})
		col = start + target.Len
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

// patternMatches returns the matches of the pattern compiled in table on
// line, matched as search matches it. A pattern can match no
// text at all, which leaves nothing to show, so such matches are left out.
func patternMatches(frame *Frame, line *text.Line, table *pattern.Table) []searchMatch {
	if table == nil {
		return nil
	}
	var searched pattern.Line
	setPatternLine(&searched, frame, line)
	var matches []searchMatch
	col, markFlag := 1, false
	for {
		wasMarkFlag := markFlag
		match, found := pattern.Recognize(table, &searched, col, &markFlag)
		if !found {
			break
		}
		if match.Finish > match.Start {
			matches = append(matches, searchMatch{match.Start, match.Finish})
		}
		if match.Finish == col && wasMarkFlag {
			// Nothing moved on since the last match, so the scan would
			// repeat it for ever.
			break
		}
		col = match.Finish
		if col == match.Start {
			markFlag = true
		}
		if col > line.Used {
			break
		}
	}
	return matches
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
		ss.drawMarked(line, m.start, m.finish-1, false)
	}
	if current := ss.searchCurrent; current.line == line {
		ss.drawMarked(line, current.start, current.finish-1, true)
	}
}
