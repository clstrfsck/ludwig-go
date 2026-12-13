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

import (
	"unicode"
	"unicode/utf8"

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

	hitMargin := false
	if utf8.RuneCountInString(str) >= maxlen {
		str = firstChars(str, max(maxlen, 0))
		hitMargin = true
	}

	printWithStandIns(str)

	if !hitMargin && clearToEol {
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

// firstChars returns the first n characters of str.
func firstChars(str string, n int) string {
	for i := range str {
		if n == 0 {
			return str[:i]
		}
		n--
	}
	return str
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

// ReadChar returns the character that a typed key starts. A terminal using
// UTF-8 sends a character beyond ASCII as several bytes, each arriving as a
// key of its own. When key begins such a sequence and the rest has already
// arrived, ReadChar reads it and returns the whole character. Otherwise key is
// taken as the Latin-1 character with its value, which is also what a byte
// from a terminal that is not using UTF-8 means.
func ReadChar(key int) rune {
	need := utf8SequenceLength(key)
	if need < 2 {
		return rune(key)
	}
	seq := []byte{byte(key)}
	for len(seq) < need && KeyPending() {
		next := GetKey()
		if Interrupted() {
			return rune(key)
		}
		if next < 0x80 || next > 0xBF {
			TakeBackKey(next)
			break
		}
		seq = append(seq, byte(next))
	}
	r, size := utf8.DecodeRune(seq)
	if r == utf8.RuneError || size != len(seq) || len(seq) < need {
		// Pushed-back keys are read last first, so return them in reverse.
		for i := len(seq) - 1; i >= 1; i-- {
			TakeBackKey(int(seq[i]))
		}
		return rune(key)
	}
	return r
}

// utf8SequenceLength returns how many bytes a UTF-8 sequence starting with
// the byte lead has, or 0 if lead cannot start one of two or more bytes.
func utf8SequenceLength(lead int) int {
	switch {
	case lead >= 0xC2 && lead <= 0xDF:
		return 2
	case lead >= 0xE0 && lead <= 0xEF:
		return 3
	case lead >= 0xF0 && lead <= 0xF4:
		return 4
	}
	return 0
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
				ch := ReadChar(key)
				getLen--
				outlen++
				get.Set(outlen, ch)
				terminal.PutChar(ch)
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
			ch := ReadChar(key)
			terminal.PutChar(ch)
			terminal.Flush()
			result++
			str.Set(result, ch)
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
	setAttr(attrBold)
}

// Dim turns on dim attribute
func Dim() {
	setAttr(attrDim)
}

// Normal turns off all attributes
func Normal() {
	setAttr(AttrNormal)
}

func setAttr(attr Attr) {
	currentAttr = attr
	terminal.SetAttr(attr)
}

// ColorOn selects a syntax highlighting color pair
func ColorOn(pair int) {
	terminal.ColorOn(pair)
}

// ColorOff deselects a syntax highlighting color pair
func ColorOff(pair int) {
	terminal.ColorOff(pair)
}
