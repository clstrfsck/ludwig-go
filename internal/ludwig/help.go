// Ludwig HELP facility.

package ludwig

import (
	"cmp"
	"fmt"
	"strings"

	"ludwig-go/internal/help"
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/terminal"
)

const (
	helpMargin = 2
	// helpPromptRows is how many rows of the screen are left for the prompt and the
	// blank row above it.
	helpPromptRows = 2
	// helpOverlap is how many rows stay in view when scrolling a screenful.
	helpOverlap = 2

	// helpBackKey is the Backspace key.
	helpBackKey = terminal.DEL
)

// helpHelp shows the help on selection, such as SD, or the contents if it is
// empty, and then on whatever else is asked for.
func helpHelp(selection string) {
	Screen.unload()
	screenHome(true)
	file, err := help.Open(FileData.OldCmds)
	if err != nil {
		screenWriteStr(3, "Can't open HELP file")
		screenWriteln()
		Screen.pause()
		return
	}
	for topic := cmp.Or(selection, help.Contents); topic != ""; {
		if entry := file.Entry(topic); entry != nil {
			topic = showHelp(entry)
		} else {
			topic = helpNotFound()
		}
	}
}

// helpNotFound says that there is no such topic, and returns the next one.
func helpNotFound() string {
	reply, key := "", terminal.ResizeKey
	for key == terminal.ResizeKey {
		_, height := helpScreenSize()
		screenHome(true)
		screenWriteStr(3, "Can't find command or section in HELP")
		reply, key = askForHelp(height, helpPrompt(true, false), "", reply, terminal.ResizeKey)
	}
	return nextTopic(reply)
}

// showHelp shows entry, scrolling it if it does not fit, and returns the topic
// to show next, or nothing to leave the help.
func showHelp(entry *help.Entry) string {
	view := newHelpView(entry)
	styles := newHelpStyles()
	typed := ""
	for {
		view.draw(styles)
		reply, key := askForHelp(view.screenHeight, helpPrompt(view.atEnd(), view.top > 0), view.progress(), typed,
			helpBackKey, terminal.UpKey, terminal.DownKey, terminal.PageUpKey, terminal.PageDownKey,
			terminal.HomeKey, terminal.EndKey, terminal.ResizeKey)
		typed = ""
		switch {
		case terminal.Interrupted():
			return ""
		case key == terminal.ResizeKey:
			view.resize()
			typed = reply
		case key == terminal.UpKey:
			view.scrollTo(view.top - 1)
		case key == terminal.DownKey:
			view.scrollTo(view.top + 1)
		case key == helpBackKey || key == terminal.PageUpKey:
			view.scrollTo(view.top - view.screenful())
		case key == terminal.PageDownKey, isSpace(reply) && !view.atEnd():
			view.scrollTo(view.top + view.screenful())
		case key == terminal.HomeKey:
			view.scrollTo(0)
		case key == terminal.EndKey:
			view.scrollTo(len(view.rows))
		default:
			return nextTopic(reply)
		}
	}
}

// helpView is the part of an entry that is on the screen: height rows from top.
type helpView struct {
	entry        *help.Entry
	rows         []help.Row
	top          int
	height       int
	screenHeight int
	// place is the row last scrolled to. A resize looks for that and not for
	// the top row, which can start earlier, so that resizes do not add up.
	place help.Row
}

func newHelpView(entry *help.Entry) *helpView {
	v := &helpView{entry: entry}
	v.layOut()
	v.scrollTo(0)
	return v
}

func (v *helpView) layOut() {
	width, height := helpScreenSize()
	v.screenHeight = height
	v.height = max(height-helpPromptRows, 1)
	v.rows = v.entry.Rows(width-helpMargin, v.height)
}

func (v *helpView) resize() {
	v.layOut()
	v.top = min(help.RowAt(v.rows, v.place), v.lastTop())
}

func (v *helpView) scrollTo(top int) {
	v.top = max(min(top, v.lastTop()), 0)
	v.place = v.rows[v.top]
}

func (v *helpView) lastTop() int { return max(len(v.rows)-v.height, 0) }

func (v *helpView) atEnd() bool { return v.top == v.lastTop() }

// screenful is how far to scroll for the next screen.
func (v *helpView) screenful() int { return max(v.height-helpOverlap, 1) }

// progress says how much of the entry comes before the bottom of the screen, or
// nothing if it all fits.
func (v *helpView) progress() string {
	if v.lastTop() == 0 {
		return ""
	}
	return fmt.Sprintf("%d%%", 100*(v.top+v.height)/len(v.rows))
}

// draw does not clear the screen first, which would flicker when scrolling.
func (v *helpView) draw(styles helpStyles) {
	shown := v.rows[v.top:min(v.top+v.height, len(v.rows))]
	for i := range v.screenHeight {
		terminal.MoveCurs(1, 1+i)
		terminal.ClearEOL()
		if i < len(shown) {
			terminal.MoveCurs(1+helpMargin, 1+i)
			for _, span := range shown[i].Spans {
				styles.draw(span)
			}
		}
	}
}

func helpScreenSize() (width, height int) {
	if terminal.TtWinChanged {
		return terminal.GetNewDimensions()
	}
	return terminal.TerminalInfo.Width, terminal.TerminalInfo.Height
}

func helpPrompt(atEnd, canGoBack bool) string {
	switch {
	case atEnd && canGoBack:
		return "Command or section, <backspace> for back, or <return> to exit : "
	case atEnd:
		return "Command or section or <return> to exit : "
	case canGoBack:
		return "<space> for more, <backspace> for back, <return> to exit : "
	}
	return "<space> for more, <return> to exit : "
}

// askForHelp displays a help prompt on row, with note on the same row where the
// text of the help ends, and returns the reply, which starts as typed. One of
// commands ends the prompt at once if the reply is empty, and is returned as
// command. ResizeKey, if it is one of them, does so at any time, and what has
// been typed is returned with it to be passed to the next prompt.
func askForHelp(row int, prompt, note, typed string, commands ...int) (reply string, command int) {
	terminal.MoveCurs(1, row)
	reply, command = terminal.GetShortReply(prompt, note, helpMargin+help.MaxWidth, typed, commands...)
	if command == 0 {
		screenWriteln()
	}
	return reply, command
}

// nextTopic returns the topic that reply asks for, which is the contents if it
// is a space, or nothing to leave the help.
func nextTopic(reply string) string {
	switch {
	case terminal.Interrupted():
		return ""
	case isSpace(reply):
		return help.Contents
	}
	return strings.ToUpper(strings.TrimSpace(reply))
}

// isSpace reports whether reply is a space, and not a topic pasted with spaces
// around it.
func isSpace(reply string) bool {
	return reply != "" && strings.TrimSpace(reply) == ""
}

// helpStyles are the terminal styles of the parts of the help, or nil if there
// is no theme.
type helpStyles map[help.Style]int

func newHelpStyles() helpStyles {
	if syntaxTheme == nil {
		return nil
	}
	plain := syntaxTheme.DefaultStyle().FG
	heading := themeColor(plain, "markup.heading", "entity.name.section", "entity.name.function", "entity.name.type")
	code := themeColor(plain, "markup.inline.raw", "markup.raw", "string")
	return helpStyles{
		help.Title:        readableStyle(heading, highlight.Style{Bold: true, Underline: true}),
		help.Subheading:   readableStyle(heading, highlight.Style{Bold: true}),
		help.MinorHeading: readableStyle(heading, highlight.Style{}),
		help.Strong:       readableStyle(heading, highlight.Style{Bold: true}),
		help.Code:         readableStyle(code, highlight.Style{}),
		help.Placeholder:  readableStyle(plain, highlight.Style{Italic: true}),
	}
}

func (s helpStyles) draw(span help.Span) {
	if s != nil {
		terminal.SetStyle(s[span.Style])
		terminal.DisplayStr(span.Text, false)
		terminal.SetStyle(0)
		return
	}
	switch span.Style {
	case help.Title:
		terminal.BoldUnderline()
	case help.Subheading, help.Strong:
		terminal.Bold()
	case help.MinorHeading, help.Placeholder:
		terminal.Italic()
	}
	terminal.DisplayStr(span.Text, false)
	terminal.Normal()
}
