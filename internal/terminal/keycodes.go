package terminal

import "strconv"

const (
	maxFunctionKey = 63
	numLetters     = 26

	// functionKeyGroup is how many function keys xterm sends for each
	// combination of modifiers.
	functionKeyGroup = 12
)

// The special keys that Ludwig can read. Only their names matter outside this
// package, as key bindings use them, so the codes need only be unique. A
// constant that starts a range of keys is followed by one whose offset skips
// the rest of the range.
const (
	keyDown = SpecialKeyBase + iota
	keyUp
	keyLeft
	keyRight
	keyHome
	keyF0 // function key n is keyF0 + n

	keyDeleteChar = SpecialKeyBase + iota + maxFunctionKey
	keyInsertChar
	keyScrollForward
	keyScrollReverse
	keyPageDown
	keyPageUp
	keyPrint
	keyPause
	keyMenu
	keyCenter // of the numeric keypad
	keyBacktab
	keyCancel
	keyEnd
	keyHelp
	keyShiftDeleteChar
	keyShiftEnd
	keyShiftHome
	keyShiftInsertChar
	keyShiftLeft
	keyShiftRight
	keyShiftPageDown
	keyShiftPageUp
	keyControlDown
	keyControlUp
	keyControlLeft
	keyControlRight
	keyControlHome
	keyControlEnd
	keyControlInsertChar
	keyControlDeleteChar
	keyControlPageDown
	keyControlPageUp
	keyMouse
	keyResize
	keyPaste       // a whole paste
	keyCloseWindow // see CloseKey
	keyOpenFiles   // see OpenKey
	keyCopy        // see CopyKey
	keyCut         // see CutKey

	// Keys that a terminal tells apart from a plainer key only in a report
	// such as CSI u: CTRL and Shift with a letter, from CTRL with it, and
	// RETURN and TAB with a modifier, from RETURN and TAB.
	keyControlShiftA // the letters follow in order

	keyShiftReturn = SpecialKeyBase + iota + maxFunctionKey + numLetters - 1
	keyControlReturn
	keyControlTab
)

// plainKey returns the key that a terminal sends for key when it sends no
// reports, if key is one that only a report tells apart, and key otherwise.
func plainKey(key int) int {
	switch {
	case key >= keyControlShiftA && key < keyControlShiftA+numLetters:
		return key - keyControlShiftA + 1
	case key == keyShiftReturn, key == keyControlReturn:
		return CR
	case key == keyControlTab:
		return '\t'
	}
	return key
}

var specialKeyNames = []KeyNameRecord{
	{"DOWN-ARROW", keyDown},
	{"UP-ARROW", keyUp},
	{"LEFT-ARROW", keyLeft},
	{"RIGHT-ARROW", keyRight},
	{"HOME", keyHome},
	{"DELETE-CHAR", keyDeleteChar},
	{"INSERT-CHAR", keyInsertChar},
	{"SCROLL-FORWARD", keyScrollForward},
	{"SCROLL-REVERSE", keyScrollReverse},
	{"PAGE-DOWN", keyPageDown},
	{"PAGE-UP", keyPageUp},
	{"PRINT", keyPrint},
	{"PAUSE", keyPause},
	{"MENU", keyMenu},
	{"KEYPAD-CENTER", keyCenter},
	{"KEY-B2", keyCenter},
	{"CLEAR", keyCenter},
	{"BACK-TAB", keyBacktab},
	{"CANCEL", keyCancel},
	{"END", keyEnd},
	{"HELP", keyHelp},
	{"SHIFT-DELETE-CHAR", keyShiftDeleteChar},
	{"SHIFT-END", keyShiftEnd},
	{"SHIFT-HOME", keyShiftHome},
	{"SHIFT-INSERT-CHAR", keyShiftInsertChar},
	{"SHIFT-LEFT", keyShiftLeft},
	{"SHIFT-RIGHT", keyShiftRight},
	{"SHIFT-PAGE-DOWN", keyShiftPageDown},
	{"SHIFT-PAGE-UP", keyShiftPageUp},
	{"CONTROL-DOWN", keyControlDown},
	{"CONTROL-UP", keyControlUp},
	{"CONTROL-LEFT", keyControlLeft},
	{"CONTROL-RIGHT", keyControlRight},
	{"CONTROL-HOME", keyControlHome},
	{"CONTROL-END", keyControlEnd},
	{"CONTROL-INSERT-CHAR", keyControlInsertChar},
	{"CONTROL-DELETE-CHAR", keyControlDeleteChar},
	{"CONTROL-PAGE-DOWN", keyControlPageDown},
	{"CONTROL-PAGE-UP", keyControlPageUp},
	{"MOUSE", keyMouse},
	{"WINDOW-RESIZE-EVENT", keyResize},
	{"SHIFT-RETURN", keyShiftReturn},
	{"CONTROL-RETURN", keyControlReturn},
	{"CONTROL-TAB", keyControlTab},
}

// functionKeyModifiers names the modifiers that xterm sends each successive
// group of function keys for.
var functionKeyModifiers = [...]string{"", "SHIFT-", "CONTROL-", "CONTROL-SHIFT-"}

// keyNames returns the table of key names, each of which is unique. Looking a key up by its
// code finds its preferred name, which comes before any other.
func keyNames() []KeyNameRecord {
	names := make([]KeyNameRecord, 0, 256)
	add := func(name string, code int) {
		names = append(names, KeyNameRecord{KeyName: name, KeyCode: code})
	}

	ownNames := map[int]string{BS: "BACKSPACE", '\t': "TAB", NL: "LINE-FEED", CR: "RETURN"}
	for code := range SPC {
		if name, ok := ownNames[code]; ok {
			add(name, code)
		} else {
			add("CONTROL-"+string(rune('@'+code)), code)
		}
	}
	add("DELETE", DEL)

	names = append(names, specialKeyNames...)

	for n := 1; n <= maxFunctionKey; n++ {
		if group := (n - 1) / functionKeyGroup; group < len(functionKeyModifiers) {
			add(functionKeyModifiers[group]+"FUNCTION-"+strconv.Itoa((n-1)%functionKeyGroup+1), keyF0+n)
		}
		// F49 and above have only these names. Key bindings may use them for
		// F25 to F48 too.
		if n > 2*functionKeyGroup {
			add("FUNCTION-"+strconv.Itoa(n), keyF0+n)
		}
	}
	for i := range numLetters {
		add("CONTROL-SHIFT-"+string(rune('A'+i)), keyControlShiftA+i)
	}
	return names
}
