package ludwig

// SpanList is every span and frame in the session, kept as a doubly-linked
// list sorted by name. A frame appears here as a span whose Frame is set.
type SpanList struct {
	first *SpanObject
}

// First returns the first span, or nil if there are none.
func (l *SpanList) First() *SpanObject {
	return l.first
}

// All returns an iterator over the spans, in name order. The span's FLink
// is read before the body runs, so the body may destroy it.
func (l *SpanList) All() func(func(*SpanObject) bool) {
	return func(yield func(*SpanObject) bool) {
		for span := l.first; span != nil; {
			next := span.FLink
			if !yield(span) {
				return
			}
			span = next
		}
	}
}

// Frames returns an iterator over the spans that are frames.
func (l *SpanList) Frames() func(func(*SpanObject) bool) {
	return func(yield func(*SpanObject) bool) {
		for span := range l.All() {
			if span.Frame != nil && !yield(span) {
				return
			}
		}
	}
}

// Locate searches for spanName. It returns the span if found, otherwise the
// span that would follow it (nil at the end of the list), together with the
// span before that position (nil at the start), and whether it was found.
func (l *SpanList) Locate(spanName string) (ptr, oldp *SpanObject, found bool) {
	ptr = l.first
	for ptr != nil && ptr.Name < spanName {
		oldp = ptr
		ptr = ptr.FLink
	}
	if ptr == nil || ptr.Name != spanName {
		return ptr, oldp, false
	}
	return ptr, oldp, true
}

// Insert links span into the list between oldp and ptr, the positions
// Locate returned for its name.
func (l *SpanList) Insert(span, oldp, ptr *SpanObject) {
	span.BLink = oldp
	span.FLink = ptr
	if oldp == nil {
		l.first = span
	} else {
		oldp.FLink = span
	}
	if ptr != nil {
		ptr.BLink = span
	}
}

// Remove unlinks span from the list.
func (l *SpanList) Remove(span *SpanObject) {
	if span.BLink != nil {
		span.BLink.FLink = span.FLink
	} else {
		l.first = span.FLink
	}
	if span.FLink != nil {
		span.FLink.BLink = span.BLink
	}
}

// Clear empties the list.
func (l *SpanList) Clear() {
	l.first = nil
}
