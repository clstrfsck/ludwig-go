/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         FRAME
//
// Description:  Creation/destruction, manipulation of Frames.

package ludwig

import (
	"fmt"
	"strings"
)

const (
	endOfFile = "<End of File>   "
	newValues = "  New Values: "
)

type tparParser struct {
	request *TParObject
	pos     int
}

// newTparParser returns a newly initialised parser
func newTparParser(request *TParObject) *tparParser {
	return &tparParser{request: request, pos: 1}
}

// nextChar gets the next non-space character from a tpar
func (p *tparParser) nextChar() byte {
	for (p.pos < p.request.Len) && (p.request.Str.Get(p.pos) == ' ') {
		p.pos++
	}
	var ch byte
	if (p.pos > p.request.Len) || (p.request.Str.Get(p.pos) == ' ') {
		ch = 0
	} else {
		ch = p.request.Str.Get(p.pos)
	}
	if p.pos <= p.request.Len {
		p.pos++
	}
	return ch
}

// toInt returns the next int, true, or 0, false
func (p *tparParser) toInt() (int, bool) {
	n, next, ok := TparToInt(p.request, p.pos)
	p.pos = next
	return n, ok
}

// setOptions sets options on frame and Screen.Defaults.Options if requested
func (p *tparParser) setOptions(frame *FrameObject, setInitial bool) bool {
	ok := false
	ch := p.nextChar()
	if ch == '(' {
		for {
			seton := true
			ch = p.nextChar()
			if ch == '-' {
				seton = false
				ch = p.nextChar()
			}
			if setInitial {
				setOpt(frame, ch, seton, &Screen.Defaults.Options)
			}
			ok = setOpt(frame, ch, seton, &frame.Options)
			ch = p.nextChar()
			if ch != ',' && ch != ')' {
				Screen.Message(MsgSyntaxErrorInOptions)
				return false
			}
			if !ok || ch == ')' {
				break
			}
		}
	} else {
		// single option
		seton := true
		if ch == '-' {
			seton = false
			ch = p.nextChar()
		}
		if setInitial {
			setOpt(frame, ch, seton, &Screen.Defaults.Options)
		}
		ok = setOpt(frame, ch, seton, &frame.Options)
	}
	return ok
}

func (p *tparParser) setMode() bool {
	ch := p.nextChar()
	switch ch {
	case 'I':
		EditMode = ModeInsert
	case 'O':
		EditMode = ModeOvertype
	case 'C':
		EditMode = ModeCommand
	default:
		Screen.Message(MsgModeError)
		// FIXME: Original always returns true, but this should probably fail.
		// return false
	}
	return true
}

func (p *tparParser) setCmdIntr() bool {
	if LudwigMode == LudwigScreen {
		var keyName strings.Builder
		terminate := false
		for p.pos <= p.request.Len && !terminate {
			if p.request.Str.Get(p.pos) == ',' {
				terminate = true
			} else {
				keyName.WriteByte(p.request.Str.Get(p.pos))
				p.pos++
			}
		}
		keyNameStr := keyName.String()

		if len(keyNameStr) == 1 {
			if ChIsPunctuation(rune(keyNameStr[0])) {
				CommandIntroducer = int(keyNameStr[0])
				VduNewIntroducer(CommandIntroducer)
				return true
			}
			Screen.Message(MsgInvalidCmdIntroducer)
		} else if keyCode, found := UserKeyNameToCode(keyNameStr); found {
			if _, found := KeyIntroducers[keyCode]; found {
				Screen.Message(MsgInvalidCmdIntroducer)
			} else {
				CommandIntroducer = keyCode
				VduNewIntroducer(CommandIntroducer)
				return true
			}
		} else {
			Screen.Message(MsgUnrecognizedKeyName)
		}
	} else {
		Screen.Message(MsgScreenModeOnly)
	}
	return false
}

// setTabs sets tab stops for the current frame
func (p *tparParser) setTabs(frame *FrameObject, setInitial bool) bool {
	ch := p.nextChar()
	switch ch {
	case 'D': // default tabs
		if setInitial {
			Screen.Defaults.TabStops = Screen.Defaults.RegularTabStops
		}
		frame.TabStops = Screen.Defaults.RegularTabStops

	case 'T': // template match
		if frame.Dot.Line.Used > 0 {
			ts := frame.Dot.Line.Str.Get(1) != ' '
			if setInitial {
				Screen.Defaults.TabStops[1] = ts
			}
			frame.TabStops[1] = ts
		}
		for i := 2; i <= frame.Dot.Line.Used; i++ {
			chi := frame.Dot.Line.Str.Get(i)
			chim1 := frame.Dot.Line.Str.Get(i - 1)
			if setInitial {
				Screen.Defaults.TabStops[i] = (chi != ' ') && (chim1 == ' ')
			}
			frame.TabStops[i] = (chi != ' ') && (chim1 == ' ')
		}
		for i := frame.Dot.Line.Used; i <= MaxStrLen; i++ {
			if setInitial {
				Screen.Defaults.TabStops[i] = false
			}
			frame.TabStops[i] = false
		}

	case 'I': // insert tabs
		firstLine, lastLine := LinesCreate(1)
		LineChangeLength(firstLine, MaxStrLen)
		if setInitial {
			for i := 1; i <= MaxStrLen; i++ {
				if Screen.Defaults.TabStops[i] {
					firstLine.Str.Set(i, 'T')
				}
			}
			firstLine.Str.Set(Screen.Defaults.MarginLeft, 'L')
			firstLine.Str.Set(Screen.Defaults.MarginRight, 'R')
		} else {
			for i := 1; i < MaxStrLen; i++ {
				if frame.TabStops[i] {
					firstLine.Str.Set(i, 'T')
				}
			}
			firstLine.Str.Set(frame.MarginLeft, 'L')
			firstLine.Str.Set(frame.MarginRight, 'R')
		}
		// Calculate used length
		firstLine.Used = firstLine.Str.TrimmedLen(' ', MaxStrLen)
		LinesInject(firstLine, lastLine, frame.Dot.Line)
		frame.Dot = MarkCreate(firstLine, frame.Dot.Col, frame.Dot)
		frame.TextModified = true
		frame.Marks[MarkModified] = MarkCreate(firstLine, frame.Dot.Col, frame.Marks[MarkModified])

	case 'R': // Template Ruler
		i := 1
		legal := true
		const (
			lmNone = iota
			lmLeft
			lmRight
		)
		lastMargin := lmNone
		for i <= frame.Dot.Line.Used && legal {
			chi := ChToUpper(frame.Dot.Line.Str.Get(i))
			legal = (chi == 'T') || (chi == 'L') || (chi == 'R') || (chi == ' ')
			switch chi {
			case 'L':
				legal = legal && (lastMargin == lmNone)
				lastMargin = lmLeft
			case 'R':
				legal = legal && (lastMargin == lmLeft)
				lastMargin = lmRight
			}
			i++
		}
		legal = legal && (lastMargin == lmRight)
		if !legal {
			Screen.Message(MsgInvalidRuler)
			return false
		}

		i = 1
		for i <= frame.Dot.Line.Used {
			chi := ChToUpper(frame.Dot.Line.Str.Get(i))
			if setInitial {
				Screen.Defaults.TabStops[i] = (chi != ' ')
			}
			frame.TabStops[i] = (chi != ' ')
			switch chi {
			case 'L':
				if setInitial {
					Screen.Defaults.MarginLeft = i
				}
				frame.MarginLeft = i
			case 'R':
				if setInitial {
					Screen.Defaults.MarginRight = i
				}
				frame.MarginRight = i
			}
			i++
		}
		for j := frame.Dot.Line.Used + 1; j <= MaxStrLen; j++ {
			if setInitial {
				Screen.Defaults.TabStops[j] = false
			}
			frame.TabStops[j] = false
		}

		firstLine := frame.Dot.Line
		dotCol := frame.Dot.Col
		MarksSqueeze(firstLine, 1, firstLine.FLink, 1)
		LinesExtract(firstLine, firstLine)
		frame.Dot.Col = dotCol

	case 'S': // Set tab
		if frame.Dot.Col == MaxStrLenP {
			Screen.Message(MsgOutOfRangeTabValue)
			return false
		}
		if setInitial {
			Screen.Defaults.TabStops[frame.Dot.Col] = true
		}
		frame.TabStops[frame.Dot.Col] = true

	case 'C': // Clear tab
		if frame.Dot.Col == MaxStrLenP {
			Screen.Message(MsgOutOfRangeTabValue)
			return false
		}
		if setInitial {
			Screen.Defaults.TabStops[frame.Dot.Col] = false
		}
		frame.TabStops[frame.Dot.Col] = false

	case 'W': // Regular width tabs
		if w, found := p.toInt(); found && w > 1 {
			var temptab TabArray
			temptab[0] = true
			temptab[MaxStrLenP] = true
			for i := 1; i <= MaxStrLen; i++ {
				if i%w == 1 {
					temptab[i] = true
				}
			}
			if setInitial {
				Screen.Defaults.TabStops = temptab
			}
			frame.TabStops = temptab
		} else {
			return false
		}

	case '(': // multi-columns specified
		var temptab TabArray
		temptab[0] = true
		temptab[MaxStrLenP] = true
		for {
			n, found := p.toInt()
			if !found {
				Screen.Message(MsgBadFormatInTabTable)
				return false
			}
			if n >= 1 && n <= MaxStrLen {
				temptab[n] = true
			} else {
				Screen.Message(MsgOutOfRangeTabValue)
				return false
			}
			ch = p.nextChar()
			if ch != ',' && ch != ')' {
				Screen.Message(MsgBadFormatInTabTable)
				return false
			}
			if ch == ')' {
				break
			}
		}
		if setInitial {
			Screen.Defaults.TabStops = temptab
		}
		frame.TabStops = temptab

	default:
		Screen.Message(MsgInvalidTOption)
		return false
	}
	return true
}

// setLRMargin sets the left and right margins
func (p *tparParser) setLRMargin(frame *FrameObject, setInitial bool) bool {
	var tl, tr int
	if setInitial {
		tl = Screen.Defaults.MarginLeft
		tr = Screen.Defaults.MarginRight
	} else {
		tl = frame.MarginLeft
		tr = frame.MarginRight
	}
	var ok bool
	if tl, tr, ok = p.getMargins(frame, 1, MaxStrLen, tl, tr, true); !ok {
		return false
	}
	if tl < tr {
		if setInitial {
			Screen.Defaults.MarginLeft = tl
			Screen.Defaults.MarginRight = tr
		}
		frame.MarginLeft = tl
		frame.MarginRight = tr
	} else {
		Screen.Message(MsgLeftMarginGeRight)
		return false
	}
	return true
}

// setTBMargin sets the top and bottom margins
func (p *tparParser) setTBMargin(frame *FrameObject, setInitial bool) bool {
	var tt, tb int
	if setInitial {
		tt = Screen.Defaults.MarginTop
		tb = Screen.Defaults.MarginBottom
	} else {
		tt = frame.MarginTop
		tb = frame.MarginBottom
	}
	var ok bool
	if tt, tb, ok = p.getMargins(frame, 0, frame.ScrHeight, tt, tb, false); !ok {
		return false
	}
	if tt+tb >= frame.ScrHeight {
		Screen.Message(MsgMarginOutOfRange)
		return false
	}
	if setInitial {
		Screen.Defaults.MarginTop = tt
		Screen.Defaults.MarginBottom = tb
	}
	frame.MarginTop = tt
	frame.MarginBottom = tb
	return true
}

// getMargins gets left/right or top/bottom margins from the tpar. lower and
// upper are the current values; it returns them updated with any values
// specified, and whether parsing succeeded.
func (p *tparParser) getMargins(
	frame *FrameObject,
	loBnd int,
	hiBnd int,
	lower int,
	upper int,
	lr bool,
) (int, int, bool) {
	ch := p.nextChar()
	if ch != '(' {
		Screen.Message(MsgMarginSyntaxError)
		return lower, upper, false
	}
	ch = p.nextChar()
	var ok bool
	if ch == '.' {
		if lr {
			lower = frame.Dot.Col
		} else {
			lower = frame.Dot.Line.ScrRowNr
		}
		ch = p.nextChar()
	} else if ch, lower, ok = p.getMar(ch, loBnd, hiBnd, lower); !ok {
		return lower, upper, false
	}
	if ch == ',' {
		ch = p.nextChar()
		if ch == '.' {
			if lr {
				upper = frame.Dot.Col
			} else {
				upper = frame.ScrHeight - frame.Dot.Line.ScrRowNr
			}
			ch = p.nextChar()
		} else if ch, upper, ok = p.getMar(ch, loBnd, hiBnd, upper); !ok {
			return lower, upper, false
		}
	}
	if ch != ')' {
		Screen.Message(MsgMarginSyntaxError)
		return lower, upper, false
	}
	return lower, upper, true
}

// getMar gets a margin value from the tpar, if ch starts a number. It returns
// the next character, the margin (unchanged if ch is not a digit), and whether
// parsing succeeded.
func (p *tparParser) getMar(ch byte, loBnd int, hiBnd int, margin int) (byte, int, bool) {
	if ch >= '0' && ch <= '9' {
		p.pos--
		m, found := p.toInt()
		if !found {
			return ch, margin, false
		}
		if m < loBnd || m > hiBnd {
			Screen.Message(MsgMarginOutOfRange)
			return ch, margin, false
		}
		ch = p.nextChar()
		margin = m
	}
	return ch, margin, true
}

// This implements the \ED command. If frameName is empty, DefaultFrameName is
// used. It returns the selected (or newly created) frame and an ok flag
// indicating success.  FrameEdit does not update any global "current frame"
// variable as a side effect; callers must assign the returned *FrameObject
// themselves if they wish to make it the current frame.
func FrameEdit(returnFrame *FrameObject, frameName string) (*FrameObject, bool) {
	fname := frameName
	if fname == "" {
		fname = DefaultFrameName
	}

	ptr, oldp, found := spanLocate(fname)
	if found {
		if ptr.Frame != nil {
			if ptr.Frame != returnFrame {
				ptr.Frame.ReturnFrame = returnFrame
			}
			return ptr.Frame, true
		}
		Screen.Message(MsgSpanOfThatNameExists)
		return nil, false
	}

	// No Span/Frame of that name exists, create one.
	fptr := &FrameObject{}
	sptr := &SpanObject{}

	gptr := LineEOPCreate(fptr)

	// Set up span object
	sptr.BLink = oldp
	sptr.FLink = ptr
	if oldp == nil {
		FirstSpan = sptr
	} else {
		oldp.FLink = sptr
	}
	if ptr != nil {
		ptr.BLink = sptr
	}
	sptr.Name = fname
	sptr.Frame = fptr
	sptr.MarkOne = nil
	sptr.MarkTwo = nil
	sptr.Code = nil

	sptr.MarkOne = MarkCreate(gptr.FirstLine, 1, sptr.MarkOne)
	sptr.MarkTwo = MarkCreate(gptr.LastLine, 1, sptr.MarkTwo)
	fptr.Dot = nil
	fptr.Dot = MarkCreate(gptr.FirstLine, Screen.Defaults.MarginLeft, fptr.Dot)

	// Initialize frame object
	fptr.FirstGroup = gptr
	fptr.LastGroup = gptr
	fptr.Marks = Screen.Defaults.Marks
	fptr.ScrHeight = Screen.Defaults.ScrHeight
	fptr.ScrWidth = Screen.Defaults.ScrWidth
	fptr.ScrOffset = Screen.Defaults.ScrOffset
	fptr.ScrDotLine = 1
	fptr.Span = sptr
	fptr.ReturnFrame = returnFrame
	fptr.InputCount = 0
	fptr.SpaceLimit = FileData.Space
	fptr.SpaceLeft = FileData.Space
	fptr.TextModified = false
	fptr.MarginLeft = Screen.Defaults.MarginLeft
	fptr.MarginRight = Screen.Defaults.MarginRight
	fptr.MarginTop = Screen.Defaults.MarginTop
	fptr.MarginBottom = Screen.Defaults.MarginBottom
	fptr.TabStops = Screen.Defaults.TabStops
	fptr.Options = Screen.Defaults.Options
	fptr.InputFile = 0
	fptr.OutputFile = 0
	fptr.GetTpar = TParObject{}
	fptr.GetPatternPtr = nil
	fptr.EqsTpar = TParObject{}
	fptr.EqsPatternPtr = nil
	fptr.Rep1Tpar = TParObject{}
	fptr.RepPatternPtr = nil
	fptr.Rep2Tpar = TParObject{}
	fptr.VerifyTpar = TParObject{}

	LineChangeLength(gptr.LastLine, NameLen+len(endOfFile))
	// Copy end-of-file message and frame name
	lineLen := gptr.LastLine.Len()
	gptr.LastLine.Str.FillCopyBytes([]byte(endOfFile), 1, lineLen, ' ')
	eofLen := len(endOfFile) + 1
	gptr.LastLine.Str.FillCopyBytes([]byte(fname), eofLen, lineLen-eofLen, ' ')
	gptr.LastLine.Used = 0 // Special feature of the NULL line!
	return fptr, true
}

// FrameKill destroys the specified frame.
// You can't kill frame C or OOPS or the current frame.
func FrameKill(frame *FrameObject, c *Compiler, frameName string) bool {
	sptr, found := SpanFind(frameName)
	if !found {
		Screen.Message(MsgNoSuchFrame)
		return false
	}
	if sptr.Frame == nil {
		Screen.Message(MsgNoSuchFrame)
		return false
	}

	thisFrame := sptr.Frame
	if thisFrame == frame || thisFrame == Screen.Frame || thisFrame.Options.Has(OptSpecialFrame) {
		Screen.Message(MsgCantKillFrame)
		return false
	}

	if thisFrame.InputFile != 0 || thisFrame.OutputFile != 0 {
		Screen.Message(MsgFrameHasFilesAttached)
		return false
	}

	// We are now free to destroy this frame
	// Step 1: remove all ERs back to this frame and all spans into this frame
	oldp := FirstSpan
	for oldp != nil {
		sptr = oldp.FLink
		if oldp.Frame != nil {
			if oldp.Frame.ReturnFrame == thisFrame {
				oldp.Frame.ReturnFrame = nil
			}
		} else if oldp.MarkOne.Line.Group.Frame == thisFrame {
			if !SpanDestroy(c, oldp) {
				return false
			}
		}
		oldp = sptr
	}

	// Step 2: Destroy the Span
	thisFrame.Span.Frame = nil
	if !SpanDestroy(c, thisFrame.Span) {
		return false
	}

	// Step 3a: Destroy all internal lines
	thisFrame.Dot = MarkDestroy(thisFrame.Dot)
	for i := 0; i <= MaxMarkNumber; i++ {
		thisFrame.Marks[i] = MarkDestroy(thisFrame.Marks[i])
	}

	ptr2 := thisFrame.LastGroup.LastLine.BLink
	if ptr2 != nil {
		ptr1 := thisFrame.FirstGroup.FirstLine
		LinesExtract(ptr1, ptr2)
	}

	// Step 3b: Destroy the <eop> line
	thisFrame.FirstGroup = nil

	// Step 4: Dispose of the frame header and any pattern tables attached
	PatternDFATableKill(&thisFrame.EqsPatternPtr)
	PatternDFATableKill(&thisFrame.GetPatternPtr)
	PatternDFATableKill(&thisFrame.RepPatternPtr)

	return true
}

// setmemory sets the memory allocation for the specified frame
func setmemory(frame *FrameObject, sz int, setInitial bool) bool {
	if sz >= MaxSpace {
		sz = MaxSpace
	}
	if setInitial {
		FileData.Space = sz
	}

	usedStorage := frame.SpaceLimit - frame.SpaceLeft
	minSize := min(usedStorage+800, frame.SpaceLimit)
	if sz < minSize {
		sz = minSize
	}
	frame.SpaceLimit = sz
	frame.SpaceLeft = sz - usedStorage
	return true
}

// FrameSetHeight sets the screen height for the specified frame
func FrameSetHeight(frame *FrameObject, sh int, setInitial bool) bool {
	if sh >= 1 && sh <= TerminalInfo.Height {
		if setInitial {
			Screen.Defaults.ScrHeight = sh
		}
		frame.ScrHeight = sh
		band := sh / 6
		if setInitial {
			Screen.Defaults.MarginTop = band
		}
		frame.MarginTop = band
		if setInitial {
			Screen.Defaults.MarginBottom = band
		}
		frame.MarginBottom = band
		return true
	}
	Screen.Message(MsgInvalidScreenHeight)
	return false
}

// setwidth sets the screen width for the current frame
func setwidth(frame *FrameObject, wid int, setInitial bool) bool {
	if wid >= 10 && wid <= TerminalInfo.Width {
		if setInitial {
			Screen.Defaults.ScrWidth = wid
		}
		frame.ScrWidth = wid
		return true
	}
	Screen.Message(MsgScreenWidthInvalid)
	return false
}

// showOptions displays the current frame options
func showOptions(frame *FrameObject) {
	Screen.Unload()
	ScreenHome(true)
	ScreenWriteStr(0, "    Ludwig Option         Code    State")
	ScreenWriteln()
	ScreenWriteStr(0, "    --------------------  ----    -----")
	ScreenWriteln()
	ScreenWriteln()
	ScreenWriteStr(4, "Show current options  S")
	ScreenWriteln()
	ScreenWriteStr(4, "Auto-indenting        I       ")
	if frame.Options.Has(OptAutoIndent) {
		ScreenWriteStr(0, "On")
	} else {
		ScreenWriteStr(0, "Off")
	}
	ScreenWriteln()
	ScreenWriteStr(4, "New Line              N       ")
	if frame.Options.Has(OptNewLine) {
		ScreenWriteStr(0, "On")
	} else {
		ScreenWriteStr(0, "Off")
	}
	ScreenWriteln()
	ScreenWriteStr(4, "Wrap at Right Margin  W       ")
	if frame.Options.Has(OptAutoWrap) {
		ScreenWriteStr(0, "On")
	} else {
		ScreenWriteStr(0, "Off")
	}
	ScreenWriteln()
	ScreenWriteln()
	Screen.Pause()
	ScreenHome(true) // wipe out the display
}

// setOpt sets a single option
func setOpt(frame *FrameObject, ch byte, seton bool, options *FrameOptions) bool {
	switch ch {
	case 'S':
		showOptions(frame)
	case 'I':
		if seton {
			options.Set(OptAutoIndent)
		} else {
			options.Clear(OptAutoIndent)
		}
	case 'W':
		if seton {
			options.Set(OptAutoWrap)
		} else {
			options.Clear(OptAutoWrap)
		}
	case 'N':
		if seton {
			options.Set(OptNewLine)
		} else {
			options.Clear(OptNewLine)
		}
	default:
		Screen.Message(MsgUnknownOption)
		return false
	}
	return true
}

// setparam parses and sets frame parameters
func setparam(frame *FrameObject, request *TParObject) bool {
	p := newTparParser(request)
	ch := p.nextChar()
	for ch != 0 {
		setInitial := false
		if ch == '$' { // setting an initial value for a new frame
			setInitial = true
			ch = p.nextChar()
		}
		if p.nextChar() != '=' {
			Screen.Message(MsgOptionsSyntaxError)
			return false
		}
		ok := false
		switch ch {
		case 'O':
			ok = p.setOptions(frame, setInitial)
		case 'S':
			if mem, found := p.toInt(); found {
				ok = setmemory(frame, mem, setInitial)
			}
		case 'H':
			if height, found := p.toInt(); found {
				ok = FrameSetHeight(frame, height, setInitial)
			}
		case 'W':
			if width, found := p.toInt(); found {
				ok = setwidth(frame, width, setInitial)
			}
		case 'C':
			ok = p.setCmdIntr()
		case 'T':
			ok = p.setTabs(frame, setInitial)
		case 'M':
			ok = p.setLRMargin(frame, setInitial)
		case 'V':
			ok = p.setTBMargin(frame, setInitial)
		case 'K':
			ok = p.setMode()
		default:
			Screen.Message(MsgInvalidParameterCode)
			return false
		}
		if !ok {
			return false
		}
		ch = p.nextChar()
		if ch == ',' || ch == 0 {
			ch = p.nextChar()
		} else {
			Screen.Message(MsgSyntaxErrorInParamCmd)
			return false
		}
	}
	return true
}

// displayOption displays a single option character, preceded by '(' if it
// is the first option displayed or ',' otherwise.
func displayOption(ch byte, first bool) {
	if first {
		ScreenWriteCh(0, '(')
	} else {
		ScreenWriteCh(0, ',')
	}
	ScreenWriteCh(0, ch)
}

// printOptions prints the frame options
func printOptions(options FrameOptions) {
	count := 1
	first := true
	ScreenWriteCh(0, ' ')
	if options.Has(OptAutoIndent) {
		displayOption('I', first)
		first = false
		count += 2
	}
	if options.Has(OptAutoWrap) {
		displayOption('W', first)
		first = false
		count += 2
	}
	if options.Has(OptNewLine) {
		displayOption('N', first)
		first = false
		count += 2
	}
	if first {
		s := "  None    "
		ScreenWriteStr(0, s)
		count += len(s)
	} else {
		ScreenWriteCh(0, ')')
		count++
	}
	// Pad to 14 characters
	if count < 14 {
		ScreenWriteStr(0, strings.Repeat(" ", 14-count))
	}
}

// printMargins prints margin values
func printMargins(m1 int, m2 int) {
	s := fmt.Sprintf(" (%d,%d)", m1, m2)
	ScreenWriteStr(0, fmt.Sprintf("%-14s", s))
}

// FrameParameter handles the frame parameters command
func FrameParameter(frame *FrameObject, tpar *TParObject) bool {
	request := TParObject{}
	if !TparGet1(frame, tpar, CmdFrameParameters, &request) {
		return false
	}
	if request.Len > 0 {
		return setparam(frame, &request)
	}

	// Display parameters and stats
	Screen.Unload()
	ScreenHome(true)
	for {
		ScreenHome(false) // Don't clear the screen here!
		ScreenWriteStr(0, " Ludwig ")
		ScreenWriteStr(0, LudwigVersion)
		ScreenWriteStr(5, "Parameters      Frame: ")
		ScreenWriteNameStr(0, frame.Span.Name, NameLen)
		ScreenWritelnClel()
		ScreenWriteStr(1, strings.Repeat("=", 7+len(LudwigVersion)))
		ScreenWriteStr(0, "     ==========      =====")
		ScreenWritelnClel()
		ScreenWritelnClel()
		ScreenWriteStr(3, "Unused  memory available in frame    =")
		ScreenWriteInt(frame.SpaceLeft, 9)
		ScreenWritelnClel()
		ScreenWriteStr(3, "The number of lines in this frame    =")
		temp := LineToNumber(frame.LastGroup.LastLine) - 1
		ScreenWriteInt(temp, 9)
		ScreenWritelnClel()
		ScreenWriteStr(3, "Lines read from input file so far    =")
		ScreenWriteInt(frame.InputCount, 9)
		ScreenWritelnClel()
		ScreenWriteStr(3, "Current Line number in this frame    =")
		temp = LineToNumber(frame.Dot.Line)
		ScreenWriteInt(temp, 9)
		ScreenWritelnClel()
		ScreenWritelnClel()
		ScreenWriteStr(9, "Parameters")
		ScreenWriteStr(41, "Screen.Defaults")
		ScreenWritelnClel()
		ScreenWriteStr(9, "----------")
		ScreenWriteStr(41, "--------")
		ScreenWritelnClel()
		ScreenWriteStr(3, "Keyboard Mode                      K =")
		switch EditMode {
		case ModeOvertype:
			ScreenWriteStr(1, "Overtype Mode")
		case ModeInsert:
			ScreenWriteStr(1, "Insert Mode")
		case ModeCommand:
			ScreenWriteStr(1, "Command Mode")
		}
		ScreenWritelnClel()
		if LudwigMode == LudwigScreen {
			ScreenWriteStr(3, "Command introducer                 C = ")
			if keyName, found := UserKeyCodeToName(CommandIntroducer); found {
				ScreenWriteStr(0, keyName)
			} else {
				ScreenWriteCh(0, byte(CommandIntroducer))
			}
			ScreenWritelnClel()
		}
		ScreenWriteStr(3, "Maximum memory available in frame  S =")
		ScreenWriteInt(frame.SpaceLimit, 9)
		ScreenWriteStr(5, "  --  ")
		ScreenWriteInt(FileData.Space, 9)
		ScreenWritelnClel()
		ScreenWriteStr(3, "Screen height  (lines displayed)   H =")
		ScreenWriteInt(frame.ScrHeight, 9)
		ScreenWriteStr(5, "  --  ")
		ScreenWriteInt(Screen.Defaults.ScrHeight, 9)
		ScreenWritelnClel()
		ScreenWriteStr(3, "Screen width   (characters)        W =")
		ScreenWriteInt(frame.ScrWidth, 9)
		ScreenWriteStr(5, "  --  ")
		ScreenWriteInt(Screen.Defaults.ScrWidth, 9)
		ScreenWritelnClel()
		ScreenWriteStr(3, "Editing options                    O =")
		printOptions(frame.Options)
		ScreenWriteStr(0, "  --  ")
		printOptions(Screen.Defaults.Options)
		ScreenWritelnClel()
		ScreenWriteStr(3, "Horizontal margins                 M =")
		printMargins(frame.MarginLeft, frame.MarginRight)
		ScreenWriteStr(0, "  --  ")
		printMargins(Screen.Defaults.MarginLeft, Screen.Defaults.MarginRight)
		ScreenWritelnClel()
		ScreenWriteStr(3, "Vertical margins                   V =")
		printMargins(frame.MarginTop, frame.MarginBottom)
		ScreenWriteStr(0, "  --  ")
		printMargins(Screen.Defaults.MarginTop, Screen.Defaults.MarginBottom)
		ScreenWritelnClel()
		ScreenWriteStr(3, "Tab settings                       T =")
		ScreenWritelnClel()
		for i := 1; i <= frame.ScrWidth; i++ {
			if i == frame.MarginLeft {
				ScreenWriteCh(0, 'L')
			} else if i == frame.MarginRight {
				ScreenWriteCh(0, 'R')
			} else if frame.TabStops[i] {
				ScreenWriteCh(0, 'T')
			} else {
				ScreenWriteCh(0, ' ')
			}
		}
		ScreenWriteln()
		ScreenWritelnClel()
		request.Str, request.Len = Screen.GetLineP(frame, newValues, 1, 1)
		if request.Len > 0 {
			request.Str.ApplyN(ChToUpper, request.Len, 1)
			if !setparam(frame, &request) {
				ScreenBeep()
			}
		}
		if TtControlC || request.Len == 0 {
			break
		}
	}
	return true
}
