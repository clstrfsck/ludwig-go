package terminal

import "strconv"

// Ludwig numbers its special keys after the curses key codes, which X/Open
// curses fixes and every ncurses shares. A key's code is SpecialKeyBase plus
// its curses code's distance from cursesKeyMin, so that the names KeyNames
// gives, which key bindings and spans use, do not depend on the library
// that reads the keys.
const (
	cursesKeyMin       = 0401 // KEY_MIN, the first curses key code
	cursesKeyBackspace = 0407 // KEY_BACKSPACE
	cursesKeyResize    = 0632 // KEY_RESIZE, an ncurses extension
	cursesKeyMax       = 0777 // KEY_MAX, the last curses key code

	numCursesKeys = cursesKeyMax - cursesKeyMin + 1
)

// specialKey returns the key code of the special key whose curses key code
// is code.
func specialKey(code int) int {
	return SpecialKeyBase + code - cursesKeyMin
}

// keyNames returns the 1-based table of key names: the control characters,
// DELETE, and the special keys, named after the curses keys whose codes
// they are numbered by.
func keyNames() []KeyNameRecord {
	nrKeyNames := numControlChars + numCursesKeys
	kl := make([]KeyNameRecord, nrKeyNames+1)

	// Initialize control character names
	for i := 1; i < numControlChars; i++ {
		kl[i].KeyCode = i - 1
	}
	// Control character names: "CONTROL-X" with exceptions for special keys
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

	for code := cursesKeyMin; code <= cursesKeyMax; code++ {
		keyCode := specialKey(code)
		if code == cursesKeyBackspace {
			keyCode = DEL
		}
		kl[numControlChars+1+code-cursesKeyMin].KeyCode = keyCode
	}

	for i, name := range []string{"BREAK", "DOWN-ARROW", "UP-ARROW", "LEFT-ARROW", "RIGHT-ARROW", "HOME", "BACKSPACE"} {
		kl[numControlChars+1+i].KeyName = name
	}
	// FUNCTION-0 through FUNCTION-12 (indices NumControlChars+8 to NumControlChars+20)
	for n := 0; n <= 12; n++ {
		kl[numControlChars+8+n].KeyName = "FUNCTION-" + strconv.Itoa(n)
	}
	// SHIFT-FUNCTION-1 through SHIFT-FUNCTION-12 (indices NumControlChars+21 to NumControlChars+32)
	for n := 1; n <= 12; n++ {
		kl[numControlChars+20+n].KeyName = "SHIFT-FUNCTION-" + strconv.Itoa(n)
	}
	// FUNCTION-25 through FUNCTION-63 (indices NumControlChars+33 to NumControlChars+71)
	for n := 25; n <= 63; n++ {
		kl[numControlChars+8+n].KeyName = "FUNCTION-" + strconv.Itoa(n)
	}
	// Terminal-specific key names (indices NumControlChars+72 onward)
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
		"SELECT", "SEND", "SHIFT-CLEAR-EOL", "SHIFT-EXIT",
		"SHIFT-FIND", "SHIFT-HELP", "SHIFT-HOME", "SHIFT-INSERT-CHAR",
		"SHIFT-LEFT", "SHIFT-MESSAGE", "SHIFT-MOVE", "SHIFT-NEXT",
		"SHIFT-OPTIONS", "SHIFT-PREVIOUS", "SHIFT-PRINT", "SHIFT-REDO",
		"SHIFT-REPLACE", "SHIFT-RIGHT", "SHIFT-RESUME", "SHIFT-SAVE",
		"SHIFT-SUSPEND", "SHIFT-UNDO", "SUSPEND", "UNDO",
		"MOUSE", "WINDOW-RESIZE-EVENT", "SOME-OTHER-EVENT",
	} {
		kl[numControlChars+72+i].KeyName = name
	}

	return kl[:nrKeyNames:nrKeyNames]
}
