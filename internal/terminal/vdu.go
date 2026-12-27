// This module does all the complex control of the VDU type screens that
// Ludwig demands.

//               The terminal primitives are behind the Terminal interface,
//               so that screen handling can be tested without a real
//               terminal. tcellTerminal (tcell.go) is the real
//               implementation; tests use fakeTerminal.
//
//               The Vdu* functions are the rest of Ludwig's view of the
//               terminal. Most are thin wrappers over a Terminal method.
//               Those built out of several primitives are implemented
//               here, so that tests exercise them.

package terminal

import (
	"strings"
	"sync/atomic"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/width"

	"ludwig-go/internal/text"
)

// Attr is a display attribute passed to Terminal.SetAttr.
type Attr int

// The display attributes: normal, bold, dim and reverse.
const (
	AttrNormal Attr = iota
	attrBold
	attrDim
	attrReverse
)

// currentAttr is the attribute last chosen by Bold, Dim or Normal, which
// output goes back to after a stand-in character is drawn in reverse.
var currentAttr = AttrNormal

// Terminal is the set of primitive operations Ludwig needs from a terminal.
// Coordinates are 1-based, as they are throughout Ludwig.
type Terminal interface {
	// Start opens the terminal. It returns the terminal's name and size, and
	// whether the terminal was opened. If it was not, the TermInfo still
	// holds usable defaults for batch mode, unless there is a terminal that
	// cannot be driven, which is reported in the error.
	Start() (TermInfo, bool, error)

	// InitColors sets up the colours of a theme, or of the default theme
	// if theme is empty, and returns how to draw syntax, or nil if the
	// terminal cannot show colours. An unknown theme is reported in the
	// error, and the default used instead.
	InitColors(theme string) (*Colors, error)

	// Stop closes the terminal and restores it for normal use.
	Stop()

	// Lend gives the terminal back to the shell for another program to use,
	// and returns a function that takes it back. The editor must redraw
	// afterwards: whatever ran in the meantime will have left its own
	// output on the screen. It returns an error if there is no terminal to
	// give.
	Lend() (reclaim func(), err error)

	// MoveCursor moves the cursor to the 1-based position (x, y).
	MoveCursor(x, y int)

	// CursorPos returns the 1-based cursor position.
	CursorPos() (x, y int)

	// Size returns the width and height of the terminal.
	Size() (width, height int)

	// NewSize re-reads the size after the terminal has been resized.
	NewSize() (width, height int)

	// Flush makes any pending output visible, with the cursor at its
	// position.
	Flush()

	// Beep draws the user's attention.
	Beep()

	// Print writes str at the cursor. It does not wrap; callers trim str to
	// fit first.
	Print(str string)

	// PutChar writes a single character at the cursor.
	PutChar(ch rune)

	// ClearToEOL clears from the cursor to the end of the line.
	ClearToEOL()

	// ClearToEOS clears from the cursor to the end of the screen.
	ClearToEOS()

	// ClearScreen clears the whole screen.
	ClearScreen()

	// Scroll scrolls the screen up by n lines.
	Scroll(n int)

	// InsertLines inserts n blank lines at the cursor.
	InsertLines(n int)

	// DeleteLines deletes n lines at the cursor.
	DeleteLines(n int)

	// InsertChars inserts n spaces at the cursor.
	InsertChars(n int)

	// SetAttr selects the attribute that subsequent output is written with.
	// It leaves the syntax highlighting style alone, and attrReverse is
	// added to the attribute already selected.
	SetAttr(attr Attr)

	// SetStyle selects the syntax highlighting style that subsequent output
	// is written in, by a number that Colors.StyleNr gave; 0 is none.
	SetStyle(style int)

	// ReadKey waits for and returns the next key, as a Ludwig key code. It
	// neither flushes nor interprets the key; GetKey does both. Text pasted
	// into a terminal that brackets pastes is one key, PasteKey.
	ReadKey() int

	// Pasted returns the paste that ReadKey last returned as PasteKey.
	Pasted() Paste

	// Mouse returns the mouse event that ReadKey last returned as MouseKey.
	Mouse() Mouse

	// FilesToOpen returns the files asked for since it was last called, after
	// ReadKey has returned OpenKey.
	FilesToOpen() []string

	// SetMouse turns the reporting of mouse events on or off. While it is
	// on, a click or a turn of the wheel is one key, MouseKey.
	SetMouse(on bool)

	// SetDocument tells the terminal which file is on the screen, by its
	// name without a directory, or "" for none, and whether it has unsaved
	// edits.
	SetDocument(name string, edited bool)

	// SetClipboard asks the terminal to put text on the clipboard of the
	// machine it runs on. The terminal does not reply, and may ignore it.
	SetClipboard(text string)

	// UngetKey pushes a key back, to be returned by the next GetKey. A
	// PasteKey or MouseKey pushed back keeps the event Pasted or Mouse gave
	// for it.
	UngetKey(key int)

	// KeyPending reports whether a key is already waiting, so that the next
	// ReadKey will not block. It does not consume the key.
	KeyPending() bool
}

// Constants
const (
	BS  = 8
	NL  = 10
	CR  = 13
	ESC = 27
	SPC = 32
	DEL = 127

	numControlChars = 33
)

// SpecialKeyBase is the first key code of the terminal's special keys, such
// as the arrows and function keys. It is just past the largest character, so
// every key code is either a character, which is its own code point, or a
// special key.
const SpecialKeyBase int = unicode.MaxRune + 1

// PasteKey is the key GetKey returns for text pasted into a terminal that
// brackets pastes, so that the text can be taken whole, by Pasted, rather
// than as typed keys. TakeBackKey keeps its text.
var PasteKey = specialKey(cursesKeyPaste)

// BackTabKey is the key GetKey returns for TAB with Shift, the key named
// BACK-TAB.
var BackTabKey = specialKey(cursesKeyBacktab)

// UpKey and DownKey are the keys GetKey returns for the arrows named UP-ARROW
// and DOWN-ARROW.
var (
	UpKey   = specialKey(cursesKeyUp)
	DownKey = specialKey(cursesKeyDown)
)

// MouseKey is the key GetKey returns for a click or a turn of the wheel,
// while mouse events are reported, with the event itself from MouseEvent.
// It is the key named MOUSE.
var MouseKey = specialKey(cursesKeyMouse)

// CloseKey is the key GetKey returns when the user has asked for the window
// the editor is in to be closed. It has no name, so nothing can be bound to
// it.
var CloseKey = specialKey(cursesKeyCloseWindow)

// OpenKey is the key GetKey returns when the user has asked for files to be
// opened from outside the editor, which FilesToOpen names. Like CloseKey, it
// has no name.
var OpenKey = specialKey(cursesKeyOpenFiles)

// FilesToOpen returns the full names of the files that the user has asked to
// have opened since it was last called.
func FilesToOpen() []string {
	return terminal.FilesToOpen()
}

// Mouse is a mouse event: a click of the primary button, at the cell where
// the button was let go, or a step of the wheel, at the mouse's cell.
type Mouse struct {
	X, Y int // the 1-based cell
	// Wheel is -1 for a step of the wheel up, 1 for a step down, and 0
	// for a click.
	Wheel int
}

// MouseEvent returns the mouse event that GetKey last returned as MouseKey.
func MouseEvent() Mouse {
	return terminal.Mouse()
}

// SetMouse turns the reporting of mouse events on or off.
func SetMouse(on bool) {
	terminal.SetMouse(on)
}

// SetDocument tells the terminal which file is on the screen, by its name
// without a directory, or "" for none, and whether it has unsaved edits. A
// window shows them in its title.
func SetDocument(name string, edited bool) {
	terminal.SetDocument(name, edited)
}

// SetClipboard asks the terminal to put text on the clipboard of the
// machine it runs on. The terminal does not reply, and may ignore it.
func SetClipboard(text string) {
	terminal.SetClipboard(text)
}

// Paste is text pasted into a terminal that brackets pastes.
type Paste struct {
	// Text is what was pasted, with its line breaks as the terminal sent
	// them.
	Text string
	// Stalled is set if the paste was taken to have ended because it
	// paused, rather than because its end arrived; what came after the
	// pause will have been read as keys.
	Stalled bool
}

// Pasted returns the paste that GetKey last returned as PasteKey.
func Pasted() Paste {
	return terminal.Pasted()
}

// TypePaste puts the text of the paste that GetKey last returned as PasteKey
// back as the keys that typing it would give, each line break a RETURN, for
// a reader of keys that has no use for a paste as a whole.
func TypePaste() {
	keys := pasteKeys(Pasted().Text)
	for i := len(keys) - 1; i >= 0; i-- {
		terminal.UngetKey(keys[i])
	}
}

// pasteKeys returns the keys that typing str would give: its characters,
// with each line break, of whichever kind, a RETURN.
func pasteKeys(str string) []int {
	var keys []int
	for i, line := range PastedLines(str) {
		if i > 0 {
			keys = append(keys, CR)
		}
		for _, r := range line {
			keys = append(keys, int(r))
		}
	}
	return keys
}

// PastedLines splits pasted text into its lines. A line may end in CR LF,
// CR or LF, as different systems end them, and terminals often turn LF into
// CR. Text that ends with a line break gives an empty last line.
func PastedLines(str string) []string {
	return strings.Split(strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(str), "\n")
}

// IsSpecialKey reports whether key is one of the terminal's special keys
// rather than a character.
func IsSpecialKey(key int) bool {
	return key >= SpecialKeyBase
}

// terminal is the terminal Ludwig is driving, which tests replace.
var terminal Terminal = &tcellTerminal{}

// Use makes t the terminal Ludwig drives and returns the one it replaces.
// Tests use it to install a fake terminal.
func Use(t Terminal) Terminal {
	old := terminal
	terminal = t
	return old
}

// Global variables
var (
	terminators  map[int]bool
	inInsertMode bool
)

func init() {
	terminators = make(map[int]bool)
}

func isControlChar(key int) bool {
	return (key >= 0 && key <= 31) || key == 127
}

// Init opens the terminal, filling in terminalInfo, and reports whether it
// was opened; see Terminal.Start.
func Init(terminalInfo *TermInfo) (bool, error) {
	info, ok, err := terminal.Start()
	*terminalInfo = info
	if !ok {
		return false, err
	}
	ClearScr()
	return true, nil
}

// InitColors sets up the colours of a theme for syntax highlighting; see
// Terminal.InitColors. The screen is cleared again, so that a theme's
// background fills it.
func InitColors(theme string) (*Colors, error) {
	colors, err := terminal.InitColors(theme)
	ClearScr()
	return colors, err
}

// Free cleans up the VDU system
func Free() {
	terminal.Stop()
}

// Lend gives the terminal back to the shell so another program can use it,
// and returns a function that takes it back. The caller redraws afterwards.
// It returns an error if there is no terminal to give, as in a window.
func Lend() (reclaim func(), err error) {
	return terminal.Lend()
}

// MoveCurs moves the cursor to the specified position (1-based)
func MoveCurs(x, y int) {
	terminal.MoveCursor(x, y)
}

// Flush refreshes the screen
func Flush() {
	terminal.Flush()
}

// Beep rings the terminal's bell
func Beep() {
	terminal.Beep()
}

// ClearEOL clears from cursor to end of line
func ClearEOL() {
	terminal.ClearToEOL()
}

// DisplayStr displays a string with optional clear to end of line.
// The string is truncated to what fits on the rest of the line.
func DisplayStr(str string, clearToEol bool) {
	width, _ := terminal.Size()
	curX, _ := terminal.CursorPos()
	maxlen := width + 1 - curX

	printWithStandIns(FirstCells(str, max(maxlen, 0)))
	if clearToEol {
		ClearEOL()
	}
}

// printWithStandIns prints str, drawing each character that cannot be drawn
// as it is as a stand-in in reverse video, so that every character still
// takes one column; see standIn.
func printWithStandIns(str string) {
	start := 0
	for i := 0; i < len(str); {
		r, size := utf8.DecodeRuneInString(str[i:])
		if glyph, ok := standIn(r); ok {
			terminal.Print(str[start:i])
			terminal.SetAttr(attrReverse)
			terminal.PutChar(glyph)
			terminal.SetAttr(currentAttr)
			start = i + size
		}
		i += size
	}
	terminal.Print(str[start:])
}

// standIn returns the single-column character drawn in place of r, and true,
// if r cannot be drawn as it is. A control character is drawn as its Unicode
// control picture, such as ␁ for CONTROL-A. A character with no glyph of its
// own, such as a zero-width space, or a byte that was not valid UTF-8, is
// drawn as U+FFFD.
func standIn(r rune) (rune, bool) {
	switch {
	case r >= 0 && r < 0x20:
		return 0x2400 + r, true
	case r == 0x7F:
		return 0x2421, true
	case r == utf8.RuneError || !unicode.IsGraphic(r):
		return utf8.RuneError, true
	}
	return r, false
}

// FirstCells returns as much of the start of str as fits in n screen
// columns. A wide character that would only half fit is left out.
func FirstCells(str string, n int) string {
	used := 0
	for i, r := range str {
		used += CharWidth(r)
		if used > n {
			return str[:i]
		}
	}
	return str
}

// StringWidth returns how many screen columns str takes; see CharWidth.
func StringWidth(str string) int {
	cells := 0
	for _, r := range str {
		cells += CharWidth(r)
	}
	return cells
}

// CharWidth returns how many screen columns ch takes when drawn: 2 for a
// wide character, such as a CJK character or most emoji; 0 for a combining
// mark, which is drawn over the character before it; and 1 for anything
// else, including a character drawn as a stand-in (see standIn).
func CharWidth(ch rune) int {
	if _, ok := standIn(ch); ok {
		return 1
	}
	if unicode.In(ch, unicode.Mn, unicode.Me) {
		return 0
	}
	switch width.LookupRune(ch).Kind() {
	case width.EastAsianWide, width.EastAsianFullwidth:
		return 2
	}
	return 1
}

// DisplayCh displays a single character
func DisplayCh(ch rune) {
	terminal.PutChar(ch)
}

// ClearScr clears the entire screen
func ClearScr() {
	terminal.ClearScreen()
}

// ClearEOS clears from cursor to end of screen
func ClearEOS() {
	terminal.ClearToEOS()
}

// ScrollUp scrolls the screen up by n lines
func ScrollUp(n int) {
	terminal.Scroll(n)
}

// DeleteLines deletes n lines at current position
func DeleteLines(n int) {
	terminal.DeleteLines(n)
}

// InsertLines inserts n lines at current position
func InsertLines(n int) {
	terminal.InsertLines(n)
}

// InsertChars inserts n characters at current position
func InsertChars(n int) {
	terminal.InsertChars(n)
}

// DisplayCrLf displays a carriage return / line feed, scrolling if the
// cursor is on the bottom line.
func DisplayCrLf() {
	_, y := terminal.CursorPos()
	_, height := terminal.Size()

	if y == height {
		ScrollUp(1)
	} else {
		y++
	}

	terminal.MoveCursor(1, y)
	terminal.Flush()
}

// TakeBackKey pushes a key back to the input queue
func TakeBackKey(key int) {
	terminal.UngetKey(key)
}

// NewIntroducer sets up terminators for input
func NewIntroducer(key int) {
	terminators = make(map[int]bool)
	for k := range unicode.MaxLatin1 + 1 {
		if unicode.IsControl(k) {
			terminators[int(k)] = true
		}
	}
	if key > 0 {
		terminators[key] = true
	}
}

// EndsText reports whether key ends a run of typed text, as it does for
// [GetText]: the control characters (C0, DEL and C1), the command
// introducer, the special keys, and any character beyond Latin-1 that is
// not printable. Latin-1's other non-printing characters, the no-break
// space and the soft hyphen, are text.
func EndsText(key int) bool {
	// The no-break space is typed on purpose, as Option-Space on a Mac,
	// although unicode.IsPrint says it is not printable.
	if key >= 0 && key <= unicode.MaxLatin1 {
		return terminators[key]
	}
	return !unicode.IsPrint(rune(key))
}

// KeyPending reports whether a key has already been typed and is waiting to
// be read, such as the rest of a paste.
func KeyPending() bool {
	return terminal.KeyPending()
}

// keyBound reports whether a key has a binding of its own; see SetKeyBound.
var keyBound func(key int) bool

// SetKeyBound tells GetKey which keys have bindings of their own. A key that
// only a terminal's report tells apart from a plainer key, such as
// SHIFT-RETURN from RETURN, is returned as the plainer key unless bound,
// so that it does what it does on a terminal that sends no reports. Until
// this is called, every key is returned as typed.
func SetKeyBound(bound func(key int) bool) {
	keyBound = bound
}

// keySuspends reports whether a key suspends the editor; see SetKeySuspends.
var keySuspends func(key int) bool

// suspendCharIsKey is set while the suspend character, typed as a command
// runs, is a key rather than a suspend. GetKey sets it from keySuspends, as
// the goroutine that reads the terminal may not look at the key bindings.
var suspendCharIsKey atomic.Bool

// SetKeySuspends tells GetKey which keys suspend the editor as the terminal's
// suspend character does. Typed while a command runs, that character
// suspends the editor at once only if suspends reports true for it; if not,
// it waits to be read as a key, as a key bound to some other command must.
// Until this is called, it always suspends.
func SetKeySuspends(suspends func(key int) bool) {
	keySuspends = suspends
	suspendCharIsKey.Store(false)
}

// GetKey shows what has been drawn and waits for the next key, which it
// returns as a Ludwig key code. It returns 0 at once if an interrupt is
// pending, as the command it was reading for is being abandoned, and 0 for
// the interrupt character, which it turns into an interrupt. A suspend
// asked for while a command ran happens first. If a signal has told the
// editor to wind up, it winds up instead of waiting; see OnHangup. A signal
// that arrives while it waits makes it return 0, as an interrupt does, so
// that the work in hand can be kept before the windup.
func GetKey() int {
	windUpIfTold()
	if Interrupted() {
		return 0
	}
	if suspendRequested.Load() {
		Suspend()
	}
	if keySuspends != nil {
		suspendCharIsKey.Store(!keySuspends(suspendChar))
	}
	terminal.Flush()

	keyHooks.beforeWait()
	key := terminal.ReadKey()
	if WindingUp() {
		return 0
	}
	keyHooks.afterRead(key)
	if keyBound != nil && !keyBound(key) {
		key = plainKey(key)
	}

	switch key {
	case interruptChar:
		Interrupt()
		return 0
	case specialKey(cursesKeyResize):
		TtWinChanged = true
	}
	return key
}

// GetPromptKey is GetKey for a prompt or a command being typed. A click or a
// turn of the wheel there does nothing. A request to close the window or open
// a file interrupts, so that the prompt is abandoned, and is kept for the
// command loop to read next.
func GetPromptKey() int {
	for {
		switch key := GetKey(); key {
		case MouseKey:
		case CloseKey, OpenKey:
			TakeBackKey(key)
			Interrupt()
			return 0
		default:
			return key
		}
	}
}

// minReplyCells is how many cells of a row a prompt leaves for the reply, on
// a screen at least twice as wide.
const minReplyCells = 10

// GetInput shows a prompt and reads a reply of up to getLen characters, which
// ends at RETURN or an interrupt. It returns the reply and its length. A
// reply too long for the row scrolls sideways, so that its end is shown.
func GetInput(prompt string, getLen int) (*text.Str, int) {
	return GetHelpedInput(prompt, getLen, ReplyHelp{})
}

// GetHelpedInput is GetInput with help for the reply. TAB and BACK-TAB
// complete it, and UP-ARROW and DOWN-ARROW bring back earlier ones. RETURN on
// a reply that has something wrong says what, beside it, and leaves it to be
// changed; RETURN again takes it as it is.
func GetHelpedInput(prompt string, getLen int, help ReplyHelp) (*text.Str, int) {
	width, _ := terminal.Size()
	curX, _ := terminal.CursorPos()
	promptCells := width + 1 - curX - min(minReplyCells, width/2)

	Bold()
	DisplayStr(FirstCells(prompt, max(promptCells, 0)), true)
	Normal()

	reply := text.NewBlankStr(text.MaxStrLen)
	getLen = min(getLen, text.MaxStrLen)
	startX, row := terminal.CursorPos()
	// The last cell is kept for the cursor.
	cells := width - startX

	outlen := 0
	accept := func(r rune) bool {
		if outlen >= getLen || isControlChar(int(r)) || !unicode.IsPrint(r) {
			return false
		}
		outlen++
		reply.Set(outlen, r)
		return true
	}
	setReply := func(str string) {
		reply.Fill(' ', 1, outlen)
		outlen = 0
		acceptAll(str, accept)
	}
	completing := completion{complete: help.Complete, maxLen: getLen}
	recalling := recall{replies: help.Earlier, at: len(help.Earlier)}
	if help.ShowLast {
		last, _ := recalling.press("", true)
		setReply(last)
	}
	problem := ""
	showReply := func() {
		// What is known of the reply can wait while more is being typed.
		if help.Changed != nil && !KeyPending() {
			str := reply.Slice(1, outlen)
			help.Changed(completing.typedOf(str), str)
		}
		MoveCurs(startX, row)
		drawReply(reply, outlen, cells, problem)
	}
	showReply()
	key := GetPromptKey()

	// GetKey returns at once while an interrupt is pending, so the loop
	// must stop on one rather than wait for a terminator; the caller sees
	// the interrupt and abandons the prompt.
	for !Interrupted() {
		entered := key == CR || key == NL
		if entered && (problem != "" || help.Check == nil) {
			break
		}
		problem = ""
		tabbed := help.Complete != nil && (key == '\t' || key == BackTabKey)
		if !tabbed {
			completing.reset()
		}
		switch {
		case entered:
			if problem = help.Check(reply.Slice(1, outlen)); problem == "" {
				return reply, outlen
			}
			Beep()
		case tabbed:
			completed, ok := completing.press(reply.Slice(1, outlen), key == BackTabKey)
			setReply(completed)
			if !ok {
				Beep()
			}
		case key == UpKey, key == DownKey:
			recalled, ok := recalling.press(reply.Slice(1, outlen), key == UpKey)
			setReply(recalled)
			if !ok {
				Beep()
			}
		case outlen > 0 && (key == BS || key == DEL):
			reply.Set(outlen, ' ')
			outlen--
		case key == PasteKey:
			// A reply is one line, so a paste gives only its first; the
			// rest is dropped rather than typed, where a line break would
			// end the reply and the lines after it run as commands.
			pasted := Pasted().Text
			if !acceptAll(PastedLines(pasted)[0], accept) || strings.ContainsAny(pasted, "\r\n") {
				Beep()
			}
		case !accept(rune(key)):
			Beep()
		}
		showReply()
		key = GetPromptKey()
	}
	return reply, outlen
}

// drawReply draws the end of the first outlen characters of reply in cells
// screen cells, with what is wrong with it beside it, and leaves the cursor
// after the reply.
func drawReply(reply *text.Str, outlen, cells int, problem string) {
	if problem == "" {
		DisplayStr(replyTail(reply, outlen, cells), true)
		return
	}
	note := "  " + problem + "; RETURN again to use it"
	noteCells := min(StringWidth(note), max(cells-minReplyCells, 0))
	DisplayStr(replyTail(reply, outlen, cells-noteCells), true)
	x, y := terminal.CursorPos()
	Bold()
	DisplayStr(FirstCells(note, noteCells), false)
	Normal()
	MoveCurs(x, y)
}

// acceptAll passes each character of str to accept until it refuses one,
// and reports whether it took them all.
func acceptAll(str string, accept func(rune) bool) bool {
	for _, r := range str {
		if !accept(r) {
			return false
		}
	}
	return true
}

// replyTail returns as much of the end of the first outlen characters of
// reply as fits in cells screen cells. It does not start with a combining
// mark whose base character does not fit.
func replyTail(reply *text.Str, outlen, cells int) string {
	first := outlen + 1
	for i := outlen; i > 0; i-- {
		charCells := CharWidth(reply.Get(i))
		if charCells > cells {
			break
		}
		cells -= charCells
		if charCells > 0 || i == 1 {
			first = i
		}
	}
	return reply.Slice(first, outlen-first+1)
}

// InsertMode sets insert mode on or off
func InsertMode(turnOn bool) {
	inInsertMode = turnOn
}

// GetText reads a run of typed text into str, echoing each character as it
// is typed, and returns how many it read. A character that does not take
// exactly one screen cell is read but not echoed, since the echo makes room
// for one cell, and it ends the run; the caller must then redraw the line.
func GetText(strLen int, str *text.Str) int {
	// Fill str with spaces
	str.Fill(' ', 1, text.MaxStrLen)

	result := 0
	curX, _ := terminal.CursorPos()
	width, _ := terminal.Size()
	maxlen := width + 1 - curX

	if strLen > maxlen {
		strLen = maxlen
	}

	for strLen > 0 {
		key := GetKey()
		if Interrupted() {
			break
		}
		if EndsText(key) {
			TakeBackKey(key)
			strLen = 0
		} else if CharWidth(rune(key)) != 1 {
			result++
			str.Set(result, rune(key))
			strLen = 0
		} else {
			if inInsertMode {
				InsertChars(1)
			}
			terminal.PutChar(rune(key))
			terminal.Flush()
			result++
			str.Set(result, rune(key))
			strLen--
		}
	}
	return result
}

// KeyboardInit clears keyIntroducers and returns the terminal's key name
// list.
func KeyboardInit(keyIntroducers map[int]struct{}) []KeyNameRecord {
	for k := range keyIntroducers {
		delete(keyIntroducers, k)
	}
	return keyNames()
}

// GetNewDimensions gets the new screen dimensions after resize
func GetNewDimensions() (int, int) {
	return terminal.NewSize()
}

// Bold turns on bold attribute
func Bold() {
	setAttr(attrBold)
}

// Dim turns on dim attribute
func Dim() {
	setAttr(attrDim)
}

// Reverse turns on reverse video, on top of whatever attribute is set, so
// the characters keep their colours, swapped.
func Reverse() {
	setAttr(attrReverse)
}

// Normal turns off all attributes
func Normal() {
	setAttr(AttrNormal)
}

func setAttr(attr Attr) {
	currentAttr = attr
	terminal.SetAttr(attr)
}

// SetStyle selects the syntax highlighting style that output is drawn in,
// by a number that Colors.StyleNr gave; 0 is none.
func SetStyle(style int) {
	terminal.SetStyle(style)
}
