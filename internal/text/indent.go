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
	blanks := 0
	for blanks < line.Used && line.Str.Get(blanks+1) == ' ' {
		blanks++
	}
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
