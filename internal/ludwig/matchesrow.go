package ludwig

import (
	"fmt"
	"slices"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// matchesRow returns the row to show what matches a reply in, or 0 if there
// is none. It is the row below the prompt, where a later prompt of the same
// command would go, unless the last prompt is at the bottom of the screen,
// when it is the row above the first. Where a display has taken the place of the
// window, it is the row below the cursor.
func (ss *ScreenState) matchesRow(thisTp, maxTp int) int {
	promptRow := promptRegion[thisTp].LineNr
	if promptRow == 0 {
		if row := terminal.CursorRow(); ss.TopLine == nil && row < terminal.TerminalInfo.Height {
			return row + 1
		}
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

// matchGap is how many cells are left after each thing in the row of matches.
const matchGap = 2

// drawMatches shows in a row what is known of reply: its effect, then as many
// of the names that match as fit, under the headings of their groups, and how
// many more there are. If reply is one of them, that one is always shown, and
// is bold.
func drawMatches(row int, m replyMatches, reply string) {
	terminal.MoveCurs(1, row)
	left := terminal.TerminalInfo.Width - 1
	if m.effect != "" {
		effect := "[" + m.effect + "]"
		terminal.DisplayStr(effect+spc(matchGap), false)
		left -= terminal.StringWidth(effect) + matchGap
	}

	names := slices.Clone(m.names)
	last := len(names) - 1
	if !m.detailed && matchCells(names, 0, last) > left {
		for i := range names {
			names[i].detail = ""
		}
	}
	isReply := func(name matchingName) bool { return m.prefix+name.name == reply }
	first := firstShown(names, max(slices.IndexFunc(names, isReply), 0), left)
	for i := first; i <= last; i++ {
		heading, label := names[i].heading(names, i, first), names[i].label()
		cells := terminal.StringWidth(heading + label)
		more := fmt.Sprintf("+%d", last+1-i)
		needed := cells
		if i < last {
			needed += matchGap + len(more)
		}
		if needed > left {
			terminal.DisplayStr(more, false)
			break
		}
		terminal.DisplayStr(heading, false)
		if isReply(names[i]) {
			terminal.Bold()
		} else {
			terminal.Dim()
		}
		terminal.DisplayStr(label, false)
		terminal.Normal()
		terminal.DisplayStr(spc(matchGap), false)
		left -= cells + matchGap
	}
	terminal.ClearEOL()
}

func (n matchingName) label() string {
	if n.detail == "" {
		return n.name
	}
	return n.name + " " + n.detail
}

// heading returns what goes before n, which is names[i], if the names are
// shown from first: its group's heading if it is the first shown of its group.
func (n matchingName) heading(names []matchingName, i, first int) string {
	if n.group == "" || i > first && names[i-1].group == n.group {
		return ""
	}
	return n.group + ": "
}

// matchCells returns how many cells the names numbered first to last take.
func matchCells(names []matchingName, first, last int) int {
	cells := -matchGap
	for i := first; i <= last; i++ {
		cells += terminal.StringWidth(names[i].heading(names, i, first)+names[i].label()) + matchGap
	}
	return cells
}

// firstShown returns the first name to show so that the one numbered current
// fits in cells screen cells, with room for how many more there are.
func firstShown(names []matchingName, current, cells int) int {
	room := cells - matchGap - len(fmt.Sprintf("+%d", len(names)))
	first := current
	for first > 0 && matchCells(names, first-1, current) <= room {
		first--
	}
	return first
}
