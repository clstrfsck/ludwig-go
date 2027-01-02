package terminal

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"ludwig-go/internal/text"
)

// minReplyCells is how many cells of a row a prompt leaves for the reply, on
// a screen at least twice as wide.
const minReplyCells = 10

// GetInput shows a prompt and reads a reply of up to getLen characters, which
// ends at RETURN or an interrupt. It returns the reply and its length. The
// reply can be changed anywhere along it, and one too long for the row scrolls
// sideways to keep the cursor in view.
func GetInput(prompt string, getLen int) (*text.Str, int) {
	return GetHelpedInput(prompt, getLen, ReplyHelp{})
}

// GetHelpedInput is GetInput with help for the reply. TAB and BACK-TAB
// complete it, and UP-ARROW and DOWN-ARROW bring back earlier ones; each works
// on the whole reply, and leaves the cursor at its end. RETURN on a reply that
// has something wrong says what, beside it, and leaves it to be changed; RETURN
// again takes it as it is.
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

// GetShortReply shows a prompt and reads a reply of up to KeyLen characters,
// which starts as typed. It ends at RETURN, a space or the last character there is
// room for. note is shown on the same row, ending at column noteEnd or at the edge
// of the screen if that is sooner, if there is room for it and the reply.
//
// One of commands ends the prompt at once if the reply is empty, and is returned
// as command. ResizeKey, if it is one of them, does so at any time.
func GetShortReply(prompt, note string, noteEnd int, typed string, commands ...int) (answer string, command int) {
	ShowPrompt(prompt)

	reply := newReplyLine(KeyLen, ReplyHelp{})
	reply.addAll(typed)
	for {
		reply.show()
		reply.showNote(note, noteEnd)
		key := GetPromptKey()
		if Interrupted() {
			return reply.typed(), 0
		}
		if slices.Contains(commands, key) && (reply.len == 0 || key == ResizeKey) {
			return reply.typed(), key
		}
		if key == SPC {
			// It ends the reply, so it does not go into the middle.
			reply.cursor = reply.len
		}
		if reply.press(key) || reply.len == KeyLen || strings.Contains(reply.typed(), " ") {
			reply.show()
			return reply.typed(), 0
		}
	}
}

// replyLine is the reply to a prompt as it is typed.
type replyLine struct {
	help       ReplyHelp
	str        *text.Str
	len        int
	cursor     int // how many characters are before the cursor
	from       int // how many are scrolled off the left of the row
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
		last, _ := l.recalling.press("", true)
		l.replace(last)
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
		if becomes, ok, handled := l.help.Key(key, l.typed(), l.cursor == l.len); handled {
			l.replace(becomes)
			if !ok {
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
		var completed string
		completed, ok = l.completing.press(l.typed(), key == BackTabKey)
		l.replace(completed)
	case key == UpKey, key == DownKey:
		var recalled string
		if recalled, ok = l.recalling.press(l.typed(), key == UpKey); ok {
			l.replace(recalled)
		}
	default:
		ok = l.edit(key)
	}
	if !ok {
		Beep()
	}
	return false
}

// edit moves the cursor or changes the reply at it, as key says, and reports
// whether it could.
func (l *replyLine) edit(key int) bool {
	ok := true
	switch {
	case key == LeftKey:
		ok = l.cursor > 0
		l.cursor = l.before(l.cursor)
	case key == RightKey:
		ok = l.cursor < l.len
		l.cursor = l.after(l.cursor)
	case key == HomeKey:
		l.cursor = 0
	case key == EndKey:
		l.cursor = l.len
	case l.cursor > 0 && (key == BS || key == DEL):
		l.remove(l.cursor-1, l.cursor)
	case l.cursor < l.len && key == DeleteCharKey:
		l.remove(l.cursor, l.after(l.cursor))
	case key == PasteKey:
		// A reply is one line, so a paste gives only its first; the
		// rest is dropped rather than typed, where a line break would
		// end the reply and the lines after it run as commands.
		pasted := Pasted().Text
		ok = l.addAll(PastedLines(pasted)[0]) && !strings.ContainsAny(pasted, "\r\n")
	default:
		ok = l.add(rune(key))
	}
	if l.cursor > 0 && l.markAt(l.cursor) {
		l.cursor = l.after(l.cursor)
	}
	return ok
}

// markAt reports whether the character after the first i is a combining mark,
// which the cursor does not go in front of.
func (l *replyLine) markAt(i int) bool {
	return i < l.len && CharWidth(l.str.Get(i+1)) == 0
}

// before returns where the character that ends at i starts. Its combining marks
// are part of it, as they are for after.
func (l *replyLine) before(i int) int {
	i = max(i-1, 0)
	for i > 0 && l.markAt(i) {
		i--
	}
	return i
}

// after returns where the character that starts at i ends.
func (l *replyLine) after(i int) int {
	i = min(i+1, l.len)
	for l.markAt(i) {
		i++
	}
	return i
}

// remove takes out what is between from and to, and leaves the cursor there.
func (l *replyLine) remove(from, to int) {
	l.str.Erase(to-from, from+1)
	l.len -= to - from
	l.cursor = from
}

// add puts r in at the cursor, and reports whether it could.
func (l *replyLine) add(r rune) bool {
	if l.len >= l.maxLen || isControlChar(int(r)) || !unicode.IsPrint(r) {
		return false
	}
	l.len++
	l.cursor++
	l.str.SetGrowing(l.len, ' ')
	l.str.Insert(1, l.cursor)
	l.str.Set(l.cursor, r)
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

// replace makes str the reply, with the cursor at its end.
func (l *replyLine) replace(str string) {
	l.str.Fill(' ', 1, l.len)
	l.len, l.cursor = 0, 0
	l.addAll(str)
}

// show draws as much of the reply as fits, with what is wrong with it beside it,
// and leaves the cursor at its place in the reply.
func (l *replyLine) show() {
	// What is known of the reply can wait while more is being typed.
	if l.help.Changed != nil && !KeyPending() {
		l.help.Changed(l.completing.typedOf(l.typed()), l.typed())
	}
	note := ""
	switch {
	case l.problem != "":
		note = "  " + l.problem + "; RETURN again to use it"
	case l.help.Note != nil:
		if known := l.help.Note(); known != "" {
			note = "  [" + known + "]"
		}
	}
	noteCells := min(StringWidth(note), max(l.cells-minReplyCells, 0))
	replyCells := l.cells - noteCells
	l.scroll(replyCells)

	MoveCurs(l.column, l.row)
	DisplayStr(l.str.Slice(l.from+1, l.cursor-l.from), false)
	x, y := terminal.CursorPos()
	rest := l.str.Slice(l.cursor+1, l.len-l.cursor)
	DisplayStr(FirstCells(rest, replyCells-(x-l.column)), true)
	if noteCells > 0 {
		Bold()
		DisplayStr(FirstCells(note, noteCells), false)
		Normal()
	}
	MoveCurs(x, y)
}

// showNote draws note on the row of the reply, as GetShortReply describes, and
// leaves the cursor where it is.
func (l *replyLine) showNote(note string, end int) {
	width, _ := terminal.Size()
	column := min(width, end) + 1 - StringWidth(note)
	if column <= l.column+KeyLen {
		return
	}
	x, y := terminal.CursorPos()
	MoveCurs(column, l.row)
	DisplayStr(note, false)
	MoveCurs(x, y)
}

// scroll moves the reply along a row of cells screen cells no further than it
// must to show the characters on both sides of the cursor, and to leave no cells
// empty while there is more of the reply to show in them.
func (l *replyLine) scroll(cells int) {
	// A mark typed at the left of the row joins the character scrolled off it.
	if l.markAt(l.from) {
		l.from = l.before(l.from)
	}
	latest := min(l.from, l.before(l.cursor), l.firstFitting(l.len, cells))
	earliest := l.firstFitting(l.after(l.cursor), cells)
	l.from = min(max(latest, earliest), l.cursor)
}

// firstFitting returns where to start to show as much as fits in cells screen
// cells of what is before end.
func (l *replyLine) firstFitting(end, cells int) int {
	return end - utf8.RuneCountInString(LastCells(l.str.Slice(1, end), cells))
}
