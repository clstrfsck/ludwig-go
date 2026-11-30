/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         SPANINDEX
//
// Description:  The span index display, the SI command.

package ludwig

import "ludwig-go/internal/terminal"

// SpanIndex displays the list of spans and frames. This is the \SI command.
func SpanIndex(l *SpanList) bool {
	Screen.Unload()
	ScreenHome(true)
	p := l.First()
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
			if lineCount > terminal.TerminalInfo.Height-2 {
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
	p = l.First()
	lineCount = terminal.TerminalInfo.Height
	for p != nil {
		if p.Frame != nil {
			if lineCount > terminal.TerminalInfo.Height-2 {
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
				ScreenWriteFileNameStr(0, FileName(p.Frame.InputFileObj(), 70))
				ScreenWriteln()
				lineCount++
			}
			if p.Frame.OutputFile != 0 {
				ScreenWriteStr(0, "  Output: ")
				ScreenWriteFileNameStr(0, FileName(p.Frame.OutputFileObj(), 70))
				ScreenWriteln()
				lineCount++
			}
		}
		p = p.FLink
	}
	Screen.Pause()
	return true
}
