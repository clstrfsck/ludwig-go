// What new indentation is made of.

package text

// Indentation says whether new indentation is made of tabs or spaces.
type Indentation uint8

// The indentation settings.
const (
	// IndentAuto follows the lines nearby, or failing them the language.
	IndentAuto Indentation = iota
	IndentTabs
	IndentSpaces
)

// indentSearchLimit is how many lines IndentsWithTabs looks at in each
// direction, so that it takes no noticeable time in a file with no indentation.
const indentSearchLimit = 1000

// LanguageUsesTabs reports whether the frame's file is in a language that is
// indented with tabs. The editor sets it, as this package knows no languages.
var LanguageUsesTabs = func(*Frame) bool { return false }

// IndentsWithTabs reports whether new indentation near line, a line of f, is
// made of tabs. If f.Indent leaves that open it is as in the nearest indented
// line, first from line up and then below it, or if there is none within
// indentSearchLimit lines, as is usual for the language.
func (f *Frame) IndentsWithTabs(line *Line) bool {
	if f.Indent != IndentAuto {
		return f.Indent == IndentTabs
	}
	for _, next := range []func(*Line) *Line{(*Line).Prev, (*Line).Next} {
		for l, n := line, 0; l != nil && n < indentSearchLimit; l, n = next(l), n+1 {
			if style := l.indentation(); style != IndentAuto {
				return style == IndentTabs
			}
		}
	}
	return LanguageUsesTabs(f)
}

// indentation returns what line is indented with, or IndentAuto if that says
// nothing of how the text is indented: it has no indentation, no text, or a
// single space, as the lines of a block comment have to line up their stars.
func (line *Line) indentation() Indentation {
	blanks := line.Str.LeadingBlanks(line.Used)
	if blanks == line.Used {
		return IndentAuto
	}
	if _, width := line.Str.NextTab(1, blanks); width > 0 {
		return IndentTabs
	}
	if blanks <= 1 {
		return IndentAuto
	}
	return IndentSpaces
}

// InsertBlanksTo inserts blanks at dst up to column col, and draws them. They
// are tabs, as many as fit, and then spaces, if that is what new indentation
// there is made of, and otherwise all spaces. The tabs take in the columns between
// the end of the line and a dst past it, and in a line's indentation the spaces
// before dst back to the last tab stop. It reports whether there was room.
func InsertBlanksTo(col int, dst *Mark) bool {
	from := min(dst.Col, dst.Line.Used+1)
	tabs := dst.Line.Frame().IndentsWithTabs(dst.Line)
	if indentStart := dst.Line.indentationFrom(from); indentStart > 0 {
		from = indentStart
	}
	if !InsertSpaces(col-dst.Col, dst) {
		return false
	}
	if tabs {
		dst.Line.spacesToTabs(from, col)
	}
	return true
}

// Padding is the columns of an otherwise blank line that typing text past its
// end fills. They indent the text, as RETURN leaves Dot at the indentation of
// an empty line, so with auto-indent on they become the frame's new
// indentation. Any other text put past the end of a line is padded with spaces.
// The zero value is no padding.
type Padding struct {
	from, to int
}

// PaddingAt returns the padding that text about to be typed at dot needs, if
// it is to have tabs.
func PaddingAt(dot *Mark) Padding {
	line := dot.Line
	frame := line.Frame()
	if dot.Col <= line.Used+1 || !frame.Options.Has(OptAutoIndent) {
		return Padding{}
	}
	from := line.indentationFrom(dot.Col)
	if from == 0 || !frame.IndentsWithTabs(line) {
		return Padding{}
	}
	return Padding{from, dot.Col}
}

// Indent makes tabs of the padding, now that the text is in line.
func (p Padding) Indent(line *Line) {
	if p.from > 0 {
		line.spacesToTabs(p.from, min(p.to, line.Used+1))
	}
}

// indentationFrom returns the last tab stop of files at or before the blanks
// that text put at col would follow, whether they are there or would pad the
// line. It returns 0 if there is anything but blanks before col.
func (line *Line) indentationFrom(col int) int {
	before := min(col-1, line.Used)
	if line.Str.TrimmedLen(' ', before) > 0 {
		return 0
	}
	from := min(col, line.Used+1)
	return from - (from-1)%line.Frame().FileTabWidth()
}

// spacesToTabs makes tabs of the spaces in columns [from, to), as many as fit,
// each reaching to the next tab stop of files.
func (line *Line) spacesToTabs(from, to int) {
	line.makeTabs(from, to, line.Str.onlySpaces)
}

// makeTabs puts a tab in place of each stretch of columns in [from, to) that
// reaches to the next tab stop of files, if replaces says so of its first column
// and width.
func (line *Line) makeTabs(from, to int, replaces func(col, width int) bool) {
	tabWidth := line.Frame().FileTabWidth()
	made := false
	for col := from; col < to; {
		width := tabWidth - (col-1)%tabWidth
		if col+width <= to && replaces(col, width) {
			recordLineChange(line, col, width, width)
			line.Str.SetTab(col, width)
			made = true
		}
		col += width
	}
	if made {
		line.changed()
		line.redraw()
	}
}

// onlySpaces reports whether the n characters from start are spaces, none of
// them in a tab.
func (s *Str) onlySpaces(start, n int) bool {
	for i := start - minIndex; i < start-minIndex+n; i++ {
		if s.raw(i) != ' ' {
			return false
		}
	}
	return true
}
