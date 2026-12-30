// Validation of entire Ludwig data structure.

package ludwig

import (
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// The bugcheck messages ValidateCommand reports, one per way the data
// structure can be inconsistent.
const (
	DbgInvalidLinePtr        text.Error = "Invalid line ptr."
	DbgInvalidLineUsedLength text.Error = "Invalid line used length."
	DbgInvalidScrParam       text.Error = "Invalid scr parameter."
	DbgInvalidScrRowNr       text.Error = "Invalid scr row nr."
	DbgInvalidSpanPtr        text.Error = "Invalid span ptr."
	DbgMarkInWrongFrame      text.Error = "Mark in wrong frame."
	DbgMarkPtrIsNil          text.Error = "Mark ptr is nil."
	DbgMarksFromDiffFrames   text.Error = "Marks from diff frames."
	DbgModifiedWithoutMark   text.Error = "Modified frame has no Modified mark."
	DbgNeededFrameNotFound   text.Error = "Frame COMMAND, HEAP or OOPS is not in the span list."
	DbgRefCountIsZero        text.Error = "Reference count is zero."
)

// validateCommand validates the data structure
func validateCommand(currentFrame *Frame, ed *Editor) error {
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
		return text.DbgInvalidFramePtr
	}
	if ed.oopsFrame() == nil || ed.cmdFrame() == nil || ed.heapFrame() == nil {
		return text.DbgInvalidFramePtr
	}

	if spans.firstSpan() == nil {
		return DbgInvalidSpanPtr
	}

	// Validate the data structure.
	frameList := 0 // Bit mask OOPS, CMD, HEAP
	scrRow := 0
	thisSpan := spans.firstSpan()
	var prevSpan *Span

	for thisSpan != nil {
		if thisSpan.BLink != prevSpan {
			return text.DbgInvalidBlink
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
			case ed.cmdFrame():
				frameList |= cmd
			case ed.oopsFrame():
				frameList |= oops
			case ed.heapFrame():
				frameList |= heap
			}

			if err := thisFrame.Check(); err != nil {
				return err
			}
			for thisLine := range thisFrame.Lines() {
				for _, thisMark := range thisLine.Marks() {
					if thisMark.Line != thisLine {
						return DbgInvalidLinePtr
					}
				}
				if thisLine.Used > thisLine.Len() {
					return DbgInvalidLineUsedLength
				}
				if thisLine.ScrRowNr() != scrRow {
					if thisLine == Screen.TopLine {
						scrRow = thisLine.ScrRowNr()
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
			}
			if thisFrame.Dot == nil {
				return DbgMarkPtrIsNil
			}
			if frameOf(thisFrame.Dot.Line.Frame()) != thisFrame {
				return DbgMarkInWrongFrame
			}
			for markNr := 0; markNr <= text.MaxMarkNumber; markNr++ {
				if thisFrame.Marks[markNr] != nil {
					if frameOf(thisFrame.Marks[markNr].Line.Frame()) != thisFrame {
						return DbgMarkInWrongFrame
					}
				}
			}
			if thisFrame.TextModified && thisFrame.Marks[text.MarkModified] == nil {
				return DbgModifiedWithoutMark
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
			if frameOf(thisSpan.MarkOne.Line.Frame()) != thisFrame ||
				frameOf(thisSpan.MarkTwo.Line.Frame()) != thisFrame {
				return DbgMarkInWrongFrame
			}
		} else if thisSpan.MarkOne.Line.Frame() != thisSpan.MarkTwo.Line.Frame() {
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
