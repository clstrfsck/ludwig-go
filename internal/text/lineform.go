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
	BreakVT
	BreakFF
	BreakNone
)

// LineForm is what is saved with a line besides its text, so that a line nobody
// edits is saved as it was read. The zero value is that of a new line.
type LineForm struct {
	// AsRead is whether the line's text is as it was read from a file, and
	// so its indentation is to be kept.
	AsRead bool
	// Blanks is the spaces and tabs that followed the text, as given by
	// Str.Blanks.
	Blanks string
	Break  LineBreak
}

// formID is a LineForm's place in lineForms. Lines with the same form share
// one, so that a line needs only a number for it.
type formID uint32

const (
	newLineForm formID = iota
	asReadForm
)

var (
	lineForms   = []LineForm{newLineForm: {}, asReadForm: {AsRead: true}}
	lineFormIDs = map[LineForm]formID{{}: newLineForm, {AsRead: true}: asReadForm}
)

func (form LineForm) id() formID {
	if form == lineForms[asReadForm] {
		return asReadForm
	}
	id, ok := lineFormIDs[form]
	if !ok {
		id = formID(len(lineForms))
		lineForms = append(lineForms, form)
		lineFormIDs[form] = id
	}
	return id
}

// Form returns what is saved with the line besides its text.
func (line *Line) Form() LineForm {
	return lineForms[line.form]
}

// SetForm sets what is saved with the line besides its text. An edit to the
// line's text drops all of it but the line break.
func (line *Line) SetForm(form LineForm) {
	line.form = form.id()
}

// formEdited makes the line's form that of one whose text has been edited.
func (line *Line) formEdited() {
	if form := line.Form(); form.AsRead {
		line.SetForm(LineForm{Break: form.Break})
	}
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

// passFormTo gives after, a new line put in after line, the form that line had
// before all of its text moved there, so that putting lines in before one does
// not count as an edit to it.
func (line *Line) passFormTo(after *Line, form LineForm) {
	after.SetForm(form)
	recordLineChange(line, line.Used+1, 0, 0)
	line.SetForm(LineForm{})
}

// tabsInBlanks returns the tabs among the blanks that followed the line's text
// in its file.
func (line *Line) tabsInBlanks() []tabSpan {
	var tabs []tabSpan
	start := 0
	for i, ch := range []byte(line.Form().Blanks) {
		switch ch {
		case tabFill:
			continue
		case tabEnd:
			tabs = append(tabs, tabSpan{line.Used + 1 + start, i + 1 - start})
		}
		start = i + 1
	}
	return tabs
}
