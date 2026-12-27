// The span index display, the SI command.

package ludwig

import "ludwig-go/internal/terminal"

// spanStart returns the start of the text on the first line of a span, up to
// maxChars characters, and whether the span has more.
func spanStart(span *Span, maxChars int) (string, bool) {
	from, to := span.MarkOne, span.MarkTwo
	more := from.Line != to.Line
	if from.Col > from.Line.Used {
		return "", more
	}
	// A span can end in the blank space past the line's text, which the
	// line's buffer need not reach, so copy no further than the text.
	toCopy := min(from.Line.Used+1-from.Col, maxChars)
	if !more {
		more = to.Col-from.Col > maxChars
		toCopy = min(toCopy, to.Col-from.Col)
	}
	return from.Line.Str.Slice(from.Col, toCopy), more
}

// spanIndex displays the list of spans and frames. This is the \SI command.
func spanIndex(l *spanList) bool {
	Screen.unload()
	screenHome(true)
	p := l.firstSpan()
	haveSpan := false
	screenWriteln()
	screenWriteStr(0, "Spans")
	screenWriteln()
	screenWriteStr(0, "=====")
	screenWriteln()
	lineCount := 3
	for p != nil {
		if p.Frame == nil {
			haveSpan = true
			if lineCount > terminal.TerminalInfo.Height-2 {
				Screen.pause()
				screenHome(true)
				screenWriteln()
				screenWriteStr(0, "Spans")
				screenWriteln()
				screenWriteStr(0, "=====")
				screenWriteln()
				lineCount = 3
			}
			screenWriteNameStr(0, p.Name, nameLen)
			screenWriteStr(0, " : ")
			start, more := spanStart(p, nameLen)
			screenWriteNameStr(0, start, nameLen)
			if more {
				screenWriteStr(1, "...")
			}
			screenWriteln()
			lineCount++
		}
		p = p.FLink
	}
	if !haveSpan {
		screenWriteStr(10, "<none>")
		screenWriteln()
		lineCount++
	}
	firstTime := true
	oldCount := lineCount
	p = l.firstSpan()
	lineCount = terminal.TerminalInfo.Height
	for p != nil {
		if p.Frame != nil {
			if lineCount > terminal.TerminalInfo.Height-2 {
				if !firstTime {
					Screen.pause()
					screenHome(true)
				}
				screenWriteln()
				screenWriteStr(0, "Frames")
				screenWriteln()
				screenWriteStr(0, "======")
				screenWriteln()
				if firstTime {
					lineCount = oldCount + 3
					firstTime = false
				} else {
					lineCount = 3
				}
			}
			screenWriteNameStr(0, p.Name, nameLen)
			screenWriteln()
			lineCount++
			if p.Frame.InputFile != 0 {
				screenWriteStr(0, "  Input:  ")
				screenWriteFileNameStr(0, fileName(p.Frame.inputFileObj(), 70))
				screenWriteln()
				lineCount++
			}
			if p.Frame.OutputFile != 0 {
				screenWriteStr(0, "  Output: ")
				screenWriteFileNameStr(0, fileName(p.Frame.outputFileObj(), 70))
				screenWriteln()
				lineCount++
			}
		}
		p = p.FLink
	}
	Screen.pause()
	return true
}
