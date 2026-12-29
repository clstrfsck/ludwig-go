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

// LineForm is what is saved with a line besides its text, so that the line is
// saved as it was read. The zero value is that of a new line.
type LineForm struct {
	Break LineBreak
}

// Form returns what is saved with the line besides its text.
func (line *Line) Form() LineForm {
	return line.form
}

// SetForm sets what is saved with the line besides its text.
func (line *Line) SetForm(form LineForm) {
	line.form = form
}

// passBreakTo gives after, a new line put in after line, the line break that
// ended line, as it now ends the text that moved to after. If no text moved,
// line keeps its own, unless it had none because it was the last.
func (line *Line) passBreakTo(after *Line, textMoved bool) {
	form := line.Form()
	if form.Break == BreakDefault || !textMoved && form.Break != BreakNone {
		return
	}
	afterForm := after.Form()
	afterForm.Break = form.Break
	after.SetForm(afterForm)

	recordLineChange(line, line.Used+1, 0, 0)
	form.Break = BreakDefault
	line.SetForm(form)
}
