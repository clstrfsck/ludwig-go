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

// deleteFromStart moves Dot to the start of the word or paragraph it is in, by
// calling advance with a count of 0, and then as advance does for rept and count.
// It then calls del to delete the text between that start and Dot. If that fails
// with the text unchanged, Dot is where it was.
func deleteFromStart(
	frame *Frame, rept LeadParam, count int, advance func(rept LeadParam, count int) error,
	del func(start *text.Mark) error,
) (err error) {
	oldLine, oldCol, edits := frame.Dot.Line, frame.Dot.Col, frame.Edits()
	defer func() {
		if err != nil && frame.Edits() == edits {
			frame.Dot = text.MarkCreate(oldLine, oldCol, frame.Dot)
		}
	}()
	if err := advance(LeadParamPInt, 0); err != nil {
		return err
	}
	start := text.MarkCreate(frame.Dot.Line, frame.Dot.Col, nil)
	defer text.MarkDestroy(start)
	if err := advance(rept, count); err != nil {
		return err
	}
	return del(start)
}

// deleteWords deletes the words that advance moves Dot over, as deleteFromStart
// calls it. If they start and end on different lines, the text after them stays
// on a line of its own, in the column that Dot was moved to.
func deleteWords(
	frame, oops *Frame, rept LeadParam, count int, advance func(rept LeadParam, count int) error,
) error {
	return deleteFromStart(frame, rept, count, advance, func(start *text.Mark) error {
		first, last := inOrder(start, frame.Dot)
		switch {
		case first.Line == last.Line:
			return deleteBetween(frame, oops, first, last)
		case last.Line.Next() == nil:
			return deleteWordsToEnd(frame, oops, first, last)
		default:
			return deleteWordsOverLines(frame, oops, first, last, frame.Dot.Col)
		}
	})
}

// deleteWordsToEnd deletes the text from first, on an earlier line, to last, on the
// null line. An empty line stays after any text that is left before first on its
// line.
func deleteWordsToEnd(frame, oops *Frame, first, last *text.Mark) error {
	err := deleteBetween(frame, oops, first, last)
	if last.Line.Next() != nil {
		// This cannot fail, as there is no text after last to fit on a line.
		end, _ := text.SplitLine(last, 1, nil)
		text.MarkDestroy(end)
	}
	return err
}

// deleteWordsOverLines deletes the text from first to last, which are on different
// lines, and moves the text after last to column col of its line.
//
// It puts the text after last on a new line before it deletes, as the deletion
// joins what is left of the two lines, which may not fit on one. An interrupt
// would stop the deletion but not the split, so it is looked for before both.
func deleteWordsOverLines(frame, oops *Frame, first, last *text.Mark, col int) error {
	if text.Interrupted() {
		return text.ErrQuiet
	}
	end, err := text.SplitLine(last, col, nil)
	if err != nil {
		return err
	}
	defer text.MarkDestroy(end)
	err = deleteBetween(frame, oops, first, end)
	if first.Line == end.Line {
		text.MarksSqueeze(first.Line, first.Col, last.Line, last.Col)
	}
	return err
}
