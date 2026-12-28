package terminal

import "strconv"

// Ludwig numbers its special keys after the curses key codes, which X/Open
// curses fixes and every ncurses shares. A key's code is SpecialKeyBase plus
// its curses code's distance from cursesKeyMin, so that the names KeyNames
// gives, which key bindings and spans use, do not depend on the library
// that reads the keys.
const (
	cursesKeyMin       = 0401 // KEY_MIN, the first curses key code
	cursesKeyDown      = 0402 // KEY_DOWN
	cursesKeyUp        = 0403 // KEY_UP
	cursesKeyBackspace = 0407 // KEY_BACKSPACE
	cursesKeyF0        = 0410 // KEY_F0; KEY_F(n) is KEY_F0 + n
	cursesMaxF         = 63   // the highest n that KEY_F(n) has a name for
	cursesKeyBacktab   = 0541 // KEY_BTAB
	cursesKeyMouse     = 0631 // KEY_MOUSE, an ncurses extension
	cursesKeyResize    = 0632 // KEY_RESIZE, an ncurses extension
	cursesKeyPaste     = 0634 // not a curses key; the one code Ludwig gives a whole paste
	cursesKeyMax       = 0777 // KEY_MAX, the last curses key code

	// Codes for keys that curses has no codes for, and that a terminal
	// tells apart from a plainer key only in a report such as CSI u: CTRL
	// and Shift with a letter, from CTRL with it, and RETURN and TAB with
	// a modifier, from RETURN and TAB.
	cursesKeyControlShiftA = 0635
	cursesKeyShiftReturn   = cursesKeyControlShiftA + 26
	cursesKeyControlReturn = cursesKeyShiftReturn + 1
	cursesKeyControlTab    = cursesKeyControlReturn + 1

	cursesKeyCloseWindow = cursesKeyControlTab + 1  // not a curses key; see CloseKey
	cursesKeyOpenFiles   = cursesKeyCloseWindow + 1 // not a curses key; see OpenKey

	numCursesKeys = cursesKeyMax - cursesKeyMin + 1
)

// plainKey returns the key that a terminal sends for key when it sends no
// reports, if key is one that only a report tells apart, and key otherwise.
func plainKey(key int) int {
	switch {
	case key >= specialKey(cursesKeyControlShiftA) && key < specialKey(cursesKeyControlShiftA+26):
		return key - specialKey(cursesKeyControlShiftA) + 1
	case key == specialKey(cursesKeyShiftReturn), key == specialKey(cursesKeyControlReturn):
		return CR
	case key == specialKey(cursesKeyControlTab):
		return '\t'
	}
	return key
}

// specialKey returns the key code of the special key whose curses key code
// is code.
func specialKey(code int) int {
	return SpecialKeyBase + code - cursesKeyMin
}

// keyNames returns the 1-based table of key names: the control characters,
// DELETE, and the special keys, named after the curses keys whose codes
// they are numbered by, then other names for some of those keys. Looking a
// key up by its code finds its first name.
func keyNames() []KeyNameRecord {
	nrKeyNames := numControlChars + numCursesKeys
	kl := make([]KeyNameRecord, nrKeyNames+1)

	for i := 1; i < numControlChars; i++ {
		kl[i].KeyCode = i - 1
	}
	// The control characters are CONTROL-@ to CONTROL-_, except for the four
	// that have keys of their own.
	ctrlOverrides := map[int]string{9: "BACKSPACE", 10: "TAB", 11: "LINE-FEED", 14: "RETURN"}
	for i := 1; i <= 32; i++ {
		if name, ok := ctrlOverrides[i]; ok {
			kl[i].KeyName = name
		} else {
			kl[i].KeyName = "CONTROL-" + string(rune('@'+i-1))
		}
	}
	kl[33].KeyCode = DEL
	kl[33].KeyName = "DELETE"

	special := func(code int) *KeyNameRecord {
		return &kl[numControlChars+1+code-cursesKeyMin]
	}
	for code := cursesKeyMin; code <= cursesKeyMax; code++ {
		keyCode := specialKey(code)
		if code == cursesKeyBackspace {
			keyCode = DEL
		}
		special(code).KeyCode = keyCode
	}

	for i, name := range []string{"BREAK", "DOWN-ARROW", "UP-ARROW", "LEFT-ARROW", "RIGHT-ARROW", "HOME", "BACKSPACE"} {
		special(cursesKeyMin + i).KeyName = name
	}
	// F13 to F48 are named for the F1 to F12 with Shift, CTRL, and both,
	// that xterm sends as them. Ludwig once named F25 to F48 by number, so
	// those names are kept as well, after the table.
	var formerNames []KeyNameRecord
	for n := 0; n <= cursesMaxF; n++ {
		name := "FUNCTION-" + strconv.Itoa(n)
		if prefix, ok := functionKeyModifiers[(n-1)/12]; ok && n > 12 {
			name = prefix + "FUNCTION-" + strconv.Itoa((n-1)%12+1)
			if n > 24 {
				formerNames = append(formerNames, KeyNameRecord{KeyName: "FUNCTION-" + strconv.Itoa(n), KeyCode: specialKey(cursesKeyF0 + n)})
			}
		}
		special(cursesKeyF0 + n).KeyName = name
	}
	for i, name := range []string{
		"DELETE-LINE", "INSERT-LINE", "DELETE-CHAR", "INSERT-CHAR",
		"EIC", "CLEAR", "CLEAR-EOS", "CLEAR-EOL",
		"SCROLL-FORWARD", "SCROLL-REVERSE", "PAGE-DOWN", "PAGE-UP",
		"SET-TAB", "CLEAR-TAB", "CLEAR-ALL-TABS", "SEND",
		"SOFT-RESET", "RESET", "PRINT", "LOWER-LEFT",
		"KEY-A1", "KEY-A3", "KEY-B2", "KEY-C1", "KEY-C3",
		"BACK-TAB", "BEGIN", "CANCEL", "CLOSE", "COMMAND",
		"COPY", "CREATE", "END", "EXIT", "FIND", "HELP",
		"MARK", "MESSAGE", "MOVE", "NEXT", "OPEN", "OPTIONS",
		"PREVIOUS", "REDO", "REFERENCE", "REFRESH", "REPLACE",
		"RESTART", "RESUME", "SAVE",
		"SHIFT-BEGIN", "SHIFT-CANCEL", "SHIFT-COMMAND", "SHIFT-COPY",
		"SHIFT-CREATE", "SHIFT-DELETE-CHAR", "SHIFT-DELETE-LINE",
		"SELECT", "SHIFT-END", "SHIFT-CLEAR-EOL", "SHIFT-EXIT",
		"SHIFT-FIND", "SHIFT-HELP", "SHIFT-HOME", "SHIFT-INSERT-CHAR",
		"SHIFT-LEFT", "SHIFT-MESSAGE", "SHIFT-MOVE", "SHIFT-NEXT",
		"SHIFT-OPTIONS", "SHIFT-PREVIOUS", "SHIFT-PRINT", "SHIFT-REDO",
		"SHIFT-REPLACE", "SHIFT-RIGHT", "SHIFT-RESUME", "SHIFT-SAVE",
		"SHIFT-SUSPEND", "SHIFT-UNDO", "SUSPEND", "UNDO",
		"MOUSE", "WINDOW-RESIZE-EVENT", "SOME-OTHER-EVENT",
	} {
		special(cursesKeyF0 + cursesMaxF + 1 + i).KeyName = name
	}
	for i := range 26 {
		special(cursesKeyControlShiftA + i).KeyName = "CONTROL-SHIFT-" + string(rune('A'+i))
	}
	special(cursesKeyShiftReturn).KeyName = "SHIFT-RETURN"
	special(cursesKeyControlReturn).KeyName = "CONTROL-RETURN"
	special(cursesKeyControlTab).KeyName = "CONTROL-TAB"

	return append(kl[:nrKeyNames:nrKeyNames], formerNames...)
}

// functionKeyModifiers gives the modifiers that xterm sends each further
// twelve function keys for, after F1 to F12, in the order of their names.
var functionKeyModifiers = map[int]string{1: "SHIFT-", 2: "CONTROL-", 3: "CONTROL-SHIFT-"}
