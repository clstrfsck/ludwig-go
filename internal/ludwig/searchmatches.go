package ludwig

import (
	"ludwig-go/internal/pattern"
	"ludwig-go/internal/text"
)

// searchMatch is the columns a match of a search covers: from start up to,
// but not including, finish, where G leaves Dot after a forward match. A
// plain target that ends in a space can match the space just past the end
// of the line, so finish can be past line.Used+1.
type searchMatch struct {
	start, finish int
}

// searchMatches returns the matches of frame's last G target on line, from
// column 1, in order and without overlapping, as G with each count from
// column 1 would find them. A pattern uses the table G compiled for it.
func searchMatches(frame *Frame, line *text.Line) []searchMatch {
	target := frame.GetTpar
	if target.Len == 0 || target.Str == nil {
		return nil
	}
	if target.Dlm == text.TpdSmart {
		return patternMatches(frame, line, frame.GetPatternPtr)
	}
	return plainMatches(line, target)
}

// plainMatches returns the matches of a target that is not a pattern on
// line, matched as eqsgetrepDumbGet matches it.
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
// line, matched as eqsgetrepPatternGet matches it. A pattern can match no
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
