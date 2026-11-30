/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         VDU
//
// Description:  This module does all the complex control of the VDU type
//               screens that Ludwig demands.
//
//               The terminal primitives are behind the Terminal interface,
//               so that screen handling can be tested without a real
//               terminal. ncursesTerminal (vduncurses.go) is the real
//               implementation; tests use fakeTerminal.
//
//               The Vdu* functions are the rest of Ludwig's view of the
//               terminal. Most are thin wrappers over a Terminal method.
//               Those built out of several primitives are implemented
//               here, so that tests exercise them.

package ludwig

import "ludwig-go/internal/text"

// TerminalAttr is a display attribute passed to Terminal.SetAttr.
type TerminalAttr int

const (
	AttrNormal TerminalAttr = iota
	AttrBold
	AttrDim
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
	SetAttr(attr TerminalAttr)

	// ColorOn selects a syntax highlighting color pair.
	ColorOn(pair int)

	// ColorOff deselects a syntax highlighting color pair.
	ColorOff(pair int)

	// GetKey waits for and returns the next key, as a Ludwig key code.
	GetKey() int

	// UngetKey pushes a key back, to be returned by the next GetKey.
	UngetKey(key int)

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

	NumControlChars = 33
)

// Key code ranges
const (
	MinNormalCode = 0
	MaxNormalCode = text.OrdMaxChar
)

// terminal is the terminal Ludwig is driving: ncurses, except in tests.
var terminal Terminal = &ncursesTerminal{}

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

// VduInit initializes the VDU system
func VduInit(terminalInfo *TermInfo) (map[string]int, bool) {
	info, colors, ok := terminal.Start(FileData.Highlighting)
	*terminalInfo = info
	if !ok {
		return nil, false
	}
	VduClearScr()
	return colors, true
}

// VduFree cleans up the VDU system
func VduFree() {
	terminal.Stop()
}

// VduMoveCurs moves the cursor to the specified position (1-based)
func VduMoveCurs(x, y int) {
	terminal.MoveCursor(x, y)
}

// VduFlush refreshes the screen
func VduFlush() {
	terminal.Flush()
}

// VduBeep produces a beep or flash
func VduBeep() {
	terminal.Beep()
}

// VduClearEOL clears from cursor to end of line
func VduClearEOL() {
	terminal.ClearToEOL()
}

// VduDisplayStr displays a string with optional clear to end of line.
// The string is truncated to what fits on the rest of the line.
func VduDisplayStr(str string, clearToEol bool) {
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
		VduClearEOL()
	}
}

// VduDisplayCh displays a single character
func VduDisplayCh(ch byte) {
	terminal.PutChar(ch)
}

// VduClearScr clears the entire screen
func VduClearScr() {
	terminal.ClearScreen()
}

// VduClearEOS clears from cursor to end of screen
func VduClearEOS() {
	terminal.ClearToEOS()
}

// VduScrollUp scrolls the screen up by n lines
func VduScrollUp(n int) {
	terminal.Scroll(n)
}

// VduDeleteLines deletes n lines at current position
func VduDeleteLines(n int) {
	terminal.DeleteLines(n)
}

// VduInsertLines inserts n lines at current position
func VduInsertLines(n int) {
	terminal.InsertLines(n)
}

// VduInsertChars inserts n characters at current position
func VduInsertChars(n int) {
	terminal.InsertChars(n)
}

// VduDeleteChars deletes n characters at current position
func VduDeleteChars(n int) {
	terminal.DeleteChars(n)
}

// VduDisplayCrLf displays a carriage return / line feed, scrolling if the
// cursor is on the bottom line.
func VduDisplayCrLf() {
	_, y := terminal.CursorPos()
	_, height := terminal.Size()

	if y == height {
		VduScrollUp(1)
	} else {
		y++
	}

	terminal.MoveCursor(1, y)
	terminal.Flush()
}

// VduTakeBackKey pushes a key back to the input queue
func VduTakeBackKey(key int) {
	terminal.UngetKey(key)
}

// VduNewIntroducer sets up terminators for input
func VduNewIntroducer(key int) {
	terminators = make(map[int]bool)
	for k := range 32 {
		terminators[k] = true
	}
	terminators[127] = true
	if key > 0 {
		terminators[key] = true
	}
}

// VduGetKey gets a single key from the user
func VduGetKey() int {
	return terminal.GetKey()
}

// VduGetInput gets a line of input from the user with a prompt
func VduGetInput(prompt string, getLen int) (*text.Str, int) {
	VduBold()
	VduDisplayStr(prompt, true)
	VduNormal()

	// Fill get with spaces
	get := text.NewBlankStr(text.MaxStrLen)

	curX, _ := terminal.CursorPos()
	width, _ := terminal.Size()
	maxlen := min(text.MaxStrLen, width+1-curX)

	if getLen > maxlen {
		getLen = maxlen
	}

	outlen := 0
	key := VduGetKey()

	for getLen > 0 && key != CR && key != NL {
		if outlen > 0 && (key == BS || key == DEL) {
			getLen += 1
			outlen -= 1
			terminal.PutChar(BS)
			terminal.PutChar(SPC)
			terminal.PutChar(BS)
		} else {
			if key < 0 || key > text.OrdMaxChar || isControlChar(key) {
				VduBeep()
			} else {
				getLen -= 1
				outlen += 1
				get.Set(outlen, byte(key))
				terminal.PutChar(byte(key))
			}
		}
		key = VduGetKey()
	}
	return get, outlen
}

// VduInsertMode sets insert mode on or off
func VduInsertMode(turnOn bool) {
	inInsertMode = turnOn
}

// VduGetText gets text input from the user
func VduGetText(strLen int, str *text.Str) int {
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
		key := VduGetKey()
		if key < 0 || key > text.OrdMaxChar || terminators[key] {
			VduTakeBackKey(key)
			strLen = 0
		} else {
			if inInsertMode {
				VduInsertChars(1)
			}
			terminal.PutChar(byte(key))
			terminal.Flush()
			result += 1
			str.Set(result, byte(key))
			strLen -= 1
		}
	}
	return result
}

// VduKeyboardInit clears keyIntroducers and returns the terminal's key name
// list.
func VduKeyboardInit(keyIntroducers map[int]struct{}) []KeyNameRecord {
	for k := range keyIntroducers {
		delete(keyIntroducers, k)
	}
	return terminal.KeyNames()
}

// VduGetNewDimensions gets the new screen dimensions after resize
func VduGetNewDimensions() (int, int) {
	return terminal.NewSize()
}

// VduBold turns on bold attribute
func VduBold() {
	terminal.SetAttr(AttrBold)
}

// VduDim turns on dim attribute
func VduDim() {
	terminal.SetAttr(AttrDim)
}

// VduNormal turns off all attributes
func VduNormal() {
	terminal.SetAttr(AttrNormal)
}

// VduColorOn selects a syntax highlighting color pair
func VduColorOn(pair int) {
	terminal.ColorOn(pair)
}

// VduColorOff deselects a syntax highlighting color pair
func VduColorOff(pair int) {
	terminal.ColorOff(pair)
}
