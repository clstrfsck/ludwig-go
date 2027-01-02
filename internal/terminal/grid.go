// The cell grid implementation of the Terminal interface, for a window.

package terminal

import (
	"errors"
	"os"
	"os/signal"
	"slices"
	"strings"
	"sync"
	"syscall"

	"github.com/clipperhouse/uax29/v2/graphemes"
	"github.com/gdamore/tcell/v3"

	"ludwig-go/internal/highlight"
)

// GridWindow is what a GridTerminal asks of the window that shows it. Its
// methods are called on the editor's goroutine, without the grid's lock.
type GridWindow interface {
	// Open opens the window, and returns once it is open or cannot be. The
	// other methods are called only if it opened.
	Open() error
	// Redraw asks for the grid's View to be drawn again. It does not wait
	// for it.
	Redraw()
	// Beep draws the user's attention.
	Beep()
	// SetDocument shows which file is being edited, by its name without a
	// directory, or "" for none, and whether it has unsaved edits. It may
	// wait for the next Redraw to do so.
	SetDocument(name string, edited bool)
	// SetClipboard puts text on the system's clipboard, if it can.
	SetClipboard(text string)
	// Clipboard returns the text on the system's clipboard, or false if there
	// is none or it cannot be read.
	Clipboard() (text string, ok bool)
	// Close closes the window, as the editor has finished with it.
	Close()
}

// GridCell is one cell of a GridTerminal.
type GridCell struct {
	// Text is a grapheme cluster, or empty in the right half of a wide one.
	Text string
	// Width is how many cells Text fills: 1 or 2, or 0 in the right half of
	// a wide cluster.
	Width              int
	Bold, Dim, Reverse bool
	Italic, Underline  bool
	// Style is an index into the view's Styles.
	Style int
}

// GridView is what a GridTerminal showed when it was last flushed. It is
// never changed, so any goroutine may read it.
type GridView struct {
	Cells [][]GridCell // by row, then column
	// CursorX and CursorY are the cursor's column and row, from 0. The
	// column is one past the last when the cursor is past the right edge.
	CursorX, CursorY int
	// Styles are the highlighting styles, by number. Style 0 is the theme's
	// default, which blank cells are drawn in too.
	Styles []highlight.Style
	// CursorColor is the theme's colour for the cursor, or DefaultColor if
	// it has none.
	CursorColor highlight.Color
}

var blankCell = GridCell{Text: " ", Width: 1}

// GridTerminal is a terminal that is a grid of cells in memory, for a window
// to show. The editor draws on it from one goroutine while the window reads
// its View, resizes it and queues keys from another.
//
// Its methods that are not documented here are those of Terminal.
type GridTerminal struct{ gridTerminal }

type gridTerminal struct {
	window GridWindow
	keys   *keyQueue

	mu            sync.Mutex // guards the fields below
	width, height int
	cells         [][]GridCell // by row, then column
	// newWidth and newHeight are the size the window last asked for, which
	// the grid takes when the editor calls NewSize, so that its size does
	// not change while the editor is drawing.
	newWidth, newHeight int

	// The cursor, from 0. It is always on a row of the grid, and on a column
	// or one past the last.
	x, y    int
	attr    Attr
	reverse bool
	style   int

	styles      []highlight.Style
	cursorColor highlight.Color
	mouseOn     bool
	filesToOpen []string

	view *GridView // as of the last flush

	stopHangups func()
}

var errNoTerminalToLend = errors.New("A shell cannot be run in a window.")

var _ Terminal = (*GridTerminal)(nil)

// NewGridTerminal returns a blank grid of the given size for window to show.
func NewGridTerminal(window GridWindow, width, height int) *GridTerminal {
	width, height = max(width, 1), max(height, 1)
	t := &GridTerminal{gridTerminal{
		window:      window,
		keys:        newKeyQueue(),
		width:       width,
		height:      height,
		newWidth:    width,
		newHeight:   height,
		styles:      []highlight.Style{{FG: highlight.DefaultColor, BG: highlight.DefaultColor}},
		cursorColor: highlight.DefaultColor,
	}}
	t.cells = make([][]GridCell, height)
	for y := range t.cells {
		t.cells[y] = blankCells(width)
	}
	t.updateView()
	return t
}

// View returns what the window should show. It is never nil.
func (t *gridTerminal) View() *GridView {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.view
}

func (t *gridTerminal) updateView() {
	cells := make([][]GridCell, len(t.cells))
	for y, row := range t.cells {
		cells[y] = slices.Clone(row)
	}
	t.view = &GridView{
		Cells:       cells,
		CursorX:     t.x,
		CursorY:     t.y,
		Styles:      slices.Clip(t.styles),
		CursorColor: t.cursorColor,
	}
}

// PressKey is called by the window for each key press: tcell.KeyRune with the
// character typed, or another key. It gives the editor the key codes that the
// press gives in a terminal, except that CTRL with a character that has no
// control character gives nothing, where a terminal types the character.
func (t *gridTerminal) PressKey(key tcell.Key, char rune, mod tcell.ModMask) {
	keys := pressedKeys(key, string(char), mod)
	if key == tcell.KeyRune && mod&tcell.ModCtrl != 0 && keys[len(keys)-1] == int(char) {
		return
	}
	t.keys.pressed(keys)
}

func blankCells(n int) []GridCell {
	return slices.Repeat([]GridCell{blankCell}, n)
}

func fillBlank(cells []GridCell) {
	for i := range cells {
		cells[i] = blankCell
	}
}

// SetSize gives the grid another size than it was made with. It must be called
// before Start.
func (t *gridTerminal) SetSize(width, height int) {
	t.mu.Lock()
	t.newWidth, t.newHeight = max(width, 1), max(height, 1)
	t.mu.Unlock()
	t.NewSize()
}

// Resize is called by the window when it has room for a grid of a new size.
// The editor is told by a key, and the grid changes when it calls NewSize.
func (t *gridTerminal) Resize(width, height int) {
	width, height = max(width, 1), max(height, 1)
	t.mu.Lock()
	changed := width != t.newWidth || height != t.newHeight
	t.newWidth, t.newHeight = width, height
	t.mu.Unlock()
	if changed {
		t.keys.push(keyResize)
	}
}

// Paste is called by the window to queue text pasted.
func (t *gridTerminal) Paste(text string) {
	t.keys.pushPaste(Paste{Text: text})
}

// Copy is called by the window when the user asks to copy what is selected.
func (t *gridTerminal) Copy() {
	t.keys.push(CopyKey)
}

// Cut is Copy, but to remove it too.
func (t *gridTerminal) Cut() {
	t.keys.push(CutKey)
}

// PostMouse is called by the window to queue a mouse event, which is dropped
// unless the editor has asked for them.
func (t *gridTerminal) PostMouse(mouse Mouse) {
	t.mu.Lock()
	on := t.mouseOn
	t.mu.Unlock()
	if on {
		t.keys.pushMouse(mouse)
	}
}

// Start opens the window, and reports why if it cannot be opened, as there is
// then nothing to edit in.
func (t *gridTerminal) Start() (TermInfo, bool, error) {
	width, height := t.Size()
	info := TermInfo{Name: "ludwig-gui", Width: width, Height: height}
	if err := t.window.Open(); err != nil {
		return info, false, err
	}
	if windup != nil {
		t.stopHangups = catchHangups(t.wake, unignored(syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT)...)
	}
	return info, true, nil
}

// unignored returns those of signals that the program was not started
// ignoring, as nohup starts one so that it outlives the terminal.
func unignored(signals ...os.Signal) []os.Signal {
	return slices.DeleteFunc(signals, signal.Ignored)
}

func (t *gridTerminal) wake() {
	t.keys.push(0)
}

// RequestClose is called by the window when the user asks for it to be closed.
// The editor is told by CloseKey, once it has done what it is doing. Asking
// again before then interrupts that, as it may never end.
func (t *gridTerminal) RequestClose() {
	if !t.keys.pushOnce(CloseKey) {
		Interrupt()
	}
}

// RequestOpen is called by the window when the user asks for files to be
// opened, by their full names. The editor is told by OpenKey, once it has done
// what it is doing.
func (t *gridTerminal) RequestOpen(names ...string) {
	t.mu.Lock()
	t.filesToOpen = append(t.filesToOpen, names...)
	t.mu.Unlock()
	t.keys.pushOnce(OpenKey)
}

func (t *gridTerminal) FilesToOpen() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	names := t.filesToOpen
	t.filesToOpen = nil
	return names
}

// HangUp is called by the window when it has failed. The editor winds up, as
// OnHangup describes, as if told to terminate.
func (t *gridTerminal) HangUp() {
	hangUp(syscall.SIGTERM, t.wake)
}

// InitColors gives styles the theme's own colours, as a window can show any.
func (t *gridTerminal) InitColors(theme string) (*Colors, error) {
	chosen, err := highlight.ChooseTheme(theme, 256)
	if chosen == nil {
		return nil, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.styles = []highlight.Style{chosen.DefaultStyle()}
	t.style = 0
	t.cursorColor = highlight.DefaultColor
	if c, ok := chosen.CursorColor(); ok {
		t.cursorColor = c
	}
	styleNrs := map[highlight.Style]int{}
	return &Colors{Theme: chosen, styleNr: func(s highlight.Style) int {
		nr, ok := styleNrs[s]
		if !ok {
			t.mu.Lock()
			defer t.mu.Unlock()
			nr = len(t.styles)
			t.styles = append(t.styles, s)
			styleNrs[s] = nr
		}
		return nr
	}}, err
}

func (t *gridTerminal) Stop() {
	if t.stopHangups != nil {
		t.stopHangups()
		t.stopHangups = nil
	}
	t.window.Close()
}

// Lend refuses, as no other program can draw on the grid.
func (t *gridTerminal) Lend() (reclaim func(), err error) {
	return nil, errNoTerminalToLend
}

func (t *gridTerminal) MoveCursor(x, y int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.x = min(max(x-1, 0), t.width)
	t.y = min(max(y-1, 0), t.height-1)
}

func (t *gridTerminal) CursorPos() (int, int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.x + 1, t.y + 1
}

func (t *gridTerminal) Size() (int, int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.width, t.height
}

// NewSize gives the grid the size the window last asked for, keeping what
// still fits of its top left.
func (t *gridTerminal) NewSize() (int, int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	cells := make([][]GridCell, t.newHeight)
	for y := range cells {
		cells[y] = blankCells(t.newWidth)
		if y < t.height {
			copy(cells[y], t.cells[y])
			blankCutCell(cells[y])
		}
	}
	t.cells, t.width, t.height = cells, t.newWidth, t.newHeight
	t.x, t.y = min(t.x, t.width), min(t.y, t.height-1)
	return t.width, t.height
}

func (t *gridTerminal) Flush() {
	t.mu.Lock()
	t.updateView()
	t.mu.Unlock()
	t.window.Redraw()
}

func (t *gridTerminal) Beep() {
	t.Flush()
	t.window.Beep()
}

// Print puts str at the cursor a grapheme cluster at a time, and moves the
// cursor on by the width Ludwig gives the cluster's characters, the sum of
// CharWidth's. A cluster wider than two cells, such as an emoji with a skin
// tone, is put a character at a time instead.
//
// Text past the right edge is dropped, and the cursor stops one column past
// it; a wide cluster with only one column left blanks that column. Drawing
// over half of a wide cluster blanks its other half. A combining mark with
// nothing before it in str joins the character left of the cursor.
func (t *gridTerminal) Print(str string) {
	str = strings.Map(func(r rune) rune {
		glyph, _ := standIn(r)
		return glyph
	}, str)
	t.mu.Lock()
	defer t.mu.Unlock()
	clusters := graphemes.FromString(str)
	for clusters.Next() {
		cluster := clusters.Value()
		if width := StringWidth(cluster); width <= 2 {
			t.put(cluster, width)
			continue
		}
		for _, r := range cluster {
			t.put(string(r), CharWidth(r))
		}
	}
}

func (t *gridTerminal) put(cluster string, width int) {
	row := t.cells[t.y]
	switch {
	case width == 0:
		t.join(cluster)
		return
	case t.x >= t.width:
		return
	case t.x+width > t.width:
		cluster, width = " ", 1
	}
	splitWide(row, t.x)
	splitWide(row, t.x+width)
	cell := GridCell{
		Text:      cluster,
		Width:     width,
		Bold:      t.attr == attrBold || t.attr == attrBoldUnderline,
		Dim:       t.attr == attrDim,
		Reverse:   t.reverse,
		Italic:    t.attr == attrItalic,
		Underline: t.attr == attrBoldUnderline,
		Style:     t.style,
	}
	row[t.x] = cell
	if width == 2 {
		cell.Text, cell.Width = "", 0
		row[t.x+1] = cell
	}
	t.x += width
}

func (t *gridTerminal) join(marks string) {
	x := t.x - 1
	if x < 0 {
		return
	}
	row := t.cells[t.y]
	if row[x].Width == 0 {
		x--
	}
	row[x].Text += marks
}

// splitWide blanks both halves of the wide cluster that column x is the
// right half of, if it is, so that the row can be changed from there.
func splitWide(row []GridCell, x int) {
	if x < len(row) && row[x].Width == 0 {
		for i := x - 1; i <= x; i++ {
			row[i].Text, row[i].Width = " ", 1
		}
	}
}

// blankCutCell blanks a wide cluster whose right half is past the row's end.
func blankCutCell(row []GridCell) {
	if last := &row[len(row)-1]; last.Width == 2 {
		*last = blankCell
	}
}

func (t *gridTerminal) PutChar(ch rune) {
	if ch == BS {
		t.mu.Lock()
		defer t.mu.Unlock()
		t.x = max(t.x-1, 0)
		return
	}
	t.Print(string(ch))
}

func (t *gridTerminal) ClearToEOL() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.clearToEOL()
}

func (t *gridTerminal) clearToEOL() {
	row := t.cells[t.y]
	splitWide(row, t.x)
	fillBlank(row[t.x:])
}

func (t *gridTerminal) ClearToEOS() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.clearToEOL()
	for _, row := range t.cells[t.y+1:] {
		fillBlank(row)
	}
}

func (t *gridTerminal) ClearScreen() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, row := range t.cells {
		fillBlank(row)
	}
	t.x, t.y = 0, 0
}

func (t *gridTerminal) Scroll(n int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	moveRowsUp(t.cells, n)
}

func (t *gridTerminal) InsertLines(n int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	rows := t.cells[t.y:]
	n = min(max(n, 0), len(rows))
	moved := slices.Concat(rows[len(rows)-n:], rows[:len(rows)-n])
	copy(rows, moved)
	for _, row := range rows[:n] {
		fillBlank(row)
	}
}

func (t *gridTerminal) DeleteLines(n int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	moveRowsUp(t.cells[t.y:], n)
}

// moveRowsUp moves rows up by n, dropping the first n and leaving n blank
// rows at the end.
func moveRowsUp(rows [][]GridCell, n int) {
	n = min(max(n, 0), len(rows))
	moved := slices.Concat(rows[n:], rows[:n])
	copy(rows, moved)
	for _, row := range rows[len(rows)-n:] {
		fillBlank(row)
	}
}

func (t *gridTerminal) InsertChars(n int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	row := t.cells[t.y]
	splitWide(row, t.x)
	rest := row[t.x:]
	n = min(max(n, 0), len(rest))
	copy(rest[n:], rest)
	fillBlank(rest[:n])
	blankCutCell(row)
}

func (t *gridTerminal) SetAttr(attr Attr) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if attr == attrReverse {
		t.reverse = true
		return
	}
	t.attr, t.reverse = attr, false
}

func (t *gridTerminal) SetStyle(style int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if style >= 0 && style < len(t.styles) {
		t.style = style
	}
}

func (t *gridTerminal) ReadKey() int {
	return t.keys.wait()
}

func (t *gridTerminal) Pasted() Paste {
	return t.keys.lastPaste()
}

func (t *gridTerminal) Mouse() Mouse {
	return t.keys.lastMouse()
}

func (t *gridTerminal) SetMouse(on bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.mouseOn = on
}

func (t *gridTerminal) SetDocument(name string, edited bool) {
	t.window.SetDocument(name, edited)
}

func (t *gridTerminal) SetClipboard(text string) {
	t.window.SetClipboard(text)
}

func (t *gridTerminal) Clipboard() (string, bool) {
	return t.window.Clipboard()
}

func (t *gridTerminal) UngetKey(key int) {
	t.keys.pushFront(key)
}

func (t *gridTerminal) KeyPending() bool {
	return t.keys.pending()
}
