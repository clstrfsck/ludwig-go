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
// on a line of its own, in the column it was in.
func deleteWords(
	frame, oops *Frame, rept LeadParam, count int, advance func(rept LeadParam, count int) error,
) error {
	start, err := advanceFromStart(frame, rept, count, advance)
	if err != nil {
		return err
	}
	defer text.MarkDestroy(start)
	endCol := frame.Dot.Col
	onOneLine := start.Line == frame.Dot.Line
	err = deleteBetween(frame, oops, start, frame.Dot)
	if onOneLine {
		return err
	}
	split, err := text.SplitLine(frame.Dot, endCol, nil)
	text.MarkDestroy(split)
	return err
}
