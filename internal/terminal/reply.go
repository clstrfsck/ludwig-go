package terminal

import (
	"strings"
	"unicode"

	"ludwig-go/internal/text"
)

// minReplyCells is how many cells of a row a prompt leaves for the reply, on
// a screen at least twice as wide.
const minReplyCells = 10

// GetInput shows a prompt and reads a reply of up to getLen characters, which
// ends at RETURN or an interrupt. It returns the reply and its length. A
// reply too long for the row scrolls sideways, so that its end is shown.
func GetInput(prompt string, getLen int) (*text.Str, int) {
	return GetHelpedInput(prompt, getLen, ReplyHelp{})
}

// GetHelpedInput is GetInput with help for the reply. TAB and BACK-TAB
// complete it, and UP-ARROW and DOWN-ARROW bring back earlier ones. RETURN on
// a reply that has something wrong says what, beside it, and leaves it to be
// changed; RETURN again takes it as it is.
func GetHelpedInput(prompt string, getLen int, help ReplyHelp) (*text.Str, int) {
	ShowPrompt(prompt)

	reply := newReplyLine(getLen, help)
	reply.show()
	key := GetPromptKey()
	// GetKey returns at once while an interrupt is pending, so the loop
	// must stop on one rather than wait for a terminator; the caller sees
	// the interrupt and abandons the prompt.
	for !Interrupted() && !reply.press(key) {
		reply.show()
		key = GetPromptKey()
	}
	return reply.str, reply.len
}

// ShowPrompt draws a prompt at the cursor as GetHelpedInput does, cut short if
// it would leave too little room for the reply.
func ShowPrompt(prompt string) {
	width, _ := terminal.Size()
	curX, _ := terminal.CursorPos()
	promptCells := width + 1 - curX - min(minReplyCells, width/2)

	Bold()
	DisplayStr(FirstCells(prompt, max(promptCells, 0)), true)
	Normal()
}

// ShowBesideReply draws str on the cursor's row so that it ends at column end, or
// at the edge of the screen if that is sooner, and leaves the cursor where it is.
// It does nothing if that would leave no room for the name of a key to be typed.
func ShowBesideReply(str string, end int) {
	width, _ := terminal.Size()
	x, y := terminal.CursorPos()
	column := min(width, end) + 1 - StringWidth(str)
	if column <= x+KeyLen {
		return
	}
	MoveCurs(column, y)
	DisplayStr(str, false)
	MoveCurs(x, y)
}

// replyLine is the reply to a prompt as it is typed.
type replyLine struct {
	help       ReplyHelp
	str        *text.Str
	len        int
	maxLen     int
	column     int // where on the screen the reply starts
	row        int
	cells      int // how many cells of the row it has
	completing completion
	recalling  recall
	problem    string // what RETURN found wrong, until another key is pressed
}

// newReplyLine returns a reply that starts at the cursor.
func newReplyLine(maxLen int, help ReplyHelp) *replyLine {
	width, _ := terminal.Size()
	column, row := terminal.CursorPos()
	maxLen = min(maxLen, text.MaxStrLen)
	l := &replyLine{
		help:   help,
		str:    text.EmptyStr(),
		maxLen: maxLen,
		column: column,
		row:    row,
		// The last cell is kept for the cursor.
		cells:      width - column,
		completing: completion{complete: help.Complete, maxLen: maxLen},
		recalling:  recall{replies: help.Earlier, at: len(help.Earlier)},
	}
	if help.ShowLast {
		l.replace(l.recalling.press("", true))
	}
	return l
}

func (l *replyLine) typed() string {
	return l.str.Slice(1, l.len)
}

// press does what key does to the reply, and reports whether it ends it.
func (l *replyLine) press(key int) bool {
	queried := l.problem != ""
	l.problem = ""
	tabbed := l.help.Complete != nil && (key == '\t' || key == BackTabKey)
	if !tabbed {
		l.completing.reset()
	}
	ends := key == CR || key == NL
	if l.help.Key != nil && !ends {
		if becomes, ok, handled := l.help.Key(key, l.typed()); handled {
			if !l.replace(becomes, ok) {
				Beep()
			}
			return false
		}
	}
	ok := true
	switch {
	case ends:
		if queried || l.help.Check == nil {
			return true
		}
		l.problem = l.help.Check(l.typed())
		if l.problem == "" {
			return true
		}
		ok = false
	case tabbed:
		ok = l.replace(l.completing.press(l.typed(), key == BackTabKey))
	case key == UpKey, key == DownKey:
		ok = l.replace(l.recalling.press(l.typed(), key == UpKey))
	case l.len > 0 && (key == BS || key == DEL):
		l.str.Set(l.len, ' ')
		l.len--
	case key == PasteKey:
		// A reply is one line, so a paste gives only its first; the
		// rest is dropped rather than typed, where a line break would
		// end the reply and the lines after it run as commands.
		pasted := Pasted().Text
		ok = l.addAll(PastedLines(pasted)[0]) && !strings.ContainsAny(pasted, "\r\n")
	default:
		ok = l.add(rune(key))
	}
	if !ok {
		Beep()
	}
	return false
}

// add adds r to the reply, and reports whether it could.
func (l *replyLine) add(r rune) bool {
	if l.len >= l.maxLen || isControlChar(int(r)) || !unicode.IsPrint(r) {
		return false
	}
	l.len++
	l.str.SetGrowing(l.len, r)
	return true
}

// addAll adds each character of str until one cannot be, and reports whether
// they all were.
func (l *replyLine) addAll(str string) bool {
	for _, r := range str {
		if !l.add(r) {
			return false
		}
	}
	return true
}

// replace makes str the reply. It returns ok, which came with str.
func (l *replyLine) replace(str string, ok bool) bool {
	l.str.Fill(' ', 1, l.len)
	l.len = 0
	l.addAll(str)
	return ok
}

// show draws as much of the end of the reply as fits, with what is wrong with
// it beside it, and leaves the cursor after the reply.
func (l *replyLine) show() {
	// What is known of the reply can wait while more is being typed.
	if l.help.Changed != nil && !KeyPending() {
		l.help.Changed(l.completing.typedOf(l.typed()), l.typed())
	}
	MoveCurs(l.column, l.row)
	note := ""
	switch {
	case l.problem != "":
		note = "  " + l.problem + "; RETURN again to use it"
	case l.help.Note != nil:
		if known := l.help.Note(); known != "" {
			note = "  [" + known + "]"
		}
	}
	if note == "" {
		DisplayStr(l.tail(l.cells), true)
		return
	}
	noteCells := min(StringWidth(note), max(l.cells-minReplyCells, 0))
	DisplayStr(l.tail(l.cells-noteCells), true)
	x, y := terminal.CursorPos()
	Bold()
	DisplayStr(FirstCells(note, noteCells), false)
	Normal()
	MoveCurs(x, y)
}

// tail returns as much of the end of the reply as fits in cells screen cells.
// It does not start with a combining mark whose base character does not fit.
func (l *replyLine) tail(cells int) string {
	first := l.len + 1
	for i := l.len; i > 0; i-- {
		charCells := CharWidth(l.str.Get(i))
		if charCells > cells {
			break
		}
		cells -= charCells
		if charCells > 0 || i == 1 {
			first = i
		}
	}
	return l.str.Slice(first, l.len-first+1)
}
