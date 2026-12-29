// Tabs at the end of a line.
//
// A line's text never ends in blanks, so a tab at its end is trimmed at once.
// While Dot stays on the line the tab is kept here, to go back in whenever the
// line is edited, so that text put after it follows a tab and not spaces.

package text

// KeptTabs is the tabs trimmed from the end of a line. They are beyond its
// text. The zero value has none.
type KeptTabs struct {
	line *Line
	// tabs is shared by copies, so it is replaced, never changed in place.
	tabs []tabSpan
}

type tabSpan struct {
	start, width int
}

var kept KeptTabs

// SaveKeptTabs returns the tabs now kept, for Restore to put back.
func SaveKeptTabs() KeptTabs {
	return kept
}

// Restore keeps k in place of the tabs now kept. The line must have the text it
// had when k was saved.
func (k KeptTabs) Restore() {
	kept = k
}

// putBackKept puts the tabs kept for the line, or those that followed its text
// in its file, back at the end of its text, and reports whether there were any.
// If so trimText must follow, unless text then goes in after them.
func (line *Line) putBackKept() bool {
	var tabs []tabSpan
	if kept.line == line {
		tabs = kept.tabs
		kept = KeptTabs{}
	} else {
		tabs = line.tabsInBlanks()
	}
	if len(tabs) == 0 {
		return false
	}
	first, last := tabs[0], tabs[len(tabs)-1]
	if first.start <= line.Used {
		return false
	}
	end := last.start + last.width
	recordLineChange(line, first.start, end-first.start, end-first.start)
	line.grow(end - 1)
	for _, tab := range tabs {
		line.Str.SetTab(tab.start, tab.width)
	}
	line.Used = end - 1
	line.noteSlack()
	return true
}

// keepTabs keeps the tabs after column used, which trimText is about to take
// off, if Dot is on the line.
func (line *Line) keepTabs(used int) {
	frame := line.Frame()
	if frame == nil || frame.Dot == nil || frame.Dot.Line != line {
		return
	}
	var tabs []tabSpan
	for from := used + 1; ; {
		start, width := line.Str.NextTab(from, line.Used)
		if width == 0 {
			break
		}
		tabs = append(tabs, tabSpan{start, width})
		from = start + width
	}
	if len(tabs) > 0 {
		kept = KeptTabs{line, tabs}
	}
}

// DropLeftTabs forgets the tabs kept for a line that Dot has left. Ending a step
// does this too, so only a command that shows Dot moving before then need call
// it.
func DropLeftTabs() {
	if kept.line == nil {
		return
	}
	if frame := kept.line.Frame(); frame == nil || frame.Dot == nil || frame.Dot.Line != kept.line {
		kept = KeptTabs{}
	}
}

// InsertTabs inserts count tabs at dst, each reaching to the next tab stop of
// files, and draws them. It reports whether there was room.
func InsertTabs(count int, dst *Mark) bool {
	if count <= 0 {
		return true
	}
	tabWidth := TabWidth()
	width := tabWidth - (dst.Col-1)%tabWidth
	if count > MaxStrLen || dst.Col-1+width+(count-1)*tabWidth > MaxStrLen {
		return false
	}
	length := width + (count-1)*tabWidth
	tabs := NewBlankStr(length)
	for col := 1; col <= length; {
		tabs.SetTab(col, width)
		col += width
		width = tabWidth
	}
	return Insert(true, 1, tabs, length, dst)
}
