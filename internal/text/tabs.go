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

// CharBefore returns the first column of what is just before column col: the
// whole of a tab that ends there, or else a single column.
func (s *Str) CharBefore(col int) int {
	start := col - 1
	if start < minIndex || start > s.Len() || s.raw(start-minIndex) != tabEnd {
		return start
	}
	for start > minIndex && s.raw(start-1-minIndex) == tabFill {
		start--
	}
	return start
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

// TextEnd returns the column of the last character on the line that is not a
// blank, or 0 if there is none.
func (line *Line) TextEnd() int {
	return line.Str.TrimmedLen(' ', line.Used)
}

// TrimBlanks deletes the blanks at the end of the line, and reports whether
// there were any. It leaves the line's marks where they are.
func (line *Line) TrimBlanks() bool {
	end := line.TextEnd()
	if !line.eraseChars(end+1, line.Used-end) {
		return false
	}
	if line.ScrRowNr() != 0 {
		display.LineRedrawn(line)
	}
	return true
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
