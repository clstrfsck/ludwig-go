// This module handles syntax highlighting using ncurses.

package ludwig

import (
	"strings"

	"ludwig-go/internal/highlight"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// syntaxColorLookup maps highlight Group IDs to the terminal styles they
// are drawn in.
var syntaxColorLookup map[highlight.Group]int

// buildColorTable maps highlight group names to terminal styles
func buildColorTable(groupStyles map[string]int) {
	if possibleDefault, ok := groupStyles["default"]; ok {
		defaultStyle = possibleDefault
	}

	syntaxColorLookup = make(map[highlight.Group]int)
	for name, style := range groupStyles {
		if g, ok := highlight.Groups[name]; ok {
			syntaxColorLookup[g] = style
		}
	}

	// Pre-compute hierarchical lookups for all groups
	for name, groupID := range highlight.Groups {
		if syntaxColorLookup[groupID] == 0 {
			syntaxColorLookup[groupID] = findColorForGroup(name)
		}
	}
}

func findColorForGroup(name string) int {
	for name != "" {
		if g, ok := highlight.Groups[name]; ok {
			if id := syntaxColorLookup[g]; id != 0 {
				return id
			}
		}
		if idx := strings.LastIndex(name, "."); idx != -1 {
			name = name[:idx]
		} else {
			break
		}
	}
	return 0
}

var (
	syntaxDefs    []*highlight.Def
	syntaxHeaders []*highlight.Header
	syntaxEnabled bool
	defaultStyle  int
)

// SyntaxInit loads all embedded syntax definitions
func SyntaxInit(groupStyles map[string]int) {
	if groupStyles == nil {
		return
	}
	entries, err := highlight.SyntaxFiles.ReadDir("syntax")
	if err != nil {
		return
	}
	var files []*highlight.File
	for _, entry := range entries {
		data, err := highlight.SyntaxFiles.ReadFile("syntax/" + entry.Name())
		if err != nil {
			continue
		}
		hdr, err := highlight.MakeHeaderYaml(data)
		if err != nil {
			continue
		}
		f, err := highlight.ParseFile(data)
		if err != nil {
			continue
		}
		def, err := highlight.ParseDef(f, hdr)
		if err != nil {
			continue
		}
		syntaxDefs = append(syntaxDefs, def)
		syntaxHeaders = append(syntaxHeaders, hdr)
		files = append(files, f)
	}
	// Resolve cross-file includes
	for i, def := range syntaxDefs {
		if highlight.HasIncludes(def) {
			highlight.ResolveIncludes(syntaxDefs[i], files)
		}
	}
	buildColorTable(groupStyles)
	syntaxEnabled = len(syntaxDefs) > 0
}

func syntaxDetect(match func(*highlight.Header) bool) *highlight.Highlighter {
	if !syntaxEnabled {
		return nil
	}
	for i, hdr := range syntaxHeaders {
		if match(hdr) {
			return highlight.NewHighlighter(syntaxDefs[i])
		}
	}
	return nil
}

// syntaxDetectFilename returns a Highlighter for the given filename, or nil if none matches
func syntaxDetectFilename(filename string) *highlight.Highlighter {
	return syntaxDetect(func(hdr *highlight.Header) bool {
		return hdr.MatchFileName(filename)
	})
}

// syntaxDetectHeader returns a Highlighter for the given header, or nil if none matches
func syntaxDetectHeader(header []byte) *highlight.Highlighter {
	return syntaxDetect(func(hdr *highlight.Header) bool {
		return hdr.MatchFileHeader(header)
	})
}

// setupSyntaxHighlighting sets up syntax highlighting for a file based on the
// extension of the file, or if no match based on the contents of an optionally
// specified first line of a file.
func setupSyntaxHighlighting(frame *Frame) {
	if !syntaxEnabled {
		return
	}

	if frame.InputFile <= 0 {
		clearFrameHighlighting(frame)
		return
	}

	// If a highlighter is already attached, we should just re-apply it unless
	// we are at the start of a file.  This avoids changing or detaching the
	// highlighter when paging changes the first visible line, but also allows
	// for loading new files into the frame.
	inputFile := frame.inputFileObj()
	if frame.Highlighter != nil {
		lastLine := frame.LastGroup.LastLine
		if lastLine.Number() < inputFile.LCounter+1 {
			syntaxHighlightFrame(frame, frame.Highlighter)
			return
		}
	}

	filename := inputFile.Filename
	if filename != "" {
		if h := syntaxDetectFilename(filename); h != nil {
			frame.Highlighter = h
			syntaxHighlightFrame(frame, h)
			return
		}
	}
	firstLine := frame.FirstGroup.FirstLine
	if firstLine.Str != nil {
		lineContents := firstLine.Str.Slice(1, firstLine.Used)
		if h := syntaxDetectHeader([]byte(lineContents)); h != nil {
			frame.Highlighter = h
			syntaxHighlightFrame(frame, h)
			return
		}
	}

	// No highlighter.  Make sure we remove existing.
	clearFrameHighlighting(frame)
}

// clearFrameHighlighting removes any per-line syntax highlighting state from
// all lines in the given frame. This is used when detaching a highlighter to
// ensure stale highlighting does not remain visible.
func clearFrameHighlighting(frame *Frame) {
	if frame == nil {
		return
	}
	for line := range frame.Lines() {
		line.HlMatch = nil
		line.HlState = nil
	}
	frame.Highlighter = nil
	frame.DirtyLine = 0
}

// ludwigBuffer implements highlight.LineStates over a frame's line list
// using lazy cursor-based navigation to avoid materialising the full line slice.
type ludwigBuffer struct {
	frame    *Frame
	numLines int
	curIdx   int
	curLine  *text.Line
}

// newLudwigBuffer creates a LudwigBuffer for frame. It counts lines in
// O(groups) time rather than walking every line.
func newLudwigBuffer(frame *Frame) *ludwigBuffer {
	total := 0
	for g := range frame.Groups() {
		total += g.NrLines
	}
	if total > 0 {
		total-- // exclude the end-of-page sentinel
	}
	return &ludwigBuffer{frame: frame, numLines: total, curIdx: -1}
}

// lineAt returns the line at 0-based index n. Sequential forward/backward
// access is O(1) via the cursor; random access goes through LineFromNumber.
func (b *ludwigBuffer) lineAt(n int) *text.Line {
	if n < 0 || n >= b.numLines {
		return nil
	}
	if b.curIdx == n && b.curLine != nil {
		return b.curLine
	}
	// Common cases: one step forward or backward from the cursor.
	if b.curIdx >= 0 && b.curLine != nil {
		switch n {
		case b.curIdx + 1:
			if line := b.curLine.Next(); line != nil {
				b.curIdx, b.curLine = n, line
				return line
			}
		case b.curIdx - 1:
			if line := b.curLine.Prev(); line != nil {
				b.curIdx, b.curLine = n, line
				return line
			}
		}
	}
	line := b.frame.LineFromNumber(n + 1)
	if line != nil {
		b.curIdx, b.curLine = n, line
	}
	return line
}

func (b *ludwigBuffer) LineBytes(n int) []byte {
	line := b.lineAt(n)
	if line == nil || line.Str == nil || line.Used == 0 {
		return nil
	}
	return []byte(line.Str.Slice(1, line.Used))
}

func (b *ludwigBuffer) LinesNum() int { return b.numLines }

func (b *ludwigBuffer) State(n int) highlight.State {
	if line := b.lineAt(n); line != nil {
		return line.HlState
	}
	return nil
}

func (b *ludwigBuffer) SetState(n int, s highlight.State) {
	if line := b.lineAt(n); line != nil {
		line.HlState = s
	}
}

func (b *ludwigBuffer) SetMatch(n int, m highlight.MatchEntries) {
	if line := b.lineAt(n); line != nil {
		line.HlMatch = m
	}
}

func (b *ludwigBuffer) Lock()   {} // Ludwig is single-threaded
func (b *ludwigBuffer) Unlock() {}

// syntaxHighlightFrame runs a full highlight pass on a frame
func syntaxHighlightFrame(frame *Frame, h *highlight.Highlighter) {
	buf := newLudwigBuffer(frame)
	h.HighlightStates(buf)
	if buf.LinesNum() > 0 {
		h.HighlightMatches(buf, 0, buf.LinesNum()-1)
	}
}

// syntaxRehighlightFrom re-highlights incrementally from a changed line
func syntaxRehighlightFrom(frame *Frame, h *highlight.Highlighter, fromLine int) {
	buf := newLudwigBuffer(frame)
	end := h.ReHighlightStates(buf, fromLine)
	h.HighlightMatches(buf, fromLine, end)
}

// syntaxMarkLineDirty records that a line has been modified and needs re-highlighting.
// The re-highlighting is deferred and applied by SyntaxApplyDirty before the next screen redraw.
func syntaxMarkLineDirty(frame *Frame, line *text.Line) {
	if frame.Highlighter == nil {
		return
	}
	idx := max(line.Group.FirstLineNr+line.OffsetNr, 1)
	if frame.DirtyLine == 0 || idx < frame.DirtyLine {
		frame.DirtyLine = idx
	}
}

// syntaxApplyDirty applies any pending incremental re-highlighting for the frame
// and redraws all currently visible lines so the updated colors take effect.
// screenExpand only draws lines not yet on screen, so we must do this ourselves.
func syntaxApplyDirty(frame *Frame) {
	h := frame.Highlighter
	if h == nil {
		return
	}
	if frame.DirtyLine > 0 {
		idx := frame.DirtyLine - 1
		frame.DirtyLine = 0
		syntaxRehighlightFrom(frame, h, idx)
		// Redraw visible lines so updated HlMatch values are shown.
		if Screen.Frame == frame && Screen.TopLine != nil {
			scrTopLineNum := Screen.TopLine.Group.FirstLineNr + Screen.TopLine.OffsetNr
			line := Screen.TopLine
			for idx+1 > scrTopLineNum && line.Next() != nil {
				line = line.Next()
				scrTopLineNum++
			}
			for line != nil {
				Screen.drawLine(line)
				if line == Screen.BotLine {
					break
				}
				line = line.Next()
			}
		}
	}
}

// syntaxDrawLine renders line content with syntax highlighting.
// offset and strlen are already computed by ScreenDrawLine.
func syntaxDrawLine(line *text.Line, offset, strlen int) {
	match := line.HlMatch

	currentStyle := defaultStyle
	if currentStyle != 0 {
		terminal.StyleOn(currentStyle)
	}
	defer func() {
		if currentStyle != 0 {
			terminal.StyleOff(currentStyle)
		}
	}()
	if len(match) == 0 {
		terminal.DisplayStr(line.Str.Slice(offset+1, strlen), true)
		return
	}

	// Walk the line segment by segment, switching colors
	col := offset // current rune column (0-based)
	end := offset + strlen

	for _, entry := range match {
		if entry.Position >= end {
			break
		}
		newStyle, found := syntaxColorLookup[entry.Group]
		if !found || newStyle == 0 {
			newStyle = defaultStyle
		}

		// Render any gap before this position
		if entry.Position > col {
			segLen := entry.Position - col
			if col+segLen > end {
				segLen = end - col
			}
			terminal.DisplayStr(line.Str.Slice(col+1, segLen), false)
			col += segLen
		}

		if currentStyle != newStyle {
			if currentStyle != 0 {
				terminal.StyleOff(currentStyle)
			}
			currentStyle = newStyle
			if currentStyle != 0 {
				terminal.StyleOn(currentStyle)
			}
		}
	}

	// Render the remaining tail
	if col < end {
		terminal.DisplayStr(line.Str.Slice(col+1, end-col), false)
	}
}
