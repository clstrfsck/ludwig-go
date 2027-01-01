// Ludwig HELP facility.

package ludwig

import (
	"cmp"
	"strings"

	"ludwig-go/internal/help"
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/terminal"
)

const (
	helpMargin = 2
	// helpPromptRows is how many rows a page leaves for the prompt and the
	// blank row above it.
	helpPromptRows = 2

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
	screenHome(true)
	screenWriteStr(3, "Can't find command or section in HELP")
	_, height := helpScreenSize()
	reply, _ := askForHelp(height, helpPrompt(true, false))
	return nextTopic(reply)
}

// showHelp shows entry a page at a time, and returns the topic to show next, or
// nothing to leave the help.
func showHelp(entry *help.Entry) string {
	width, height := helpScreenSize()
	pages := helpPages(entry, width, height)
	styles := newHelpStyles()
	page := 0
	// place is the page last gone to. A resize looks for that and not for the
	// page shown, which can start earlier, so that resizes do not add up.
	place := pages[page]
	// ending is whether RETURN has been pressed before the last page, which
	// offers a choice of another topic.
	ending := false
	for {
		drawHelp(pages[page], styles)
		last := ending || page == len(pages)-1
		reply, key := askForHelp(height, helpPrompt(last, page > 0),
			helpBackKey, terminal.PageUpKey, terminal.PageDownKey, terminal.ResizeKey)
		switch {
		case key == terminal.ResizeKey:
			width, height = helpScreenSize()
			pages = helpPages(entry, width, height)
			page = help.PageAt(pages, place)
			continue
		case key == helpBackKey || key == terminal.PageUpKey:
			page, ending = max(page-1, 0), false
		case key == terminal.PageDownKey:
			page, ending = min(page+1, len(pages)-1), false
		case last || terminal.Interrupted():
			return nextTopic(reply)
		case strings.HasPrefix(reply, " "):
			page++
		case reply == "":
			ending = true
		default:
			return nextTopic(reply)
		}
		place = pages[page]
	}
}

func helpScreenSize() (width, height int) {
	if terminal.TtWinChanged {
		return terminal.GetNewDimensions()
	}
	return terminal.TerminalInfo.Width, terminal.TerminalInfo.Height
}

func helpPages(entry *help.Entry, width, height int) []help.Page {
	return entry.Pages(width-helpMargin, height-helpPromptRows)
}

func helpPrompt(last, canGoBack bool) string {
	switch {
	case last && canGoBack:
		return "Command or section, <backspace> for back, or <return> to exit : "
	case last:
		return "Command or section or <return> to exit : "
	case canGoBack:
		return "<space> for more, <backspace> for back, <return> to exit : "
	}
	return "<space> for more, <return> to exit : "
}

// askForHelp asks for a reply on the last row, which is height. See
// screenHelpPrompt for commands.
func askForHelp(height int, prompt string, commands ...int) (reply string, command int) {
	terminal.MoveCurs(1, height)
	return screenHelpPrompt(prompt, commands...)
}

// nextTopic returns the topic that reply asks for, which is the contents if it
// is a space, or nothing to leave the help.
func nextTopic(reply string) string {
	switch {
	case terminal.Interrupted():
		return ""
	case strings.HasPrefix(reply, " "):
		return help.Contents
	}
	return strings.ToUpper(strings.TrimSpace(reply))
}

func drawHelp(page help.Page, styles helpStyles) {
	screenHome(true)
	for i, row := range page {
		terminal.MoveCurs(1+helpMargin, 1+i)
		for _, span := range row.Spans {
			styles.draw(span)
		}
	}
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
