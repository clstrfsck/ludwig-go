package ludwig

import (
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/text"
)

// microEngine highlights with micro's highlighter.
type microEngine struct {
	h *highlight.Highlighter
}

func newMicroEngine(def *highlight.Def) *microEngine {
	return &microEngine{h: highlight.NewHighlighter(def)}
}

func (e *microEngine) language() string {
	return e.h.Def.FileType
}

func (e *microEngine) highlightAll(buf *ludwigBuffer) {
	lines := microLines{buf}
	e.h.HighlightStates(lines)
	if lines.LinesNum() > 0 {
		e.h.HighlightMatches(lines, 0, lines.LinesNum()-1)
	}
}

func (e *microEngine) rehighlightFrom(buf *ludwigBuffer, from int) {
	lines := microLines{buf}
	end := e.h.ReHighlightStates(lines, from)
	e.h.HighlightMatches(lines, from, end)
}

// microLines gives micro's highlighter a frame's lines, converting its
// states and matches to and from those the lines keep.
type microLines struct {
	*ludwigBuffer
}

func (l microLines) State(n int) highlight.State {
	s, _ := l.state(n).(highlight.State)
	return s
}

// SetState stores a nil state as an untyped nil, so that a line's state is
// nil whenever micro's is.
func (l microLines) SetState(n int, s highlight.State) {
	if s == nil {
		l.setState(n, nil)
	} else {
		l.setState(n, s)
	}
}

func (l microLines) SetMatch(n int, m highlight.MatchEntries) {
	runs := make([]text.StyleRun, len(m))
	for i, entry := range m {
		runs[i] = text.StyleRun{Start: entry.Position, Style: groupStyle(entry.Group)}
	}
	l.setRuns(n, runs)
}

func (l microLines) Lock()   {} // Ludwig is single-threaded
func (l microLines) Unlock() {}

func groupStyle(g highlight.Group) int {
	if style, ok := syntaxColorLookup[g]; ok && style != 0 {
		return style
	}
	return defaultStyle
}
