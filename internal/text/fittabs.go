// Fitting tabs to the tab stops, once an edit has moved them.
//
// An edit moves the tabs after it as it does any text, so that columns stay
// where a command left them while the rest of a procedure runs. FitTabs then
// gives each tab the width that takes it to the next tab stop.

package text

import "slices"

// TabWidth returns how far apart the tab stops of files are. The editor sets
// it to read the width the user chose.
var TabWidth = func() int { return 8 }

// unfitFrames are the frames whose unfit lists are not empty.
var unfitFrames []*Frame

// tabFit is a tab, by where it is before any is fitted, and the width that
// fits it.
type tabFit struct {
	start, width, fitted int
}

func (f tabFit) end() int { return f.start + f.width }

// tabFits returns the tabs in the first used columns whose width must change to
// take them to the next tab stop, allowing for the changes before them, and how
// much longer that makes the text.
func (s *Str) tabFits(used, tabWidth int) (fits []tabFit, longer int) {
	for from := 1; ; {
		start, width := s.NextTab(from, used)
		if width == 0 {
			return fits, longer
		}
		fitted := tabWidth - (start+longer-1)%tabWidth
		if fitted != width {
			fits = append(fits, tabFit{start, width, fitted})
			longer += fitted - width
		}
		from = start + width
	}
}

// fittedText returns the text from the first of fits to the last, with those
// tabs fitted.
func (s *Str) fittedText(fits []tabFit, longer int) *Str {
	first := fits[0].start
	str := NewBlankStr(fits[len(fits)-1].end() - first + longer)
	from, to := first, 1
	for _, fit := range fits {
		str.Copy(s, from, fit.start-from, to)
		to += fit.start - from
		str.SetTab(to, fit.fitted)
		to += fit.fitted
		from = fit.end()
	}
	return str
}

// WithTabsFitted returns the first used characters of s with each tab reaching
// just to the next tab stop, and their number, which may be more than a line
// can hold. It returns s itself if they all do.
func (s *Str) WithTabsFitted(used, tabWidth int) (*Str, int) {
	fits, longer := s.tabFits(used, tabWidth)
	if len(fits) == 0 {
		return s, used
	}
	middle := s.fittedText(fits, longer)
	first, end := fits[0].start, fits[len(fits)-1].end()
	str := NewStrCopy(s, 1, first-1, used+longer)
	str.Copy(middle, 1, middle.Len(), first)
	str.Copy(s, end, used+1-end, end+longer)
	return str, used + longer
}

// changed reports that an edit has changed the line's text, for highlighting,
// and lists the line for FitTabs if a tab in it no longer fits.
func (line *Line) changed() {
	display.TextDirtied(line.Frame(), line)
	line.noteTabs()
}

func (line *Line) noteTabs() {
	frame := line.Frame()
	if frame == nil || line == frame.eop || suspended > 0 {
		return
	}
	n := len(frame.unfit)
	if n > 0 && frame.unfit[n-1] == line {
		return
	}
	if fits, _ := line.Str.tabFits(min(line.Used, line.Len()), TabWidth()); len(fits) == 0 && kept.line != line {
		return
	}
	if n == 0 {
		unfitFrames = append(unfitFrames, frame)
	}
	frame.unfit = append(frame.unfit, line)
}

// FitTabs fits the tabs of the lines edited since it was last called, moving
// the text and marks after them. Ending a step does this too, so only a command
// that shows its edits before then need call it.
func FitTabs() {
	frames := unfitFrames
	unfitFrames = nil
	for _, f := range frames {
		listed := f.unfit
		f.unfit = nil
		for _, line := range listed {
			if line.Frame() == f {
				line.fitTabs(TabWidth())
			}
		}
	}
}

// fitTabs fits the line's tabs, those kept from its end too. It leaves them all
// as they are if that would make the line too long.
func (line *Line) fitTabs(tabWidth int) {
	if line.putBackKept() {
		defer line.trimText()
	}
	fits, longer := line.Str.tabFits(line.Used, tabWidth)
	used := line.Used + longer
	if len(fits) == 0 || used > MaxStrLen {
		return
	}
	fitted := line.Str.fittedText(fits, longer)
	first, end := fits[0].start, fits[len(fits)-1].end()
	recordLineChange(line, first, end-first, fitted.Len())

	line.grow(used)
	line.Str.Copy(&line.Str, end, line.usedFrom(end), end+longer)
	line.Str.Copy(fitted, 1, fitted.Len(), first)
	line.Str.Fill(' ', used+1, line.Used)
	line.Used = used
	line.noteSlack()
	for _, mark := range line.Marks() {
		mark.Col = fittedCol(fits, mark.Col)
	}

	display.TextDirtied(line.Frame(), line)
	if line.ScrRowNr() != 0 {
		display.LineRedrawn(line)
	}
}

// fittedCol returns where column col goes when fits are made. One in a tab
// keeps its distance from the tab's start, or goes just past the tab if that
// is now too narrow.
func fittedCol(fits []tabFit, col int) int {
	i, _ := slices.BinarySearchFunc(fits, col, func(f tabFit, col int) int { return f.end() - col - 1 })
	longer := 0
	for _, fit := range fits[:i] {
		longer += fit.fitted - fit.width
	}
	if i < len(fits) && col > fits[i].start {
		col = min(col, fits[i].start+fits[i].fitted)
	}
	return min(col+longer, MaxStrLenP)
}
