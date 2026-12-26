package text

// lineExtras holds what only some lines need. A line has them only while
// one is set, so that the many lines with no marks, beyond the highlighted
// part of a file and off the screen, cost one pointer for all of them.
type lineExtras struct {
	marks []*Mark
	// gutterNr is the number last drawn beside the line on screen, so the
	// screen can find the numbers that lines inserted or removed above have
	// made wrong.
	gutterNr int
	// hlState is the syntax engine's state at the end of the line, which
	// only the engine reads. hlRuns are the line's coloured runs, in order
	// of their start; nil means the line is not highlighted.
	hlState any
	hlRuns  []StyleRun
}

func (e *lineExtras) empty() bool {
	return len(e.marks) == 0 && e.gutterNr == 0 && e.hlState == nil && e.hlRuns == nil
}

// extras returns the line's extras, giving it some if it has none.
func (line *Line) extras() *lineExtras {
	if line.extra == nil {
		line.extra = &lineExtras{}
	}
	return line.extra
}

// dropEmptyExtras frees the line's extras once nothing in them is set.
func (line *Line) dropEmptyExtras() {
	if line.extra != nil && line.extra.empty() {
		line.extra = nil
	}
}

// Marks returns the marks on the line, the most recently placed first.
func (line *Line) Marks() []*Mark {
	if line.extra == nil {
		return nil
	}
	return line.extra.marks
}

func (line *Line) setMarks(marks []*Mark) {
	if len(marks) == 0 && line.extra == nil {
		return
	}
	line.extras().marks = marks
	line.dropEmptyExtras()
}

func (line *Line) addMark(mark *Mark) {
	line.setMarks(append([]*Mark{mark}, line.Marks()...))
}

func (line *Line) removeMark(mark *Mark) {
	marks := line.Marks()
	for i, m := range marks {
		if m == mark {
			line.setMarks(append(marks[:i], marks[i+1:]...))
			return
		}
	}
}

// GutterNr returns the number last drawn beside the line on screen, or 0.
func (line *Line) GutterNr() int {
	if line.extra == nil {
		return 0
	}
	return line.extra.gutterNr
}

// SetGutterNr records the number drawn beside the line on screen, 0 for none.
func (line *Line) SetGutterNr(nr int) {
	if nr == 0 && line.extra == nil {
		return
	}
	line.extras().gutterNr = nr
	line.dropEmptyExtras()
}

// HlState returns the syntax engine's state at the end of the line, which
// only the engine reads.
func (line *Line) HlState() any {
	if line.extra == nil {
		return nil
	}
	return line.extra.hlState
}

// SetHlState records the syntax engine's state at the end of the line.
func (line *Line) SetHlState(state any) {
	if state == nil && line.extra == nil {
		return
	}
	line.extras().hlState = state
	line.dropEmptyExtras()
}

// HlRuns returns the line's coloured runs, in order of their start; nil
// means the line is not highlighted.
func (line *Line) HlRuns() []StyleRun {
	if line.extra == nil {
		return nil
	}
	return line.extra.hlRuns
}

// SetHlRuns records the line's coloured runs; nil marks it not highlighted.
func (line *Line) SetHlRuns(runs []StyleRun) {
	if runs == nil && line.extra == nil {
		return
	}
	line.extras().hlRuns = runs
	line.dropEmptyExtras()
}
