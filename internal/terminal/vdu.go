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
	"slices"
	"strings"
	"sync/atomic"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/width"

	"ludwig-go/internal/text"
)

// Attr is a display attribute passed to Terminal.SetAttr.
type Attr int

// The display attributes.
const (
	AttrNormal Attr = iota
	attrBold
	attrDim
	attrReverse
	attrItalic
	attrBoldUnderline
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
	// on, a click, a turn of the wheel or a step of a drag is one key,
	// MouseKey.
	SetMouse(on bool)

	// SetDocument tells the terminal which file is on the screen, by its
	// name without a directory, or "" for none, and whether it has unsaved
	// edits.
	SetDocument(name string, edited bool)

	// SetClipboard asks the terminal to put text on the clipboard of the
	// machine it runs on. The terminal does not reply, and may ignore it.
	SetClipboard(text string)

	// Clipboard returns the text on the clipboard, or false if there is none.
	// In a terminal, which seldom lets its clipboard be read, it is the text
	// last given to SetClipboard.
	Clipboard() (text string, ok bool)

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
)

// SpecialKeyBase is the first key code of the terminal's special keys, such
// as the arrows and function keys. It is just past the largest character, so
// every key code is either a character, which is its own code point, or a
// special key.
const SpecialKeyBase int = unicode.MaxRune + 1

// PasteKey is the key GetKey returns for text pasted into a terminal that
// brackets pastes, so that the text can be taken whole, by Pasted, rather
// than as typed keys. TakeBackKey keeps its text.
const PasteKey = keyPaste

// PageUpKey and PageDownKey are the keys GetKey returns for the keys named
// PAGE-UP and PAGE-DOWN.
const (
	PageUpKey   = keyPageUp
	PageDownKey = keyPageDown
)

// HomeKey and EndKey are the keys GetKey returns for the keys named HOME and
// END.
const (
	HomeKey = keyHome
	EndKey  = keyEnd
)

// ResizeKey is the key GetKey returns when the size of the terminal has changed.
const ResizeKey = keyResize

// BackTabKey is the key GetKey returns for TAB with Shift, the key named
// BACK-TAB.
const BackTabKey = keyBacktab

// UpKey and DownKey are the keys GetKey returns for the arrows named UP-ARROW
// and DOWN-ARROW.
const (
	UpKey   = keyUp
	DownKey = keyDown
)

// LeftKey and RightKey are the keys GetKey returns for the arrows named
// LEFT-ARROW and RIGHT-ARROW.
const (
	LeftKey  = keyLeft
	RightKey = keyRight
)

// DeleteCharKey is the key GetKey returns for the key named DELETE-CHAR.
const DeleteCharKey = keyDeleteChar

// MouseKey is the key GetKey returns for a click, a drag or a turn of the
// wheel, while mouse events are reported, with the event itself from MouseEvent.
// It is the key named MOUSE.
const MouseKey = keyMouse

// CloseKey is the key GetKey returns when the user has asked for the window
// the editor is in to be closed. It has no name, so nothing can be bound to
// it.
const CloseKey = keyCloseWindow

// OpenKey is the key GetKey returns when the user has asked for files to be
// opened from outside the editor, which FilesToOpen names. Like CloseKey, it
// has no name.
const OpenKey = keyOpenFiles

// CopyKey and CutKey are the keys GetKey returns when the user has asked the
// window the editor is in to copy or cut what is selected. Like CloseKey, they
// have no names.
const (
	CopyKey = keyCopy
	CutKey  = keyCut
)

// FilesToOpen returns the full names of the files that the user has asked to
// have opened since it was last called.
func FilesToOpen() []string {
	return terminal.FilesToOpen()
}

// Mouse is a mouse event: a click, a step of a drag with the primary button, or
// a step of the wheel, at the mouse's cell.
type Mouse struct {
	X, Y int // the 1-based cell
	// Wheel is -1 for a step of the wheel up, 1 for a step down, and 0
	// for a click or a drag.
	Wheel int
	Drag  Drag
	// Secondary is set for a click of the secondary button, usually the right.
	Secondary bool
}

// Drag is what part of a drag a mouse event is.
type Drag int

const (
	// NoDrag is for a click or the wheel.
	NoDrag Drag = iota
	// DragStart gives where the button was pressed. It comes once the mouse
	// has left that cell, and so just before the first DragTo.
	DragStart
	// DragTo gives where the mouse has been dragged to.
	DragTo
	// DragHold comes repeatedly while a drag is held on the first or last
	// row. A DragTo or DragHold not yet read is replaced by the next.
	DragHold
)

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

// Clipboard returns the text on the clipboard, or false if there is none. In a
// terminal, which seldom lets its clipboard be read, it is the text last given
// to SetClipboard.
func Clipboard() (text string, ok bool) {
	return terminal.Clipboard()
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
	for _, key := range slices.Backward(keys) {
		terminal.UngetKey(key)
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

// CursorRow returns the row the cursor is in, counting from 1.
func CursorRow() int {
	_, row := terminal.CursorPos()
	return row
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

// LastCells returns as much of the end of str as fits in n screen columns. A
// wide character that would only half fit is left out, and so is a combining
// mark without the character it is drawn over.
func LastCells(str string, n int) string {
	start := len(str)
	for i := len(str); i > 0; {
		r, size := utf8.DecodeLastRuneInString(str[:i])
		i -= size
		cells := CharWidth(r)
		n -= cells
		if n < 0 {
			break
		}
		if cells > 0 {
			start = i
		}
	}
	return str[start:]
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
	case keyResize:
		TtWinChanged = true
	}
	return key
}

// GetPromptKey is GetKey for a prompt or a command being typed. The mouse,
// and asking to copy or cut, do nothing there. A request to close the window
// or open a file interrupts, so that the prompt is abandoned, and is kept for
// the command loop to read next.
func GetPromptKey() int {
	for {
		switch key := GetKey(); key {
		case MouseKey, CopyKey, CutKey:
		case CloseKey, OpenKey:
			TakeBackKey(key)
			Interrupt()
			return 0
		default:
			return key
		}
	}
}

// InsertMode sets insert mode on or off
func InsertMode(turnOn bool) {
	inInsertMode = turnOn
}

// GetText reads a run of up to strLen characters of typed text, echoing each
// as it is typed, and returns the text and its length. A character that does
// not take exactly one screen cell is read but not echoed, since the echo makes
// room for one cell, and it ends the run; the caller must then redraw the line.
func GetText(strLen int) (*text.Str, int) {
	str := text.EmptyStr()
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
			str.SetGrowing(result, rune(key))
			strLen = 0
		} else {
			if inInsertMode {
				InsertChars(1)
			}
			terminal.PutChar(rune(key))
			terminal.Flush()
			result++
			str.SetGrowing(result, rune(key))
			strLen--
		}
	}
	return str, result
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

// Italic turns on italic, which some terminals do not show.
func Italic() {
	setAttr(attrItalic)
}

// BoldUnderline turns on bold and underline together.
func BoldUnderline() {
	setAttr(attrBoldUnderline)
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
