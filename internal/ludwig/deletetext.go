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

// deleteWords deletes from the start of the word at Dot to where advance, given
// rept and count, then moves Dot. Given a count of 0, advance moves Dot to the
// start of its word. If the two are on different lines, what is left of them
// stays on two lines, and in the columns it was in.
func deleteWords(
	frame, oops *Frame, rept LeadParam, count int, advance func(rept LeadParam, count int) error,
) error {
	oldLine, oldCol := frame.Dot.Line, frame.Dot.Col
	if err := advance(LeadParamPInt, 0); err != nil {
		return err
	}
	start := text.MarkCreate(frame.Dot.Line, frame.Dot.Col, nil)
	defer text.MarkDestroy(start)
	if err := advance(rept, count); err != nil {
		frame.Dot = text.MarkCreate(oldLine, oldCol, frame.Dot)
		return err
	}
	endCol := frame.Dot.Col
	onOneLine := start.Line == frame.Dot.Line
	err := deleteBetween(frame, oops, start, frame.Dot)
	if onOneLine {
		return err
	}
	split, err := text.SplitLine(frame.Dot, endCol, nil)
	text.MarkDestroy(split)
	return err
}
