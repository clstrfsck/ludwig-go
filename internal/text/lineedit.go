package text

import (
	"slices"
	"strings"
)

// changeCost is about how many bytes a change takes besides its text. Edits
// to a line with less text than that between them are kept as one.
const changeCost = 100

// lineEdit is what an edit replaced in a line: added characters are now at
// col in place of old, and used was the length of the line's text. Undoing it
// swaps the two, which leaves the edit that redoes it. A line is taken to be
// spaces for ever after its text, so old may have more or fewer spaces at the
// end of the line than it had. old is encoded as by encodeRaw.
type lineEdit struct {
	col   int
	old   []byte
	added int
	used  int
	// form is the line's form before the edit.
	form LineForm
}

// include widens e to take in an edit about to be made to line, which replaces
// removed characters at col with added others. It reports whether the two are
// near enough to be kept as one.
func (e *lineEdit) include(line *Line, col, removed, added int) bool {
	end := e.col + e.added
	if col > end+changeCost || col+removed < e.col-changeCost {
		return false
	}
	if col < e.col {
		e.old = slices.Concat([]byte(line.padded(col, e.col-col)), e.old)
	}
	newEnd := max(end, col+removed)
	e.old = append(e.old, line.padded(end, newEnd-end)...)
	e.col = min(e.col, col)
	e.added = newEnd - e.col - removed + added
	return true
}

// swap puts back the text that e holds, leaving e to hold what it replaced.
func (e *lineEdit) swap(line *Line) {
	old := decodeRaw(string(e.old))
	oldLen := len(old)
	tail := e.col + e.added
	tailLen := line.usedFrom(tail)
	replaced := []byte(line.rawText(e.col, min(e.added, line.usedFrom(e.col))))
	textEnd := min(e.col-1+oldLen+tailLen, e.used)

	if e.used > line.Len() {
		line.ChangeLength(e.used)
	}
	line.Str.Copy(&line.Str, tail, min(tailLen, textEnd+1-e.col-oldLen), e.col+oldLen)
	line.Str.putChars(old, e.col, textEnd+1-e.col)
	line.Str.Fill(' ', textEnd+1, max(line.Used, e.used))

	e.old, e.added = replaced, oldLen
	line.Used, e.used = e.used, line.Used
	line.form, e.form = e.form, line.form
}

// recordLineChange records that removed characters of line at col are about to
// be replaced with added others. removed may run past the end of the text. The
// line is no longer as it was read.
func recordLineChange(line *Line, col, removed, added int) {
	form := line.form
	line.formEdited()
	frame := line.Frame()
	if frame == nil {
		return
	}
	h := frame.recorder()
	if h == nil {
		return
	}
	removed = min(removed, line.usedFrom(col))
	nr := line.Number()
	if n := len(h.open.changes); n > 0 {
		last := &h.open.changes[n-1]
		if last.kind == lineChanged && last.line == nr {
			size := last.size()
			if last.edit.include(line, col, removed, added) {
				h.charge(last.size()-size, frame.SpaceLimit)
				return
			}
		}
	}
	edit := &lineEdit{col: col, old: []byte(line.padded(col, removed)), added: added, used: line.Used, form: form}
	h.add(change{kind: lineChanged, line: nr, edit: edit}, frame.SpaceLimit)
}

// padded returns length characters from col, taking those past the end of the
// text to be spaces, encoded as by encodeRaw.
func (line *Line) padded(col, length int) string {
	inText := min(length, line.usedFrom(col))
	return line.rawText(col, inText) + strings.Repeat(" ", length-inText)
}
