package help

import (
	"strings"
	"unicode/utf8"

	"ludwig-go/internal/terminal"
)

// maxWidth is the longest row, as longer ones are hard to read.
const maxWidth = 77

// leadingParameter is the label of the line that ends the help on a command,
// which is set apart from the rest by another blank row if there is room.
const leadingParameter = "LEADING PARAMETER:"

const (
	// blockIndent is how far fenced blocks, tables and definitions are set in.
	blockIndent = 2
	columnGap   = 2
	// minLastColumn is the narrowest that the last column of a table is made
	// to fit the screen. With less room than that it goes below the others.
	minLastColumn = 10
)

// keyWidth is how much of the title's row the key takes.
const keyWidth = 8

// Row is a row of the screen.
type Row struct {
	Spans []Span
	// at is how much of the entry's text comes before the row, which is
	// the same place however wide the screen is.
	at int
	// kept is whether the row has to be on the same page as the one before.
	kept bool
}

func (r Row) blank() bool { return len(r.Spans) == 0 }

// Page is the rows shown at once.
type Page []Row

// Pages lays the entry out in pages of at most height rows, each at most width
// columns unless it is from a fenced block.
func (e *Entry) Pages(width, height int) []Page {
	width, height = max(min(width, maxWidth), 1), max(height, 1)
	pages := paginate(e.rows(width, true), height)
	if closer := paginate(e.rows(width, false), height); len(closer) < len(pages) {
		return closer
	}
	return pages
}

// PageAt returns the number of the page that shows what starts page was in
// another layout of the same entry.
func PageAt(pages []Page, was Page) int {
	found := 0
	for i, page := range pages {
		if len(was) > 0 && len(page) > 0 && page[0].at <= was[0].at {
			found = i
		}
	}
	return found
}

// rows lays the entry out as one page, with another blank row before the
// leading parameter if setApart.
func (e *Entry) rows(width int, setApart bool) []Row {
	l := layout{width: width}
	l.add(e.title())
	l.keepNext = true
	for i, b := range e.blocks {
		if i == 0 || b.spaced && !b.continuesList(e.blocks[i-1]) {
			l.add(nil)
		}
		if setApart && b.spaced && i > 0 && b.startsWith(leadingParameter) {
			l.add(nil)
		}
		switch b.kind {
		case verbatim:
			l.addVerbatim(b)
		case table:
			l.addTable(b)
		case definition:
			l.addDefinition(b, termsWith(e.blocks, i))
		default:
			l.addText(b)
		}
	}
	return l.rows
}

// title returns the entry's heading. The contents, whose key is no command,
// show only the title.
func (e *Entry) title() []Span {
	if e.Key == Contents {
		return []Span{{e.Title, Title}}
	}
	gap := strings.Repeat(" ", max(keyWidth-len(e.Key), 1))
	return []Span{{e.Key, Title}, {gap, Plain}, {e.Title, Title}}
}

type layout struct {
	width int
	rows  []Row
	at    int
	// keepNext is whether the next block has to start on the page of the
	// last row.
	keepNext bool
}

func (l *layout) add(spans []Span) {
	l.rows = append(l.rows, Row{Spans: spans, at: l.at, kept: l.keepNext})
	for _, s := range spans {
		l.at += len(s.Text) - strings.Count(s.Text, " ")
	}
}

func (l *layout) addText(b block) {
	first := strings.Repeat(" ", b.indent) + b.marker
	rest := strings.Repeat(" ", len(first))
	for i, spans := range wrap(b.spans, max(l.width-len(first), 1)) {
		lead := rest
		if i == 0 {
			lead = first
		}
		if lead != "" {
			spans = append([]Span{{lead, Plain}}, spans...)
		}
		l.add(spans)
		l.keepNext = false
	}
	l.keepNext = b.kind == heading || b.isLabel()
}

// addVerbatim indents the lines of b, unless they then would not fit.
func (l *layout) addVerbatim(b block) {
	longest := 0
	for _, line := range b.lines {
		longest = max(longest, terminal.StringWidth(line))
	}
	indent := strings.Repeat(" ", b.indent+min(max(l.width-b.indent-longest, 0), blockIndent))
	for _, line := range b.lines {
		if line == "" {
			l.add(nil)
		} else {
			l.add([]Span{{indent + line, b.lineStyle}})
		}
		l.keepNext = false
	}
}

// addTable lays out b in columns as wide as what is in them, but for the last,
// which wraps to fit the screen. Columns that there is no room for go below.
func (l *layout) addTable(b block) {
	rows := b.cells
	if b.headings != nil {
		headings := make([][]Span, len(b.headings))
		for i, cell := range b.headings {
			for _, s := range cell {
				headings[i] = append(headings[i], Span{s.Text, Strong})
			}
		}
		rows = append([][][]Span{headings}, rows...)
	}
	var widths []int
	for _, cells := range rows {
		for i, cell := range cells {
			if i == len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], spansWidth(cell))
		}
	}
	indent := b.indent + blockIndent
	beside := l.columnsThatFit(indent, widths)
	for i, cells := range rows {
		l.addColumns(indent, widths, cells, beside)
		l.keepNext = i == 0 && b.headings != nil
	}
}

// columnsThatFit returns how many columns of widths fit side by side, which is
// at least one. The last of them all can wrap, so it needs less room.
func (l *layout) columnsThatFit(indent int, widths []int) int {
	start := indent
	for i, width := range widths {
		needed := width
		if i == len(widths)-1 {
			needed = min(width, minLastColumn)
		}
		if i > 0 && start+needed > l.width {
			return i
		}
		start += width + columnGap
	}
	return len(widths)
}

// addColumns lays out the first beside of cells side by side, and each of the
// rest below them, set in.
func (l *layout) addColumns(indent int, widths []int, cells [][]Span, beside int) {
	beside = min(beside, len(cells))
	var lead []Span
	used, start := 0, indent
	for i, cell := range cells[:beside-1] {
		if len(cell) > 0 {
			lead = append(lead, Span{strings.Repeat(" ", start-used), Plain})
			lead = append(lead, cell...)
			used = start + spansWidth(cell)
		}
		start += widths[i] + columnGap
	}
	l.addWrapped(lead, used, start, cells[beside-1])
	for _, cell := range cells[beside:] {
		l.addWrapped(nil, 0, indent+blockIndent, cell)
	}
	l.keepNext = false
}

// addWrapped wraps spans from the column start, after lead on the first row,
// which takes used columns. It keeps what is added next on the same page.
func (l *layout) addWrapped(lead []Span, used, start int, spans []Span) {
	if len(spans) == 0 {
		if lead != nil {
			l.add(lead)
			l.keepNext = true
		}
		return
	}
	for _, row := range wrap(spans, max(l.width-start, 1)) {
		if start > used {
			lead = append(lead, Span{strings.Repeat(" ", start-used), Plain})
		}
		l.add(append(lead, row...))
		l.keepNext = true
		lead, used = nil, 0
	}
}

// addDefinition lays out b's term with what it means beside it, in line with
// the others in its list, whose terms are terms.
func (l *layout) addDefinition(b block, terms [][]Span) {
	indent := b.indent + blockIndent
	widest := 0
	for _, term := range terms {
		if width := spansWidth(term); width <= (l.width-indent)/2 {
			widest = max(widest, width)
		}
	}
	if widest == 0 {
		widest = blockIndent
	}
	if spansWidth(b.term) > widest {
		l.addWrapped(nil, 0, indent, b.term)
		l.addWrapped(nil, 0, indent+widest+columnGap, b.spans)
		l.keepNext = false
		return
	}
	l.addColumns(indent, []int{widest}, [][]Span{b.term, b.spans}, 2)
}

// termsWith returns the terms of the list of definitions that blocks[at] is in.
// Blocks set in further are part of the definitions.
func termsWith(blocks []block, at int) [][]Span {
	indent := blocks[at].indent
	inList := func(b block) bool { return b.indent > indent || b.kind == definition && b.indent == indent }
	first, end := at, at+1
	for first > 0 && inList(blocks[first-1]) {
		first--
	}
	for end < len(blocks) && inList(blocks[end]) {
		end++
	}
	var terms [][]Span
	for _, b := range blocks[first:end] {
		if b.kind == definition && b.indent == indent {
			terms = append(terms, b.term)
		}
	}
	return terms
}

func spansWidth(spans []Span) int {
	width := 0
	for _, s := range spans {
		width += terminal.StringWidth(s.Text)
	}
	return width
}

// wrap breaks spans into rows of at most width columns. It breaks code only if
// the code is wider than a row.
func wrap(spans []Span, width int) [][]Span {
	w := wrapper{width: width}
	for _, s := range spans {
		if s.Style == Code {
			w.word = append(w.word, s)
			continue
		}
		for i, part := range strings.Split(s.Text, " ") {
			if i > 0 {
				w.endWord()
				w.space = s.Style
			}
			if part != "" {
				w.word = append(w.word, Span{part, s.Style})
			}
		}
	}
	w.endWord()
	return append(w.rows, w.row)
}

type wrapper struct {
	width int
	rows  [][]Span
	row   []Span
	used  int
	// word is what has been read since the last space.
	word []Span
	// space is the style of that space.
	space Style
}

func (w *wrapper) endWord() {
	if len(w.word) == 0 {
		return
	}
	cells := spansWidth(w.word)
	if w.used > 0 {
		if w.used+1+cells > w.width {
			w.endRow()
		} else {
			w.put(Span{" ", w.space})
		}
	}
	for _, s := range w.word {
		for w.used+terminal.StringWidth(s.Text) > w.width {
			part := terminal.FirstCells(s.Text, w.width-w.used)
			if part == "" && w.used == 0 {
				_, size := utf8.DecodeRuneInString(s.Text)
				if size == len(s.Text) {
					break
				}
				part = s.Text[:size]
			}
			w.put(Span{part, s.Style})
			s.Text = s.Text[len(part):]
			w.endRow()
		}
		w.put(s)
	}
	w.word = nil
}

func (w *wrapper) endRow() {
	w.rows = append(w.rows, w.row)
	w.row, w.used = nil, 0
}

func (w *wrapper) put(s Span) {
	if s.Text == "" {
		return
	}
	w.used += terminal.StringWidth(s.Text)
	if last := len(w.row) - 1; last >= 0 && w.row[last].Style == s.Style {
		w.row[last].Text += s.Text
		return
	}
	w.row = append(w.row, s)
}

// paginate splits rows into pages, without the blank rows between two pages.
func paginate(rows []Row, height int) []Page {
	var pages []Page
	for {
		for len(rows) > 0 && rows[0].blank() {
			rows = rows[1:]
		}
		for len(rows) > 0 && rows[len(rows)-1].blank() {
			rows = rows[:len(rows)-1]
		}
		if len(rows) <= height {
			return append(pages, Page(rows))
		}
		end := pageEnd(rows, height)
		page := rows[:end]
		for page[len(page)-1].blank() {
			page = page[:len(page)-1]
		}
		pages = append(pages, Page(page))
		rows = rows[end:]
	}
}

// pageEnd returns how many of rows, which are more than height, go on the first
// page. It is where a group of rows ends in the lower half of the page, unless
// the next group is too long to be kept whole on any page.
func pageEnd(rows []Row, height int) int {
	for end := height; end > height/2; end-- {
		if rows[end].kept || !rows[end].blank() && !rows[end-1].blank() {
			continue
		}
		if end == height || groupLen(rows[end:]) <= height {
			return end
		}
		break
	}
	for end := height; end > height/2; end-- {
		if !rows[end].kept {
			return end
		}
	}
	return height
}

// groupLen returns how many rows there are before the first blank row between
// groups, after any that rows starts with.
func groupLen(rows []Row) int {
	length := 0
	for _, r := range rows {
		if !r.blank() || r.kept {
			length++
		} else if length > 0 {
			break
		}
	}
	return length
}
