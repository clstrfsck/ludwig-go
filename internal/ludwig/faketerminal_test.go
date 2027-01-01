// A fake terminal.Terminal for tests: an in-memory screen that records what Ludwig
// draws, and a queue of keys to feed it.

package ludwig

import (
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
	attr          terminal.Attr
	keys          []int // keys ReadKey will return, in order
	// pastes are the pastes of the PasteKeys in keys, in order, and pasted
	// that of the PasteKey ReadKey last returned.
	pastes []terminal.Paste
	pasted terminal.Paste
	// mice are the events of the MouseKeys in keys, in order, and mouse
	// that of the MouseKey ReadKey last returned. mouseOn is whether mouse
	// events are reported.
	mice           []terminal.Mouse
	mouse          terminal.Mouse
	mouseOn        bool
	document       string
	documentEdited bool
	filesToOpen    []string
	// clipboard is the text of each SetClipboard, in order.
	clipboard []string
	// idle, if set, runs when ReadKey finds no key queued: the moment a real
	// terminal would block. It may queue more keys.
	idle func()
	// polled, if set, runs when KeyPending is asked for a key. It may queue
	// one, as if it were typed while Ludwig works.
	polled  func()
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
	oldScreen, oldDefaults, oldHangup, oldAbort := Screen, Defaults, Hangup, ExitAbort
	oldShow := showMessageText
	oldTerminal := terminal.Use(ft)
	tb.Cleanup(func() {
		terminal.Use(oldTerminal)
		terminal.TerminalInfo, terminal.LudwigMode = oldInfo, oldMode
		Screen, Defaults, Hangup, ExitAbort = oldScreen, oldDefaults, oldHangup, oldAbort
		showMessageText = oldShow
		// Running out of keys raises an interrupt; clear it so it does not
		// leak into the next test.
		terminal.ClearInterrupt()
	})

	terminal.TerminalInfo = terminal.TermInfo{Name: "fake", Width: width, Height: height}
	terminal.LudwigMode = terminal.LudwigScreen
	Hangup, ExitAbort = false, false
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

// Type queues keys for ReadKey to return.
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

func (t *fakeTerminal) InitColors(string) (*terminal.Colors, error) { return nil, nil }

func (t *fakeTerminal) Stop() { t.started = false }

// Lend records that the terminal was handed to another program, and scribbles
// on the screen the way that program's output would, so a test can check the
// editor redraws on the way back.
func (t *fakeTerminal) Lend() (reclaim func(), err error) {
	t.lent++
	t.lentNow = true
	return func() {
		t.lentNow = false
		for y := range t.cells {
			for x := range t.cells[y] {
				t.cells[y][x] = "#"
			}
		}
	}, nil
}

func (t *fakeTerminal) MoveCursor(x, y int) {
	t.x = min(max(x, 1), t.width)
	t.y = min(max(y, 1), t.height)
}

func (t *fakeTerminal) CursorPos() (int, int) { return t.x, t.y }

func (t *fakeTerminal) Size() (int, int) { return t.width, t.height }

func (t *fakeTerminal) NewSize() (int, int) { return t.width, t.height }

// resize changes the terminal's size, and tells the editor as GetKey does.
func (t *fakeTerminal) resize(width, height int) {
	t.width, t.height = width, height
	t.cells = make([][]string, height)
	for y := range t.cells {
		t.cells[y] = t.blankRow()
	}
	terminal.TtWinChanged = true
}

func (t *fakeTerminal) Flush() { t.flushes++ }

func (t *fakeTerminal) Beep() { t.beeps++ }

// Print writes str at the cursor a character at a time; see put.
func (t *fakeTerminal) Print(str string) {
	for _, ch := range str {
		t.put(ch)
	}
}

func (t *fakeTerminal) PutChar(ch rune) {
	t.put(ch)
}

// put draws ch at the cursor as the tcell terminal does. A wide character
// takes its cell and the next, which is left empty, and a zero-width
// character joins the character left of the cursor. Text past the right
// edge is dropped, and the cursor stops one column past it; a wide
// character with only one column left blanks that column instead. Drawing
// over half of a wide character blanks its other half.
func (t *fakeTerminal) put(ch rune) {
	if ch == terminal.BS {
		if t.x > 1 {
			t.x--
		}
		return
	}
	row := t.cells[t.y-1]
	width := terminal.CharWidth(ch)
	if width == 0 {
		x := t.x - 1
		if x > 1 && row[x-1] == "" {
			x--
		}
		if x >= 1 {
			row[x-1] += string(ch)
		}
		return
	}
	if t.x > t.width {
		return
	}
	if t.x+width-1 > t.width {
		t.set(t.x, " ")
		t.x = t.width + 1
		return
	}
	if t.x > 1 && row[t.x-1] == "" {
		t.set(t.x-1, " ")
	}
	if after := t.x + width; after <= t.width && row[after-1] == "" {
		t.set(after, " ")
	}
	t.set(t.x, string(ch))
	if width == 2 {
		t.set(t.x+1, "")
	}
	t.x += width
}

func (t *fakeTerminal) set(x int, cell string) {
	t.cells[t.y-1][x-1] = cell
	t.mark(x)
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
		delete(t.marked, [2]int{i + 1, t.y})
		delete(t.styled, [2]int{i + 1, t.y})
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
	t.x, t.y = 1, 1
}

// moveMarks moves the marks and styles of the rows from the 1-based row first
// down by rows, or up if it is negative, dropping those that leave the rows
// from first to the last.
func (t *fakeTerminal) moveMarks(first, rows int) {
	t.marked = movedRows(t.marked, first, rows, t.height)
	t.styled = movedRows(t.styled, first, rows, t.height)
}

func movedRows[V any](cells map[[2]int]V, first, rows, height int) map[[2]int]V {
	moved := map[[2]int]V{}
	for cell, v := range cells {
		if cell[1] >= first {
			cell[1] += rows
			if cell[1] < first || cell[1] > height {
				continue
			}
		}
		moved[cell] = v
	}
	return moved
}

func (t *fakeTerminal) Scroll(n int) {
	t.moveMarks(1, -n)
	for range n {
		t.cells = append(t.cells[1:], t.blankRow())
	}
}

func (t *fakeTerminal) InsertLines(n int) {
	t.moveMarks(t.y, n)
	for range n {
		rows := append([][]string{}, t.cells[:t.y-1]...)
		rows = append(rows, t.blankRow())
		rows = append(rows, t.cells[t.y-1:t.height-1]...)
		t.cells = rows
	}
}

func (t *fakeTerminal) DeleteLines(n int) {
	t.moveMarks(t.y, -n)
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

func (t *fakeTerminal) SetAttr(attr terminal.Attr) { t.attr = attr }

func (t *fakeTerminal) SetStyle(style int) { t.style = style }

// ReadKey returns the next queued key. If the queue is empty it returns
// CONTROL-C, the interrupt character, so that code waiting for input stops
// rather than hangs.
func (t *fakeTerminal) ReadKey() int {
	if len(t.keys) == 0 && t.idle != nil {
		t.idle()
	}
	if len(t.keys) == 0 {
		return 3
	}
	k := t.keys[0]
	t.keys = t.keys[1:]
	switch k {
	case terminal.PasteKey:
		t.pasted, t.pastes = t.pastes[0], t.pastes[1:]
	case terminal.MouseKey:
		t.mouse, t.mice = t.mice[0], t.mice[1:]
	}
	return k
}

func (t *fakeTerminal) Mouse() terminal.Mouse { return t.mouse }

func (t *fakeTerminal) FilesToOpen() []string {
	names := t.filesToOpen
	t.filesToOpen = nil
	return names
}

func (t *fakeTerminal) SetMouse(on bool) { t.mouseOn = on }

func (t *fakeTerminal) SetDocument(name string, edited bool) {
	t.document, t.documentEdited = name, edited
}

func (t *fakeTerminal) SetClipboard(text string) { t.clipboard = append(t.clipboard, text) }

func (t *fakeTerminal) Clipboard() (string, bool) {
	if len(t.clipboard) == 0 {
		return "", false
	}
	return t.clipboard[len(t.clipboard)-1], true
}

// The events of the mouse at column x of the window's row y.
func click(x, y int) terminal.Mouse            { return terminal.Mouse{X: x, Y: y} }
func secondaryClickAt(x, y int) terminal.Mouse { return terminal.Mouse{X: x, Y: y, Secondary: true} }
func dragFrom(x, y int) terminal.Mouse         { return terminal.Mouse{X: x, Y: y, Drag: terminal.DragStart} }
func dragTo(x, y int) terminal.Mouse           { return terminal.Mouse{X: x, Y: y, Drag: terminal.DragTo} }
func dragHeld(x, y int) terminal.Mouse         { return terminal.Mouse{X: x, Y: y, Drag: terminal.DragHold} }

var (
	wheelUp   = terminal.Mouse{X: 1, Y: 1, Wheel: -1}
	wheelDown = terminal.Mouse{X: 1, Y: 1, Wheel: 1}
)

// QueueMouse queues a mouse event.
func (t *fakeTerminal) QueueMouse(ev terminal.Mouse) {
	t.keys = append(t.keys, terminal.MouseKey)
	t.mice = append(t.mice, ev)
}

func (t *fakeTerminal) Pasted() terminal.Paste { return t.pasted }

// Paste queues text as one paste, as a terminal that brackets pastes sends
// it.
func (t *fakeTerminal) Paste(text string) {
	t.QueuePaste(terminal.Paste{Text: text})
}

// QueuePaste queues paste, as Paste does its text.
func (t *fakeTerminal) QueuePaste(paste terminal.Paste) {
	t.keys = append(t.keys, terminal.PasteKey)
	t.pastes = append(t.pastes, paste)
}

func (t *fakeTerminal) KeyPending() bool {
	if t.polled != nil {
		t.polled()
	}
	return len(t.keys) > 0
}

func (t *fakeTerminal) UngetKey(key int) {
	t.keys = append([]int{key}, t.keys...)
	switch key {
	case terminal.PasteKey:
		t.pastes = append([]terminal.Paste{t.pasted}, t.pastes...)
	case terminal.MouseKey:
		t.mice = append([]terminal.Mouse{t.mouse}, t.mice...)
	}
}
