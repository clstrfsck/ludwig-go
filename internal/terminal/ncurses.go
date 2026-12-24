// The ncurses implementation of the Terminal interface.

package terminal

import (
	"fmt"
	"os"
	"strconv"
	"time"
	"unicode/utf8"

	"golang.org/x/term"

	nc "ludwig-go/internal/ncurses"
)

// ncursesTerminal drives a real terminal through ncurses.
type ncursesTerminal struct {
	stdscr       *nc.Window
	setup        bool
	refreshDelay int
	// stopInterrupts stops catching SIGINT, so that once the terminal is
	// closed the interrupt character kills the editor again.
	stopInterrupts func()
	stopSuspends   func()
}

// massageKey converts what ncurses read into a Ludwig key code. A character
// is its own code point. A function key, reported with isKey set, becomes a
// special key, which keeps it clear of every character.
func massageKey(value int, isKey bool) int {
	if !isKey {
		return value
	}
	if value == cursesKeyBackspace {
		return DEL
	}
	if value >= cursesKeyMin && value <= cursesKeyMax {
		return specialKey(value)
	}
	return 0
}

// Start opens the terminal, if standard input and output are a terminal.
func (t *ncursesTerminal) Start() (TermInfo, bool, error) {
	info := TermInfo{Name: "", Width: 80, Height: 4}
	if v, err := strconv.Atoi(os.Getenv("LUD_REFRESH_DELAY")); err == nil && v > 0 {
		t.refreshDelay = v
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return info, false, nil
	}
	if err := nc.CheckTerminal(); err != nil {
		return info, false, unusableTerminal(os.Getenv("TERM"), err)
	}
	t.stopSuspends = catchSuspends()
	stdscr, err := nc.Init()
	if err != nil {
		t.stopSuspends()
		t.stopSuspends = nil
		return info, false, nil
	}
	t.stdscr = stdscr
	t.setup = true
	// Between keystrokes the terminal stays in cbreak, so an interrupt typed
	// while a long command is running arrives as SIGINT and CatchInterrupts
	// records it. GetKey drops to raw for the read itself, so that a key
	// typed at the prompt is seen as a key rather than a signal, which a
	// blocking read would not notice.
	readControlChars()
	nc.CBreak(true)
	t.stopInterrupts = CatchInterrupts()
	nc.Echo(false)
	nc.NewLines(false)
	nc.CursSet(0)
	stdscr.IntrFlush(false)
	stdscr.Keypad(true)
	stdscr.Idlok(true)
	stdscr.Idcok(true)
	stdscr.ScrollOk(false)

	maxY, maxX := stdscr.MaxYX()
	info.Width = maxX
	info.Height = maxY
	info.Name = os.Getenv("TERM")

	return info, true, nil
}

// unusableTerminal explains why the editor cannot run on a terminal of type
// termType, and what to do instead.
func unusableTerminal(termType string, reason error) error {
	const advice = "Ludwig needs a full-screen terminal, or input redirected for batch mode."
	if termType == "" {
		return fmt.Errorf("TERM is not set.\n%s", advice)
	}
	return fmt.Errorf("Terminal type %q %w.\n%s", termType, reason, advice)
}

func (t *ncursesTerminal) InitColors(theme string) (*Colors, error) {
	return ncursesColors(theme)
}

// Stop scrolls the screen, leaves the cursor on the bottom line and closes
// ncurses.
func (t *ncursesTerminal) Stop() {
	if t.setup {
		t.setup = false
		t.Scroll(1)
		_, height := t.Size()
		t.MoveCursor(1, height)
		t.Flush()
		nc.EndWin()
		if t.stopInterrupts != nil {
			t.stopInterrupts()
			t.stopInterrupts = nil
		}
		if t.stopSuspends != nil {
			t.stopSuspends()
			t.stopSuspends = nil
		}
	}
}

// Lend hands the terminal back to the shell: it records the editor's modes,
// moves below the last line so the child's output does not overwrite the
// frame, and leaves curses. reset_prog_mode on the way back restores the
// modes without reopening the screen, and the interrupt handler is dropped
// for the duration so that an interrupt meant for the child does not reach
// the editor.
func (t *ncursesTerminal) Lend() (reclaim func()) {
	if !t.setup {
		return func() {}
	}
	if t.stopInterrupts != nil {
		t.stopInterrupts()
		t.stopInterrupts = nil
	}
	nc.SaveProgMode()
	_, height := t.Size()
	t.MoveCursor(1, height)
	t.Flush()
	nc.EndWin()
	return func() {
		nc.RestoreProgMode()
		t.stopInterrupts = CatchInterrupts()
	}
}

func (t *ncursesTerminal) MoveCursor(x, y int) {
	t.stdscr.Move(y-1, x-1)
}

func (t *ncursesTerminal) CursorPos() (int, int) {
	y, x := t.stdscr.CursorYX()
	return x + 1, y + 1
}

func (t *ncursesTerminal) Size() (int, int) {
	maxY, maxX := t.stdscr.MaxYX()
	return maxX, maxY
}

func (t *ncursesTerminal) NewSize() (int, int) {
	nc.EndWin()
	t.stdscr.Refresh()
	return t.Size()
}

func (t *ncursesTerminal) Flush() {
	t.stdscr.Refresh()
	if t.refreshDelay > 0 {
		time.Sleep(time.Duration(t.refreshDelay) * time.Millisecond)
	}
}

func (t *ncursesTerminal) Beep() {
	nc.Flash()
}

func (t *ncursesTerminal) Print(str string) {
	t.stdscr.Print(str)
}

func (t *ncursesTerminal) PutChar(ch rune) {
	if ch < utf8.RuneSelf {
		t.stdscr.AddChar(nc.Char(ch))
		return
	}
	// waddch takes a single byte, so anything beyond ASCII goes as a UTF-8
	// string, which ncurses decodes under the locale set at start-up.
	t.stdscr.Print(string(ch))
}

func (t *ncursesTerminal) ClearToEOL() {
	t.stdscr.ClearToEOL()
}

func (t *ncursesTerminal) ClearToEOS() {
	t.stdscr.ClearToBottom()
}

func (t *ncursesTerminal) ClearScreen() {
	t.stdscr.Clear()
}

func (t *ncursesTerminal) Scroll(n int) {
	t.stdscr.ScrollOk(true)
	t.stdscr.Scroll(n)
	t.stdscr.ScrollOk(false)
}

func (t *ncursesTerminal) InsertLines(n int) {
	t.stdscr.InsDelLines(n)
}

func (t *ncursesTerminal) DeleteLines(n int) {
	t.stdscr.InsDelLines(-n)
}

func (t *ncursesTerminal) InsertChars(n int) {
	for range n {
		t.stdscr.InsChar(nc.Char(' '))
	}
}

func (t *ncursesTerminal) DeleteChars(n int) {
	for range n {
		t.stdscr.DelChar()
	}
}

func (t *ncursesTerminal) SetAttr(attr Attr) {
	switch attr {
	case attrBold:
		t.stdscr.AttrOn(nc.A_BOLD)
		t.stdscr.AttrOff(nc.A_DIM)
		t.stdscr.AttrOff(nc.A_REVERSE)
	case attrDim:
		t.stdscr.AttrOff(nc.A_BOLD)
		t.stdscr.AttrOn(nc.A_DIM)
		t.stdscr.AttrOff(nc.A_REVERSE)
	case attrReverse:
		// Added to whatever is set, so a stand-in keeps its colour.
		t.stdscr.AttrOn(nc.A_REVERSE)
	default:
		t.stdscr.AttrOff(nc.A_BOLD)
		t.stdscr.AttrOff(nc.A_DIM)
		t.stdscr.AttrOff(nc.A_REVERSE)
	}
}

func (t *ncursesTerminal) StyleOn(style int) {
	t.stdscr.AttrOn(style)
}

func (t *ncursesTerminal) StyleOff(style int) {
	t.stdscr.AttrOff(style)
}

func (t *ncursesTerminal) GetKey() int {
	// An interrupt already waiting means the editor should not sit waiting
	// for a key: the command that was interrupted is being abandoned.
	if Interrupted() {
		return 0
	}
	if suspendRequested.Load() {
		Suspend()
		t.stdscr.ClearOk(true)
		t.stdscr.Refresh()
	}
	nc.CursSet(1)
	t.Flush()

	// Read with the driver's signal characters switched off, so that the
	// interrupt and suspend characters arrive as ordinary keys. A signal
	// will not do for a key typed at the prompt: Go installs its handlers
	// with SA_RESTART, so the kernel resumes the read the signal
	// interrupted and wgetch keeps waiting until the user presses another
	// key, which is what left the screen stale. They are switched back on
	// straight afterwards, so an interrupt typed while a long command runs
	// still arrives as SIGINT and stops it.
	keyHooks.beforeWait()
	restore := disableSignalChars()
	var value int
	var isKey bool
	for {
		var ok bool
		value, isKey, ok = t.stdscr.GetWideChar()
		if ok && (isKey || value != 0) {
			break
		}
	}
	restore()
	key := massageKey(value, isKey)
	keyHooks.afterRead(key)

	if !isKey && value == interruptChar {
		Interrupt()
		nc.CursSet(0)
		return 0
	}

	if isKey && value == cursesKeyResize {
		TtWinChanged = true
	}
	nc.CursSet(0)
	return key
}

func (t *ncursesTerminal) KeyPending() bool {
	t.stdscr.NoDelay(true)
	defer t.stdscr.NoDelay(false)
	for {
		value, isKey, ok := t.stdscr.GetWideChar()
		if !ok {
			return false
		}
		// GetKey discards NUL, so it is not a key that would be read; drop
		// it here too rather than report it, or push it back, as pending.
		if isKey || value != 0 {
			t.UngetKey(massageKey(value, isKey))
			return true
		}
	}
}

func (t *ncursesTerminal) UngetKey(key int) {
	if IsSpecialKey(key) {
		nc.UnGetChar(nc.Char(key - SpecialKeyBase + cursesKeyMin))
		return
	}
	if key >= 0 {
		nc.UnGetWideChar(rune(key))
	}
}

// KeyNames returns the 1-based table of key names.
func (t *ncursesTerminal) KeyNames() []KeyNameRecord {
	return keyNames()
}
