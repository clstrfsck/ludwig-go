package terminal

import "strconv"

// Ludwig numbers its special keys as curses does, from KEY_MIN, since it
// once read them with curses and still names them after its keys. Only the
// names matter outside this package, as key bindings use them; the numbers
// need only be unique, and in the order in which keyNames lists the names. A
// key's code is SpecialKeyBase plus its number's distance from keyMin.
const (
	keyMin             = 0401
	keyDown            = 0402
	keyUp              = 0403
	keyLeft            = 0404
	keyRight           = 0405
	keyHome            = 0406
	keyBackspace       = 0407
	keyF0              = 0410 // function key n is keyF0 + n
	maxFunctionKey     = 63
	keyDeleteChar      = 0512
	keyInsertChar      = 0513
	keyClear           = 0515
	keyScrollForward   = 0520
	keyScrollReverse   = 0521
	keyPageDown        = 0522
	keyPageUp          = 0523
	keyPrint           = 0532
	keyA1              = 0534
	keyA3              = 0535
	keyB2              = 0536
	keyC1              = 0537
	keyC3              = 0540
	keyBacktab         = 0541
	keyCancel          = 0543
	keyEnd             = 0550
	keyExit            = 0551
	keyHelp            = 0553
	keyShiftDeleteChar = 0577
	keyShiftEnd        = 0602
	keyShiftHome       = 0607
	keyShiftInsertChar = 0610
	keyShiftLeft       = 0611
	keyShiftRight      = 0622
	keyMouse           = 0631
	keyResize          = 0632
	keyMax             = 0777

	// The rest are Ludwig's own. keyPaste stands for a whole paste.
	keyPaste = 0634

	// Keys that a terminal tells apart from a plainer key only in a report
	// such as CSI u: CTRL and Shift with a letter, from CTRL with it, and
	// RETURN and TAB with a modifier, from RETURN and TAB.
	keyControlShiftA = 0635
	keyShiftReturn   = keyControlShiftA + 26
	keyControlReturn = keyShiftReturn + 1
	keyControlTab    = keyControlReturn + 1

	keyCloseWindow = keyControlTab + 1  // see CloseKey
	keyOpenFiles   = keyCloseWindow + 1 // see OpenKey

	numSpecialKeys = keyMax - keyMin + 1
)

// plainKey returns the key that a terminal sends for key when it sends no
// reports, if key is one that only a report tells apart, and key otherwise.
func plainKey(key int) int {
	switch {
	case key >= specialKey(keyControlShiftA) && key < specialKey(keyControlShiftA+26):
		return key - specialKey(keyControlShiftA) + 1
	case key == specialKey(keyShiftReturn), key == specialKey(keyControlReturn):
		return CR
	case key == specialKey(keyControlTab):
		return '\t'
	}
	return key
}

// specialKey returns the key code of the special key numbered nr.
func specialKey(nr int) int {
	return SpecialKeyBase + nr - keyMin
}

// keyNames returns the 1-based table of key names: the control characters,
// DELETE, and the special keys, in the order of their numbers, then other names for some of those keys. Looking a
// key up by its code finds its first name.
func keyNames() []KeyNameRecord {
	nrKeyNames := numControlChars + numSpecialKeys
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
		return &kl[numControlChars+1+code-keyMin]
	}
	for code := keyMin; code <= keyMax; code++ {
		keyCode := specialKey(code)
		if code == keyBackspace {
			keyCode = DEL
		}
		special(code).KeyCode = keyCode
	}

	for i, name := range []string{"BREAK", "DOWN-ARROW", "UP-ARROW", "LEFT-ARROW", "RIGHT-ARROW", "HOME", "BACKSPACE"} {
		special(keyMin + i).KeyName = name
	}
	// F13 to F48 are named for the F1 to F12 with Shift, CTRL, and both,
	// that xterm sends as them. Ludwig once named F25 to F48 by number, so
	// those names are kept as well, after the table.
	var formerNames []KeyNameRecord
	for n := 0; n <= maxFunctionKey; n++ {
		name := "FUNCTION-" + strconv.Itoa(n)
		if prefix, ok := functionKeyModifiers[(n-1)/12]; ok && n > 12 {
			name = prefix + "FUNCTION-" + strconv.Itoa((n-1)%12+1)
			if n > 24 {
				formerNames = append(formerNames, KeyNameRecord{KeyName: "FUNCTION-" + strconv.Itoa(n), KeyCode: specialKey(keyF0 + n)})
			}
		}
		special(keyF0 + n).KeyName = name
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
		special(keyF0 + maxFunctionKey + 1 + i).KeyName = name
	}
	for i := range 26 {
		special(keyControlShiftA + i).KeyName = "CONTROL-SHIFT-" + string(rune('A'+i))
	}
	special(keyShiftReturn).KeyName = "SHIFT-RETURN"
	special(keyControlReturn).KeyName = "CONTROL-RETURN"
	special(keyControlTab).KeyName = "CONTROL-TAB"

	return append(kl[:nrKeyNames:nrKeyNames], formerNames...)
}

// functionKeyModifiers gives the modifiers that xterm sends each further
// twelve function keys for, after F1 to F12, in the order of their names.
var functionKeyModifiers = map[int]string{1: "SHIFT-", 2: "CONTROL-", 3: "CONTROL-SHIFT-"}
