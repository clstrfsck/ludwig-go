/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         NEWWORD
//
// Description:  Word Processing Commands for the new Ludwig command set.

package ludwig

import "ludwig-go/internal/text"

// currentWord positions the mark at the start of the current word
func currentWord(dot *text.Mark) bool {
	if dot.Line.Used+2 < dot.Col {
		// check that we aren't past the last word in the para
		if dot.Line.Next() == nil { // no more lines => end of para
			return false
		}
		if dot.Line.Next().Used == 0 { // next line blank => end of para
			return false
		}
		// In the middle of a paragraph so go to end of line
		dot.Col = dot.Line.Used
	} else if dot.Line.Used < dot.Col {
		dot.Col = dot.Line.Used
	}
	// But were we in the blank line before a paragraph?
	if dot.Col == 0 {
		return false
	}
	for (dot.Col > 1) && text.IsWordElement(0, rune(dot.Line.Str.Get(dot.Col))) {
		dot.Col--
	}
	if text.IsWordElement(0, rune(dot.Line.Str.Get(dot.Col))) {
		// we must have been somewhere on the line before the first word
		if dot.Line.Prev() == nil { // oops top of the frame reached
			return false
		}
		if dot.Line.Prev().Used == 0 { // inside a paragraph break
			return false
		}
		dot = text.MarkCreate(dot.Line.Prev(), dot.Line.Prev().Used, dot)
	}
	// ASSERT: we now have dot sitting on part of a word
	element := 0
	for !text.IsWordElement(element, rune(dot.Line.Str.Get(dot.Col))) {
		element++
	}
	// Now find the start of this word
	for (dot.Col > 1) && text.IsWordElement(element, rune(dot.Line.Str.Get(dot.Col))) {
		dot.Col--
	}
	if !text.IsWordElement(element, rune(dot.Line.Str.Get(dot.Col))) {
		dot.Col++
	}
	return true
}

// nextWord positions the mark at the start of the next word
func nextWord(dot *text.Mark) bool {
	if dot.Col > dot.Line.Used {
		// check that we aren't on a blank line
		if dot.Line.Used == 0 {
			return false
		}
		// All clear so fake it that we were at the end of the last word!
		dot.Col = dot.Line.Used
	}
	element := 0
	for !text.IsWordElement(element, rune(dot.Line.Str.Get(dot.Col))) {
		element++
	}
	for (dot.Col < dot.Line.Used) && text.IsWordElement(element, rune(dot.Line.Str.Get(dot.Col))) {
		dot.Col++
	}
	if text.IsWordElement(element, rune(dot.Line.Str.Get(dot.Col))) {
		if dot.Line.Next() == nil { // no more lines
			return false
		}
		if dot.Line.Next().Used == 0 { // end of paragraph
			return false
		}
		dot = text.MarkCreate(dot.Line.Next(), 1, dot)
	}
	for text.IsWordElement(0, rune(dot.Line.Str.Get(dot.Col))) {
		dot.Col++
	}
	return true
}

// previousWord positions the mark at the start of the previous word
func previousWord(dot *text.Mark) bool {
	element := 0
	for !text.IsWordElement(element, rune(dot.Line.Str.Get(dot.Col))) {
		element++
	}
	for (dot.Col > 1) && text.IsWordElement(element, rune(dot.Line.Str.Get(dot.Col))) {
		dot.Col--
	}
	if text.IsWordElement(element, rune(dot.Line.Str.Get(dot.Col))) {
		if dot.Line.Prev() == nil { // no more lines
			return false
		}
		if dot.Line.Prev().Used == 0 { // top of paragraph
			return false
		}
		dot = text.MarkCreate(dot.Line.Prev(), dot.Line.Prev().Used, dot)
	}
	if !currentWord(dot) {
		return false
	}
	return true
}

// NewwordAdvanceWord advances cursor by word count
func NewwordAdvanceWord(frame *Frame, rept LeadParam, count int) bool {
	var newDot *text.Mark
	newDot = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, newDot)
	defer func() { newDot = text.MarkDestroy(newDot) }()

	if rept == LeadParamMarker {
		newDot = text.MarkCreate(frame.Marks[count].Line, frame.Marks[count].Col, newDot)
		rept = LeadParamNInt
		count = 0
	}
	// If we are doing a 0AW we need to go to the current word, -nAW does this
	if (rept == LeadParamPInt) && (count == 0) {
		rept = LeadParamNInt
	}
	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		for count > 0 {
			count--
			if !nextWord(newDot) {
				return false
			}
		}
		frame.Dot = text.MarkCreate(newDot.Line, newDot.Col, frame.Dot)

	case LeadParamMinus, LeadParamNInt:
		count = -count
		if !currentWord(newDot) {
			return false
		}
		for count > 0 {
			count--
			if !previousWord(newDot) {
				return false
			}
		}
		frame.Dot = text.MarkCreate(newDot.Line, newDot.Col, frame.Dot)

	case LeadParamPIndef:
		if newDot.Line.Used == 0 { // Fail if we are on a blank line
			return false
		}
		if newDot.Col > newDot.Line.Used+2 {
			// check that we aren't past the last word in the para
			if newDot.Line.Next() == nil { // no more lines => end of para
				return false
			}
			if newDot.Line.Next().Used == 0 { // next line blank => end of para
				return false
			}
			// In the middle of a paragraph so go it end of line
			newDot.Col = newDot.Line.Used
		}
		for nextWord(newDot) {
			frame.Dot = text.MarkCreate(newDot.Line, newDot.Col, frame.Dot)
		}
		// now on last word of paragraph
		//*** next statement should be more sophisticated
		//    what about the right margin??
		if newDot.Line.Used+2 > text.MaxStrLenP {
			frame.Dot = text.MarkCreate(newDot.Line, text.MaxStrLenP, frame.Dot)
		} else {
			frame.Dot = text.MarkCreate(newDot.Line, newDot.Line.Used+2, frame.Dot)
		}

	case LeadParamNIndef:
		if !currentWord(newDot) {
			return false
		}
		frame.Dot = text.MarkCreate(newDot.Line, newDot.Col, frame.Dot)
		for previousWord(newDot) {
			frame.Dot = text.MarkCreate(newDot.Line, newDot.Col, frame.Dot)
		}

	default:
		// marker Handled above
		return false
	}
	return true
}

// NewwordDeleteWord deletes words (same words as advance word advances over)
// Note that frameOops must not be nil.
func NewwordDeleteWord(frame *Frame, frameOops *Frame, rept LeadParam, count int) error {
	result := false
	var moveErr error
	var oldPos *text.Mark
	var here *text.Mark
	var theOtherMark *text.Mark
	oldPos = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, oldPos)

	defer func() {
		oldPos = text.MarkDestroy(oldPos)
		here = text.MarkDestroy(here)
		theOtherMark = text.MarkDestroy(theOtherMark)
	}()

	// First Step: Get to the beginning of the word if we are in the middle of it
	if !NewwordAdvanceWord(frame, LeadParamPInt, 0) {
		return text.ErrQuiet
	}
	// ASSERTION: We are on the beginning of a word
	here = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, here)
	if !NewwordAdvanceWord(frame, rept, count) {
		// Put Dot back and bail out
		frame.Dot = text.MarkCreate(oldPos.Line, oldPos.Col, frame.Dot)
		return text.ErrQuiet
	}
	// OK. We now wipe out everything from Dot to here
	oldDotCol := frame.Dot.Col
	theOtherMark = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, theOtherMark)
	lineNr := theOtherMark.Line.Number()
	newLineNr := here.Line.Number()
	if (lineNr > newLineNr) || ((lineNr == newLineNr) && (theOtherMark.Col > here.Col)) {
		// Reverse mark pointers to get The_Other_Mark first.
		anotherMark := here
		here = theOtherMark
		theOtherMark = anotherMark
	}
	if frame != frameOops {
		// Make sure oops_span is okay.
		frameOops.Span.MarkTwo = text.MarkCreate(frameOops.LastGroup.LastLine, 1, frameOops.Span.MarkTwo)
		frameOops.Marks[text.MarkEquals], frameOops.Dot, moveErr = text.Move(
			false,                            // Don't copy, transfer
			1,                                // One instance of
			theOtherMark,                     // starting pos.
			here,                             // ending pos.
			frameOops.Span.MarkTwo,           // destination.
			frameOops.Marks[text.MarkEquals], // leave at start.
			frameOops.Dot,                    // leave at end.
		)
		result = moveErr == nil
	} else {
		result = text.Remove(
			theOtherMark, // starting pos.
			here,         // ending pos.
		)
		moveErr = text.ErrQuiet
	}
	if lineNr != newLineNr {
		var err error
		here, err = text.SplitLine(frame.Dot, oldDotCol, here)
		return err
	}
	if !result {
		return moveErr
	}
	return nil
}

// currentParagraph positions the mark at the start of the current paragraph
func currentParagraph(dot *text.Mark) bool {
	newLine := dot.Line
	var pos int
	if dot.Col < dot.Line.Used {
		pos = dot.Col
		for (pos > 1) && text.IsWordElement(0, rune(newLine.Str.Get(pos))) {
			pos--
		}
		if text.IsWordElement(0, rune(newLine.Str.Get(pos))) {
			if newLine.Prev() == nil {
				return false
			}
			newLine = newLine.Prev()
		}
	}
	for (newLine.Prev() != nil) && (newLine.Used == 0) {
		newLine = newLine.Prev()
	}
	if newLine.Used == 0 {
		return false
	}
	for (newLine.Prev() != nil) && (newLine.Used != 0) {
		newLine = newLine.Prev()
	}
	if newLine.Used == 0 {
		newLine = newLine.Next() // Oops too far!
	}
	pos = 1
	for text.IsWordElement(0, rune(newLine.Str.Get(pos))) {
		pos++
	}
	text.MarkCreate(newLine, pos, dot)
	return true
}

// nextParagraph positions the mark at the start of the next paragraph
func nextParagraph(dot *text.Mark) bool {
	newLine := dot.Line
	var pos int
	if dot.Col < dot.Line.Used {
		pos = dot.Col
		for (pos > 1) && text.IsWordElement(0, rune(newLine.Str.Get(pos))) {
			pos--
		}
		if text.IsWordElement(0, rune(newLine.Str.Get(pos))) {
			if newLine.Prev() == nil {
				dot.Col = 1
				for text.IsWordElement(0, rune(newLine.Str.Get(dot.Col))) {
					dot.Col++
				}
				return true
			}
			newLine = newLine.Prev()
		}
	}
	for (newLine.Next() != nil) && (newLine.Used != 0) {
		newLine = newLine.Next()
	}
	if newLine.Used != 0 {
		return false
	}
	for (newLine.Next() != nil) && (newLine.Used == 0) {
		newLine = newLine.Next()
	}
	if newLine.Used == 0 {
		return false
	}
	pos = 1
	for text.IsWordElement(0, rune(newLine.Str.Get(pos))) {
		pos++
	}
	text.MarkCreate(newLine, pos, dot)
	return true
}

// NewwordAdvanceParagraph advances cursor by paragraph count
func NewwordAdvanceParagraph(frame *Frame, rept LeadParam, count int) bool {
	var newDot *text.Mark
	newDot = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, newDot)
	defer func() { newDot = text.MarkDestroy(newDot) }()

	if rept == LeadParamMarker {
		newDot = text.MarkCreate(frame.Marks[count].Line, frame.Marks[count].Col, newDot)
		rept = LeadParamNInt
		count = 0
	}
	// If we are doing a 0AP we need to go to the current para, -nAP does this
	if (rept == LeadParamPInt) && (count == 0) {
		rept = LeadParamNInt
	}
	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		for count > 0 {
			count--
			if !nextParagraph(newDot) {
				return false
			}
		}
		frame.Dot = text.MarkCreate(newDot.Line, newDot.Col, frame.Dot)

	case LeadParamMinus, LeadParamNInt:
		count = -count
		if !currentParagraph(newDot) {
			return false
		}
		for count > 0 {
			count--
			if newDot.Line.Prev() == nil {
				return false
			}
			newDot = text.MarkCreate(newDot.Line.Prev(), 1, newDot)
			if !currentParagraph(newDot) {
				return false
			}
		}
		frame.Dot = text.MarkCreate(newDot.Line, newDot.Col, frame.Dot)

	case LeadParamPIndef:
		frame.Dot = text.MarkCreate(frame.LastGroup.LastLine, frame.MarginLeft, frame.Dot)

	case LeadParamNIndef:
		newLine := newDot.Line
		for (newLine.Prev() != nil) && (newLine.Used == 0) {
			newLine = newLine.Prev()
		}
		if newLine.Used == 0 {
			return false
		}
		// OK we know that there is a paragraph behind us, so goto
		// the top of the file and go down to the first paragraph
		newLine = frame.FirstGroup.FirstLine
		for newLine.Used == 0 {
			newLine = newLine.Next()
		}
		pos := 1
		for text.IsWordElement(0, rune(newLine.Str.Get(pos))) {
			pos++
		}
		frame.Dot = text.MarkCreate(newLine, pos, frame.Dot)

	default:
		// Others handled elsewhere (marker) or ignored.
		break
	}
	return true
}

// NewwordDeleteParagraph deletes paragraphs.
// Note that frameOops must not be nil.
func NewwordDeleteParagraph(frame *Frame, frameOops *Frame, rept LeadParam, count int) error {
	var oldPos *text.Mark
	var here *text.Mark
	var theOtherMark *text.Mark
	oldPos = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, oldPos)

	defer func() {
		oldPos = text.MarkDestroy(oldPos)
		here = text.MarkDestroy(here)
		theOtherMark = text.MarkDestroy(theOtherMark)
	}()

	// Get to the beginning of the paragraph
	if !NewwordAdvanceParagraph(frame, LeadParamPInt, 0) {
		return text.ErrQuiet
	}
	here = text.MarkCreate(frame.Dot.Line, 1, here)
	if !NewwordAdvanceParagraph(frame, rept, count) {
		// Something wrong so put dot back and abort
		frame.Dot = text.MarkCreate(oldPos.Line, oldPos.Col, frame.Dot)
		return text.ErrQuiet
	}

	// Now delete all the lines between marks dot and here
	theOtherMark = text.MarkCreate(frame.Dot.Line, 1, theOtherMark)
	lineNr := theOtherMark.Line.Number()
	newLineNr := here.Line.Number()
	if lineNr > newLineNr {
		// reverse marks to get the_other_mark first.
		anotherMark := here
		here = theOtherMark
		theOtherMark = anotherMark
	}
	if frame != frameOops {
		// Make sure oops_span is okay.
		frameOops.Span.MarkTwo = text.MarkCreate(frameOops.LastGroup.LastLine, 1, frameOops.Span.MarkTwo)
		var moveErr error
		frameOops.Marks[text.MarkEquals], frameOops.Dot, moveErr = text.Move(
			false,                            // Don't copy, transfer
			1,                                // One instance of
			theOtherMark,                     // starting pos.
			here,                             // ending pos.
			frameOops.Span.MarkTwo,           // destination.
			frameOops.Marks[text.MarkEquals], // leave at start.
			frameOops.Dot,                    // leave at end.
		)
		return moveErr
	} else if !text.Remove(
		theOtherMark, // starting pos.
		here,         // ending pos.
	) {
		return text.ErrQuiet
	}
	return nil
}
