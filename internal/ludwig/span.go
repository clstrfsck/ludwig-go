/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         SPAN
//
// Description:  Creation/destruction, manipulation of spans.

package ludwig

// spanLocate is Spans.Locate, but if the span found is a frame it also resets
// the frame's two marks to cover the whole frame.
func spanLocate(spanName string) (ptr, oldp *SpanObject, found bool) {
	ptr, oldp, found = Spans.Locate(spanName)
	if !found {
		return ptr, oldp, false
	}
	if ptr.Frame != nil {
		ptr.MarkOne = MarkCreate(ptr.Frame.FirstGroup.FirstLine, 1, ptr.MarkOne)
		ptr.MarkTwo = MarkCreate(ptr.Frame.LastGroup.LastLine, 1, ptr.MarkTwo)
	}
	return ptr, oldp, true
}

// SpanFind finds a span of the specified name, and returns it and true if
// found, or nil and false if not.
// If the span is a frame then reset the frame's two marks.
func SpanFind(spanName string) (*SpanObject, bool) {
	ptr, _, found := spanLocate(spanName)
	if !found {
		return nil, false
	}
	return ptr, true
}

// SpanCreate creates a span of the specified name over the specified range of lines.
// Checks first that a span of this name doesn't already exist. If it does, it re-defines it.
// Fails if span already exists and is a frame.
func SpanCreate(c *Compiler, spanName string, firstMark *MarkObject, lastMark *MarkObject) bool {
	var ptr *SpanObject
	var mrk1 *MarkObject
	var mrk2 *MarkObject

	p, oldp, found := spanLocate(spanName)
	if found {
		if p.Frame != nil {
			Screen.Message(MsgFrameOfThatNameExists)
			return false
		}
		ptr = p
		ptr.Code = c.Discard(ptr.Code)
		mrk1 = ptr.MarkOne
		mrk2 = ptr.MarkTwo
	} else {
		mrk1 = nil
		mrk2 = nil
		ptr = &SpanObject{Name: spanName}
		Spans.Insert(ptr, oldp, p)
	}

	mrk1 = MarkCreate(firstMark.Line, firstMark.Col, mrk1)
	mrk2 = MarkCreate(lastMark.Line, lastMark.Col, mrk2)

	lineNrFirst := LineToNumber(mrk1.Line)
	lineNrLast := LineToNumber(mrk2.Line)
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
	return true
}

// SpanDestroy destroys the specified span.
// Fails if span is a frame or if span is not destroyed.
func SpanDestroy(c *Compiler, span *SpanObject) bool {
	if span.Frame != nil {
		Screen.Message(MsgCantKillFrame)
		return false
	}
	span.Code = c.Discard(span.Code)
	Spans.Remove(span)
	span.MarkOne = MarkDestroy(span.MarkOne)
	span.MarkTwo = MarkDestroy(span.MarkTwo)
	return true
}

// SpanIndex displays the list of spans. This is the \SI command.
func SpanIndex() bool {
	Screen.Unload()
	ScreenHome(true)
	p := Spans.First()
	haveSpan := false
	ScreenWriteln()
	ScreenWriteStr(0, "Spans")
	ScreenWriteln()
	ScreenWriteStr(0, "=====")
	ScreenWriteln()
	lineCount := 3
	for p != nil {
		if p.Frame == nil {
			haveSpan = true
			if lineCount > TerminalInfo.Height-2 {
				Screen.Pause()
				ScreenHome(true)
				ScreenWriteln()
				ScreenWriteStr(0, "Spans")
				ScreenWriteln()
				ScreenWriteStr(0, "=====")
				ScreenWriteln()
				lineCount = 3
			}
			ScreenWriteNameStr(0, p.Name, NameLen)
			ScreenWriteStr(0, " : ")
			continu := p.MarkOne.Line != p.MarkTwo.Line
			var spanStart string
			if p.MarkOne.Col <= p.MarkOne.Line.Used {
				if !continu {
					continu = p.MarkTwo.Col-p.MarkOne.Col > NameLen
					toCopy := min(p.MarkTwo.Col-p.MarkOne.Col, NameLen)
					spanStart = p.MarkOne.Line.Str.Slice(p.MarkOne.Col, p.MarkOne.Col+toCopy)
				} else {
					toCopy := min(p.MarkOne.Line.Used+1-p.MarkOne.Col, NameLen)
					spanStart = p.MarkOne.Line.Str.Slice(p.MarkOne.Col, p.MarkOne.Col+toCopy)
				}
			}
			ScreenWriteNameStr(0, spanStart, NameLen)
			if continu {
				ScreenWriteStr(1, "...")
			}
			ScreenWriteln()
			lineCount++
		}
		p = p.FLink
	}
	if !haveSpan {
		ScreenWriteStr(10, "<none>")
		ScreenWriteln()
		lineCount++
	}
	firstTime := true
	oldCount := lineCount
	p = Spans.First()
	lineCount = TerminalInfo.Height
	for p != nil {
		if p.Frame != nil {
			if lineCount > TerminalInfo.Height-2 {
				if !firstTime {
					Screen.Pause()
					ScreenHome(true)
				}
				ScreenWriteln()
				ScreenWriteStr(0, "Frames")
				ScreenWriteln()
				ScreenWriteStr(0, "======")
				ScreenWriteln()
				if firstTime {
					lineCount = oldCount + 3
					firstTime = false
				} else {
					lineCount = 3
				}
			}
			ScreenWriteNameStr(0, p.Name, NameLen)
			ScreenWriteln()
			lineCount++
			if p.Frame.InputFile != 0 {
				ScreenWriteStr(0, "  Input:  ")
				ScreenWriteFileNameStr(0, FileName(FileSlots.Files[p.Frame.InputFile], 70))
				ScreenWriteln()
				lineCount++
			}
			if p.Frame.OutputFile != 0 {
				ScreenWriteStr(0, "  Output: ")
				ScreenWriteFileNameStr(0, FileName(FileSlots.Files[p.Frame.OutputFile], 70))
				ScreenWriteln()
				lineCount++
			}
		}
		p = p.FLink
	}
	Screen.Pause()
	return true
}
