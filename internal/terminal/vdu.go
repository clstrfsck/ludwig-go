// This module does all the complex control of the VDU type screens that
// Ludwig demands.

//               The terminal primitives are behind the Terminal interface,
//               so that screen handling can be tested without a real
//               terminal. ncursesTerminal (vduncurses.go) is the real
//               implementation; tests use fakeTerminal.
//
//               The Vdu* functions are the rest of Ludwig's view of the
//               terminal. Most are thin wrappers over a Terminal method.
//               Those built out of several primitives are implemented
//               here, so that tests exercise them.

package terminal

import "ludwig-go/internal/text"

// Attr is a display attribute passed to Terminal.SetAttr.
type Attr int

// The display attributes: normal, bold and dim.
const (
	AttrNormal Attr = iota
	attrBold
	attrDim
)

// Terminal is the set of primitive operations Ludwig needs from a terminal.
// Coordinates are 1-based, as they are throughout Ludwig.
type Terminal interface {
	// Start opens the terminal. It returns the terminal's name and size, the
	// syntax highlighting color map, and whether the terminal was opened.
	// If it was not, the TermInfo still holds usable defaults.
	Start(highlighting bool) (TermInfo, map[string]int, bool)

	// Stop closes the terminal and restores it for normal use.
	Stop()

	// Lend gives the terminal back to the shell for another program to use,
	// and returns a function that takes it back. The editor must redraw
	// afterwards: whatever ran in the meantime will have left its own
	// output on the screen.
	Lend() (reclaim func())

	// MoveCursor moves the cursor to the 1-based position (x, y).
	MoveCursor(x, y int)

	// CursorPos returns the 1-based cursor position.
	CursorPos() (x, y int)

	// Size returns the width and height of the terminal.
	Size() (width, height int)

	// NewSize re-reads the size after the terminal has been resized.
	NewSize() (width, height int)

	// Flush makes any pending output visible.
	Flush()

	// Beep draws the user's attention.
	Beep()

	// Print writes str at the cursor. It does not wrap; callers trim str to
	// fit first.
	Print(str string)

	// PutChar writes a single character at the cursor.
	PutChar(ch byte)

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

	// DeleteChars deletes n characters at the cursor.
	DeleteChars(n int)

	// SetAttr selects the attribute that subsequent output is written with.
	SetAttr(attr Attr)

	// ColorOn selects a syntax highlighting color pair.
	ColorOn(pair int)

	// ColorOff deselects a syntax highlighting color pair.
	ColorOff(pair int)

	// GetKey waits for and returns the next key, as a Ludwig key code.
	GetKey() int

	// UngetKey pushes a key back, to be returned by the next GetKey.
	UngetKey(key int)

	// KeyPending reports whether a key is already waiting, so that the next
	// GetKey will not block. It does not consume the key.
	KeyPending() bool

	// KeyNames returns the 1-based table of key names for this terminal.
	// It is only valid after a successful Start.
	KeyNames() []KeyNameRecord
}

// Constants
const (
	BS  = 8
	NL  = 10
	CR  = 13
	SPC = 32
	DEL = 127

	numControlChars = 33
)

// Key code ranges
const (
	minNormalCode = 0
	maxNormalCode = text.OrdMaxChar
)

// terminal is the terminal Ludwig is driving: ncurses, except in tests.
var terminal Terminal = &ncursesTerminal{}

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

// Init opens the terminal, filling in terminalInfo, and returns the syntax
// highlighting color map when highlighting is wanted.
func Init(terminalInfo *TermInfo, highlighting bool) (map[string]int, bool) {
	info, colors, ok := terminal.Start(highlighting)
	*terminalInfo = info
	if !ok {
		return nil, false
	}
	ClearScr()
	return colors, true
}

// Free cleans up the VDU system
func Free() {
	terminal.Stop()
}

// Lend gives the terminal back to the shell so another program can use it,
// and returns a function that takes it back. The caller redraws afterwards.
func Lend() (reclaim func()) {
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

// Beep produces a beep or flash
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

	slen := len(str)
	hitMargin := false
	if slen >= maxlen {
		slen = maxlen
		hitMargin = true
	}

	terminal.Print(str[:slen])

	if !hitMargin && clearToEol {
		ClearEOL()
	}
}

// DisplayCh displays a single character
func DisplayCh(ch byte) {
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

// DeleteChars deletes n characters at current position
func DeleteChars(n int) {
	terminal.DeleteChars(n)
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
	for k := range 32 {
		terminators[k] = true
	}
	terminators[127] = true
	if key > 0 {
		terminators[key] = true
	}
}

// EndsText reports whether key ends a run of typed text, as it does for
// [GetText]: control characters, DEL, the command introducer and any key
// outside the character set.
func EndsText(key int) bool {
	return key < 0 || key > text.OrdMaxChar || terminators[key]
}

// KeyPending reports whether a key has already been typed and is waiting to
// be read, such as the rest of a paste.
func KeyPending() bool {
	return terminal.KeyPending()
}

// GetKey gets a single key from the user
func GetKey() int {
	return terminal.GetKey()
}

// GetInput gets a line of input from the user with a prompt
func GetInput(prompt string, getLen int) (*text.Str, int) {
	Bold()
	DisplayStr(prompt, true)
	Normal()

	// Fill get with spaces
	get := text.NewBlankStr(text.MaxStrLen)

	curX, _ := terminal.CursorPos()
	width, _ := terminal.Size()
	maxlen := min(text.MaxStrLen, width+1-curX)

	if getLen > maxlen {
		getLen = maxlen
	}

	outlen := 0
	key := GetKey()

	// GetKey returns at once while an interrupt is pending, so the loop
	// must stop on one rather than wait for a terminator; the caller sees
	// the interrupt and abandons the prompt.
	for getLen > 0 && key != CR && key != NL && !Interrupted() {
		if outlen > 0 && (key == BS || key == DEL) {
			getLen++
			outlen--
			terminal.PutChar(BS)
			terminal.PutChar(SPC)
			terminal.PutChar(BS)
		} else {
			if key < 0 || key > text.OrdMaxChar || isControlChar(key) {
				Beep()
			} else {
				getLen--
				outlen++
				get.Set(outlen, byte(key))
				terminal.PutChar(byte(key))
			}
		}
		key = GetKey()
	}
	return get, outlen
}

// InsertMode sets insert mode on or off
func InsertMode(turnOn bool) {
	inInsertMode = turnOn
}

// GetText gets text input from the user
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
		} else {
			if inInsertMode {
				InsertChars(1)
			}
			terminal.PutChar(byte(key))
			terminal.Flush()
			result++
			str.Set(result, byte(key))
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
	return terminal.KeyNames()
}

// GetNewDimensions gets the new screen dimensions after resize
func GetNewDimensions() (int, int) {
	return terminal.NewSize()
}

// Bold turns on bold attribute
func Bold() {
	terminal.SetAttr(attrBold)
}

// Dim turns on dim attribute
func Dim() {
	terminal.SetAttr(attrDim)
}

// Normal turns off all attributes
func Normal() {
	terminal.SetAttr(AttrNormal)
}

// ColorOn selects a syntax highlighting color pair
func ColorOn(pair int) {
	terminal.ColorOn(pair)
}

// ColorOff deselects a syntax highlighting color pair
func ColorOff(pair int) {
	terminal.ColorOff(pair)
}
