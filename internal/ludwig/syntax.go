// This module handles syntax highlighting using ncurses.

package ludwig

import (
	"bytes"
	"strings"

	"ludwig-go/internal/highlight"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// syntaxGroupStyles is the terminal style for each group the colour scheme
// names, and syntaxColorLookup the style each syntax group is drawn in.
// Groups are registered as syntax files are parsed, so the lookup grows with
// them; a group the scheme has no style for is drawn in defaultStyle.
var (
	syntaxGroupStyles map[string]int
	syntaxColorLookup map[highlight.Group]int
	defaultStyle      int
)

func buildColorTable(groupStyles map[string]int) {
	syntaxGroupStyles = groupStyles
	if possibleDefault, ok := groupStyles["default"]; ok {
		defaultStyle = possibleDefault
	}
	syntaxColorLookup = make(map[highlight.Group]int)
	updateColorTable()
}

// updateColorTable finds the styles of groups registered since it last ran.
func updateColorTable() {
	for name, g := range highlight.Groups {
		if _, done := syntaxColorLookup[g]; done {
			continue
		}
		if style, ok := findColorForGroup(name); ok {
			syntaxColorLookup[g] = style
		}
	}
}

// findColorForGroup returns the scheme's style for a group, or for the
// nearest group it belongs to: "constant.string.char", then
// "constant.string", then "constant".
func findColorForGroup(name string) (int, bool) {
	for {
		if style, ok := syntaxGroupStyles[name]; ok {
			return style, true
		}
		idx := strings.LastIndex(name, ".")
		if idx < 0 {
			return 0, false
		}
		name = name[:idx]
	}
}

// syntaxFile is one of the embedded syntax definitions. Only its header is
// read at start-up; its rules are parsed the first time a file needs them.
type syntaxFile struct {
	header *highlight.Header
	data   []byte
	def    *highlight.Def
}

// syntaxSignatureLines is how many of a file's first lines are searched for
// a signature, as micro's default "detectlimit".
const syntaxSignatureLines = 100

var (
	syntaxFiles   []*syntaxFile
	syntaxDefault *syntaxFile
	syntaxEnabled bool
)

// SyntaxInit reads the headers of the embedded syntax definitions and sets
// the style of each syntax group from groupStyles. Without groupStyles,
// there is no highlighting.
func SyntaxInit(groupStyles map[string]int) {
	if groupStyles == nil {
		return
	}
	entries, err := highlight.SyntaxFiles.ReadDir("syntax")
	if err != nil {
		return
	}
	syntaxFiles, syntaxDefault = nil, nil
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		data, err := highlight.SyntaxFiles.ReadFile("syntax/" + entry.Name())
		if err != nil {
			continue
		}
		hdr, err := highlight.MakeHeaderYaml(syntaxHeaderPart(data))
		if err != nil {
			continue
		}
		file := &syntaxFile{header: hdr, data: data}
		if entry.Name() == "default.yaml" {
			syntaxDefault = file
		} else {
			syntaxFiles = append(syntaxFiles, file)
		}
	}
	buildColorTable(groupStyles)
	syntaxEnabled = len(syntaxFiles) > 0
}

// syntaxHeaderPart returns the part of a syntax file before its rules,
// which is all its header needs and much quicker to parse than the whole.
func syntaxHeaderPart(data []byte) []byte {
	if i := bytes.Index(data, []byte("\nrules:")); i >= 0 {
		return data[:i+1]
	}
	return data
}

// definition returns the file's parsed rules, with the rules of the files
// they include, parsing them the first time.
func (sf *syntaxFile) definition() *highlight.Def {
	if sf.def != nil {
		return sf.def
	}
	f, err := highlight.ParseFile(sf.data)
	if err != nil {
		return nil
	}
	def, err := highlight.ParseDef(f, sf.header)
	if err != nil {
		return nil
	}
	if included := syntaxIncludedFiles(def); len(included) > 0 {
		highlight.ResolveIncludes(def, included)
	}
	sf.def = def
	updateColorTable()
	return def
}

// syntaxIncludedFiles parses the files def includes, and those they include
// in turn, so that HTML embedded in PHP still has its JavaScript and CSS.
func syntaxIncludedFiles(def *highlight.Def) []*highlight.File {
	var files []*highlight.File
	seen := map[string]bool{}
	pending := highlight.GetIncludes(def)
	for len(pending) > 0 {
		fileType := pending[0]
		pending = pending[1:]
		if seen[fileType] {
			continue
		}
		seen[fileType] = true
		sf := syntaxByFileType(fileType)
		if sf == nil {
			continue
		}
		f, err := highlight.ParseFile(sf.data)
		if err != nil {
			continue
		}
		files = append(files, f)
		if d, err := highlight.ParseDef(f, sf.header); err == nil {
			pending = append(pending, highlight.GetIncludes(d)...)
		}
	}
	return files
}

func syntaxByFileType(fileType string) *syntaxFile {
	for _, sf := range syntaxFiles {
		if sf.header.FileType == fileType {
			return sf
		}
	}
	return nil
}

// syntaxDetect returns a highlighter for a file, chosen as micro chooses
// one: by the file's name, or if no name matches, by its first line. If
// several match, the first whose signature matches one of lines wins, and
// otherwise the first of them. If none matches, the default syntax is used.
// lines holds the file's first lines, as many as there are up to
// syntaxSignatureLines.
func syntaxDetect(filename string, lines [][]byte) *highlight.Highlighter {
	if !syntaxEnabled {
		return nil
	}
	var matches []*syntaxFile
	if filename != "" {
		for _, sf := range syntaxFiles {
			if sf.header.MatchFileName(filename) {
				matches = append(matches, sf)
			}
		}
	}
	if len(matches) == 0 && len(lines) > 0 {
		for _, sf := range syntaxFiles {
			if sf.header.MatchFileHeader(lines[0]) {
				matches = append(matches, sf)
			}
		}
	}
	chosen := syntaxDefault
	if len(matches) > 0 {
		chosen = syntaxBySignature(matches, lines)
	}
	if chosen == nil {
		return nil
	}
	def := chosen.definition()
	if def == nil {
		return nil
	}
	return highlight.NewHighlighter(def)
}

func syntaxBySignature(matches []*syntaxFile, lines [][]byte) *syntaxFile {
	if len(matches) > 1 {
		for _, sf := range matches {
			if !sf.header.HasFileSignature() {
				continue
			}
			for _, line := range lines {
				if sf.header.MatchFileSignature(line) {
					return sf
				}
			}
		}
	}
	return matches[0]
}

// syntaxDetectFilename returns a highlighter for a file of the given name
// whose contents are not known.
func syntaxDetectFilename(filename string) *highlight.Highlighter {
	return syntaxDetect(filename, nil)
}

// setupSyntaxHighlighting chooses how to highlight a frame's file, from its
// name and first lines, and highlights it.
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

	buf := newLudwigBuffer(frame)
	lines := make([][]byte, min(buf.LinesNum(), syntaxSignatureLines))
	for i := range lines {
		lines[i] = buf.LineBytes(i)
	}
	if h := syntaxDetect(inputFile.Filename, lines); h != nil {
		frame.Highlighter = h
		syntaxHighlightFrame(frame, h)
		return
	}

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
