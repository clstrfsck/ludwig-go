// A fake terminal.Terminal for tests: an in-memory screen that records what Ludwig
// draws, and a queue of keys to feed it.

package ludwig

import (
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
	"strings"
	"testing"
)

// fakeTerminal is an in-memory terminal.Terminal. The screen is a grid of bytes;
// colors are not recorded. The current attribute is kept, so tests can check
// it is restored, and so are the cells written in any other attribute, and
// the cells written in a syntax style.
type fakeTerminal struct {
	width, height int
	cells         [][]string
	x, y          int // 1-based cursor position
	// lastX and lastY are the cell drawn last, which a combining mark joins.
	lastX, lastY int
	attr         terminal.Attr
	keys         []int // keys GetKey will return, in order
	// idle, if set, runs when GetKey finds no key queued: the moment a real
	// terminal would block. It may queue more keys.
	idle    func()
	beeps   int
	flushes int
	started bool
	lent    int  // times the terminal was lent out
	lentNow bool // whether it is lent out at the moment
	// marked records, by 1-based (x, y), the cells last written with an
	// attribute other than normal.
	marked map[[2]int]terminal.Attr
	style  int
	// styled records, by 1-based (x, y), the syntax style of the cells last
	// written in one.
	styled map[[2]int]int
}

func newFakeTerminal(width, height int) *fakeTerminal {
	t := &fakeTerminal{width: width, height: height, x: 1, y: 1}
	t.ClearScreen()
	return t
}

// useFakeTerminal installs a fake terminal of the given size, in screen mode,
// for the duration of the test.
func useFakeTerminal(tb testing.TB, width, height int) *fakeTerminal {
	tb.Helper()
	ft := newFakeTerminal(width, height)

	oldInfo, oldMode := terminal.TerminalInfo, terminal.LudwigMode
	oldScreen, oldDefaults, oldHangup := Screen, Defaults, Hangup
	oldShow := showMessageText
	oldTerminal := terminal.Use(ft)
	tb.Cleanup(func() {
		terminal.Use(oldTerminal)
		terminal.TerminalInfo, terminal.LudwigMode = oldInfo, oldMode
		Screen, Defaults, Hangup = oldScreen, oldDefaults, oldHangup
		showMessageText = oldShow
		// Running out of keys raises an interrupt; clear it so it does not
		// leak into the next test.
		terminal.ClearInterrupt()
	})

	terminal.TerminalInfo = terminal.TermInfo{Name: "fake", Width: width, Height: height}
	terminal.LudwigMode = terminal.LudwigScreen
	Hangup = false
	Screen = ScreenState{MsgRow: height + 1}
	Defaults = FrameDefaults{}
	showMessageText = Screen.messageText
	return ft
}

// Row returns screen row y (1-based) with trailing spaces removed.
func (t *fakeTerminal) Row(y int) string {
	return strings.TrimRight(strings.Join(t.cells[y-1], ""), " ")
}

// Shown returns the message on the bottom row, as an Error, for comparing
// with the Msg* and Dbg* constants.
func (t *fakeTerminal) Shown() text.Error {
	return text.Error(t.Row(t.height))
}

// Rows returns every screen row, trimmed as by Row.
func (t *fakeTerminal) Rows() []string {
	rows := make([]string, t.height)
	for y := range rows {
		rows[y] = t.Row(y + 1)
	}
	return rows
}

// Messages returns the screen's rows joined as the messages on them were
// written: each wraps a message after all but the last column, which is left
// blank. A message then reads back whole wherever it wraps, even with a space
// at the end of a row.
func (t *fakeTerminal) Messages() string {
	var b strings.Builder
	for _, row := range t.cells {
		b.WriteString(strings.Join(row[:t.width-1], ""))
	}
	return strings.TrimSpace(b.String())
}

// Type queues keys for GetKey to return.
func (t *fakeTerminal) Type(keys ...int) {
	t.keys = append(t.keys, keys...)
}

// TypeString queues the bytes of s as keys.
func (t *fakeTerminal) TypeString(s string) {
	for i := 0; i < len(s); i++ {
		t.keys = append(t.keys, int(s[i]))
	}
}

func (t *fakeTerminal) blankRow() []string {
	row := make([]string, t.width)
	for i := range row {
		row[i] = " "
	}
	return row
}

func (t *fakeTerminal) Start() (terminal.TermInfo, bool, error) {
	t.started = true
	return terminal.TermInfo{Name: "fake", Width: t.width, Height: t.height}, true, nil
}

func (t *fakeTerminal) InitColors(string) (*highlight.Colors, error) { return nil, nil }

func (t *fakeTerminal) Stop() { t.started = false }

// Lend records that the terminal was handed to another program, and scribbles
// on the screen the way that program's output would, so a test can check the
// editor redraws on the way back.
func (t *fakeTerminal) Lend() (reclaim func()) {
	t.lent++
	t.lentNow = true
	return func() {
		t.lentNow = false
		for y := range t.cells {
			for x := range t.cells[y] {
				t.cells[y][x] = "#"
			}
		}
	}
}

func (t *fakeTerminal) MoveCursor(x, y int) {
	t.x = min(max(x, 1), t.width)
	t.y = min(max(y, 1), t.height)
	t.lastX, t.lastY = max(t.x-1, 1), t.y
}

func (t *fakeTerminal) CursorPos() (int, int) { return t.x, t.y }

func (t *fakeTerminal) Size() (int, int) { return t.width, t.height }

func (t *fakeTerminal) NewSize() (int, int) { return t.width, t.height }

func (t *fakeTerminal) Flush() { t.flushes++ }

func (t *fakeTerminal) Beep() { t.beeps++ }

// Print writes str at the cursor as ncurses's waddstr does: it is PutChar for
// each character, stopping at the first that fails, so text running past the
// bottom-right corner is dropped.
func (t *fakeTerminal) Print(str string) {
	for _, ch := range str {
		if !t.put(ch) {
			return
		}
	}
}

// PutChar draws ch at the cursor as ncurses's waddch does with scrolling
// off; see put.
func (t *fakeTerminal) PutChar(ch rune) {
	t.put(ch)
}

// put draws ch at the cursor and reports whether the cursor could move on
// past it. A wide character takes its cell and the next, which is left
// empty, and a combining mark is added to the cell drawn last rather than
// taking one of its own. Text reaching the right edge wraps to the next row,
// and a wide character with only one column left blanks that column and
// wraps first. On the bottom row there is no next row: the cursor stays in
// the last column, so each further character overwrites it, and a wide
// character that does not fit is not drawn.
func (t *fakeTerminal) put(ch rune) bool {
	if ch == terminal.BS {
		if t.x > 1 {
			t.x--
		}
		return true
	}
	width := terminal.CharWidth(ch)
	if width == 0 {
		t.cells[t.lastY-1][t.lastX-1] += string(ch)
		return true
	}
	if t.x+width-1 > t.width {
		for x := t.x; x <= t.width; x++ {
			t.cells[t.y-1][x-1] = " "
			t.mark(x)
		}
		if !t.wrap() {
			return false
		}
	}
	t.cells[t.y-1][t.x-1] = string(ch)
	t.mark(t.x)
	t.lastX, t.lastY = t.x, t.y
	if width == 2 {
		t.cells[t.y-1][t.x] = ""
		t.mark(t.x + 1)
	}
	t.x += width
	if t.x > t.width {
		return t.wrap()
	}
	return true
}

// wrap moves the cursor to the start of the next row, or, on the bottom row,
// leaves it in the last column and reports that it could not.
func (t *fakeTerminal) wrap() bool {
	if t.y == t.height {
		t.x = t.width
		return false
	}
	t.x, t.y = 1, t.y+1
	return true
}

func (t *fakeTerminal) mark(x int) {
	if t.style == 0 {
		delete(t.styled, [2]int{x, t.y})
	} else {
		if t.styled == nil {
			t.styled = map[[2]int]int{}
		}
		t.styled[[2]int{x, t.y}] = t.style
	}
	if t.attr == terminal.AttrNormal {
		delete(t.marked, [2]int{x, t.y})
		return
	}
	if t.marked == nil {
		t.marked = map[[2]int]terminal.Attr{}
	}
	t.marked[[2]int{x, t.y}] = t.attr
}

func (t *fakeTerminal) ClearToEOL() {
	row := t.cells[t.y-1]
	for i := t.x - 1; i < t.width; i++ {
		row[i] = " "
	}
}

func (t *fakeTerminal) ClearToEOS() {
	t.ClearToEOL()
	for y := t.y; y < t.height; y++ {
		t.cells[y] = t.blankRow()
	}
}

func (t *fakeTerminal) ClearScreen() {
	t.cells = make([][]string, t.height)
	for y := range t.cells {
		t.cells[y] = t.blankRow()
	}
	t.x, t.y, t.lastX, t.lastY = 1, 1, 1, 1
}

func (t *fakeTerminal) Scroll(n int) {
	for range n {
		t.cells = append(t.cells[1:], t.blankRow())
	}
}

func (t *fakeTerminal) InsertLines(n int) {
	for range n {
		rows := append([][]string{}, t.cells[:t.y-1]...)
		rows = append(rows, t.blankRow())
		rows = append(rows, t.cells[t.y-1:t.height-1]...)
		t.cells = rows
	}
}

func (t *fakeTerminal) DeleteLines(n int) {
	for range n {
		rows := append([][]string{}, t.cells[:t.y-1]...)
		rows = append(rows, t.cells[t.y:]...)
		rows = append(rows, t.blankRow())
		t.cells = rows
	}
}

func (t *fakeTerminal) InsertChars(n int) {
	row := t.cells[t.y-1]
	for range n {
		copy(row[t.x:], row[t.x-1:t.width-1])
		row[t.x-1] = " "
	}
}

func (t *fakeTerminal) DeleteChars(n int) {
	row := t.cells[t.y-1]
	for range n {
		copy(row[t.x-1:], row[t.x:])
		row[t.width-1] = " "
	}
}

func (t *fakeTerminal) SetAttr(attr terminal.Attr) { t.attr = attr }

func (t *fakeTerminal) StyleOn(style int) { t.style = style }

func (t *fakeTerminal) StyleOff(int) { t.style = 0 }

// GetKey returns the next queued key. If the queue is empty it reports
// CONTROL-C, so that code waiting for input stops rather than hangs.
func (t *fakeTerminal) GetKey() int {
	if len(t.keys) == 0 && t.idle != nil {
		t.idle()
	}
	if len(t.keys) == 0 {
		terminal.Interrupt()
		return 3
	}
	k := t.keys[0]
	t.keys = t.keys[1:]
	return k
}

func (t *fakeTerminal) KeyPending() bool { return len(t.keys) > 0 }

func (t *fakeTerminal) UngetKey(key int) {
	t.keys = append([]int{key}, t.keys...)
}

func (t *fakeTerminal) KeyNames() []terminal.KeyNameRecord {
	return []terminal.KeyNameRecord{
		{},
		{KeyName: "UP-ARROW", KeyCode: terminal.SpecialKeyBase},
		{KeyName: "DOWN-ARROW", KeyCode: terminal.SpecialKeyBase + 1},
	}
}
