package ludwig

// spanList is every span and frame in the session, kept as a doubly-linked
// list sorted by name. A frame appears here as a span whose Frame is set.
type spanList struct {
	first *Span
}

// firstSpan returns the first span, or nil if there are none.
func (l *spanList) firstSpan() *Span {
	return l.first
}

// all returns an iterator over the spans, in name order. The span's FLink
// is read before the body runs, so the body may destroy it.
func (l *spanList) all() func(func(*Span) bool) {
	return func(yield func(*Span) bool) {
		for span := l.first; span != nil; {
			next := span.FLink
			if !yield(span) {
				return
			}
			span = next
		}
	}
}

// frames returns an iterator over the spans that are frames.
func (l *spanList) frames() func(func(*Span) bool) {
	return func(yield func(*Span) bool) {
		for span := range l.all() {
			if span.Frame != nil && !yield(span) {
				return
			}
		}
	}
}

// locatePosition searches for spanName. It returns the span if found, otherwise the
// span that would follow it (nil at the end of the list), together with the
// span before that position (nil at the start), and whether it was found.
func (l *spanList) locatePosition(spanName string) (ptr, oldp *Span, found bool) {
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

// insert links span into the list between oldp and ptr, the positions
// Locate returned for its name.
func (l *spanList) insert(span, oldp, ptr *Span) {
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

// remove unlinks span from the list.
func (l *spanList) remove(span *Span) {
	if span.BLink != nil {
		span.BLink.FLink = span.FLink
	} else {
		l.first = span.FLink
	}
	if span.FLink != nil {
		span.FLink.BLink = span.BLink
	}
}

// clear empties the list.
func (l *spanList) clear() {
	l.first = nil
}

var spans spanList
