package terminal

import (
	"bytes"
	"unicode"
	"unicode/utf8"

	"github.com/gdamore/tcell/v3"
)

// tcellSpecialKeys gives the key code of each of tcell's special keys that
// Ludwig has a name for.
var tcellSpecialKeys = map[tcell.Key]int{
	tcell.KeyDown:    keyDown,
	tcell.KeyUp:      keyUp,
	tcell.KeyLeft:    keyLeft,
	tcell.KeyRight:   keyRight,
	tcell.KeyHome:    keyHome,
	tcell.KeyDelete:  keyDeleteChar,
	tcell.KeyInsert:  keyInsertChar,
	tcell.KeyClear:   keyCenter, // as tcell reads the keypad
	tcell.KeyPgDn:    keyPageDown,
	tcell.KeyPgUp:    keyPageUp,
	tcell.KeyPrint:   keyPrint,
	tcell.KeyPause:   keyPause,
	tcell.KeyMenu:    keyMenu,
	tcell.KeyCenter:  keyCenter,
	tcell.KeyBacktab: keyBacktab,
	tcell.KeyCancel:  keyCancel,
	tcell.KeyEnd:     keyEnd,
	tcell.KeyHelp:    keyHelp,
}

// tcellShiftedKeys gives the key code of each special key that has a name of
// its own when shifted.
var tcellShiftedKeys = map[tcell.Key]int{
	tcell.KeyDown:   keyScrollForward,
	tcell.KeyUp:     keyScrollReverse,
	tcell.KeyDelete: keyShiftDeleteChar,
	tcell.KeyEnd:    keyShiftEnd,
	tcell.KeyHome:   keyShiftHome,
	tcell.KeyInsert: keyShiftInsertChar,
	tcell.KeyLeft:   keyShiftLeft,
	tcell.KeyRight:  keyShiftRight,
	tcell.KeyPgDn:   keyShiftPageDown,
	tcell.KeyPgUp:   keyShiftPageUp,
}

// tcellControlKeys gives the key code of each special key that has a name of
// its own with CTRL. With Shift as well, it is taken as the shifted key.
var tcellControlKeys = map[tcell.Key]int{
	tcell.KeyDown:   keyControlDown,
	tcell.KeyUp:     keyControlUp,
	tcell.KeyLeft:   keyControlLeft,
	tcell.KeyRight:  keyControlRight,
	tcell.KeyHome:   keyControlHome,
	tcell.KeyEnd:    keyControlEnd,
	tcell.KeyInsert: keyControlInsertChar,
	tcell.KeyDelete: keyControlDeleteChar,
	tcell.KeyPgDn:   keyControlPageDown,
	tcell.KeyPgUp:   keyControlPageUp,
}

// The Kitty protocol numbers keys that have no character from the private use
// area. tcell passes on the numbers it does not know, such as those of the
// media keys, as if they were characters typed.
const (
	kittyFirstKey    = 57358
	kittyKeypadBegin = 57427 // the centre of the keypad, with Num Lock off
	kittyLastKey     = 57454
)

// typedKeys is tcellKeys for a key event that is not part of a paste, so that
// a character numbered as one of Kitty's keys is that key.
func typedKeys(ev *tcell.EventKey) []int {
	if ev.Key() == tcell.KeyRune {
		r, _ := utf8.DecodeRuneInString(ev.Str())
		switch {
		case r == kittyKeypadBegin:
			return pressedKeys(tcell.KeyCenter, "", ev.Modifiers())
		case r >= kittyFirstKey && r <= kittyLastKey:
			return nil
		}
	}
	return tcellKeys(ev)
}

// tcellKeys returns the Ludwig key codes for a key event: none for a key
// that Ludwig has no name for, two for a key typed with Alt, which
// a terminal sends as Escape and then the key, and one otherwise.
func tcellKeys(ev *tcell.EventKey) []int {
	return pressedKeys(ev.Key(), ev.Str(), ev.Modifiers())
}

func pressedKeys(k tcell.Key, str string, mod tcell.ModMask) []int {
	alt := mod&(tcell.ModAlt|tcell.ModMeta) != 0
	key, ok := tcellKey(k, str, mod&^(tcell.ModAlt|tcell.ModMeta))
	switch {
	case !ok:
		return nil
	case alt:
		return []int{ESC, key}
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
		if mod&tcell.ModCtrl != 0 {
			if mod&tcell.ModShift != 0 {
				if key, ok := controlShiftLetter(r); ok {
					return key, true
				}
			}
			return controlCode(r), true
		}
		if mod&tcell.ModShift != 0 {
			// The Kitty protocol reports Alt and Shift with a letter as the
			// unshifted letter and Shift.
			r = unicode.ToUpper(r)
		}
		return int(r), true
	case k >= tcell.KeyCtrlA && k <= tcell.KeyCtrlZ:
		if mod&tcell.ModShift != 0 {
			return keyControlShiftA + int(k-tcell.KeyCtrlA), true
		}
		return int(k-tcell.KeyCtrlA) + 1, true
	case k == tcell.KeyBackspace:
		// The terminal sends DEL for the Backspace key, and tcell reports
		// it as Backspace. CTRL/H, which tcell would report the same way,
		// reaches it rewritten by ctrlHTty, so arrives with CTRL.
		if mod&tcell.ModCtrl != 0 {
			return BS, true
		}
		return DEL, true
	case k == tcell.KeyEnter && mod == tcell.ModShift:
		return keyShiftReturn, true
	case k == tcell.KeyEnter && mod == tcell.ModCtrl:
		return keyControlReturn, true
	case k == tcell.KeyTab && mod == tcell.ModCtrl:
		return keyControlTab, true
	case k == tcell.KeyBacktab:
		// With CTRL too, as CTRL and Shift with TAB is reported.
		return tcellSpecialKeys[k], true
	case k == tcell.KeyTab, k == tcell.KeyEnter, k == tcell.KeyEsc:
		return int(k), true
	case k < ' ' || k == tcell.KeyDEL:
		return int(k), true
	case k >= tcell.KeyF1 && k <= tcell.KeyF64:
		return functionKey(int(k-tcell.KeyF1)+1, mod)
	}
	var codes map[tcell.Key]int
	switch {
	case mod&tcell.ModShift != 0:
		codes = tcellShiftedKeys
	case mod == tcell.ModCtrl:
		codes = tcellControlKeys
	case mod == tcell.ModNone:
		codes = tcellSpecialKeys
	}
	code, ok := codes[k]
	return code, ok
}

// controlCode returns the key typed as CTRL with r, as a terminal sends it
// when it sends no report: a control character where terminals have one,
// such as CTRL/2 for NUL, CTRL/6 for RS and CTRL/- for US, and otherwise r.
func controlCode(r rune) int {
	switch {
	case r == ' ' || r == '@' || r == '2':
		return 0
	case r >= 'a' && r <= 'z':
		return int(r-'a') + 1
	case r >= 'A' && r <= '_':
		return int(r - '@')
	case r >= '3' && r <= '7':
		return ESC + int(r-'3')
	case r == '8' || r == '?':
		return DEL
	case r == '/' || r == '-':
		return 0x1f
	}
	return int(r)
}

// controlShiftLetter returns the key typed as CTRL and Shift with r, if r
// is a letter, which a terminal may report in either case.
func controlShiftLetter(r rune) (int, bool) {
	switch {
	case r >= 'a' && r <= 'z':
		return keyControlShiftA + int(r-'a'), true
	case r >= 'A' && r <= 'Z':
		return keyControlShiftA + int(r-'A'), true
	}
	return 0, false
}

// functionKey returns the key code of function key n with modifiers. xterm
// sends a modified F1 to F12 as a higher function key, as its terminfo
// description names them: twelve more for each of Shift, CTRL, CTRL and
// Shift, and Alt, so that SHIFT-FUNCTION-1 is F13.
func functionKey(n int, mod tcell.ModMask) (int, bool) {
	if mod != tcell.ModNone {
		if n > functionKeyGroup {
			return 0, false
		}
		switch mod {
		case tcell.ModShift:
			n += functionKeyGroup
		case tcell.ModCtrl:
			n += 2 * functionKeyGroup
		case tcell.ModCtrl | tcell.ModShift:
			n += 3 * functionKeyGroup
		default:
			return 0, false
		}
	}
	if n > maxFunctionKey {
		return 0, false
	}
	return keyF0 + n, true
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
