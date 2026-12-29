// What edits do to the tabs in a line.
//
// The columns of a tab are never left half marked: an edit that starts or ends
// inside a tab makes spaces of all of it, or of the part that no longer
// reaches the tab's last column.

package text

// tabAcross returns the columns [start, end) of the tab that column col is
// inside, or false if col is outside any tab or is a tab's first column. While
// an edit has left the tab without its last columns, end can be col.
func (s *Str) tabAcross(col int) (start, end int, ok bool) {
	if col <= minIndex || col > s.Len()+1 || s.raw(col-1-minIndex) != tabFill {
		return 0, 0, false
	}
	start, end = col-1, col
	for start > minIndex && s.raw(start-1-minIndex) == tabFill {
		start--
	}
	for end <= s.Len() && s.raw(end-minIndex) == tabFill {
		end++
	}
	if end <= s.Len() && s.raw(end-minIndex) == tabEnd {
		end++
	}
	return start, end, true
}

// cutTab makes spaces of the tab that column col is inside, if any.
func (line *Line) cutTab(col int) {
	if start, end, ok := line.Str.tabAcross(col); ok {
		line.tabToSpaces(start, end)
	}
}

// cutTabBefore makes spaces of the columns before col of the tab that col is
// inside, if any. The rest stays a tab.
func (line *Line) cutTabBefore(col int) {
	if start, _, ok := line.Str.tabAcross(col); ok {
		line.tabToSpaces(start, col)
	}
}

// tabToSpaces makes spaces of any tabs in columns [start, end), and records
// that.
func (line *Line) tabToSpaces(start, end int) {
	recordLineChange(line, start, end-start, end-start)
	line.Str.clearTabs(start-minIndex, end-minIndex)
}

// clearBrokenTab makes spaces of what is left of a tab that ran to column
// col-1, if the text now at col is not the rest of it.
func (line *Line) clearBrokenTab(col int) {
	if start, end, ok := line.Str.tabAcross(col); ok && end == col {
		line.tabToSpaces(start, end)
	}
}

// trimText ends the line's text at its last character that is not a space. It
// makes spaces of any tabs that cuts off.
func (line *Line) trimText() {
	used := line.Str.TrimmedLen(' ', line.Used)
	if used < line.Used {
		if _, width := line.Str.NextTab(used+1, line.Used); width > 0 {
			line.keepTabs(used)
			line.tabToSpaces(used+1, line.Used+1)
		}
	}
	line.Used = used
}
