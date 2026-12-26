// Creation/destruction, manipulation of Frames.

package ludwig

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// computeLineRange returns the range of lines specified by the REPT/COUNT pair.
// The final result is false if the range does not exist.
// firstLine is nil if the range is empty.
// The range returned WILL NOT include the null line.
// mark is the mark a LeadParamMarker names, and is not used otherwise.
func computeLineRange(
	frame *Frame,
	rept LeadParam,
	count int,
	mark *text.Mark,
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
			lastLine = frame.LastLine().Prev()
		}

	case LeadParamNIndef:
		lastLine = frame.Dot.Line.Prev()
		if lastLine == nil {
			firstLine = nil
		} else {
			firstLine = frame.FirstLine()
		}

	case LeadParamMarker:
		markLine := mark.Line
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
	// MaxSpace is the largest a frame's space, its S parameter, may be set.
	// The space decides how much of a file is read into the frame at once.
	MaxSpace = 1_000_000_000

	// defaultSpace is a new frame's space unless -s or EP $S sets another.
	defaultSpace = 100_000_000

	// epNumberWidth is the width of the numbers EP shows, enough for
	// MaxSpace.
	epNumberWidth = 10

	// DefaultFrameName is the name of the frame a session starts in.
	DefaultFrameName = "LUDWIG"
)

// Messages from the frame and EP parameter commands.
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
	MsgMouseError            text.Error = "Illegal Mouse specification -- must be ON or OFF"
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
func (p *tparParser) nextChar() rune {
	for (p.pos < p.request.Len) && (p.request.Str.Get(p.pos) == ' ') {
		p.pos++
	}
	var ch rune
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
	n, next, err := tparToInt(p.request, p.pos)
	p.pos = next
	return n, err
}

// setOptions sets options on frame and Defaults.Options if requested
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
				setOpt(frame, ch, seton, &Defaults.Options)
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
		setOpt(frame, ch, seton, &Defaults.Options)
	}
	return setOpt(frame, ch, seton, &frame.Options)
}

func (p *tparParser) setMode() error {
	ch := p.nextChar()
	switch ch {
	case 'I':
		editMode = modeInsert
	case 'O':
		editMode = modeOvertype
	case 'C':
		editMode = modeCommand
	default:
		// The original reports the bad mode but leaves the mode alone and
		// treats the command as successful, so the message is shown here
		// rather than returned.
		ShowMessage(MsgModeError)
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
				keyName.WriteRune(p.request.Str.Get(p.pos))
				p.pos++
			}
		}
		keyNameStr := keyName.String()

		if utf8.RuneCountInString(keyNameStr) == 1 {
			ch, _ := utf8.DecodeRuneInString(keyNameStr)
			// Characters beyond Latin-1 can be typed only as text, never as
			// a key with a binding.
			if ch > text.MaxBindableChar || !text.IsDelimiter(ch) {
				return MsgInvalidCmdIntroducer
			}
			CommandIntroducer = int(ch)
		} else if keyCode, found := userKeyNameToCode(keyNameStr); !found {
			return MsgUnrecognizedKeyName
		} else if _, isIntroducer := keyIntroducers[keyCode]; isIntroducer {
			return MsgInvalidCmdIntroducer
		} else {
			CommandIntroducer = keyCode
		}
		terminal.NewIntroducer(CommandIntroducer)
		return nil
	}
	return MsgScreenModeOnly
}

// setMouse turns the reporting of clicks and the wheel on or off, from ON
// or OFF up to the next comma.
func (p *tparParser) setMouse() error {
	var word strings.Builder
	for p.pos <= p.request.Len && p.request.Str.Get(p.pos) != ',' {
		word.WriteRune(unicode.ToUpper(p.request.Str.Get(p.pos)))
		p.pos++
	}
	switch strings.TrimSpace(word.String()) {
	case "ON":
		SetMouseReporting(true)
	case "OFF":
		SetMouseReporting(false)
	default:
		return MsgMouseError
	}
	return nil
}

// setTabs sets tab stops for the current frame
func (p *tparParser) setTabs(frame *Frame, setInitial bool) error {
	ch := p.nextChar()
	switch ch {
	case 'D': // default tabs
		if setInitial {
			Defaults.TabStops = Defaults.RegularTabStops
		}
		frame.TabStops = Defaults.RegularTabStops

	case 'T': // template match
		if frame.Dot.Line.Used > 0 {
			ts := frame.Dot.Line.Str.Get(1) != ' '
			if setInitial {
				Defaults.TabStops[1] = ts
			}
			frame.TabStops[1] = ts
		}
		for i := 2; i <= frame.Dot.Line.Used; i++ {
			chi := frame.Dot.Line.Str.Get(i)
			chim1 := frame.Dot.Line.Str.Get(i - 1)
			if setInitial {
				Defaults.TabStops[i] = (chi != ' ') && (chim1 == ' ')
			}
			frame.TabStops[i] = (chi != ' ') && (chim1 == ' ')
		}
		for i := frame.Dot.Line.Used + 1; i <= text.MaxStrLen; i++ {
			if setInitial {
				Defaults.TabStops[i] = false
			}
			frame.TabStops[i] = false
		}

	case 'I': // insert tabs
		firstLine := text.NewLine()
		firstLine.ChangeLength(text.MaxStrLen)
		if setInitial {
			for i := 1; i <= text.MaxStrLen; i++ {
				if Defaults.TabStops[i] {
					firstLine.Str.Set(i, 'T')
				}
			}
			firstLine.Str.Set(Defaults.MarginLeft, 'L')
			firstLine.Str.Set(Defaults.MarginRight, 'R')
		} else {
			for i := 1; i <= text.MaxStrLen; i++ {
				if frame.TabStops[i] {
					firstLine.Str.Set(i, 'T')
				}
			}
			firstLine.Str.Set(frame.MarginLeft, 'L')
			firstLine.Str.Set(frame.MarginRight, 'R')
		}
		// Calculate used length
		firstLine.Used = firstLine.Str.TrimmedLen(' ', text.MaxStrLen)
		text.LinesInject([]*text.Line{firstLine}, frame.Dot.Line)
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
			chi := unicode.ToUpper(frame.Dot.Line.Str.Get(i))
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
			chi := unicode.ToUpper(frame.Dot.Line.Str.Get(i))
			if setInitial {
				Defaults.TabStops[i] = (chi != ' ')
			}
			frame.TabStops[i] = (chi != ' ')
			switch chi {
			case 'L':
				if setInitial {
					Defaults.MarginLeft = i
				}
				frame.MarginLeft = i
			case 'R':
				if setInitial {
					Defaults.MarginRight = i
				}
				frame.MarginRight = i
			}
			i++
		}
		for j := frame.Dot.Line.Used + 1; j <= text.MaxStrLen; j++ {
			if setInitial {
				Defaults.TabStops[j] = false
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
			Defaults.TabStops[frame.Dot.Col] = true
		}
		frame.TabStops[frame.Dot.Col] = true

	case 'C': // Clear tab
		if frame.Dot.Col == text.MaxStrLenP {
			return MsgOutOfRangeTabValue
		}
		if setInitial {
			Defaults.TabStops[frame.Dot.Col] = false
		}
		frame.TabStops[frame.Dot.Col] = false

	case 'W': // Regular width tabs
		if w, err := p.toInt(); err == nil && w > 1 {
			var temptab tabArray
			temptab[0] = true
			temptab[text.MaxStrLenP] = true
			for i := 1; i <= text.MaxStrLen; i++ {
				if i%w == 1 {
					temptab[i] = true
				}
			}
			if setInitial {
				Defaults.TabStops = temptab
			}
			frame.TabStops = temptab
		} else if err != nil {
			return err
		} else {
			return text.ErrQuiet
		}

	case '(': // multi-columns specified
		var temptab tabArray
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
			Defaults.TabStops = temptab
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
		tl = Defaults.MarginLeft
		tr = Defaults.MarginRight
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
			Defaults.MarginLeft = tl
			Defaults.MarginRight = tr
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
		tt = Defaults.MarginTop
		tb = Defaults.MarginBottom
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
		Defaults.MarginTop = tt
		Defaults.MarginBottom = tb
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
			lower = frame.Dot.Line.ScrRowNr()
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
				upper = frame.ScrHeight - frame.Dot.Line.ScrRowNr()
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
func (p *tparParser) getMar(ch rune, loBnd int, hiBnd int, margin int) (rune, int, error) {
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

// FrameEdit implements the ED command. If frameName is empty, DefaultFrameName is
// used. It returns the selected (or newly created) frame and an ok flag
// indicating success.  FrameEdit does not update any global "current frame"
// variable as a side effect; callers must assign the returned *Frame
// themselves if they wish to make it the current frame.
func FrameEdit(returnFrame *Frame, frameName string) (*Frame, bool) {
	fname := frameName
	if fname == "" {
		fname = DefaultFrameName
	}

	ptr, oldp, found := spans.locate(fname)
	if found {
		if ptr.Frame != nil {
			if ptr.Frame != returnFrame {
				ptr.Frame.ReturnFrame = returnFrame
			}
			return ptr.Frame, true
		}
		ShowMessage(MsgSpanOfThatNameExists)
		return nil, false
	}

	// No Span/Frame of that name exists, create one.
	fptr := newFrame()
	sptr := &Span{}

	eop := fptr.CreateEOP()

	spans.insert(sptr, oldp, ptr)
	sptr.Name = fname
	sptr.Frame = fptr
	sptr.MarkOne = nil
	sptr.MarkTwo = nil
	sptr.Code = nil

	sptr.MarkOne = text.MarkCreate(eop, 1, sptr.MarkOne)
	sptr.MarkTwo = text.MarkCreate(eop, 1, sptr.MarkTwo)
	fptr.Dot = nil
	fptr.Dot = text.MarkCreate(eop, Defaults.MarginLeft, fptr.Dot)

	// Initialize frame object
	fptr.Marks = Defaults.Marks
	fptr.ScrHeight = Defaults.ScrHeight
	fptr.ScrWidth = Defaults.ScrWidth
	fptr.ScrOffset = Defaults.ScrOffset
	fptr.ScrDotLine = 1
	fptr.Span = sptr
	fptr.ReturnFrame = returnFrame
	fptr.InputCount = 0
	fptr.SpaceLimit = FileData.Space
	fptr.SpaceLeft = FileData.Space
	fptr.TextModified = false
	fptr.History = text.NewHistory()
	fptr.MarginLeft = Defaults.MarginLeft
	fptr.MarginRight = Defaults.MarginRight
	fptr.MarginTop = Defaults.MarginTop
	fptr.MarginBottom = Defaults.MarginBottom
	fptr.TabStops = Defaults.TabStops
	fptr.Options = Defaults.Options
	fptr.GetTpar = text.TPar{}
	fptr.GetPatternPtr = nil
	fptr.EqsTpar = text.TPar{}
	fptr.EqsPatternPtr = nil
	fptr.Rep1Tpar = text.TPar{}
	fptr.RepPatternPtr = nil
	fptr.Rep2Tpar = text.TPar{}
	fptr.VerifyTpar = text.TPar{}

	eop.ChangeLength(nameLen + len(endOfFile))
	// Copy end-of-file message and frame name
	lineLen := eop.Len()
	eop.Str.FillCopyString(endOfFile, 1, lineLen, ' ')
	eofLen := len(endOfFile) + 1
	eop.Str.FillCopyString(fname, eofLen, lineLen-eofLen, ' ')
	eop.Used = 0 // Special feature of the NULL line!
	return fptr, true
}

// MakeSpecial marks one of the editor's own frames, which cannot be killed
// and keep no history: the editor refills COMMAND and HEAP itself, and OOPS
// holds what other frames lose.
func (frame *Frame) MakeSpecial() {
	frame.Options.Set(text.OptSpecialFrame)
	frame.History = nil
}

// frameKill destroys the specified frame.
// You can't kill frame C or OOPS or the current frame.
func frameKill(frame *Frame, c *compiler, frameName string) error {
	sptr, found := spans.find(frameName)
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
	for span := range spans.all() {
		if span.Frame != nil {
			if span.Frame.ReturnFrame == thisFrame {
				span.Frame.ReturnFrame = nil
			}
		} else if frameOf(span.MarkOne.Line.Frame()) == thisFrame {
			if err := spans.destroy(c, span); err != nil {
				return err
			}
		}
	}

	thisFrame.Span.Frame = nil
	if err := spans.destroy(c, thisFrame.Span); err != nil {
		return err
	}
	thisFrame.History = nil

	thisFrame.Dot = text.MarkDestroy(thisFrame.Dot)
	for i := 0; i <= text.MaxMarkNumber; i++ {
		thisFrame.Marks[i] = text.MarkDestroy(thisFrame.Marks[i])
	}

	ptr2 := thisFrame.LastLine().Prev()
	if ptr2 != nil {
		ptr1 := thisFrame.FirstLine()
		text.LinesExtract(ptr1, ptr2)
	}

	// Step 3b: Destroy the <eop> line
	thisFrame.DestroyEOP()

	// Step 4: Dispose of the frame header and any pattern tables attached
	thisFrame.EqsPatternPtr = nil
	thisFrame.GetPatternPtr = nil
	thisFrame.RepPatternPtr = nil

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
			Defaults.ScrHeight = sh
		}
		frame.ScrHeight = sh
		band := sh / 6
		if setInitial {
			Defaults.MarginTop = band
		}
		frame.MarginTop = band
		if setInitial {
			Defaults.MarginBottom = band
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
			Defaults.ScrWidth = wid
		}
		frame.ScrWidth = wid
		return nil
	}
	return MsgScreenWidthInvalid
}

// showOptions displays the current frame options
func showOptions(frame *Frame) {
	Screen.unload()
	screenHome(true)
	screenWriteStr(0, "    Ludwig Option         Code    State")
	screenWriteln()
	screenWriteStr(0, "    --------------------  ----    -----")
	screenWriteln()
	screenWriteln()
	screenWriteStr(4, "Show current options  S")
	screenWriteln()
	screenWriteStr(4, "Auto-indenting        I       ")
	if frame.Options.Has(text.OptAutoIndent) {
		screenWriteStr(0, "On")
	} else {
		screenWriteStr(0, "Off")
	}
	screenWriteln()
	screenWriteStr(4, "New Line              N       ")
	if frame.Options.Has(text.OptNewLine) {
		screenWriteStr(0, "On")
	} else {
		screenWriteStr(0, "Off")
	}
	screenWriteln()
	screenWriteStr(4, "Wrap at Right Margin  W       ")
	if frame.Options.Has(text.OptAutoWrap) {
		screenWriteStr(0, "On")
	} else {
		screenWriteStr(0, "Off")
	}
	screenWriteln()
	screenWriteStr(4, "Line Numbers          L       ")
	if frame.Options.Has(text.OptLineNumbers) {
		screenWriteStr(0, "On")
	} else {
		screenWriteStr(0, "Off")
	}
	screenWriteln()
	screenWriteStr(4, "Matching Brackets     B       ")
	if frame.Options.Has(text.OptBracketMatch) {
		screenWriteStr(0, "On")
	} else {
		screenWriteStr(0, "Off")
	}
	screenWriteln()
	screenWriteStr(4, "Search Matches        G       ")
	if frame.Options.Has(text.OptSearchMatches) {
		screenWriteStr(0, "On")
	} else {
		screenWriteStr(0, "Off")
	}
	screenWriteln()
	screenWriteln()
	Screen.pause()
	screenHome(true) // wipe out the display
}

// setOpt sets a single option
func setOpt(frame *Frame, ch rune, seton bool, options *text.FrameOptions) error {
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
	case 'L':
		if seton {
			options.Set(text.OptLineNumbers)
		} else {
			options.Clear(text.OptLineNumbers)
		}
	case 'B':
		if seton {
			options.Set(text.OptBracketMatch)
		} else {
			options.Clear(text.OptBracketMatch)
		}
	case 'G':
		if seton {
			options.Set(text.OptSearchMatches)
		} else {
			options.Clear(text.OptSearchMatches)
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
		case 'P':
			err = p.setMouse()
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
		screenWriteCh(0, '(')
	} else {
		screenWriteCh(0, ',')
	}
	screenWriteCh(0, ch)
}

// printOptions prints the frame options
func printOptions(options text.FrameOptions) {
	count := 1
	first := true
	screenWriteCh(0, ' ')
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
	if options.Has(text.OptLineNumbers) {
		displayOption('L', first)
		first = false
		count += 2
	}
	if options.Has(text.OptBracketMatch) {
		displayOption('B', first)
		first = false
		count += 2
	}
	if options.Has(text.OptSearchMatches) {
		displayOption('G', first)
		first = false
		count += 2
	}
	if first {
		s := "  None    "
		screenWriteStr(0, s)
		count += len(s)
	} else {
		screenWriteCh(0, ')')
		count++
	}
	// Pad to 14 characters
	if count < 14 {
		screenWriteStr(0, strings.Repeat(" ", 14-count))
	}
}

// printMargins prints margin values
func printMargins(m1 int, m2 int) {
	s := fmt.Sprintf(" (%d,%d)", m1, m2)
	screenWriteStr(0, fmt.Sprintf("%-14s", s))
}

// parameter handles the frame parameters (EP) command
func (frame *Frame) parameter(tpar *text.TPar) error {
	request := text.TPar{}
	if err := tparGet1(frame, tpar, CmdFrameParameters, &request); err != nil {
		return err
	}
	if request.Len > 0 {
		return setparam(frame, &request)
	}

	// Display parameters and stats
	Screen.unload()
	screenHome(true)
	for {
		screenHome(false) // Don't clear the screen here!
		screenWriteStr(0, " Ludwig ")
		screenWriteStr(0, ludwigVersion)
		screenWriteStr(5, "Parameters      Frame: ")
		screenWriteNameStr(0, frame.Span.Name, nameLen)
		screenWritelnClel()
		screenWriteStr(1, strings.Repeat("=", 7+len(ludwigVersion)))
		screenWriteStr(0, "     ==========      =====")
		screenWritelnClel()
		screenWritelnClel()
		screenWriteStr(3, "Unused  memory available in frame    =")
		screenWriteInt(frame.SpaceLeft, epNumberWidth)
		screenWritelnClel()
		screenWriteStr(3, "The number of lines in this frame    =")
		temp := frame.LastLine().Number() - 1
		screenWriteInt(temp, epNumberWidth)
		screenWritelnClel()
		screenWriteStr(3, "Lines read from input file so far    =")
		screenWriteInt(frame.InputCount, epNumberWidth)
		screenWritelnClel()
		screenWriteStr(3, "Current Line number in this frame    =")
		temp = frame.Dot.Line.Number()
		screenWriteInt(temp, epNumberWidth)
		screenWritelnClel()
		screenWritelnClel()
		screenWriteStr(9, "Parameters")
		screenWriteStr(41, "Defaults")
		screenWritelnClel()
		screenWriteStr(9, "----------")
		screenWriteStr(41, "--------")
		screenWritelnClel()
		screenWriteStr(3, "Keyboard Mode                      K =")
		switch editMode {
		case modeOvertype:
			screenWriteStr(1, "Overtype Mode")
		case modeInsert:
			screenWriteStr(1, "Insert Mode")
		case modeCommand:
			screenWriteStr(1, "Command Mode")
		}
		screenWritelnClel()
		if terminal.LudwigMode == terminal.LudwigScreen {
			screenWriteStr(3, "Command introducer                 C = ")
			if keyName, found := userKeyCodeToName(CommandIntroducer); found {
				screenWriteStr(0, keyName)
			} else {
				screenWriteCh(0, byte(CommandIntroducer))
			}
			screenWritelnClel()
			screenWriteStr(3, "Mouse (clicks and the wheel)       P = ")
			if mouseReporting {
				screenWriteStr(0, "On")
			} else {
				screenWriteStr(0, "Off")
			}
			screenWritelnClel()
		}
		screenWriteStr(3, "Maximum memory available in frame  S =")
		screenWriteInt(frame.SpaceLimit, epNumberWidth)
		screenWriteStr(5, "  --  ")
		screenWriteInt(FileData.Space, epNumberWidth)
		screenWritelnClel()
		screenWriteStr(3, "Screen height  (lines displayed)   H =")
		screenWriteInt(frame.ScrHeight, epNumberWidth)
		screenWriteStr(5, "  --  ")
		screenWriteInt(Defaults.ScrHeight, epNumberWidth)
		screenWritelnClel()
		screenWriteStr(3, "Screen width   (characters)        W =")
		screenWriteInt(frame.ScrWidth, epNumberWidth)
		screenWriteStr(5, "  --  ")
		screenWriteInt(Defaults.ScrWidth, epNumberWidth)
		screenWritelnClel()
		screenWriteStr(3, "Editing options                    O =")
		printOptions(frame.Options)
		screenWriteStr(0, "  --  ")
		printOptions(Defaults.Options)
		screenWritelnClel()
		screenWriteStr(3, "Horizontal margins                 M =")
		printMargins(frame.MarginLeft, frame.MarginRight)
		screenWriteStr(0, "  --  ")
		printMargins(Defaults.MarginLeft, Defaults.MarginRight)
		screenWritelnClel()
		screenWriteStr(3, "Vertical margins                   V =")
		printMargins(frame.MarginTop, frame.MarginBottom)
		screenWriteStr(0, "  --  ")
		printMargins(Defaults.MarginTop, Defaults.MarginBottom)
		screenWritelnClel()
		screenWriteStr(3, "Tab settings                       T =")
		screenWritelnClel()
		for i := 1; i <= frame.ScrWidth; i++ {
			if i == frame.MarginLeft {
				screenWriteCh(0, 'L')
			} else if i == frame.MarginRight {
				screenWriteCh(0, 'R')
			} else if frame.TabStops[i] {
				screenWriteCh(0, 'T')
			} else {
				screenWriteCh(0, ' ')
			}
		}
		screenWriteln()
		screenWritelnClel()
		request.Str, request.Len = Screen.getLineP(frame, newValues, 1, 1)
		if request.Len > 0 {
			request.Str.ApplyN(unicode.ToUpper, request.Len, 1)
			if err := setparam(frame, &request); err != nil {
				ShowMessage(err)
				ScreenBeep()
			}
		}
		if terminal.Interrupted() || request.Len == 0 {
			break
		}
	}
	return nil
}
