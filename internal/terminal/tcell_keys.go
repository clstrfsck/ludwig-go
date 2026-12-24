package terminal

import (
	"bytes"
	"unicode/utf8"

	"github.com/gdamore/tcell/v3"
)

// tcellSpecialKeys gives the curses key code that ncurses reports for each
// of tcell's special keys, under the usual xterm description.
var tcellSpecialKeys = map[tcell.Key]int{
	tcell.KeyDown:      0402, // KEY_DOWN
	tcell.KeyUp:        0403, // KEY_UP
	tcell.KeyLeft:      0404, // KEY_LEFT
	tcell.KeyRight:     0405, // KEY_RIGHT
	tcell.KeyHome:      0406, // KEY_HOME
	tcell.KeyDelete:    0512, // KEY_DC
	tcell.KeyInsert:    0513, // KEY_IC
	tcell.KeyClear:     0515, // KEY_CLEAR
	tcell.KeyPgDn:      0522, // KEY_NPAGE
	tcell.KeyPgUp:      0523, // KEY_PPAGE
	tcell.KeyPrint:     0532, // KEY_PRINT
	tcell.KeyUpLeft:    0534, // KEY_A1
	tcell.KeyUpRight:   0535, // KEY_A3
	tcell.KeyCenter:    0536, // KEY_B2
	tcell.KeyDownLeft:  0537, // KEY_C1
	tcell.KeyDownRight: 0540, // KEY_C3
	tcell.KeyBacktab:   0541, // KEY_BTAB
	tcell.KeyCancel:    0543, // KEY_CANCEL
	tcell.KeyEnd:       0550, // KEY_END
	tcell.KeyExit:      0551, // KEY_EXIT
	tcell.KeyHelp:      0553, // KEY_HELP
}

// tcellShiftedKeys gives the curses key code of each special key that
// curses has a code for when shifted.
var tcellShiftedKeys = map[tcell.Key]int{
	tcell.KeyDown:   0520, // KEY_SF
	tcell.KeyUp:     0521, // KEY_SR
	tcell.KeyDelete: 0577, // KEY_SDC
	tcell.KeyEnd:    0602, // KEY_SEND
	tcell.KeyHome:   0607, // KEY_SHOME
	tcell.KeyInsert: 0610, // KEY_SIC
	tcell.KeyLeft:   0611, // KEY_SLEFT
	tcell.KeyRight:  0622, // KEY_SRIGHT
}

const (
	cursesKeyF0  = 0410 // KEY_F0; KEY_F(n) is KEY_F0 + n
	cursesMaxF   = 63
	escapeKey    = 27
	ctrlModifier = tcell.ModCtrl
)

// tcellKeys returns the Ludwig key codes for a key event: none for a key
// that ncurses would not report either, two for a key typed with Alt, which
// a terminal sends as Escape and then the key, and one otherwise.
func tcellKeys(ev *tcell.EventKey) []int {
	mod := ev.Modifiers()
	alt := mod&(tcell.ModAlt|tcell.ModMeta) != 0
	key, ok := tcellKey(ev.Key(), ev.Str(), mod&^(tcell.ModAlt|tcell.ModMeta))
	switch {
	case !ok:
		return nil
	case alt:
		return []int{escapeKey, key}
	default:
		return []int{key}
	}
}

func tcellKey(k tcell.Key, str string, mod tcell.ModMask) (int, bool) {
	switch {
	case k == tcell.KeyRune:
		r, size := utf8.DecodeRuneInString(str)
		if size == 0 || size != len(str) {
			return 0, false
		}
		if mod&ctrlModifier != 0 {
			return controlCode(r)
		}
		return int(r), true
	case k >= tcell.KeyCtrlA && k <= tcell.KeyCtrlZ:
		return int(k-tcell.KeyCtrlA) + 1, true
	case k == tcell.KeyBackspace:
		// The terminal sends DEL for the Backspace key, and tcell reports
		// it as Backspace. CTRL/H, which tcell would report the same way,
		// reaches it rewritten by ctrlHTty, so arrives with CTRL.
		if mod&ctrlModifier != 0 {
			return BS, true
		}
		return DEL, true
	case k == tcell.KeyTab, k == tcell.KeyEnter, k == tcell.KeyEsc:
		return int(k), true
	case k < ' ' || k == tcell.KeyDEL:
		return int(k), true
	case k >= tcell.KeyF1 && k <= tcell.KeyF64:
		return functionKey(int(k-tcell.KeyF1)+1, mod)
	}
	if mod&tcell.ModShift != 0 {
		code, ok := tcellShiftedKeys[k]
		return specialKey(code), ok
	}
	if mod != tcell.ModNone {
		return 0, false
	}
	code, ok := tcellSpecialKeys[k]
	return specialKey(code), ok
}

// controlCode returns the control character typed as CTRL with r.
func controlCode(r rune) (int, bool) {
	switch {
	case r == ' ' || r == '@':
		return 0, true
	case r >= 'a' && r <= 'z':
		return int(r-'a') + 1, true
	case r >= 'A' && r <= '_':
		return int(r - '@'), true
	}
	return 0, false
}

// functionKey returns the key code of function key n with modifiers. xterm
// sends a modified F1 to F12 as a higher function key, as its terminfo
// description names them: twelve more for each of Shift, CTRL, CTRL and
// Shift, and Alt, so that ncurses reports SHIFT-FUNCTION-1 as F13.
func functionKey(n int, mod tcell.ModMask) (int, bool) {
	if mod != tcell.ModNone {
		if n > 12 {
			return 0, false
		}
		switch mod {
		case tcell.ModShift:
			n += 12
		case tcell.ModCtrl:
			n += 24
		case tcell.ModCtrl | tcell.ModShift:
			n += 36
		default:
			return 0, false
		}
	}
	if n > cursesMaxF {
		return 0, false
	}
	return specialKey(cursesKeyF0 + n), true
}

// ctrlHSequence is how ctrlHTty passes on CTRL/H: the CSI u form of CTRL
// with h, which tcell decodes as CTRL/H wherever it is enabled or not.
const ctrlHSequence = "\x1b[104;5u"

// ctrlHTty reads from a terminal, passing on CTRL/H as ctrlHSequence. tcell
// reads both CTRL/H and DEL as the Backspace key, but Ludwig binds them to
// different commands, as a terminal's Backspace key sends DEL. Neither byte
// can occur within an escape sequence or a UTF-8 character.
type ctrlHTty struct {
	tcell.Tty
	pending []byte
}

func (t *ctrlHTty) Read(b []byte) (int, error) {
	if len(t.pending) > 0 {
		n := copy(b, t.pending)
		t.pending = t.pending[n:]
		return n, nil
	}
	n, err := t.Tty.Read(b)
	if bytes.IndexByte(b[:n], BS) < 0 {
		return n, err
	}
	out := bytes.ReplaceAll(b[:n], []byte{BS}, []byte(ctrlHSequence))
	n = copy(b, out)
	t.pending = append(t.pending[:0], out[n:]...)
	return n, err
}
