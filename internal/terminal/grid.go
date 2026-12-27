// The cell grid implementation of the Terminal interface, for a window.

package terminal

import (
	"slices"
	"strings"
	"sync"

	"github.com/clipperhouse/uax29/v2/graphemes"

	"ludwig-go/internal/highlight"
)

// gridWindow is what a gridTerminal asks of the window that shows it. Its
// methods are called on the editor's goroutine, without the grid's lock.
type gridWindow interface {
	// Redraw asks for the grid to be drawn again. It does not wait for it.
	Redraw()
	// Beep draws the user's attention.
	Beep()
	// SetClipboard puts text on the system's clipboard.
	SetClipboard(text string)
	// Close closes the window, as the editor has finished with it.
	Close()
}

// gridCell is one cell of a gridTerminal.
type gridCell struct {
	// text is a grapheme cluster, or empty in the right half of a wide one.
	text string
	// width is how many cells text fills: 1 or 2, or 0 in the right half of
	// a wide cluster.
	width int
	// attr is normal, bold or dim; reverse is apart, as it adds to them.
	attr    Attr
	reverse bool
	// style is an index into the grid's styles.
	style int
}

var blankCell = gridCell{text: " ", width: 1}

// gridTerminal is a terminal that is a grid of cells in memory, for a window
// to show. The editor draws on it from one goroutine while the window reads
// it, resizes it and queues keys from another.
type gridTerminal struct {
	window gridWindow
	keys   *keyQueue

	mu            sync.Mutex // guards the fields below
	width, height int
	cells         [][]gridCell // by row, then column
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

	// styles are the highlighting styles, by number. Style 0 is the theme's
	// default, which blank cells are drawn in too.
	styles []highlight.Style
	// cursorColor is the theme's colour for the cursor, or DefaultColor if it
	// has none.
	cursorColor highlight.Color
	mouseOn     bool
}

var _ Terminal = (*gridTerminal)(nil)

func newGridTerminal(window gridWindow, width, height int) *gridTerminal {
	width, height = max(width, 1), max(height, 1)
	t := &gridTerminal{
		window:      window,
		keys:        newKeyQueue(),
		width:       width,
		height:      height,
		newWidth:    width,
		newHeight:   height,
		styles:      []highlight.Style{{FG: highlight.DefaultColor, BG: highlight.DefaultColor}},
		cursorColor: highlight.DefaultColor,
	}
	t.cells = make([][]gridCell, height)
	for y := range t.cells {
		t.cells[y] = blankCells(width)
	}
	return t
}

func blankCells(n int) []gridCell {
	return slices.Repeat([]gridCell{blankCell}, n)
}

func fillBlank(cells []gridCell) {
	for i := range cells {
		cells[i] = blankCell
	}
}

// resize is called by the window when it has room for a grid of a new size.
// The editor is told by a key, and the grid changes when it calls NewSize.
func (t *gridTerminal) resize(width, height int) {
	width, height = max(width, 1), max(height, 1)
	t.mu.Lock()
	changed := width != t.newWidth || height != t.newHeight
	t.newWidth, t.newHeight = width, height
	t.mu.Unlock()
	if changed {
		t.keys.push(specialKey(cursesKeyResize))
	}
}

// postMouse is called by the window to queue a mouse event, which is dropped
// unless the editor has asked for them.
func (t *gridTerminal) postMouse(mouse Mouse) {
	t.mu.Lock()
	on := t.mouseOn
	t.mu.Unlock()
	if on {
		t.keys.pushMouse(mouse)
	}
}

// Start always succeeds, as the window is opened before the editor starts.
func (t *gridTerminal) Start() (TermInfo, bool, error) {
	width, height := t.Size()
	return TermInfo{Name: "ludwig-gui", Width: width, Height: height}, true, nil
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
	t.window.Close()
}

// Lend does nothing, as there is no shell behind the window to lend it to,
// and whatever runs in the meantime cannot draw on it.
func (t *gridTerminal) Lend() (reclaim func()) {
	return func() {}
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
	cells := make([][]gridCell, t.newHeight)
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
	t.window.Redraw()
}

func (t *gridTerminal) Beep() {
	t.window.Redraw()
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
	cell := gridCell{text: cluster, width: width, attr: t.attr, reverse: t.reverse, style: t.style}
	row[t.x] = cell
	if width == 2 {
		cell.text, cell.width = "", 0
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
	if row[x].width == 0 {
		x--
	}
	row[x].text += marks
}

// splitWide blanks both halves of the wide cluster that column x is the
// right half of, if it is, so that the row can be changed from there.
func splitWide(row []gridCell, x int) {
	if x < len(row) && row[x].width == 0 {
		for i := x - 1; i <= x; i++ {
			row[i].text, row[i].width = " ", 1
		}
	}
}

// blankCutCell blanks a wide cluster whose right half is past the row's end.
func blankCutCell(row []gridCell) {
	if last := &row[len(row)-1]; last.width == 2 {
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
func moveRowsUp(rows [][]gridCell, n int) {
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

func (t *gridTerminal) SetClipboard(text string) {
	t.window.SetClipboard(text)
}

func (t *gridTerminal) UngetKey(key int) {
	t.keys.pushFront(key)
}

func (t *gridTerminal) KeyPending() bool {
	return t.keys.pending()
}
