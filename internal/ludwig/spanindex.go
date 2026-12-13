// The span index display, the SI command.

package ludwig

import "ludwig-go/internal/terminal"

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
			continu := p.MarkOne.Line != p.MarkTwo.Line
			var spanStart string
			if p.MarkOne.Col <= p.MarkOne.Line.Used {
				// A span can end in the blank space past the line's text,
				// which the line's buffer need not reach, so copy no further
				// than the text.
				toCopy := min(p.MarkOne.Line.Used+1-p.MarkOne.Col, nameLen)
				if !continu {
					continu = p.MarkTwo.Col-p.MarkOne.Col > nameLen
					toCopy = min(toCopy, p.MarkTwo.Col-p.MarkOne.Col)
				}
				spanStart = p.MarkOne.Line.Str.Slice(p.MarkOne.Col, toCopy)
			}
			screenWriteNameStr(0, spanStart, nameLen)
			if continu {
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
