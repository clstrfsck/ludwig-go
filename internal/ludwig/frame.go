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

	"ludwig-go/internal/pattern"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// ComputeLineRange returns the range of lines specified by the REPT/COUNT pair.
// The final result is false if the range does not exist.
// firstLine is nil if the range is empty.
// The range returned WILL NOT include the null line.
// It is assumed that the mark (if any) has been checked for validity.
func ComputeLineRange(
	frame *Frame,
	rept LeadParam,
	count int,
) (firstLine, lastLine *text.Line, ok bool) {
	firstLine = frame.Dot.Line
	lastLine = frame.Dot.Line

	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		if count == 0 {
			firstLine = nil
		} else if count <= 20 { // TRY TO OPTIMIZE COMMON CASE
			for lineNr := 1; lineNr < count; lineNr++ {
				lastLine = lastLine.Next()
				if lastLine == nil {
					return nil, nil, false
				}
			}
			if lastLine.Next() == nil {
				return nil, nil, false
			}
		} else {
			lineNr := firstLine.Number()
			lastLine = frame.LineFromNumber(lineNr + count - 1)
			if lastLine == nil {
				return nil, nil, false
			}
			if lastLine.Next() == nil {
				return nil, nil, false
			}
		}

	case LeadParamMinus, LeadParamNInt:
		count = -count
		lastLine = frame.Dot.Line.Prev()
		if lastLine == nil {
			return nil, nil, false
		}
		if count <= 20 {
			for lineNr := 1; lineNr <= count; lineNr++ {
				firstLine = firstLine.Prev()
				if firstLine == nil {
					return nil, nil, false
				}
			}
		} else {
			lineNr := lastLine.Number()
			if count > lineNr {
				return nil, nil, false
			}
			lineNr = lineNr - count + 1
			firstLine = frame.LineFromNumber(lineNr)
		}

	case LeadParamPIndef:
		if frame.Dot.Line.Next() == nil {
			firstLine = nil
		} else {
			lastLine = frame.LastGroup.LastLine.Prev()
		}

	case LeadParamNIndef:
		lastLine = frame.Dot.Line.Prev()
		if lastLine == nil {
			firstLine = nil
		} else {
			firstLine = frame.FirstGroup.FirstLine
		}

	case LeadParamMarker:
		markLine := frame.Marks[count].Line
		if markLine == firstLine { // TRY TO OPTIMIZE MOST COMMON CASES
			firstLine = nil
		} else if markLine.Next() == firstLine {
			firstLine = markLine
			lastLine = markLine
		} else if markLine.Prev() == firstLine {
			lastLine = firstLine
		} else { // DO IT THE HARD WAY!
			markLineNr := markLine.Number()
			lineNr := frame.Dot.Line.Number()
			if markLineNr < lineNr {
				firstLine = markLine
				lastLine = lastLine.Prev()
			} else {
				lastLine = markLine.Prev()
			}
		}
	}

	return firstLine, lastLine, true
}

const (
	// MaxSpace is the max chars allowed per frame
	MaxSpace = 1000000

	DefaultFrameName = "LUDWIG"
)

const (
	MsgBadFormatInTabTable   text.Error = "Bad Format for list of Tab stops."
	MsgFrameHasFilesAttached text.Error = "Frame Has Files Attached."
	MsgInvalidCmdIntroducer  text.Error = "Invalid command introducer."
	MsgInvalidScreenHeight   text.Error = "Invalid height for screen."
	MsgInvalidTOption        text.Error = "Invalid Tab Option."
	MsgInvalidRuler          text.Error = "Invalid Ruler."
	MsgInvalidParameterCode  text.Error = "Invalid Parameter Code."
	MsgMarginOutOfRange      text.Error = "Margin out of Range."
	MsgMarginSyntaxError     text.Error = "Margin Syntax Error."
	MsgNoSuchFrame           text.Error = "No such frame."
	MsgOptionsSyntaxError    text.Error = "Syntax error in options."
	MsgOutOfRangeTabValue    text.Error = "Invalid value for tab stop."
	MsgScreenWidthInvalid    text.Error = "Invalid screen width specified."
	MsgSpanOfThatNameExists  text.Error = "Span of that name already exists."
	MsgSyntaxErrorInOptions  text.Error = "Syntax error in options."
	MsgSyntaxErrorInParamCmd text.Error = "Syntax error in parameter command."
	MsgUnknownOption         text.Error = "Not a valid option."
	MsgModeError             text.Error = "Illegal Mode specification -- must be O,C or I"
	MsgUnrecognizedKeyName   text.Error = "Unrecognized key name"
)

const (
	endOfFile = "<End of File>   "
	newValues = "  New Values: "
)

type tparParser struct {
	request *text.TPar
	pos     int
}

// newTparParser returns a newly initialised parser
func newTparParser(request *text.TPar) *tparParser {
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

func (p *tparParser) toInt() (int, error) {
	n, next, err := TparToInt(p.request, p.pos)
	p.pos = next
	return n, err
}

// setOptions sets options on frame and Screen.Defaults.Options if requested
func (p *tparParser) setOptions(frame *Frame, setInitial bool) error {
	var err error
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
			err = setOpt(frame, ch, seton, &frame.Options)
			ch = p.nextChar()
			if ch != ',' && ch != ')' {
				return MsgSyntaxErrorInOptions
			}
			if err != nil || ch == ')' {
				break
			}
		}
		return err
	}
	// single option
	seton := true
	if ch == '-' {
		seton = false
		ch = p.nextChar()
	}
	if setInitial {
		setOpt(frame, ch, seton, &Screen.Defaults.Options)
	}
	return setOpt(frame, ch, seton, &frame.Options)
}

func (p *tparParser) setMode() error {
	ch := p.nextChar()
	switch ch {
	case 'I':
		EditMode = ModeInsert
	case 'O':
		EditMode = ModeOvertype
	case 'C':
		EditMode = ModeCommand
	default:
		// The original reports the bad mode but leaves the mode alone and
		// treats the command as successful, so the message is shown here
		// rather than returned.
		Screen.Message(MsgModeError)
	}
	return nil
}

func (p *tparParser) setCmdIntr() error {
	if terminal.LudwigMode == terminal.LudwigScreen {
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
			if !text.IsPunctuation(rune(keyNameStr[0])) {
				return MsgInvalidCmdIntroducer
			}
			CommandIntroducer = int(keyNameStr[0])
		} else if keyCode, found := UserKeyNameToCode(keyNameStr); !found {
			return MsgUnrecognizedKeyName
		} else if _, isIntroducer := KeyIntroducers[keyCode]; isIntroducer {
			return MsgInvalidCmdIntroducer
		} else {
			CommandIntroducer = keyCode
		}
		terminal.NewIntroducer(CommandIntroducer)
		return nil
	}
	return MsgScreenModeOnly
}

// setTabs sets tab stops for the current frame
func (p *tparParser) setTabs(frame *Frame, setInitial bool) error {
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
		for i := frame.Dot.Line.Used; i <= text.MaxStrLen; i++ {
			if setInitial {
				Screen.Defaults.TabStops[i] = false
			}
			frame.TabStops[i] = false
		}

	case 'I': // insert tabs
		firstLine, lastLine := text.LinesCreate(1)
		firstLine.ChangeLength(text.MaxStrLen)
		if setInitial {
			for i := 1; i <= text.MaxStrLen; i++ {
				if Screen.Defaults.TabStops[i] {
					firstLine.Str.Set(i, 'T')
				}
			}
			firstLine.Str.Set(Screen.Defaults.MarginLeft, 'L')
			firstLine.Str.Set(Screen.Defaults.MarginRight, 'R')
		} else {
			for i := 1; i < text.MaxStrLen; i++ {
				if frame.TabStops[i] {
					firstLine.Str.Set(i, 'T')
				}
			}
			firstLine.Str.Set(frame.MarginLeft, 'L')
			firstLine.Str.Set(frame.MarginRight, 'R')
		}
		// Calculate used length
		firstLine.Used = firstLine.Str.TrimmedLen(' ', text.MaxStrLen)
		text.LinesInject(firstLine, lastLine, frame.Dot.Line)
		frame.Dot = text.MarkCreate(firstLine, frame.Dot.Col, frame.Dot)
		frame.TextModified = true
		frame.Marks[text.MarkModified] = text.MarkCreate(firstLine, frame.Dot.Col, frame.Marks[text.MarkModified])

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
			chi := text.ToUpper(frame.Dot.Line.Str.Get(i))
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
			return MsgInvalidRuler
		}

		i = 1
		for i <= frame.Dot.Line.Used {
			chi := text.ToUpper(frame.Dot.Line.Str.Get(i))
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
		for j := frame.Dot.Line.Used + 1; j <= text.MaxStrLen; j++ {
			if setInitial {
				Screen.Defaults.TabStops[j] = false
			}
			frame.TabStops[j] = false
		}

		firstLine := frame.Dot.Line
		dotCol := frame.Dot.Col
		text.MarksSqueeze(firstLine, 1, firstLine.Next(), 1)
		text.LinesExtract(firstLine, firstLine)
		frame.Dot.Col = dotCol

	case 'S': // Set tab
		if frame.Dot.Col == text.MaxStrLenP {
			return MsgOutOfRangeTabValue
		}
		if setInitial {
			Screen.Defaults.TabStops[frame.Dot.Col] = true
		}
		frame.TabStops[frame.Dot.Col] = true

	case 'C': // Clear tab
		if frame.Dot.Col == text.MaxStrLenP {
			return MsgOutOfRangeTabValue
		}
		if setInitial {
			Screen.Defaults.TabStops[frame.Dot.Col] = false
		}
		frame.TabStops[frame.Dot.Col] = false

	case 'W': // Regular width tabs
		if w, err := p.toInt(); err == nil && w > 1 {
			var temptab TabArray
			temptab[0] = true
			temptab[text.MaxStrLenP] = true
			for i := 1; i <= text.MaxStrLen; i++ {
				if i%w == 1 {
					temptab[i] = true
				}
			}
			if setInitial {
				Screen.Defaults.TabStops = temptab
			}
			frame.TabStops = temptab
		} else if err != nil {
			return err
		} else {
			return text.ErrQuiet
		}

	case '(': // multi-columns specified
		var temptab TabArray
		temptab[0] = true
		temptab[text.MaxStrLenP] = true
		for {
			n, err := p.toInt()
			if err != nil {
				return MsgBadFormatInTabTable
			}
			if n < 1 || n > text.MaxStrLen {
				return MsgOutOfRangeTabValue
			}
			temptab[n] = true
			ch = p.nextChar()
			if ch != ',' && ch != ')' {
				return MsgBadFormatInTabTable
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
		return MsgInvalidTOption
	}
	return nil
}

// setLRMargin sets the left and right margins
func (p *tparParser) setLRMargin(frame *Frame, setInitial bool) error {
	var tl, tr int
	if setInitial {
		tl = Screen.Defaults.MarginLeft
		tr = Screen.Defaults.MarginRight
	} else {
		tl = frame.MarginLeft
		tr = frame.MarginRight
	}
	var err error
	if tl, tr, err = p.getMargins(frame, 1, text.MaxStrLen, tl, tr, true); err != nil {
		return err
	}
	if tl < tr {
		if setInitial {
			Screen.Defaults.MarginLeft = tl
			Screen.Defaults.MarginRight = tr
		}
		frame.MarginLeft = tl
		frame.MarginRight = tr
	} else {
		return MsgLeftMarginGeRight
	}
	return nil
}

// setTBMargin sets the top and bottom margins
func (p *tparParser) setTBMargin(frame *Frame, setInitial bool) error {
	var tt, tb int
	if setInitial {
		tt = Screen.Defaults.MarginTop
		tb = Screen.Defaults.MarginBottom
	} else {
		tt = frame.MarginTop
		tb = frame.MarginBottom
	}
	var err error
	if tt, tb, err = p.getMargins(frame, 0, frame.ScrHeight, tt, tb, false); err != nil {
		return err
	}
	if tt+tb >= frame.ScrHeight {
		return MsgMarginOutOfRange
	}
	if setInitial {
		Screen.Defaults.MarginTop = tt
		Screen.Defaults.MarginBottom = tb
	}
	frame.MarginTop = tt
	frame.MarginBottom = tb
	return nil
}

// getMargins gets left/right or top/bottom margins from the tpar. lower and
// upper are the current values; it returns them updated with any values
// specified, and whether parsing succeeded.
func (p *tparParser) getMargins(
	frame *Frame,
	loBnd int,
	hiBnd int,
	lower int,
	upper int,
	lr bool,
) (int, int, error) {
	ch := p.nextChar()
	if ch != '(' {
		return lower, upper, MsgMarginSyntaxError
	}
	ch = p.nextChar()
	var err error
	if ch == '.' {
		if lr {
			lower = frame.Dot.Col
		} else {
			lower = frame.Dot.Line.ScrRowNr
		}
		ch = p.nextChar()
	} else if ch, lower, err = p.getMar(ch, loBnd, hiBnd, lower); err != nil {
		return lower, upper, err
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
		} else if ch, upper, err = p.getMar(ch, loBnd, hiBnd, upper); err != nil {
			return lower, upper, err
		}
	}
	if ch != ')' {
		return lower, upper, MsgMarginSyntaxError
	}
	return lower, upper, nil
}

// getMar gets a margin value from the tpar, if ch starts a number. It returns
// the next character and the margin, unchanged if ch is not a digit.
func (p *tparParser) getMar(ch byte, loBnd int, hiBnd int, margin int) (byte, int, error) {
	if ch >= '0' && ch <= '9' {
		p.pos--
		m, err := p.toInt()
		if err != nil {
			return ch, margin, err
		}
		if m < loBnd || m > hiBnd {
			return ch, margin, MsgMarginOutOfRange
		}
		ch = p.nextChar()
		margin = m
	}
	return ch, margin, nil
}

// This implements the \ED command. If frameName is empty, DefaultFrameName is
// used. It returns the selected (or newly created) frame and an ok flag
// indicating success.  FrameEdit does not update any global "current frame"
// variable as a side effect; callers must assign the returned *Frame
// themselves if they wish to make it the current frame.
func FrameEdit(returnFrame *Frame, frameName string) (*Frame, bool) {
	fname := frameName
	if fname == "" {
		fname = DefaultFrameName
	}

	ptr, oldp, found := Spans.locate(fname)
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
	fptr := NewFrame()
	sptr := &Span{}

	gptr := text.LineEOPCreate(fptr.Frame)

	Spans.Insert(sptr, oldp, ptr)
	sptr.Name = fname
	sptr.Frame = fptr
	sptr.MarkOne = nil
	sptr.MarkTwo = nil
	sptr.Code = nil

	sptr.MarkOne = text.MarkCreate(gptr.FirstLine, 1, sptr.MarkOne)
	sptr.MarkTwo = text.MarkCreate(gptr.LastLine, 1, sptr.MarkTwo)
	fptr.Dot = nil
	fptr.Dot = text.MarkCreate(gptr.FirstLine, Screen.Defaults.MarginLeft, fptr.Dot)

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
	fptr.GetTpar = text.TPar{}
	fptr.GetPatternPtr = nil
	fptr.EqsTpar = text.TPar{}
	fptr.EqsPatternPtr = nil
	fptr.Rep1Tpar = text.TPar{}
	fptr.RepPatternPtr = nil
	fptr.Rep2Tpar = text.TPar{}
	fptr.VerifyTpar = text.TPar{}

	gptr.LastLine.ChangeLength(NameLen + len(endOfFile))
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
func FrameKill(frame *Frame, c *Compiler, frameName string) error {
	sptr, found := Spans.Find(frameName)
	if !found || sptr.Frame == nil {
		return MsgNoSuchFrame
	}

	thisFrame := sptr.Frame
	if thisFrame == frame || thisFrame == Screen.Frame || thisFrame.Options.Has(text.OptSpecialFrame) {
		return MsgCantKillFrame
	}

	if thisFrame.InputFile != 0 || thisFrame.OutputFile != 0 {
		return MsgFrameHasFilesAttached
	}

	// Drop every ER back to this frame, and destroy every span into it.
	for span := range Spans.All() {
		if span.Frame != nil {
			if span.Frame.ReturnFrame == thisFrame {
				span.Frame.ReturnFrame = nil
			}
		} else if frameOf(span.MarkOne.Line.Group.Frame) == thisFrame {
			if err := Spans.Destroy(c, span); err != nil {
				return err
			}
		}
	}

	thisFrame.Span.Frame = nil
	if err := Spans.Destroy(c, thisFrame.Span); err != nil {
		return err
	}

	thisFrame.Dot = text.MarkDestroy(thisFrame.Dot)
	for i := 0; i <= text.MaxMarkNumber; i++ {
		thisFrame.Marks[i] = text.MarkDestroy(thisFrame.Marks[i])
	}

	ptr2 := thisFrame.LastGroup.LastLine.Prev()
	if ptr2 != nil {
		ptr1 := thisFrame.FirstGroup.FirstLine
		text.LinesExtract(ptr1, ptr2)
	}

	// Step 3b: Destroy the <eop> line
	thisFrame.FirstGroup = nil

	// Step 4: Dispose of the frame header and any pattern tables attached
	thisFrame.EqsPatternPtr = pattern.Release(thisFrame.EqsPatternPtr)
	thisFrame.GetPatternPtr = pattern.Release(thisFrame.GetPatternPtr)
	thisFrame.RepPatternPtr = pattern.Release(thisFrame.RepPatternPtr)

	return nil
}

// setmemory sets the memory allocation for the specified frame
func setmemory(frame *Frame, sz int, setInitial bool) error {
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
	return nil
}

// SetHeight sets the screen height for the frame
func (frame *Frame) SetHeight(sh int, setInitial bool) error {
	if sh >= 1 && sh <= terminal.TerminalInfo.Height {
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
		return nil
	}
	return MsgInvalidScreenHeight
}

// setwidth sets the screen width for the current frame
func setwidth(frame *Frame, wid int, setInitial bool) error {
	if wid >= 10 && wid <= terminal.TerminalInfo.Width {
		if setInitial {
			Screen.Defaults.ScrWidth = wid
		}
		frame.ScrWidth = wid
		return nil
	}
	return MsgScreenWidthInvalid
}

// showOptions displays the current frame options
func showOptions(frame *Frame) {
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
	if frame.Options.Has(text.OptAutoIndent) {
		ScreenWriteStr(0, "On")
	} else {
		ScreenWriteStr(0, "Off")
	}
	ScreenWriteln()
	ScreenWriteStr(4, "New Line              N       ")
	if frame.Options.Has(text.OptNewLine) {
		ScreenWriteStr(0, "On")
	} else {
		ScreenWriteStr(0, "Off")
	}
	ScreenWriteln()
	ScreenWriteStr(4, "Wrap at Right Margin  W       ")
	if frame.Options.Has(text.OptAutoWrap) {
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
func setOpt(frame *Frame, ch byte, seton bool, options *text.FrameOptions) error {
	switch ch {
	case 'S':
		showOptions(frame)
	case 'I':
		if seton {
			options.Set(text.OptAutoIndent)
		} else {
			options.Clear(text.OptAutoIndent)
		}
	case 'W':
		if seton {
			options.Set(text.OptAutoWrap)
		} else {
			options.Clear(text.OptAutoWrap)
		}
	case 'N':
		if seton {
			options.Set(text.OptNewLine)
		} else {
			options.Clear(text.OptNewLine)
		}
	default:
		return MsgUnknownOption
	}
	return nil
}

// setparam parses and sets frame parameters
func setparam(frame *Frame, request *text.TPar) error {
	p := newTparParser(request)
	ch := p.nextChar()
	for ch != 0 {
		setInitial := false
		if ch == '$' { // setting an initial value for a new frame
			setInitial = true
			ch = p.nextChar()
		}
		if p.nextChar() != '=' {
			return MsgOptionsSyntaxError
		}
		var err error
		switch ch {
		case 'O':
			err = p.setOptions(frame, setInitial)
		case 'S':
			var mem int
			if mem, err = p.toInt(); err == nil {
				err = setmemory(frame, mem, setInitial)
			}
		case 'H':
			var height int
			if height, err = p.toInt(); err == nil {
				err = frame.SetHeight(height, setInitial)
			}
		case 'W':
			var width int
			if width, err = p.toInt(); err == nil {
				err = setwidth(frame, width, setInitial)
			}
		case 'C':
			err = p.setCmdIntr()
		case 'T':
			err = p.setTabs(frame, setInitial)
		case 'M':
			err = p.setLRMargin(frame, setInitial)
		case 'V':
			err = p.setTBMargin(frame, setInitial)
		case 'K':
			err = p.setMode()
		default:
			return MsgInvalidParameterCode
		}
		if err != nil {
			return err
		}
		ch = p.nextChar()
		if ch != ',' && ch != 0 {
			return MsgSyntaxErrorInParamCmd
		}
		ch = p.nextChar()
	}
	return nil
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
func printOptions(options text.FrameOptions) {
	count := 1
	first := true
	ScreenWriteCh(0, ' ')
	if options.Has(text.OptAutoIndent) {
		displayOption('I', first)
		first = false
		count += 2
	}
	if options.Has(text.OptAutoWrap) {
		displayOption('W', first)
		first = false
		count += 2
	}
	if options.Has(text.OptNewLine) {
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

// Parameter handles the frame parameters (EP) command
func (frame *Frame) Parameter(tpar *text.TPar) error {
	request := text.TPar{}
	if err := TparGet1(frame, tpar, CmdFrameParameters, &request); err != nil {
		return err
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
		temp := frame.LastGroup.LastLine.Number() - 1
		ScreenWriteInt(temp, 9)
		ScreenWritelnClel()
		ScreenWriteStr(3, "Lines read from input file so far    =")
		ScreenWriteInt(frame.InputCount, 9)
		ScreenWritelnClel()
		ScreenWriteStr(3, "Current Line number in this frame    =")
		temp = frame.Dot.Line.Number()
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
		if terminal.LudwigMode == terminal.LudwigScreen {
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
			request.Str.ApplyN(text.ToUpper, request.Len, 1)
			if err := setparam(frame, &request); err != nil {
				Screen.Message(err)
				ScreenBeep()
			}
		}
		if TtControlC || request.Len == 0 {
			break
		}
	}
	return nil
}
