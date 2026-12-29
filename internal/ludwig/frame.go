// Creation/destruction, manipulation of Frames.

package ludwig

import (
	"bytes"
	"cmp"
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
// The range returned does not include the null line.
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
		} else if count <= 20 {
			// Stepping over a few lines avoids looking one up by its number.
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
		// A mark on this line or next to it, the usual case, needs no line numbers.
		if markLine == firstLine {
			firstLine = nil
		} else if markLine.Next() == firstLine {
			firstLine = markLine
			lastLine = markLine
		} else if markLine.Prev() == firstLine {
			lastLine = firstLine
		} else {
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

	minScreenWidth = 10

	// DefaultFrameName is the name of the frame a session starts in.
	DefaultFrameName = "LUDWIG"
)

// Messages from the frame and EP parameter commands.
const (
	MsgBadFormatInTabTable   text.Error = "Bad format for list of tab stops."
	MsgFrameHasFilesAttached text.Error = "Frame has files attached."
	MsgInvalidCmdIntroducer  text.Error = "Invalid command introducer."
	MsgInvalidScreenHeight   text.Error = "Invalid height for screen."
	MsgInvalidTOption        text.Error = "Invalid tab option."
	MsgInvalidRuler          text.Error = "Invalid ruler."
	MsgInvalidParameterCode  text.Error = "Invalid parameter code."
	MsgMarginOutOfRange      text.Error = "Margin out of range."
	MsgMarginSyntaxError     text.Error = "Margin syntax error."
	MsgNoSuchFrame           text.Error = "No such frame."
	MsgOutOfRangeTabValue    text.Error = "Invalid value for tab stop."
	MsgScreenWidthInvalid    text.Error = "Invalid screen width specified."
	MsgSpanOfThatNameExists  text.Error = "Span of that name already exists."
	MsgSyntaxErrorInOptions  text.Error = "Syntax error in options."
	MsgSyntaxErrorInParamCmd text.Error = "Syntax error in parameter command."
	MsgUnknownOption         text.Error = "Not a valid option."
	MsgModeError             text.Error = "Illegal mode specification -- must be O, C or I."
	MsgIndentError           text.Error = "Illegal indentation -- must be A, S or T."
	MsgMouseError            text.Error = "Illegal mouse specification -- must be ON or OFF."
	MsgUnrecognizedKeyName   text.Error = "Unrecognized key name."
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

// SetScreenOptions turns on, for new frames, the options that make editing on a
// screen work as users of other editors expect. They are not for batch mode,
// where N and I would change what ZC and SL do in existing procedures.
func SetScreenOptions() {
	for _, opt := range []text.FrameOptionsElts{
		text.OptBracketMatch, text.OptFindAsTyped, text.OptSearchMatches,
		text.OptAutoIndent, text.OptNewLine, text.OptTabKeyInserts,
		text.OptTrailingBlanks,
	} {
		Defaults.Options.Set(opt)
	}
}

// setOptions sets options on frame and Defaults.Options if requested
func (p *tparParser) setOptions(frame *Frame, setInitial bool) error {
	highlighting := false
	showedBlanks := frame.Options.Has(text.OptTrailingBlanks)
	err := p.eachOption(func(ch rune, seton bool) error {
		if ch == 'S' {
			if setInitial {
				showOptions("Options for new frames", Defaults.Options)
			} else {
				showOptions("Options for frame "+frame.Span.Name, frame.Options)
			}
			return nil
		}
		opt, ok := frameOptionNamed(ch)
		if !ok {
			return MsgUnknownOption
		}
		if setInitial {
			Defaults.Options.Put(opt.flag, seton)
		}
		frame.Options.Put(opt.flag, seton)
		highlighting = highlighting || ch == highlightLetter
		return nil
	})
	if frame.Options.Has(text.OptTrailingBlanks) != showedBlanks && terminal.LudwigMode == terminal.LudwigScreen {
		Screen.redraw()
	}
	if highlighting {
		return cmp.Or(err, applyHighlightOption(frame))
	}
	return err
}

// eachOption reads one option, or a list of them in parentheses, and calls set
// for each until it fails. An option after a minus sign is to be turned off.
func (p *tparParser) eachOption(set func(ch rune, seton bool) error) error {
	setNext := func(ch rune) error {
		if ch == '-' {
			return set(p.nextChar(), false)
		}
		return set(ch, true)
	}
	ch := p.nextChar()
	if ch != '(' {
		return setNext(ch)
	}
	for {
		err := setNext(p.nextChar())
		ch = p.nextChar()
		if ch != ',' && ch != ')' {
			return MsgSyntaxErrorInOptions
		}
		if err != nil || ch == ')' {
			return err
		}
	}
}

func (p *tparParser) setMode() {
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
	change := func(f func(tabs *tabStops)) {
		if setInitial {
			f(&Defaults.TabStops)
			Defaults.tabStopsFrom = chosenByUser
		}
		f(&frame.TabStops)
		frame.tabStopsFrom = chosenByUser
	}
	replace := func(with tabStops) {
		change(func(tabs *tabStops) { *tabs = with })
	}

	ch := p.nextChar()
	switch ch {
	case 'D': // default tabs
		replace(Defaults.RegularTabStops)

	case 'T': // template match
		change(func(tabs *tabStops) { *tabs = templateTabStops(frame.Dot.Line, tabs) })

	case 'I': // insert tabs
		if err := checkEditable(frame); err != nil {
			return err
		}
		tabs, left, right := &frame.TabStops, frame.MarginLeft, frame.MarginRight
		if setInitial {
			tabs, left, right = &Defaults.TabStops, Defaults.MarginLeft, Defaults.MarginRight
		}
		ruler := rulerText(tabs, left, right, text.MaxStrLen)
		firstLine := newTextLine(strings.TrimRight(ruler, " "))
		text.LinesInject([]*text.Line{firstLine}, frame.Dot.Line)
		frame.Dot = text.MarkCreate(firstLine, frame.Dot.Col, frame.Dot)
		frame.TextModified = true
		frame.Marks[text.MarkModified] = text.MarkCreate(firstLine, frame.Dot.Col, frame.Marks[text.MarkModified])

	case 'R': // Template Ruler
		if err := checkEditable(frame); err != nil {
			return err
		}
		stops, left, right, ok := parseRuler(frame.Dot.Line)
		if !ok {
			return MsgInvalidRuler
		}
		replace(listedTabStops(stops...))
		if setInitial {
			Defaults.MarginLeft, Defaults.MarginRight = left, right
		}
		frame.MarginLeft, frame.MarginRight = left, right

		firstLine := frame.Dot.Line
		dotCol := frame.Dot.Col
		text.MarksSqueeze(firstLine, 1, firstLine.Next(), 1)
		text.LinesExtract(firstLine, firstLine)
		frame.Dot.Col = dotCol

	case 'S', 'C': // Set or clear tab
		if frame.Dot.Col == text.MaxStrLenP {
			return MsgOutOfRangeTabValue
		}
		change(func(tabs *tabStops) { tabs.set(frame.Dot.Col, ch == 'S') })

	case 'W': // Regular width tabs
		if w, err := p.toInt(); err == nil && w > 1 {
			replace(regularTabStops(w))
		} else if err != nil {
			return err
		} else {
			return text.ErrQuiet
		}

	case '(': // multi-columns specified
		var stops []int
		for {
			n, err := p.toInt()
			if err != nil {
				return MsgBadFormatInTabTable
			}
			if n < 1 || n > text.MaxStrLen {
				return MsgOutOfRangeTabValue
			}
			stops = append(stops, n)
			ch = p.nextChar()
			if ch != ',' && ch != ')' {
				return MsgBadFormatInTabTable
			}
			if ch == ')' {
				break
			}
		}
		replace(listedTabStops(stops...))

	default:
		return MsgInvalidTOption
	}
	return nil
}

// templateTabStops returns a stop at the start of each word on line. If line
// is empty it returns only the stop old has at column 1, if any: such a line
// says nothing about that column.
func templateTabStops(line *text.Line, old *tabStops) tabStops {
	if line.Used == 0 {
		var stops tabStops
		stops.set(1, old.has(1))
		return stops
	}
	var stops []int
	last := ' '
	for col := 1; col <= line.Used; col++ {
		ch := line.Str.Get(col)
		if ch != ' ' && last == ' ' {
			stops = append(stops, col)
		}
		last = ch
	}
	return listedTabStops(stops...)
}

// parseRuler reads a ruler line, on which T, L and R mark tab stops, all of
// them, and the left and right margins. ok is false unless it has one of each
// margin, the left first, and no other characters.
func parseRuler(line *text.Line) (stops []int, left, right int, ok bool) {
	for col := 1; col <= line.Used; col++ {
		ch := unicode.ToUpper(line.Str.Get(col))
		switch {
		case ch == ' ':
			continue
		case ch == 'L' && left == 0 && right == 0:
			left = col
		case ch == 'R' && left != 0 && right == 0:
			right = col
		case ch != 'T':
			return nil, 0, 0, false
		}
		stops = append(stops, col)
	}
	return stops, left, right, right != 0
}

// rulerText marks the margins with L and R, and other tab stops with T, in the
// first width columns.
func rulerText(tabs *tabStops, left, right, width int) string {
	ruler := bytes.Repeat([]byte{' '}, width)
	for col := tabs.next(0, 1); col <= width; col = tabs.next(col, 1) {
		ruler[col-1] = 'T'
	}
	if left <= width {
		ruler[left-1] = 'L'
	}
	if right <= width {
		ruler[right-1] = 'R'
	}
	return string(ruler)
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
	fptr.Indent = Defaults.Indent
	fptr.tabStopsFrom = Defaults.tabStopsFrom
	fptr.indentFrom = Defaults.indentFrom
	fptr.TabWidth = FileData.TabWidth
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

// removeLines empties the frame, leaving its marks at the end.
func (frame *Frame) removeLines() {
	if last := frame.LastLine().Prev(); last != nil {
		text.MarksSqueeze(frame.FirstLine(), 1, frame.LastLine(), 1)
		text.LinesExtract(frame.FirstLine(), last)
	}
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
func setmemory(frame *Frame, sz int, setInitial bool) {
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
	if wid >= minScreenWidth && wid <= terminal.TerminalInfo.Width {
		if setInitial {
			Defaults.ScrWidth = wid
		}
		frame.ScrWidth = wid
		return nil
	}
	return MsgScreenWidthInvalid
}

// showOptions shows each frame option and whether options has it, under
// heading, until a key is pressed.
func showOptions(heading string, options text.FrameOptions) {
	Screen.unload()
	screenHome(true)
	screenWriteLines(
		"    "+heading,
		"",
		"    Ludwig Option         Code    State",
		"    --------------------  ----    -----",
		"",
		"    Show current options  S",
	)
	for _, opt := range frameOptions {
		screenWriteLines(fmt.Sprintf("    %-22s%c       %s", opt.name, opt.letter, onOff(options.Has(opt.flag))))
	}
	screenWriteln()
	Screen.pause()
	screenHome(true) // wipe out the display
}

// frameOption is a frame option as EP's O parameter names it.
type frameOption struct {
	letter rune
	flag   text.FrameOptionsElts
	name   string
}

const highlightLetter = 'H'

// frameOptions lists the frame options, in the order EP and EP'O=S'
// display them.
var frameOptions = []frameOption{
	{'B', text.OptBracketMatch, "Matching Brackets"},
	{'F', text.OptFindAsTyped, "Find as Typed"},
	{'G', text.OptSearchMatches, "Search Matches"},
	{highlightLetter, text.OptHighlight, "Syntax Highlighting"},
	{'I', text.OptAutoIndent, "Auto-indenting"},
	{'L', text.OptLineNumbers, "Line Numbers"},
	{'N', text.OptNewLine, "New Line"},
	{'T', text.OptTabKeyInserts, "Tab Key Inserts Space"},
	{'V', text.OptTrailingBlanks, "View Trailing Blanks"},
	{'W', text.OptAutoWrap, "Wrap at Right Margin"},
}

// frameOptionNamed returns the frame option whose letter is ch.
func frameOptionNamed(ch rune) (frameOption, bool) {
	for _, opt := range frameOptions {
		if opt.letter == ch {
			return opt, true
		}
	}
	return frameOption{}, false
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
			return MsgSyntaxErrorInOptions
		}
		var err error
		switch ch {
		case 'O':
			err = p.setOptions(frame, setInitial)
		case 'S':
			var mem int
			if mem, err = p.toInt(); err == nil {
				setmemory(frame, mem, setInitial)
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
		case 'I':
			err = p.setIndent(frame, setInitial)
		case 'M':
			err = p.setLRMargin(frame, setInitial)
		case 'V':
			err = p.setTBMargin(frame, setInitial)
		case 'K':
			p.setMode()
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

// showParameters writes the EP display: frame's counts, then each of its
// parameters beside its default, then its margins and tab stops as a ruler, and then the command that
// keeps its options.
func (frame *Frame) showParameters() {
	version := "Ludwig " + ludwigVersion
	lines := []string{
		fmt.Sprintf(" %s     Parameters      Frame: %.*s", version, nameLen, frame.Span.Name),
		fmt.Sprintf(" %s     ==========      =====", strings.Repeat("=", len(version))),
		fmt.Sprintf("   Unused  memory available in frame   =%*d", epNumberWidth, frame.SpaceLeft),
		fmt.Sprintf("   The number of lines in this frame   =%*d", epNumberWidth, frame.LastLine().Number()-1),
		fmt.Sprintf("   Lines read from input file so far   =%*d", epNumberWidth, frame.InputCount),
		fmt.Sprintf("   Current Line number in this frame   =%*d", epNumberWidth, frame.Dot.Line.Number()),
		"",
		fmt.Sprintf("%9s%-54s%s", "", "Parameters   (FF shows the file's settings)", "Defaults"),
		fmt.Sprintf("%9s%-54s%s", "", "----------", "--------"),
		epSetting("Keyboard Mode", 'K', keyboardModeNames[editMode]+" Mode", nil),
	}
	if terminal.LudwigMode == terminal.LudwigScreen {
		lines = append(lines,
			epSetting("Command introducer", 'C', commandIntroducerName(), nil),
			epSetting("Mouse (clicks and the wheel)", 'P', onOff(mouseReporting), nil),
		)
	}
	keep := ""
	if command := frame.commandToKeep(); command != "" && terminal.LudwigMode == terminal.LudwigScreen {
		keep = "   To keep in ~/.ludwigrc: " + command
	}
	lines = append(lines,
		epSetting("Maximum memory available in frame", 'S', frame.SpaceLimit, FileData.Space),
		epSetting("Screen height  (lines displayed)", 'H', frame.ScrHeight, Defaults.ScrHeight),
		epSetting("Screen width   (characters)", 'W', frame.ScrWidth, Defaults.ScrWidth),
		epSetting("Editing options", 'O', optionList(frame.Options), optionList(Defaults.Options)),
		epSetting("Horizontal margins", 'M', marginPair(frame.MarginLeft, frame.MarginRight),
			marginPair(Defaults.MarginLeft, Defaults.MarginRight)),
		epSetting("Vertical margins", 'V', marginPair(frame.MarginTop, frame.MarginBottom),
			marginPair(Defaults.MarginTop, Defaults.MarginBottom)),
		epSetting("Indentation", 'I', frame.indentName(), indentNames[Defaults.Indent]),
		epSetting("Tab settings", 'T', "", nil),
		rulerText(&frame.TabStops, frame.MarginLeft, frame.MarginRight, frame.ScrWidth),
		keep,
	)
	screenWriteLines(lines...)
}

// epSetting is a line of the EP display: a parameter's name and letter, its
// value, and its default unless that is nil. A number is right-aligned in
// epNumberWidth columns, and anything else follows a space.
func epSetting(name string, letter rune, value, deflt any) string {
	line := fmt.Sprintf("   %-34s%c =", name, letter)
	if _, number := value.(int); !number {
		line += " "
	}
	line += epValue(value)
	if deflt != nil {
		line = fmt.Sprintf("%-59s -- %s", line, epValue(deflt))
	}
	return line
}

func epValue(v any) string {
	if n, ok := v.(int); ok {
		return fmt.Sprintf("%*d", epNumberWidth, n)
	}
	return fmt.Sprint(v)
}

var keyboardModeNames = map[keyboardMode]string{
	modeOvertype: "Overtype",
	modeInsert:   "Insert",
	modeCommand:  "Command",
}

func commandIntroducerName() string {
	if name, found := userKeyCodeToName(CommandIntroducer); found {
		return name
	}
	return string(rune(byte(CommandIntroducer)))
}

func onOff(on bool) string {
	if on {
		return "On"
	}
	return "Off"
}

// optionList lists the letters of the options set, as EP's O parameter
// takes them.
func optionList(options text.FrameOptions) string {
	var letters []string
	for _, opt := range frameOptions {
		if options.Has(opt.flag) {
			letters = append(letters, string(opt.letter))
		}
	}
	if len(letters) == 0 {
		return "  None"
	}
	return "(" + strings.Join(letters, ",") + ")"
}

func marginPair(m1, m2 int) string {
	return fmt.Sprintf("(%d,%d)", m1, m2)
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

	Screen.unload()
	screenHome(true)
	help := helpWithSettings(frame.readParameters)
	help.keptAs = ParamPrompt
	for {
		screenHome(false) // Don't clear the screen here!
		frame.showParameters()
		request.Str, request.Len = Screen.getLineP(frame, newValues, 1, 1, help)
		help.ShowLast = false
		if request.Len > 0 {
			request.Str.ApplyN(unicode.ToUpper, request.Len, 1)
			if err := setparam(frame, &request); err != nil {
				ShowMessage(err)
				ScreenBeep()
				help.ShowLast = true
			}
		}
		if terminal.Interrupted() || request.Len == 0 {
			break
		}
	}
	return nil
}
