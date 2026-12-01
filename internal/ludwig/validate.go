/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         VALIDATE
//
// Description:  Validation of entire Ludwig data structure.

package ludwig

import (
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

const (
	DbgFirstNotAtTop         text.Error = "First Not at Top."
	DbgInvalidBlink          text.Error = "Incorrect blink."
	DbgInvalidFramePtr       text.Error = "Invalid frame ptr."
	DbgInvalidGroupPtr       text.Error = "Invalid group ptr."
	DbgInvalidLineLength     text.Error = "Invalid line length."
	DbgInvalidLineNr         text.Error = "Invalid line nr."
	DbgInvalidLinePtr        text.Error = "Invalid line ptr."
	DbgInvalidLineUsedLength text.Error = "Invalid line used length."
	DbgInvalidNrLines        text.Error = "Invalid nr lines."
	DbgInvalidOffsetNr       text.Error = "Invalid offset nr."
	DbgInvalidScrParam       text.Error = "Invalid SCR Parameter."
	DbgInvalidScrRowNr       text.Error = "Invalid scr row nr."
	DbgInvalidSpanPtr        text.Error = "Invalid span ptr."
	DbgLastNotAtEnd          text.Error = "Last not at end."
	DbgLinePtrIsNil          text.Error = "Line ptr is nil."
	DbgMarkInWrongFrame      text.Error = "Mark in wrong frame."
	DbgMarkPtrIsNil          text.Error = "Mark ptr is nil."
	DbgMarksFromDiffFrames   text.Error = "Marks from diff frames."
	DbgNeededFrameNotFound   text.Error = "Frame C or OOPS is not in the span list"
	DbgRefCountIsZero        text.Error = "Reference count is zero."
)

// ValidateCommand validates the data structure
func ValidateCommand(currentFrame *Frame, ed *Editor) error {
	/*
	  Purpose  : Validate the data structure.
	  Inputs   : none.
	  Outputs  : none.
	  Bugchecks: .lots and lots of them!
	*/

	const (
		oops = 0x0001
		cmd  = 0x0002
		heap = 0x0004
	)

	if currentFrame == nil || ed == nil {
		return DbgInvalidFramePtr
	}
	if ed.Oops() == nil || ed.Cmd() == nil || ed.Heap() == nil {
		return DbgInvalidFramePtr
	}

	if Spans.First() == nil {
		return DbgInvalidSpanPtr
	}

	// Validate the data structure.
	frameList := 0 // Bit mask OOPS, CMD, HEAP
	scrRow := 0
	thisSpan := Spans.First()
	var prevSpan *Span

	for thisSpan != nil {
		if thisSpan.BLink != prevSpan {
			return DbgInvalidBlink
		}
		if thisSpan.MarkOne == nil || thisSpan.MarkTwo == nil {
			return DbgMarkPtrIsNil
		}
		if thisSpan.Code != nil {
			if thisSpan.Code.Ref == 0 {
				return DbgRefCountIsZero
			}
		}
		if thisSpan.Frame != nil {
			thisFrame := thisSpan.Frame
			switch thisFrame {
			case ed.Cmd():
				frameList |= cmd
			case ed.Oops():
				frameList |= oops
			case ed.Heap():
				frameList |= heap
			}

			if thisFrame.FirstGroup == nil || thisFrame.LastGroup == nil {
				return DbgInvalidGroupPtr
			}
			if thisFrame.FirstGroup.Prev() != nil {
				return DbgFirstNotAtTop
			}
			endGroup := thisFrame.LastGroup.Next()
			if endGroup != nil {
				return DbgLastNotAtEnd
			}
			thisGroup := thisFrame.FirstGroup
			var prevGroup *text.Group
			thisLine := thisFrame.FirstGroup.FirstLine
			var prevLine *text.Line
			var endLine *text.Line
			lineNr := 1

			for thisGroup != endGroup {
				if thisGroup.Prev() != prevGroup {
					return DbgInvalidBlink
				}
				if frameOf(thisGroup.Frame) != thisFrame {
					return DbgInvalidFramePtr
				}
				if thisGroup.FirstLine == nil || thisGroup.LastLine == nil {
					return DbgLinePtrIsNil
				}
				if thisGroup.FirstLine != thisLine {
					return DbgFirstNotAtTop
				}
				lineCount := 0
				endLine = thisGroup.LastLine.Next()

				for thisLine != endLine {
					if thisLine.Prev() != prevLine {
						return DbgInvalidBlink
					}
					if thisLine.Group != thisGroup {
						return DbgInvalidGroupPtr
					}
					if thisLine.OffsetNr != lineCount {
						return DbgInvalidOffsetNr
					}
					for _, thisMark := range thisLine.Marks {
						if thisMark.Line != thisLine {
							return DbgInvalidLinePtr
						}
					}
					if thisLine.Str == nil && thisLine.Len() != 0 {
						return DbgInvalidLineLength
					}
					if thisLine.Used > thisLine.Len() {
						return DbgInvalidLineUsedLength
					}
					if thisLine.ScrRowNr != scrRow {
						if thisLine == Screen.TopLine {
							scrRow = thisLine.ScrRowNr
						} else {
							return DbgInvalidScrRowNr
						}
					}
					if scrRow != 0 {
						if thisLine != Screen.BotLine {
							scrRow++
						} else {
							scrRow = 0
						}
					}
					lineCount++
					prevLine = thisLine
					thisLine = thisLine.Next()
				}

				if thisGroup.LastLine != prevLine {
					return DbgLastNotAtEnd
				}
				if thisGroup.FirstLineNr != lineNr {
					return DbgInvalidLineNr
				}
				if thisGroup.NrLines != lineCount {
					return DbgInvalidNrLines
				}
				lineNr = lineNr + thisGroup.NrLines
				prevGroup = thisGroup
				thisGroup = thisGroup.Next()
			}

			if thisFrame.FirstGroup.FirstLine.Prev() != nil {
				return DbgFirstNotAtTop
			}
			if endLine != nil {
				return DbgLastNotAtEnd
			}
			if thisFrame.Dot == nil {
				return DbgMarkPtrIsNil
			}
			if frameOf(thisFrame.Dot.Line.Group.Frame) != thisFrame {
				return DbgMarkInWrongFrame
			}
			for markNr := 0; markNr <= text.MaxMarkNumber; markNr++ {
				if thisFrame.Marks[markNr] != nil {
					if frameOf(thisFrame.Marks[markNr].Line.Group.Frame) != thisFrame {
						return DbgMarkInWrongFrame
					}
				}
			}
			if thisFrame.ScrHeight == 0 || thisFrame.ScrHeight > terminal.TerminalInfo.Height {
				return DbgInvalidScrParam
			}
			if thisFrame.ScrWidth == 0 || thisFrame.ScrWidth > terminal.TerminalInfo.Width {
				return DbgInvalidScrParam
			}
			if thisFrame.Span != thisSpan {
				return DbgInvalidSpanPtr
			}
			if thisFrame.MarginLeft >= thisFrame.MarginRight {
				return MsgLeftMarginGeRight
			}
			if frameOf(thisSpan.MarkOne.Line.Group.Frame) != thisFrame ||
				frameOf(thisSpan.MarkTwo.Line.Group.Frame) != thisFrame {
				return DbgMarkInWrongFrame
			}
		} else if thisSpan.MarkOne.Line.Group.Frame != thisSpan.MarkTwo.Line.Group.Frame {
			return DbgMarksFromDiffFrames
		}
		prevSpan = thisSpan
		thisSpan = thisSpan.FLink
	}

	if frameList != (cmd | oops | heap) {
		return DbgNeededFrameNotFound
	}

	return nil
}
