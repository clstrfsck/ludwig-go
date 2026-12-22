// Package ncurses provides a minimal cgo wrapper for the ncurses library
package ncurses

/*
#cgo linux LDFLAGS: -lncursesw
#cgo !linux LDFLAGS: -lncurses
// Declare the wide-character functions such as wget_wch. macOS's ncurses
// has them in its one library; on Linux they are in ncursesw.
#define NCURSES_WIDECHAR 1
#include <ncurses.h>
#include <term.h>
#include <stdlib.h>
#include <locale.h>

#define TERMINAL_USABLE 2

// Returns TERMINAL_USABLE if the terminal named by TERM can position the
// cursor, or else setupterm's error code: 1 for a hardcopy terminal or one
// that cannot position the cursor, 0 for an unknown type, and -1 if there is
// no terminfo database to look in.
static int check_terminal(void) {
	int err = 0;
	if (setupterm(NULL, 1, &err) != OK) {
		return err;
	}
	char *cup = tigetstr("cup");
	int usable = cup != NULL && cup != (char *)-1;
	del_curterm(cur_term);
	return usable ? TERMINAL_USABLE : 1;
}

// Helper to setup locale
static WINDOW* init_ncurses() {
    setlocale(LC_ALL, "");
    return initscr();
}

// Helper function to get KEY_MAX
static int get_key_max() {
	return KEY_MAX;
}

// Helper function to wrap COLOR_PAIR macro
static int color_pair_attr(int pair) {
	return (int)COLOR_PAIR(pair);
}

static int attr_pairs(void) {
	return PAIR_NUMBER(A_COLOR) + 1;
}

// Helper functions for getyx and getmaxyx macros
static void get_yx(WINDOW *win, int *y, int *x) {
	getyx(win, *y, *x);
}

static void get_maxyx(WINDOW *win, int *y, int *x) {
	getmaxyx(win, *y, *x);
}

static int get_wide_char(WINDOW *win, int *value) {
	wint_t ch = 0;
	int status = wget_wch(win, &ch);
	*value = (int)ch;
	return status;
}

static int unget_wide_char(int ch) {
	return unget_wch((wchar_t)ch);
}
*/
import "C"
import (
	"errors"
	"unsafe"
)

// Window represents an ncurses window
type Window struct {
	win *C.WINDOW
}

// Key represents a key code
type Key int

// Char represents a character
type Char rune

// Attribute constants
const (
	A_BOLD      int = C.A_BOLD
	A_DIM       int = C.A_DIM
	A_REVERSE   int = C.A_REVERSE
	A_UNDERLINE int = C.A_UNDERLINE
	A_ITALIC    int = C.A_ITALIC
)

// Color constants (standard ncurses values)
const (
	COLOR_BLACK   = 0
	COLOR_RED     = 1
	COLOR_GREEN   = 2
	COLOR_YELLOW  = 3
	COLOR_BLUE    = 4
	COLOR_MAGENTA = 5
	COLOR_CYAN    = 6
	COLOR_WHITE   = 7
)

// Error constants
const (
	ERR = (-1)
)

// keyCodeYes is what wget_wch returns when it has read a function key, such
// as an arrow, rather than a character.
const keyCodeYes = C.KEY_CODE_YES

// Key constants
const (
	KEY_BACKSPACE = C.KEY_BACKSPACE
	KEY_RESIZE    = C.KEY_RESIZE
	KEY_DOWN      = C.KEY_DOWN
	KEY_UP        = C.KEY_UP
	KEY_LEFT      = C.KEY_LEFT
	KEY_RIGHT     = C.KEY_RIGHT
	KEY_HOME      = C.KEY_HOME
	KEY_BREAK     = C.KEY_BREAK
	KEY_F0        = C.KEY_F0
	KEY_DC        = C.KEY_DC
	KEY_IC        = C.KEY_IC
	KEY_NPAGE     = C.KEY_NPAGE
	KEY_PPAGE     = C.KEY_PPAGE
	KEY_END       = C.KEY_END
	KEY_BTAB      = C.KEY_BTAB
)

var (
	// KEY_MAX is the maximum key value
	KEY_MAX int
	// stdscr is the standard screen window
	stdscr *Window
)

// Init initializes ncurses and returns the standard screen window
func Init() (*Window, error) {
	cwin := C.init_ncurses()
	if cwin == nil {
		return nil, ErrInitFailed
	}
	KEY_MAX = int(C.get_key_max())
	stdscr = &Window{win: cwin}
	return stdscr, nil
}

// EndWin leaves curses mode and restores the terminal.
func EndWin() {
	C.endwin()
}

// SaveProgMode records the current terminal modes as the program's, so that
// RestoreProgMode can return to them after the terminal has been lent out.
func SaveProgMode() {
	C.def_prog_mode()
}

// RestoreProgMode returns the terminal to the modes SaveProgMode recorded.
func RestoreProgMode() {
	C.reset_prog_mode()
}

// Raw sets raw mode
func Raw(enable bool) {
	if enable {
		C.raw()
	} else {
		C.noraw()
	}
}

// CBreak sets cbreak mode, which delivers keys as they are typed but leaves
// the terminal driver handling the interrupt, quit and suspend characters.
func CBreak(enable bool) {
	if enable {
		C.cbreak()
	} else {
		C.nocbreak()
	}
}

// Echo sets echo mode
func Echo(enable bool) {
	if enable {
		C.echo()
	} else {
		C.noecho()
	}
}

// NewLines sets newline translation mode
func NewLines(enable bool) {
	if enable {
		C.nl()
	} else {
		C.nonl()
	}
}

// Flash flashes the screen
func Flash() {
	C.flash()
}

// CursSet sets the cursor visibility
func CursSet(visibility int) {
	C.curs_set(C.int(visibility))
}

// UnGetChar pushes a character back to the input queue
func UnGetChar(ch Char) {
	C.ungetch(C.int(ch))
}

// UnGetWideChar pushes a character back to the input queue, to be read again
// by GetWideChar as one character, whatever its encoding.
func UnGetWideChar(ch rune) {
	C.unget_wide_char(C.int(ch))
}

// ErrInitFailed is returned by Init when curses could not be started.
var ErrInitFailed = errors.New("ncurses initialization failed")

// The reasons CheckTerminal gives for curses being unable to drive a
// terminal.
var (
	ErrCannotPositionCursor = errors.New("cannot position the cursor")
	ErrUnknownTerminal      = errors.New("is unknown")
	ErrNoTerminfo           = errors.New("cannot be looked up, as no terminfo database was found")
)

// CheckTerminal reports why curses cannot use the terminal that TERM
// names, or nil if it can. Init exits the program instead of returning an
// error for such a terminal, so this must be called first.
func CheckTerminal() error {
	switch C.check_terminal() {
	case C.TERMINAL_USABLE:
		return nil
	case 1:
		return ErrCannotPositionCursor
	case 0:
		return ErrUnknownTerminal
	default:
		return ErrNoTerminfo
	}
}

// Window methods

// Move moves the cursor to the specified position
func (w *Window) Move(y, x int) {
	C.wmove(w.win, C.int(y), C.int(x))
}

// Refresh refreshes the window
func (w *Window) Refresh() {
	C.wrefresh(w.win)
}

// ClearToEOL clears from cursor to end of line
func (w *Window) ClearToEOL() {
	C.wclrtoeol(w.win)
}

// Print prints a string
func (w *Window) Print(str string) {
	cstr := C.CString(str)
	defer C.free(unsafe.Pointer(cstr))
	C.waddstr(w.win, cstr)
}

// AddChar adds a character at the cursor position
func (w *Window) AddChar(ch Char) {
	C.waddch(w.win, C.chtype(ch))
}

// Clear clears the entire window
func (w *Window) Clear() {
	C.wclear(w.win)
}

// ClearToBottom clears from cursor to bottom of window
func (w *Window) ClearToBottom() {
	C.wclrtobot(w.win)
}

// ClearOk makes the next Refresh redraw the whole screen from scratch.
func (w *Window) ClearOk(enable bool) {
	C.clearok(w.win, C.bool(enable))
}

// ScrollOk sets scrolling mode
func (w *Window) ScrollOk(enable bool) {
	C.scrollok(w.win, C.bool(enable))
}

// Scroll scrolls the window by n lines
func (w *Window) Scroll(n int) {
	C.wscrl(w.win, C.int(n))
}

// InsDelLines inserts or deletes lines (negative n deletes)
func (w *Window) InsDelLines(n int) {
	C.winsdelln(w.win, C.int(n))
}

// InsChar inserts a character at cursor position
func (w *Window) InsChar(ch Char) {
	C.winsch(w.win, C.chtype(ch))
}

// DelChar deletes character at cursor position
func (w *Window) DelChar() {
	C.wdelch(w.win)
}

// CursorYX returns the current cursor position
func (w *Window) CursorYX() (y, x int) {
	var cy, cx C.int
	C.get_yx(w.win, &cy, &cx)
	return int(cy), int(cx)
}

// MaxYX returns the maximum window size
func (w *Window) MaxYX() (y, x int) {
	var my, mx C.int
	C.get_maxyx(w.win, &my, &mx)
	return int(my), int(mx)
}

// GetChar gets a character from the window
func (w *Window) GetChar() Key {
	ch := C.wgetch(w.win)
	return Key(ch)
}

// GetWideChar reads one key: a whole character, however many bytes the
// terminal sent it as, or a function key. It returns the character, or with
// isKey set an ncurses key code such as KEY_LEFT. ok is false when nothing was
// read, as when the window is in no-delay mode and no key is waiting.
func (w *Window) GetWideChar() (value int, isKey bool, ok bool) {
	var v C.int
	switch C.get_wide_char(w.win, &v) {
	case C.OK:
		return int(v), false, true
	case keyCodeYes:
		return int(v), true, true
	}
	return 0, false, false
}

// NoDelay makes GetChar return ERR at once, rather than wait, when no key
// is available.
func (w *Window) NoDelay(enable bool) {
	C.nodelay(w.win, C.bool(enable))
}

// Keypad enables or disables keypad mode
func (w *Window) Keypad(enable bool) {
	C.keypad(w.win, C.bool(enable))
}

// AttrOn turns on the specified attributes
func (w *Window) AttrOn(attr int) {
	C.wattron(w.win, C.int(attr))
}

// AttrOff turns off the specified attributes
func (w *Window) AttrOff(attr int) {
	C.wattroff(w.win, C.int(attr))
}

// StartColor initializes color support
func StartColor() { C.start_color() }

// UseDefaultColors allows use of -1 as default terminal color
func UseDefaultColors() { C.use_default_colors() }

// HasColors returns true if the terminal supports colors
func HasColors() bool { return bool(C.has_colors()) }

// Colors returns the number of colors supported
func Colors() int { return int(C.COLORS) }

// ColorPairs returns the number of color pairs supported
func ColorPairs() int { return int(C.COLOR_PAIRS) }

// AttrPairs returns the number of colour pairs that an attribute value, as
// ColorPair returns, can hold. The value for a pair at or above it is not
// that pair's: newer ncurses masks it, so that it wraps to a lower pair,
// and older ncurses, such as macOS's, lets it spill into other attributes'
// bits, such as standout's.
func AttrPairs() int { return int(C.attr_pairs()) }

// CanChangeColor reports whether the terminal allows its colours to be
// redefined.
func CanChangeColor() bool { return bool(C.can_change_color()) }

// InitPair initializes a color pair (pair, fg, bg); use -1 for default color.
// Returns true on success, false on failure.
func InitPair(pair, fg, bg int) bool {
	return C.init_pair(C.short(pair), C.short(fg), C.short(bg)) != ERR
}

// InitColor initializes a color definition (color, r, g, b) with RGB values 0-1000.
// Returns true on success, false on failure.
func InitColor(color, r, g, b int) bool {
	return C.init_color(C.short(color), C.short(r), C.short(g), C.short(b)) != ERR
}

// ColorContent reads a colour's red, green and blue components, reporting
// whether it succeeded.
func ColorContent(color int, r, g, b *int) bool {
	var cr, cg, cb C.short
	result := C.color_content(C.short(color), &cr, &cg, &cb)
	*r = int(cr)
	*g = int(cg)
	*b = int(cb)
	return result != ERR
}

// ColorPair returns the attribute value for a color pair
func ColorPair(pair int) int {
	return int(C.color_pair_attr(C.int(pair)))
}

// BkColor sets the background color pair
func BkColor(pair int) {
	C.bkgdset(C.chtype(C.color_pair_attr(C.int(pair))) | C.chtype(' '))
}

// IntrFlush controls interrupt flush
func (w *Window) IntrFlush(enable bool) {
	C.intrflush(w.win, C.bool(enable))
}

// Idlok enables or disables use of hardware insert/delete line feature
func (w *Window) Idlok(enable bool) {
	C.idlok(w.win, C.bool(enable))
}

// Idcok enables or disables use of hardware insert/delete character feature
func (w *Window) Idcok(enable bool) {
	C.idcok(w.win, C.bool(enable))
}
