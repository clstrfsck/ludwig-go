// What the commands that delete text between two places share.

package ludwig

import "ludwig-go/internal/text"

// moveToOops moves the text from first to last to the end of frame oops, and
// leaves the Equals mark and Dot there at its start and end.
func moveToOops(oops *Frame, first, last *text.Mark) error {
	oops.Span.MarkTwo = text.MarkCreate(oops.LastLine(), 1, oops.Span.MarkTwo)
	var err error
	oops.Marks[text.MarkEquals], oops.Dot, err = text.Move(
		false, 1, first, last, oops.Span.MarkTwo, oops.Marks[text.MarkEquals], oops.Dot,
	)
	return err
}

// deleteBetween deletes the text between a and b, which are in frame and in
// either order. It goes to frame oops, unless that is frame, where it is gone.
func deleteBetween(frame, oops *Frame, a, b *text.Mark) error {
	first, last := inOrder(a, b)
	if frame != oops {
		return moveToOops(oops, first, last)
	}
	defer frame.ModifiedAtDotSince(frame.Edits())
	if !text.Remove(first, last) {
		return text.ErrQuiet
	}
	return nil
}

// advanceFromStart moves Dot to the start of the word or paragraph it is in, by
// calling advance with a count of 0, and then as advance does for rept and count.
// It returns a mark at that start, for the caller to destroy. If it fails, there
// is no mark and Dot is where it was.
func advanceFromStart(
	frame *Frame, rept LeadParam, count int, advance func(rept LeadParam, count int) error,
) (start *text.Mark, err error) {
	oldLine, oldCol := frame.Dot.Line, frame.Dot.Col
	if err := advance(LeadParamPInt, 0); err != nil {
		return nil, err
	}
	startLine, startCol := frame.Dot.Line, frame.Dot.Col
	if err := advance(rept, count); err != nil {
		frame.Dot = text.MarkCreate(oldLine, oldCol, frame.Dot)
		return nil, err
	}
	return text.MarkCreate(startLine, startCol, nil), nil
}

// deleteWords deletes the words that advance moves Dot over, as advanceFromStart
// calls it. If they start and end on different lines, the text after them stays
// on a line of its own, in the column that Dot was moved to. If that fails with
// nothing deleted, Dot is where it was.
func deleteWords(
	frame, oops *Frame, rept LeadParam, count int, advance func(rept LeadParam, count int) error,
) error {
	was := text.MarkCreate(frame.Dot.Line, frame.Dot.Col, nil)
	defer text.MarkDestroy(was)
	start, err := advanceFromStart(frame, rept, count, advance)
	if err != nil {
		return err
	}
	defer text.MarkDestroy(start)
	first, last := inOrder(start, frame.Dot)
	if first.Line == last.Line {
		return deleteBetween(frame, oops, first, last)
	}
	var deleted bool
	if last.Line.Next() == nil {
		deleted, err = deleteWordsToEnd(frame, oops, first, last)
	} else {
		deleted, err = deleteWordsOverLines(frame, oops, first, last, frame.Dot.Col)
	}
	if !deleted {
		frame.Dot = text.MarkCreate(was.Line, was.Col, frame.Dot)
	}
	return err
}

// deleteWordsToEnd deletes the text from first, on an earlier line, to last, on the
// null line, and reports whether it did, as deleteWordsOverLines does. An empty
// line stays after any text that is left before first on its line.
func deleteWordsToEnd(frame, oops *Frame, first, last *text.Mark) (deleted bool, err error) {
	err = deleteBetween(frame, oops, first, last)
	if first.Line != last.Line {
		return false, err
	}
	if last.Line.Next() == nil {
		return true, err
	}
	end, splitErr := text.SplitLine(last, 1, nil)
	text.MarkDestroy(end)
	if err == nil {
		err = splitErr
	}
	return true, err
}

// deleteWordsOverLines deletes the text from first to last, which are on different
// lines, and moves the text after last to column col of its line. It reports
// whether it deleted the text, as it can have done so and then been interrupted.
//
// It puts the text after last on a new line before it deletes, as the deletion
// joins what is left of the two lines, which may not fit on one.
func deleteWordsOverLines(frame, oops *Frame, first, last *text.Mark, col int) (deleted bool, err error) {
	keepModified := frame.KeepModified()
	lineBreak := last.Line.Break()
	end, err := text.SplitLine(last, col, nil)
	if err != nil {
		return false, err
	}
	defer text.MarkDestroy(end)
	err = deleteBetween(frame, oops, first, end)
	if first.Line != end.Line {
		text.Remove(end, last)
		last.Line.SetBreak(lineBreak)
		keepModified()
		return false, err
	}
	text.MarksSqueeze(first.Line, first.Col, last.Line, last.Col)
	return true, err
}
