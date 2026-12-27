package ludwig

import (
	"fmt"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// matchesRow returns the row to show what matches a reply in, or 0 if there
// is none. It is the row below the prompt, where a later prompt of the same
// command would go, unless the last prompt is at the bottom of the screen,
// when it is the row above the first.
func (ss *ScreenState) matchesRow(thisTp, maxTp int) int {
	promptRow := promptRegion[thisTp].LineNr
	if promptRow == 0 {
		return 0
	}
	row := promptRow + 1
	if thisTp == maxTp && promptRow != thisTp {
		row = promptRow - thisTp
	}
	if row < 1 || row >= ss.MsgRow || row > terminal.TerminalInfo.Height {
		return 0
	}
	return row
}

// restoreRow puts back what a row of the window shows.
func (ss *ScreenState) restoreRow(row int) {
	for line := range text.LinesBetween(ss.TopLine, ss.BotLine) {
		if line.ScrRowNr() == row {
			ss.drawLine(line)
			return
		}
	}
	terminal.MoveCurs(1, row)
	terminal.ClearEOL()
}

// showMatches shows m in a row, or what the window has there if m is empty.
func (ss *ScreenState) showMatches(row int, m replyMatches, reply string) {
	if m.effect == "" && len(m.names) == 0 {
		ss.restoreRow(row)
		return
	}
	drawMatches(row, m, reply)
}

// drawMatches shows in a row what is known of reply: its effect, then as many of the names that match as fit, and how many more
// there are. If reply is one of them, that one is always shown, and is bold.
func drawMatches(row int, m replyMatches, reply string) {
	const gap = 2
	terminal.MoveCurs(1, row)
	left := terminal.TerminalInfo.Width - 1
	if m.effect != "" {
		effect := "[" + m.effect + "]"
		terminal.DisplayStr(effect+spc(gap), false)
		left -= terminal.StringWidth(effect) + gap
	}

	labels := make([]string, len(m.names))
	current, total := 0, 0
	for i, name := range m.names {
		labels[i] = name.name
		if name.detail != "" {
			labels[i] += " " + name.detail
		}
		total += terminal.StringWidth(labels[i]) + gap
		if m.prefix+name.name == reply {
			current = i
		}
	}
	if total-gap > left {
		for i, name := range m.names {
			labels[i] = name.name
		}
	}

	for i := firstShown(labels, current, left, gap); i < len(labels); i++ {
		cells := terminal.StringWidth(labels[i])
		more := fmt.Sprintf("+%d", len(labels)-i)
		needed := cells
		if i < len(labels)-1 {
			needed += gap + len(more)
		}
		if needed > left {
			terminal.DisplayStr(more, false)
			break
		}
		if m.prefix+m.names[i].name == reply {
			terminal.Bold()
		} else {
			terminal.Dim()
		}
		terminal.DisplayStr(labels[i], false)
		terminal.Normal()
		terminal.DisplayStr(spc(gap), false)
		left -= cells + gap
	}
	terminal.ClearEOL()
}

// firstShown returns the first label to show so that the one numbered current
// fits in cells screen cells, with room for how many more there are.
func firstShown(labels []string, current, cells, gap int) int {
	room := cells - len(fmt.Sprintf("+%d", len(labels)))
	first := current
	for i := min(current, len(labels)-1); i >= 0; i-- {
		room -= terminal.StringWidth(labels[i]) + gap
		if room < 0 {
			break
		}
		first = i
	}
	return first
}
