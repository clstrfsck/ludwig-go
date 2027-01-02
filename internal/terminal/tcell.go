// The tcell implementation of the Terminal interface.

package terminal

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/tty"
	"golang.org/x/term"

	"ludwig-go/internal/highlight"
)

var errCannotPositionCursor = errors.New("cannot position the cursor")

// unusableTerminal explains why the editor cannot run on a terminal of type
// termType, and what to do instead.
func unusableTerminal(termType string, reason error) error {
	const advice = "Ludwig needs a full-screen terminal, or input redirected for batch mode."
	if termType == "" {
		return fmt.Errorf("TERM is not set.\n%s", advice)
	}
	return fmt.Errorf("Terminal type %q %w.\n%s", termType, reason, advice)
}

// tcellTerminal drives a real terminal through tcell. tcell draws by
// position, into cells that Show sends to the terminal, while Ludwig draws
// at a cursor; so the terminal keeps the cursor, and the style that output
// is drawn in.
type tcellTerminal struct {
	screen       tcell.Screen // nil until Start, and after Stop
	refreshDelay int

	x, y int // the cursor, from 0

	// blank is the style of an empty cell and of text drawn in no style:
	// the theme's default colours, or the terminal's.
	blank tcell.Style
	// styles are the highlighting styles InitColors set up, by number;
	// style 0 is none.
	styles            []tcell.Style
	styleNrs          map[highlight.Style]int
	style             int
	bold              bool
	dim               bool
	reverse           bool
	italic, underline bool

	keys    *keyQueue
	stop    chan struct{}
	watched sync.WaitGroup
	// pasting collects the text of a paste between the events that bracket
	// it; only the watcher touches it.
	pasting *strings.Builder
	// primary and secondary follow the mouse's buttons; only the watcher
	// touches them.
	primary, secondary MouseButton
	// copied is the text last given to SetClipboard.
	copied string

	stopInterrupts func()
	stopSuspends   func()
	stopHangups    func()

	// modifyOtherKeys is set if Ludwig asks for modifyOtherKeys itself,
	// alongside the protocol tcell asks for.
	modifyOtherKeys bool
}

// keyQueue holds the keys read from the terminal but not yet taken, and any
// put back. waiting is set while GetKey waits on it, so that the watcher can
// tell whether a key was typed at a prompt or while a command ran.
type keyQueue struct {
	mu      sync.Mutex
	keys    []queuedKey
	pasted  Paste // the paste of the PasteKey last taken
	mouse   Mouse // the event of the MouseKey last taken
	ready   chan struct{}
	waiting atomic.Bool
}

// queuedKey is a key in a keyQueue, with its paste if it is a PasteKey and
// its event if it is a MouseKey.
type queuedKey struct {
	key   int
	paste Paste
	mouse Mouse
}

func newKeyQueue() *keyQueue {
	return &keyQueue{ready: make(chan struct{}, 1)}
}

func (q *keyQueue) push(keys ...int) {
	q.mu.Lock()
	for _, key := range keys {
		q.keys = append(q.keys, queuedKey{key: key})
	}
	q.mu.Unlock()
	q.wake()
}

// pressed queues the keys that one key press gave. The interrupt character
// typed while a command runs interrupts it at once instead, and the suspend
// character asks for the editor to be suspended when the command is over.
func (q *keyQueue) pressed(keys []int) {
	if len(keys) == 1 && !q.waiting.Load() {
		// As the plain key, so that CTRL and Shift with C interrupts as it
		// does on a terminal that sends no reports.
		switch plainKey(keys[0]) {
		case interruptChar:
			Interrupt()
			return
		case suspendChar:
			if !suspendCharIsKey.Load() {
				suspendRequested.Store(true)
				return
			}
		}
	}
	if len(keys) > 0 {
		q.push(keys...)
	}
}

func (q *keyQueue) pushPaste(paste Paste) {
	q.mu.Lock()
	q.keys = append(q.keys, queuedKey{key: PasteKey, paste: paste})
	q.mu.Unlock()
	q.wake()
}

func (q *keyQueue) pushMouse(mouse Mouse) {
	q.mu.Lock()
	queued := queuedKey{key: MouseKey, mouse: mouse}
	if last := len(q.keys) - 1; mouse.Drag >= DragTo && last >= 0 && q.keys[last].mouse.Drag >= DragTo {
		q.keys[last] = queued
	} else {
		q.keys = append(q.keys, queued)
	}
	q.mu.Unlock()
	q.wake()
}

// pushOnce queues key unless it is queued already, and reports whether it was
// not.
func (q *keyQueue) pushOnce(key int) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if slices.ContainsFunc(q.keys, func(k queuedKey) bool { return k.key == key }) {
		return false
	}
	q.keys = append(q.keys, queuedKey{key: key})
	q.wake()
	return true
}

func (q *keyQueue) wake() {
	select {
	case q.ready <- struct{}{}:
	default:
	}
}

func (q *keyQueue) pushFront(key int) {
	q.mu.Lock()
	queued := queuedKey{key: key}
	switch key {
	case PasteKey:
		queued.paste = q.pasted
	case MouseKey:
		queued.mouse = q.mouse
	}
	q.keys = append([]queuedKey{queued}, q.keys...)
	q.mu.Unlock()
}

func (q *keyQueue) pending() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.keys) > 0
}

func (q *keyQueue) take() (int, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.keys) == 0 {
		return 0, false
	}
	queued := q.keys[0]
	q.keys = q.keys[1:]
	switch queued.key {
	case PasteKey:
		q.pasted = queued.paste
	case MouseKey:
		q.mouse = queued.mouse
	}
	return queued.key, true
}

func (q *keyQueue) lastMouse() Mouse {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.mouse
}

func (q *keyQueue) lastPaste() Paste {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.pasted
}

// wait returns the next key, waiting for one if there is none.
func (q *keyQueue) wait() int {
	for {
		if key, ok := q.take(); ok {
			return key
		}
		q.waiting.Store(true)
		if key, ok := q.take(); ok {
			q.waiting.Store(false)
			return key
		}
		<-q.ready
		q.waiting.Store(false)
	}
}

// Start opens the terminal, if standard input and output are a terminal.
func (t *tcellTerminal) Start() (TermInfo, bool, error) {
	info := TermInfo{Name: "", Width: 80, Height: 4}
	if v, err := strconv.Atoi(os.Getenv("LUD_REFRESH_DELAY")); err == nil && v > 0 {
		t.refreshDelay = v
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return info, false, nil
	}
	termType := os.Getenv("TERM")
	if termType == "" || termType == "dumb" {
		return info, false, unusableTerminal(termType, errCannotPositionCursor)
	}
	readControlChars()

	// The controlling terminal, rather than standard input, as tcell
	// cannot interrupt a read of standard input to give the terminal to a
	// shell, and the read left waiting takes the next keys typed.
	dev, err := tty.NewDevTty()
	if err != nil {
		return info, false, nil
	}
	screen, err := newTcellScreen(dev)
	if err != nil {
		return info, false, nil
	}
	t.stopSuspends = catchSuspends()
	if err := screen.Init(); err != nil {
		t.stopSuspends()
		t.stopSuspends = nil
		return info, false, nil
	}
	t.attach(screen)
	t.stopInterrupts = CatchInterrupts()
	if windup != nil {
		t.stopHangups = catchHangups(func() { t.keys.push(0) }, syscall.SIGHUP, syscall.SIGTERM)
	}

	info.Width, info.Height = screen.Size()
	info.Name = termType
	return info, true, nil
}

// newTcellScreen returns a screen on tty set up as Ludwig needs it. tcell
// asks the terminal for the Kitty keyboard protocol while it has the screen,
// and attach adds xterm's modifyOtherKeys, so that a terminal with either
// tells apart keys such as SHIFT-RETURN and RETURN, which send the same byte
// otherwise; a terminal with neither ignores the requests. Setting
// TCELL_KEYBOARD_PROTOCOL leaves the choice to tcell, which asks for the
// protocol it names, or none for legacy, and attach then adds nothing. It
// does not query the terminal, as Ludwig needs nothing a reply would tell
// it, and a reply arriving after the editor has stopped would be typed into
// the shell.
func newTcellScreen(tty tcell.Tty) (tcell.Screen, error) {
	return tcell.NewTerminfoScreenFromTty(newOrderedTty(&ctrlHTty{Tty: tty}),
		tcell.OptNegotiation(false),
		tcell.OptKeyboardProtocol(tcell.KittyKeyboard),
		tcell.OptAltScreen(true),
	)
}

// xterm's requests for modifyOtherKeys mode 2, which reports every key
// with a modifier, and for its end. tcell manages only one keyboard
// protocol, so Ludwig sends these itself; a terminal with both protocols
// favours the Kitty one.
const (
	modifyOtherKeysOn  = "\x1b[>4;2m"
	modifyOtherKeysOff = "\x1b[>4;0m"
)

// keyboardProtocolEnv is the variable through which tcell lets the user
// choose its keyboard protocol.
const keyboardProtocolEnv = "TCELL_KEYBOARD_PROTOCOL"

// setModifyOtherKeys asks the terminal for modifyOtherKeys, or for its end,
// unless the user has chosen tcell's keyboard protocol for it.
func (t *tcellTerminal) setModifyOtherKeys(on bool) {
	if !t.modifyOtherKeys {
		return
	}
	request := modifyOtherKeysOff
	if on {
		request = modifyOtherKeysOn
	}
	if tty, ok := t.screen.Tty(); ok {
		_, _ = tty.Write([]byte(request))
	}
}

// attach starts drawing on an initialised screen, and reading its events.
// Pastes are bracketed, so that a paste reaches the editor as text rather
// than as keys that would run as commands.
func (t *tcellTerminal) attach(screen tcell.Screen) {
	screen.EnablePaste()
	t.screen = screen
	t.blank = tcell.StyleDefault
	t.styles = []tcell.Style{tcell.StyleDefault}
	t.styleNrs = map[highlight.Style]int{}
	t.keys = newKeyQueue()
	t.primary = MouseButton{Post: t.keys.pushMouse}
	t.secondary = SecondaryButton(t.keys.pushMouse)
	t.modifyOtherKeys = os.Getenv(keyboardProtocolEnv) == ""
	t.setModifyOtherKeys(true)
	t.watch()
}

// watch starts a goroutine that reads the terminal's events for as long as
// the editor runs, and turns them into keys.
func (t *tcellTerminal) watch() {
	t.stop = make(chan struct{})
	events := t.screen.EventQ()
	w, h := t.screen.Size()
	t.watched.Go(func() {
		for {
			var stalled <-chan time.Time
			if t.pasting != nil {
				stalled = time.After(pasteIdleTimeout)
			}
			var held <-chan time.Time
			if next, ok := t.primary.Hold(time.Now(), h); ok {
				held = time.After(time.Until(next))
			}
			select {
			case <-t.stop:
				return
			case <-stalled:
				t.endPaste(true)
			case <-held:
			case ev := <-events:
				if resize, ok := ev.(*tcell.EventResize); ok {
					if rw, rh := resize.Size(); rw != w || rh != h {
						w, h = rw, rh
						t.keys.push(keyResize)
					}
					continue
				}
				t.handleEvent(ev)
			}
		}
	})
}

// pasteIdleTimeout is how long a paste may go without a key before it is
// taken to have ended. A terminal sends a paste in one burst, so a pause
// means the end was lost, or the start was typed rather than pasted; without
// a limit every key after it would be gathered into the paste, unseen.
var pasteIdleTimeout = 2 * time.Second

// endPaste queues the paste being collected, if there is one, noting
// whether it stalled rather than ended.
func (t *tcellTerminal) endPaste(stalled bool) {
	if t.pasting != nil {
		t.keys.pushPaste(Paste{Text: t.pasting.String(), Stalled: stalled})
		t.pasting = nil
	}
}

func (t *tcellTerminal) handleEvent(ev tcell.Event) {
	switch ev := ev.(type) {
	case *tcell.EventMouse:
		t.handleMouse(ev)
	case *tcell.EventPaste:
		if ev.Start() {
			t.pasting = &strings.Builder{}
		} else {
			t.endPaste(false)
		}
	case *tcell.EventKey:
		if t.pasting != nil {
			// The keys of a paste are its text, even the interrupt and
			// suspend characters. A special key has no text, so the
			// terminal will not send one in a paste.
			for _, key := range tcellKeys(ev) {
				if !IsSpecialKey(key) {
					t.pasting.WriteRune(rune(key))
				}
			}
			return
		}
		// If the terminal never reports that the button was let go, a key
		// stops the scrolling.
		t.primary.StopHolds()
		t.keys.pressed(typedKeys(ev))
	}
}

func (t *tcellTerminal) InitColors(theme string) (*Colors, error) {
	colors := t.screen.Colors()
	if colors < 8 {
		return nil, nil
	}
	trueColor := colors > 256
	colors = min(colors, 256)
	chosen, err := highlight.ChooseTheme(theme, colors)
	if chosen == nil {
		return nil, err
	}
	color := func(c highlight.Color) tcell.Color {
		if trueColor && c.RGB {
			return tcell.NewRGBColor(int32(c.R), int32(c.G), int32(c.B))
		}
		if i := highlight.TerminalColor(c, colors); i >= 0 {
			return tcell.PaletteColor(i)
		}
		return tcell.ColorDefault
	}
	tcellStyle := func(s highlight.Style) tcell.Style {
		return tcell.StyleDefault.Foreground(color(s.FG)).Background(color(s.BG)).
			Bold(s.Bold).Italic(s.Italic).Underline(s.Underline)
	}
	def := chosen.DefaultStyle()
	t.blank = tcell.StyleDefault.Foreground(color(def.FG)).Background(color(def.BG))
	t.screen.SetStyle(t.blank)
	// The cursor colour is sent as RGB whatever the palette's size, and
	// tcell puts the terminal's own colour back when it stops or suspends.
	if c, ok := chosen.CursorColor(); ok {
		t.screen.SetCursorStyle(tcell.CursorStyleDefault, tcell.NewRGBColor(int32(c.R), int32(c.G), int32(c.B)))
	}
	return &Colors{Theme: chosen, styleNr: func(s highlight.Style) int {
		nr, ok := t.styleNrs[s]
		if !ok {
			nr = len(t.styles)
			t.styles = append(t.styles, tcellStyle(s))
			t.styleNrs[s] = nr
		}
		return nr
	}}, err
}

// Stop closes the screen. It is drawn on the alternate screen, so the
// terminal goes back to showing what it showed before the editor started.
func (t *tcellTerminal) Stop() {
	if t.screen == nil {
		return
	}
	close(t.stop)
	t.watched.Wait()
	t.setModifyOtherKeys(false)
	t.screen.Fini()
	t.screen = nil
	if t.stopInterrupts != nil {
		t.stopInterrupts()
		t.stopInterrupts = nil
	}
	if t.stopSuspends != nil {
		t.stopSuspends()
		t.stopSuspends = nil
	}
	if t.stopHangups != nil {
		t.stopHangups()
		t.stopHangups = nil
	}
}

// Lend hands the terminal back to the shell, leaving the alternate screen.
// The interrupt handler is dropped for the duration, so that an interrupt
// meant for the child does not reach the editor. tcell forgets the screen's
// contents when it is suspended, so they are kept here and put back when the
// terminal is reclaimed: whatever ran in the meantime drew on the normal
// screen, and left the editor's alone.
func (t *tcellTerminal) Lend() (reclaim func(), err error) {
	if t.screen == nil {
		return func() {}, nil
	}
	if t.stopInterrupts != nil {
		t.stopInterrupts()
		t.stopInterrupts = nil
	}
	_, height := t.screen.Size()
	rows := make([][]cell, height)
	for y := range rows {
		rows[y] = t.row(y)
	}
	t.setModifyOtherKeys(false)
	_ = t.screen.Suspend()
	return func() {
		_ = t.screen.Resume()
		t.setModifyOtherKeys(true)
		t.screen.Fill(' ', t.blank)
		for y, cells := range rows {
			t.putRow(y, 0, cells)
		}
		t.screen.Show()
		t.stopInterrupts = CatchInterrupts()
	}, nil
}

func (t *tcellTerminal) MoveCursor(x, y int) {
	t.x, t.y = x-1, y-1
}

func (t *tcellTerminal) CursorPos() (int, int) {
	return t.x + 1, t.y + 1
}

func (t *tcellTerminal) Size() (int, int) {
	return t.screen.Size()
}

func (t *tcellTerminal) NewSize() (int, int) {
	t.screen.Sync()
	return t.screen.Size()
}

// Flush shows what has been drawn, with the cursor where Ludwig left it.
func (t *tcellTerminal) Flush() {
	t.screen.ShowCursor(t.x, t.y)
	t.screen.Show()
	if t.refreshDelay > 0 {
		time.Sleep(time.Duration(t.refreshDelay) * time.Millisecond)
	}
}

// SetDocument does nothing, as the title of the terminal's window belongs to
// the shell.
func (t *tcellTerminal) SetDocument(string, bool) {}

// SetClipboard sends text to the terminal in an OSC 52 sequence, which
// terminals that support it put on the clipboard, over ssh as well.
func (t *tcellTerminal) SetClipboard(text string) {
	t.copied = text
	t.screen.SetClipboard([]byte(text))
}

func (t *tcellTerminal) Clipboard() (string, bool) {
	return t.copied, t.copied != ""
}

// Beep rings the terminal's bell, so that the terminal's own settings decide
// whether it is a sound, a flash or nothing. Flashing the screen with
// reverse video, as ncurses' flash does, is not seen on a screen drawn in
// explicit colours.
func (t *tcellTerminal) Beep() {
	t.screen.Show()
	_ = t.screen.Beep()
}

// current returns the style that output is drawn in.
func (t *tcellTerminal) current() tcell.Style {
	st := t.blank
	if t.style != 0 {
		st = t.styles[t.style]
	}
	if t.italic {
		st = st.Italic(true)
	}
	if t.underline {
		st = st.Underline(true)
	}
	return st.Bold(st.HasBold() || t.bold).Dim(t.dim).Reverse(t.reverse)
}

// Print puts str at the cursor a grapheme cluster at a time, and moves the
// cursor on by the width Ludwig gives the cluster's characters, the sum of
// CharWidth's, so that it stays where Ludwig expects. tcell measures some
// clusters otherwise, such as an emoji with a variation selector or a skin
// tone; such a cluster is put a character at a time instead, without its
// zero-width characters, and a character tcell would still draw at another
// width is drawn as U+FFFD, padded to Ludwig's width.
//
// Text past the right edge is dropped, and the cursor stops one column past
// it. A zero-width character with nothing before it in its cluster, such as
// a combining mark printed alone, joins the character left of the cursor,
// unless tcell would then draw that character wider or narrower.
func (t *tcellTerminal) Print(str string) {
	width, _ := t.screen.Size()
	style := t.current()
	for str != "" {
		if r, size := utf8.DecodeRuneInString(str); CharWidth(r) == 0 {
			t.join(str[:size])
			str = str[size:]
			continue
		}
		if t.x >= width {
			break
		}
		t.splitWide(t.x)
		was, wasStyle, _ := t.screen.Get(t.x, t.y)
		rest, w := t.screen.Put(t.x, t.y, str, style)
		if rest == str {
			return
		}
		cluster := str[:len(str)-len(rest)]
		str = rest
		if want := StringWidth(cluster); w != want {
			t.screen.Put(t.x, t.y, was, wasStyle)
			t.putEach(cluster, style)
			continue
		}
		t.x += w
	}
	t.x = min(t.x, width)
}

// splitWide blanks the wide character whose right half is at column x, which
// is about to be drawn over, as a terminal would.
func (t *tcellTerminal) splitWide(x int) {
	if x == 0 {
		return
	}
	if _, style, w := t.screen.Get(x-1, t.y); w == 2 {
		t.screen.Put(x-1, t.y, " ", style)
	}
}

func (t *tcellTerminal) join(mark string) {
	x := t.x - 1
	if x < 0 {
		return
	}
	if x > 0 {
		if _, _, w := t.screen.Get(x-1, t.y); w == 2 {
			x--
		}
	}
	str, style, w := t.screen.Get(x, t.y)
	if _, joined := t.screen.Put(x, t.y, str+mark, style); joined != w {
		t.screen.Put(x, t.y, str, style)
	}
}

func (t *tcellTerminal) putEach(cluster string, style tcell.Style) {
	width, _ := t.screen.Size()
	for _, r := range cluster {
		want := CharWidth(r)
		if want == 0 {
			continue
		}
		if t.x >= width {
			return
		}
		if _, w := t.screen.Put(t.x, t.y, string(r), style); w != want {
			t.screen.Put(t.x, t.y, "\uFFFD", style)
			for i := 1; i < want; i++ {
				t.screen.Put(t.x+i, t.y, " ", style)
			}
		}
		t.x += want
	}
}

func (t *tcellTerminal) PutChar(ch rune) {
	if ch == BS {
		t.x = max(t.x-1, 0)
		return
	}
	t.Print(string(ch))
}

func (t *tcellTerminal) ClearToEOL() {
	width, _ := t.screen.Size()
	t.screen.FillArea(t.x, t.y, width-t.x, 1, ' ', t.blank)
}

func (t *tcellTerminal) ClearToEOS() {
	width, height := t.screen.Size()
	t.ClearToEOL()
	t.screen.FillArea(0, t.y+1, width, height-t.y-1, ' ', t.blank)
}

func (t *tcellTerminal) ClearScreen() {
	t.screen.Fill(' ', t.blank)
	t.x, t.y = 0, 0
}

// cell is a cell's contents as tcell holds them.
type cell struct {
	str   string
	style tcell.Style
	width int
}

// row returns the cells of row y, one for each column; the column after a
// wide character holds an empty cell.
func (t *tcellTerminal) row(y int) []cell {
	width, _ := t.screen.Size()
	cells := make([]cell, width)
	for x := 0; x < width; {
		str, style, w := t.screen.Get(x, y)
		cells[x] = cell{str, style, w}
		for i := 1; i < w && x+i < width; i++ {
			cells[x+i] = cell{"", style, 0}
		}
		x += max(w, 1)
	}
	return cells
}

// putRow writes cells into row y from column x, leaving out a wide
// character that the row's end cuts in two.
func (t *tcellTerminal) putRow(y, x int, cells []cell) {
	width, _ := t.screen.Size()
	for _, c := range cells {
		if x >= width {
			return
		}
		switch {
		case c.width == 0:
		case x+c.width > width:
			t.screen.Put(x, y, " ", t.blank)
		default:
			t.screen.Put(x, y, c.str, c.style)
		}
		x++
	}
}

// moveRows moves the rows from top to bottom, inclusive, by n rows: down if
// n is positive, up if it is negative. The rows left behind are blanked.
func (t *tcellTerminal) moveRows(top, bottom, n int) {
	width, _ := t.screen.Size()
	if n > 0 {
		for y := bottom; y >= top+n; y-- {
			t.screen.FillArea(0, y, width, 1, ' ', t.blank)
			t.putRow(y, 0, t.row(y-n))
		}
		t.screen.FillArea(0, top, width, min(n, bottom-top+1), ' ', t.blank)
		return
	}
	n = -n
	for y := top; y <= bottom-n; y++ {
		t.screen.FillArea(0, y, width, 1, ' ', t.blank)
		t.putRow(y, 0, t.row(y+n))
	}
	from := max(bottom-n+1, top)
	t.screen.FillArea(0, from, width, bottom-from+1, ' ', t.blank)
}

func (t *tcellTerminal) Scroll(n int) {
	_, height := t.screen.Size()
	t.moveRows(0, height-1, -n)
}

func (t *tcellTerminal) InsertLines(n int) {
	_, height := t.screen.Size()
	t.moveRows(t.y, height-1, n)
}

func (t *tcellTerminal) DeleteLines(n int) {
	_, height := t.screen.Size()
	t.moveRows(t.y, height-1, -n)
}

func (t *tcellTerminal) InsertChars(n int) {
	width, _ := t.screen.Size()
	cells := t.row(t.y)[t.x:]
	t.screen.FillArea(t.x, t.y, width-t.x, 1, ' ', t.blank)
	t.putRow(t.y, t.x+n, cells)
}

func (t *tcellTerminal) SetAttr(attr Attr) {
	if attr == attrReverse {
		// Added to whatever is set, so a stand-in keeps its colour.
		t.reverse = true
		return
	}
	t.reverse = false
	t.bold = attr == attrBold || attr == attrBoldUnderline
	t.dim = attr == attrDim
	t.italic = attr == attrItalic
	t.underline = attr == attrBoldUnderline
}

func (t *tcellTerminal) SetStyle(style int) {
	if style >= 0 && style < len(t.styles) {
		t.style = style
	}
}

func (t *tcellTerminal) ReadKey() int {
	return t.keys.wait()
}

func (t *tcellTerminal) KeyPending() bool {
	return t.keys.pending()
}

func (t *tcellTerminal) Pasted() Paste {
	return t.keys.lastPaste()
}

// FilesToOpen returns nothing, as a terminal has no way to ask.
func (t *tcellTerminal) FilesToOpen() []string { return nil }

func (t *tcellTerminal) Mouse() Mouse {
	return t.keys.lastMouse()
}

// SetMouse reports the buttons, the wheel, and motion while a button is down.
// A drag with the terminal's modifier key is not reported, and still selects
// text for the terminal.
func (t *tcellTerminal) SetMouse(on bool) {
	if t.screen == nil {
		return
	}
	if on {
		t.screen.EnableMouse(tcell.MouseDragEvents)
	} else {
		t.screen.DisableMouse()
	}
}

// handleMouse queues the clicks and drags of the primary button, the clicks of
// the secondary button while the primary is not down, and a step of the wheel
// as it comes. Other buttons are ignored, and so is the mouse during a paste.
func (t *tcellTerminal) handleMouse(ev *tcell.EventMouse) {
	if t.pasting != nil {
		return
	}
	x, y := ev.Position()
	x, y = x+1, y+1
	buttons := ev.Buttons()
	switch {
	case buttons&tcell.WheelUp != 0:
		t.keys.pushMouse(Mouse{X: x, Y: y, Wheel: -1})
	case buttons&tcell.WheelDown != 0:
		t.keys.pushMouse(Mouse{X: x, Y: y, Wheel: 1})
	case buttons&tcell.Button1 != 0:
		pressOrMove(&t.primary, x, y)
	case buttons&tcell.Button2 != 0 && !t.primary.Down():
		pressOrMove(&t.secondary, x, y)
	case buttons == tcell.ButtonNone:
		t.primary.Release(x, y)
		t.secondary.Release(x, y)
	}
}

// pressOrMove tells button that it is down at (x, y), which the terminal
// reports alike when it is pressed and when the mouse then moves.
func pressOrMove(button *MouseButton, x, y int) {
	if button.Down() {
		button.Move(x, y)
	} else {
		button.Press(x, y)
	}
}

func (t *tcellTerminal) UngetKey(key int) {
	t.keys.pushFront(key)
}
