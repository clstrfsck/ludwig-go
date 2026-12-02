// Creation/destruction, manipulation of spans.

package ludwig

import "ludwig-go/internal/text"

// MsgFrameOfThatNameExists is shown when EK is asked to create a frame whose
// name is already taken.
const MsgFrameOfThatNameExists text.Error = "Frame of that Name Already Exists."

// locate is Locate, but if the span found is a frame it also resets the
// frame's two marks to cover the whole frame.
func (l *spanList) locate(spanName string) (ptr, oldp *Span, found bool) {
	ptr, oldp, found = l.locatePosition(spanName)
	if !found {
		return ptr, oldp, false
	}
	if ptr.Frame != nil {
		ptr.MarkOne = text.MarkCreate(ptr.Frame.FirstGroup.FirstLine, 1, ptr.MarkOne)
		ptr.MarkTwo = text.MarkCreate(ptr.Frame.LastGroup.LastLine, 1, ptr.MarkTwo)
	}
	return ptr, oldp, true
}

// find returns the span of the given name and true, or nil and false if
// there is none. If it is a frame, the frame's two marks are reset.
func (l *spanList) find(spanName string) (*Span, bool) {
	ptr, _, found := l.locate(spanName)
	if !found {
		return nil, false
	}
	return ptr, true
}

// create makes a span of the given name over the given range of lines,
// redefining it if it already exists. It fails if a frame of that name exists.
func (l *spanList) create(c *compiler, spanName string, firstMark *text.Mark, lastMark *text.Mark) error {
	var ptr *Span
	var mrk1 *text.Mark
	var mrk2 *text.Mark

	p, oldp, found := l.locate(spanName)
	if found {
		if p.Frame != nil {
			return MsgFrameOfThatNameExists
		}
		ptr = p
		ptr.Code = c.discard(ptr.Code)
		mrk1 = ptr.MarkOne
		mrk2 = ptr.MarkTwo
	} else {
		mrk1 = nil
		mrk2 = nil
		ptr = &Span{Name: spanName}
		l.insert(ptr, oldp, p)
	}

	mrk1 = text.MarkCreate(firstMark.Line, firstMark.Col, mrk1)
	mrk2 = text.MarkCreate(lastMark.Line, lastMark.Col, mrk2)

	lineNrFirst := mrk1.Line.Number()
	lineNrLast := mrk2.Line.Number()
	ptr.Frame = nil
	if (lineNrFirst < lineNrLast) ||
		((lineNrFirst == lineNrLast) && (mrk1.Col < mrk2.Col)) {
		// Marks are in the right order
		ptr.MarkOne = mrk1
		ptr.MarkTwo = mrk2
	} else {
		// Marks are in reverse order
		ptr.MarkOne = mrk2
		ptr.MarkTwo = mrk1
	}
	return nil
}

// destroy removes span from the list. It fails if span is a frame.
func (l *spanList) destroy(c *compiler, span *Span) error {
	if span.Frame != nil {
		return MsgCantKillFrame
	}
	span.Code = c.discard(span.Code)
	l.remove(span)
	span.MarkOne = text.MarkDestroy(span.MarkOne)
	span.MarkTwo = text.MarkDestroy(span.MarkTwo)
	return nil
}
