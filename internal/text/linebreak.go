package text

// LineBreak is what ends a line of a file.
type LineBreak uint8

// The line breaks. BreakDefault is whichever the file uses, and BreakNone ends
// the last line of a file that does not end in a line break.
const (
	BreakDefault LineBreak = iota
	BreakLF
	BreakCRLF
	BreakCR
	BreakNone
)

// Break returns the line break that is saved with the line. That of a new line
// is BreakDefault.
func (line *Line) Break() LineBreak {
	return line.lineBreak
}

// SetBreak sets the line break that is saved with the line.
func (line *Line) SetBreak(lineBreak LineBreak) {
	line.lineBreak = lineBreak
}

// passBreakTo gives after, a new line put in after line, the line break that
// ended line, as it now ends the text that moved to after. If no text moved,
// line keeps its own, unless it had none because it was the last.
func (line *Line) passBreakTo(after *Line, textMoved bool) {
	lineBreak := line.lineBreak
	if lineBreak == BreakDefault || !textMoved && lineBreak != BreakNone {
		return
	}
	after.lineBreak = lineBreak
	recordLineChange(line, line.Used+1, 0, 0)
	line.lineBreak = BreakDefault
}
