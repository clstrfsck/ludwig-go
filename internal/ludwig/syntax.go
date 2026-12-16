// This module handles syntax highlighting using ncurses.

package ludwig

import (
	"bytes"
	"slices"
	"strings"

	"ludwig-go/internal/files"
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
		if style, ok := highlight.GroupStyle(syntaxGroupStyles, name); ok {
			syntaxColorLookup[g] = style
		}
	}
}

// syntaxFile is one of the embedded syntax definitions. Only its header is
// read at start-up; its rules are parsed the first time a file needs them.
type syntaxFile struct {
	header *highlight.Header
	data   []byte
	def    *highlight.Def
}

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
	syntaxFiles, syntaxDefault = readSyntaxFiles()
	buildColorTable(groupStyles)
	syntaxEnabled = len(syntaxFiles) > 0
}

// readSyntaxFiles reads the headers of the embedded syntax definitions. The
// default one, for a file of no known language, is returned apart.
func readSyntaxFiles() (languages []*syntaxFile, unknown *syntaxFile) {
	entries, err := highlight.SyntaxFiles.ReadDir("syntax")
	if err != nil {
		return nil, nil
	}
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
		addExtraSignature(hdr)
		file := &syntaxFile{header: hdr, data: data}
		if entry.Name() == "default.yaml" {
			unknown = file
		} else {
			languages = append(languages, file)
		}
	}
	return languages, unknown
}

// SyntaxLanguages returns the names of the languages that can be
// highlighted, as -L takes them, in alphabetical order.
func SyntaxLanguages() []string {
	languages, _ := readSyntaxFiles()
	names := make([]string, len(languages))
	for i, sf := range languages {
		names[i] = sf.header.FileType
	}
	slices.SortFunc(names, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	return names
}

// syntaxLanguage returns the name of the language name stands for, ignoring
// case, or false if there is no such language. It reads the syntax files
// itself, as -L is checked before SyntaxInit runs.
func syntaxLanguage(name string) (string, bool) {
	languages, _ := readSyntaxFiles()
	for _, sf := range languages {
		if strings.EqualFold(sf.header.FileType, name) {
			return sf.header.FileType, true
		}
	}
	return "", false
}

// syntaxHeaderPart returns the part of a syntax file before its rules,
// which is all its header needs and much quicker to parse than the whole.
// If the file's filetype or detect section is not before its rules, it
// returns the whole file.
func syntaxHeaderPart(data []byte) []byte {
	i := bytes.Index(data, []byte("\nrules:"))
	if i < 0 {
		return data
	}
	head := data[:i+1]
	if !bytes.Contains(head, []byte("filetype:")) || !bytes.Contains(head, []byte("detect:")) {
		return data
	}
	return head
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

// syntaxEngine colours the lines of a frame. Each line keeps the engine's
// state at its end, which only the engine reads, and its coloured runs.
type syntaxEngine interface {
	// language is the name of the language highlighted, as -L takes it.
	language() string
	// highlightLine sets the state and runs of the 0-based line n, starting
	// from the state of the line before it, and reports whether the line's
	// state is what it was.
	highlightLine(buf *ludwigBuffer, n int) (unchanged bool)
}

func (sf *syntaxFile) highlighter() syntaxEngine {
	if e := newTextMateEngine(sf.header.FileType); e != nil {
		return e
	}
	def := sf.definition()
	if def == nil {
		return nil
	}
	return newMicroEngine(def)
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

// syntaxForFile returns a highlighter for the language -L gave for file, or
// else for one detected from its name and first lines.
func syntaxForFile(file *files.File, lines [][]byte) syntaxEngine {
	if file.Language != "" {
		if sf := syntaxByFileType(file.Language); sf != nil {
			return sf.highlighter()
		}
	}
	return syntaxDetect(file.Filename, lines)
}

// syntaxDetectFilename returns a highlighter for a file of the given name
// whose contents are not known.
func syntaxDetectFilename(filename string) syntaxEngine {
	return syntaxDetect(filename, nil)
}

// setupSyntaxHighlighting chooses the language of a file newly read into a
// frame. The file is the frame's input file, or for a new file, its output
// file. Its language is the one -L gave, or else is detected from its name
// and first lines. A new file keeps its language when its output file
// changes, as the text is the same. Lines are highlighted only as they are
// drawn.
func setupSyntaxHighlighting(frame *Frame) {
	if !syntaxEnabled {
		return
	}

	file := frame.inputFileObj()
	if file == nil {
		file = frame.outputFileObj()
	}
	if file == nil {
		clearFrameHighlighting(frame)
		return
	}
	if frame.Highlighter != nil && (file == frame.highlightedFile || frame.inputFileObj() == nil) {
		return
	}

	buf := newLudwigBuffer(frame)
	lines := make([][]byte, min(buf.LinesNum(), syntaxSignatureLines))
	for i := range lines {
		lines[i] = buf.LineBytes(i)
	}
	if h := syntaxForFile(file, lines); h != nil {
		frame.Highlighter = h
		frame.highlightedFile = file
		frame.highlighted = highlightProgress{}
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
		line.HlRuns = nil
		line.HlState = nil
	}
	frame.Highlighter = nil
	frame.highlightedFile = nil
	frame.highlighted = highlightProgress{}
}

// ludwigBuffer gives a syntax engine a frame's lines by number, using lazy
// cursor-based navigation to avoid materialising the full line slice.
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
	if s := b.lineString(n); s != "" {
		return []byte(s)
	}
	return nil
}

func (b *ludwigBuffer) lineString(n int) string {
	line := b.lineAt(n)
	if line == nil || line.Str == nil || line.Used == 0 {
		return ""
	}
	return line.Str.Slice(1, line.Used)
}

func (b *ludwigBuffer) LinesNum() int { return b.numLines }

func (b *ludwigBuffer) state(n int) any {
	if line := b.lineAt(n); line != nil {
		return line.HlState
	}
	return nil
}

func (b *ludwigBuffer) setState(n int, s any) {
	if line := b.lineAt(n); line != nil {
		line.HlState = s
	}
}

func (b *ludwigBuffer) setRuns(n int, runs []text.StyleRun) {
	if line := b.lineAt(n); line != nil {
		line.HlRuns = runs
	}
}

// highlightProgress records, by line number from 1, how much of a frame's
// highlighting is known. Lines are highlighted only when they are about to
// be drawn, so a file is not highlighted past what has been shown of it.
type highlightProgress struct {
	// known is the last line whose state and runs have been computed.
	known int
	// dirtyFrom to dirtyThrough must be highlighted again, and after them
	// each line until one's state is what it was. dirtyFrom is 0 if none.
	dirtyFrom, dirtyThrough int
	// redrawFrom is the first line whose colours on screen may be out of
	// date, or 0 if none.
	redrawFrom int
}

// markDirty records that lines from to through need highlighting again.
// Lines past known are left alone, as they are highlighted when drawn.
func (p *highlightProgress) markDirty(from, through int) {
	if from > p.known {
		return
	}
	if p.dirtyFrom == 0 || from < p.dirtyFrom {
		p.dirtyFrom = from
	}
	p.dirtyThrough = max(p.dirtyThrough, min(through, p.known))
	if p.redrawFrom == 0 || from < p.redrawFrom {
		p.redrawFrom = from
	}
}

// inserted moves the line numbers past first on by count, as count lines
// have been inserted there, and marks the new lines dirty. Their states may
// match the ones they should have by chance, so they are all highlighted
// before a line whose state is unchanged can end the highlighting.
func (p *highlightProgress) inserted(first, count int) {
	if first > p.known {
		return
	}
	for _, nr := range []*int{&p.known, &p.dirtyFrom, &p.dirtyThrough, &p.redrawFrom} {
		if *nr >= first {
			*nr += count
		}
	}
	p.markDirty(first, first+count-1)
}

// removed moves the line numbers past last back, as lines first to last
// are being removed, and marks dirty the line that will follow them.
func (p *highlightProgress) removed(first, last int) {
	count := last - first + 1
	renumber := func(nr *int, inside int) {
		switch {
		case *nr > last:
			*nr -= count
		case *nr >= first:
			*nr = inside
		}
	}
	renumber(&p.known, first-1)
	if p.dirtyFrom != 0 {
		renumber(&p.dirtyFrom, first)
		renumber(&p.dirtyThrough, first-1)
	}
	if p.redrawFrom != 0 {
		renumber(&p.redrawFrom, first)
	}
	p.markDirty(first, first)
}

// syntaxMarkLineDirty records that a line has been modified and needs re-highlighting.
// The re-highlighting is deferred and applied by SyntaxApplyDirty before the next screen redraw.
func syntaxMarkLineDirty(frame *Frame, line *text.Line) {
	if frame.Highlighter == nil {
		return
	}
	nr := line.Number()
	frame.highlighted.markDirty(nr, nr)
}

// syntaxLinesInserted records that count lines, starting at firstLine, have
// been inserted into frame. Lines moved in from another frame bring their
// runs with them, which a frame without highlighting must not draw.
func syntaxLinesInserted(frame *Frame, firstLine *text.Line, count int) {
	if frame.Highlighter == nil {
		line := firstLine
		for range count {
			line.HlRuns = nil
			line.HlState = nil
			line = line.Next()
		}
		return
	}
	frame.highlighted.inserted(firstLine.Number(), count)
}

// syntaxLinesRemoved records that firstLine to lastLine are about to be
// removed from frame.
func syntaxLinesRemoved(frame *Frame, firstLine, lastLine *text.Line) {
	if frame.Highlighter == nil {
		return
	}
	frame.highlighted.removed(firstLine.Number(), lastLine.Number())
}

// syntaxRehighlightDirty highlights again the lines marked dirty, and the
// lines after them until one's state is unchanged or the end of the known
// lines is reached.
func syntaxRehighlightDirty(frame *Frame) {
	p := &frame.highlighted
	from, through := p.dirtyFrom, p.dirtyThrough
	p.dirtyFrom, p.dirtyThrough = 0, 0
	if from == 0 {
		return
	}
	buf := newLudwigBuffer(frame)
	last := min(p.known, buf.LinesNum())
	for nr := from; nr <= last; nr++ {
		if frame.Highlighter.highlightLine(buf, nr-1) && nr >= through {
			break
		}
	}
}

// syntaxHighlightThrough makes sure the lines of frame up to line are
// highlighted, ready to be drawn. If any are not, it goes a screenful
// further, so that scrolling a line at a time does not highlight a line at
// a time.
func syntaxHighlightThrough(frame *Frame, line *text.Line) {
	p := &frame.highlighted
	nr := line.Number()
	if frame.Highlighter == nil || nr <= p.known {
		return
	}
	syntaxRehighlightDirty(frame)
	buf := newLudwigBuffer(frame)
	last := min(nr+frame.ScrHeight, buf.LinesNum())
	for n := p.known + 1; n <= last; n++ {
		frame.Highlighter.highlightLine(buf, n-1)
	}
	p.known = max(p.known, last)
}

// syntaxApplyDirty applies any pending re-highlighting for the frame and
// redraws the lines on screen whose colours may have changed. screenExpand
// only draws lines not yet on screen, so we must do this ourselves.
func syntaxApplyDirty(frame *Frame) {
	if frame.Highlighter == nil {
		return
	}
	syntaxRehighlightDirty(frame)
	from := frame.highlighted.redrawFrom
	frame.highlighted.redrawFrom = 0
	if from == 0 || Screen.Frame != frame || Screen.TopLine == nil {
		return
	}
	for line := range text.LinesBetween(Screen.TopLine, Screen.BotLine) {
		if line.Number() >= from {
			Screen.drawLine(line)
		}
	}
}

// syntaxDrawLine renders line content with syntax highlighting.
// offset and strlen are already computed by ScreenDrawLine.
func syntaxDrawLine(line *text.Line, offset, strlen int) {
	runs := line.HlRuns

	currentStyle := defaultStyle
	if currentStyle != 0 {
		terminal.StyleOn(currentStyle)
	}
	defer func() {
		if currentStyle != 0 {
			terminal.StyleOff(currentStyle)
		}
	}()
	if len(runs) == 0 {
		terminal.DisplayStr(line.Str.Slice(offset+1, strlen), true)
		return
	}

	// Walk the line segment by segment, switching colors
	col := offset // current rune column (0-based)
	end := offset + strlen

	for _, run := range runs {
		if run.Start >= end {
			break
		}
		// Render any gap before this position
		if run.Start > col {
			segLen := run.Start - col
			if col+segLen > end {
				segLen = end - col
			}
			terminal.DisplayStr(line.Str.Slice(col+1, segLen), false)
			col += segLen
		}

		if currentStyle != run.Style {
			if currentStyle != 0 {
				terminal.StyleOff(currentStyle)
			}
			currentStyle = run.Style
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
