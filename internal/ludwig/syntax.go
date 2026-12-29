// This module handles syntax highlighting.

package ludwig

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"sync"

	"ludwig-go/internal/files"
	"ludwig-go/internal/grammar"
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// defaultStyle is the terminal style of text the theme gives no style.
var defaultStyle int

// lineNumberStyle is the terminal style of the numbers in the gutter, or 0
// without a theme, when they are drawn dim.
var lineNumberStyle int

// syntaxMaxChars is the most characters a frame may hold and still be
// highlighted without its language given by -L. Lines are highlighted in
// order from the top, at little more than a megabyte a second, so a jump to
// the end of a larger file would leave the screen frozen for too long.
const syntaxMaxChars = 2_000_000

// languageDef is how to detect a file of one language, and how to
// highlight it.
type languageDef struct {
	fileType                    string
	filename, header, signature *regexp.Regexp
	// grammar is the scope of the TextMate grammar that highlights the
	// language, or empty if it has none.
	grammar string
	// converted reports whether grammar was converted from the language's
	// syntax file.
	converted bool
	// firstLine is the grammar's firstLineMatch, in Oniguruma's syntax.
	firstLine string
}

var (
	languageDefs  []*languageDef
	syntaxDefault *languageDef
	syntaxEnabled bool
)

// allLanguageDefs returns the languages of the syntax files, followed by
// those only real TextMate grammars highlight.
func allLanguageDefs() []*languageDef {
	languages, _ := readLanguageDefs()
	return languages
}

// initSyntax reads the table of languages and has tokens styled by theme,
// each style drawn with the number styleNr gives it for terminal.SetStyle.
func initSyntax(theme *highlight.Theme, styleNr func(highlight.Style) int) {
	setSyntaxTheme(theme, styleNr)
	defaultStyle = syntaxStyleNr(theme.DefaultStyle())
	lineNumberStyle = styleNr(theme.LineNumberStyle())
	readSyntaxLanguages()
}

// loadTheme has the theme the user chose colour the screen, which it clears,
// and the text to be highlighted. A terminal with too few colours is left as
// it is, without highlighting. An error may only mean that the default theme
// is used instead.
func loadTheme() error {
	colors, err := terminal.InitColors(FileData.Theme)
	if colors != nil {
		initSyntax(colors.Theme, colors.StyleNr)
	}
	return err
}

// HighlightNewFrames loads the theme and turns option H on for new frames,
// unless the terminal has too few colours. Its error is that of loadTheme.
func HighlightNewFrames() error {
	err := loadTheme()
	Defaults.Options.Put(text.OptHighlight, syntaxEnabled)
	return err
}

func readSyntaxLanguages() {
	languageDefs, syntaxDefault = readLanguageDefs()
	syntaxEnabled = len(languageDefs) > 0
}

// readLanguageDefs returns the languages of the table cmd/ludwiggrambld
// builds: those of the syntax files, followed by those only real grammars
// highlight. The default one, for a file of no known language, is returned
// apart.
var readLanguageDefs = sync.OnceValues(func() (languages []*languageDef, unknown *languageDef) {
	table, err := grammar.Languages()
	if err != nil {
		return nil, nil
	}
	for _, lang := range slices.Concat(table.Languages, table.TextMateOnly) {
		if def := newLanguageDef(lang); def != nil {
			languages = append(languages, def)
		}
	}
	return languages, newLanguageDef(table.Default)
})

// newLanguageDef returns the definition of lang, or nil if one of its
// regular expressions does not compile.
func newLanguageDef(lang grammar.Language) *languageDef {
	def := &languageDef{fileType: lang.FileType, grammar: lang.Grammar, converted: lang.Converted, firstLine: lang.FirstLine}
	for _, field := range []struct {
		re  **regexp.Regexp
		src string
	}{{&def.filename, lang.Filename}, {&def.header, lang.Header}, {&def.signature, lang.Signature}} {
		if field.src == "" {
			continue
		}
		re, err := regexp.Compile(field.src)
		if err != nil {
			return nil
		}
		*field.re = re
	}
	if def.signature == nil {
		def.signature = syntaxExtraSignatures[def.fileType]
	}
	return def
}

func (d *languageDef) matchFileName(filename string) bool {
	return d.filename != nil && d.filename.MatchString(filename)
}

func (d *languageDef) matchFileHeader(firstLine []byte) bool {
	return d.header != nil && d.header.Match(firstLine)
}

func (d *languageDef) matchSignature(line []byte) bool {
	return d.signature != nil && d.signature.Match(line)
}

// SyntaxLanguages returns the names of the languages that can be
// highlighted, as -L takes them, in alphabetical order.
func SyntaxLanguages() []string {
	languages := allLanguageDefs()
	names := make([]string, len(languages))
	for i, def := range languages {
		names[i] = def.fileType
	}
	slices.SortFunc(names, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	return names
}

// syntaxLanguage returns the name of the language name stands for, ignoring
// case, or false if there is no such language. It reads the table itself,
// as -L is checked before initSyntax runs.
func syntaxLanguage(name string) (string, bool) {
	for _, def := range allLanguageDefs() {
		if strings.EqualFold(def.fileType, name) {
			return def.fileType, true
		}
	}
	return "", false
}

func syntaxByFileType(fileType string) *languageDef {
	for _, def := range allLanguageDefs() {
		if def.fileType == fileType {
			return def
		}
	}
	return nil
}

// languageFile returns the file whose language is the frame's: its input file,
// or for a new file, its output file, or nil if it has neither.
func (frame *Frame) languageFile() *files.File {
	if file := frame.inputFileObj(); file != nil {
		return file
	}
	return frame.outputFileObj()
}

// language returns the name of the language of the frame's file, or an empty
// string if it has no file. The language is the one -L gave, or else is
// detected from the file's name and the frame's first lines. It is found
// whether or not the frame is highlighted.
func (frame *Frame) language() string {
	file := frame.languageFile()
	if file == nil {
		return ""
	}
	if file.Language != "" {
		return file.Language
	}
	if frame.Highlighter != nil && frame.highlightedFile == file {
		return frame.Highlighter.fileType
	}
	if def := detectLanguage(file.Filename, firstLines(frame)); def != nil {
		return def.fileType
	}
	return ""
}

// firstLines returns the lines of frame that its language is detected from.
func firstLines(frame *Frame) [][]byte {
	buf := newLudwigBuffer(frame)
	lines := make([][]byte, min(buf.LinesNum(), syntaxSignatureLines))
	for i := range lines {
		lines[i] = buf.LineBytes(i)
	}
	return lines
}

// syntaxForFile returns a highlighter for the language -L gave for file, or
// else for one detected from its name and first lines.
func syntaxForFile(file *files.File, lines [][]byte) *textMateEngine {
	if file.Language != "" {
		if def := syntaxByFileType(file.Language); def != nil {
			return newTextMateEngine(def)
		}
	}
	return syntaxDetect(file.Filename, lines)
}

// setupSyntaxHighlighting chooses the language of a file newly read into a
// frame. The file is the frame's input file, or for a new file, its output
// file. Its language is the one -L gave, or else is detected from its name
// and first lines. A new file keeps its language when its output file
// changes, as the text is the same. Lines are highlighted only as they are
// drawn. A frame without option H is not highlighted. Nor is one holding more
// than syntaxMaxChars, unless -L gave its language, and the command loop says so.
func setupSyntaxHighlighting(frame *Frame) {
	if !syntaxEnabled || !frame.Options.Has(text.OptHighlight) {
		return
	}

	file := frame.languageFile()
	if file == nil {
		clearFrameHighlighting(frame)
		return
	}
	if frame.Highlighter != nil && (file == frame.highlightedFile || frame.inputFileObj() == nil) {
		return
	}
	if file.Language == "" && holdsMoreChars(frame, syntaxMaxChars) {
		clearFrameHighlighting(frame)
		frame.tooLargeToHighlight = true
		return
	}

	if h := syntaxForFile(file, firstLines(frame)); h != nil {
		frame.Highlighter = h
		frame.highlightedFile = file
		frame.highlighted = highlightProgress{}
		return
	}

	clearFrameHighlighting(frame)
}

// applyHighlightOption highlights frame, or stops, as its option H now says,
// and redraws the screen. The option is turned off again if the frame cannot be
// highlighted, which the error explains.
func applyHighlightOption(frame *Frame) error {
	if terminal.LudwigMode != terminal.LudwigScreen {
		return nil
	}
	if !frame.Options.Has(text.OptHighlight) {
		clearFrameHighlighting(frame)
		Screen.redraw()
		return nil
	}

	// Started with -H, the editor has not needed a theme until now.
	var themeErr error
	if !syntaxEnabled {
		themeErr = loadTheme()
		if !syntaxEnabled {
			frame.Options.Clear(text.OptHighlight)
			Defaults.Options.Clear(text.OptHighlight)
			Screen.redraw()
			return cmp.Or(themeErr, error(MsgTooFewColors))
		}
	}
	setupSyntaxHighlighting(frame)
	Screen.redraw()
	ShowMessage(themeErr)
	if frame.tooLargeToHighlight {
		frame.tooLargeToHighlight = false
		frame.Options.Clear(text.OptHighlight)
		return MsgTooLargeToHighlight
	}
	return nil
}

func holdsMoreChars(frame *Frame, limit int) bool {
	chars := 0
	for line := range frame.Lines() {
		chars += line.Used
		if chars > limit {
			return true
		}
	}
	return false
}

// clearFrameHighlighting removes any per-line syntax highlighting state from
// all lines in the given frame. This is used when detaching a highlighter to
// ensure stale highlighting does not remain visible. A frame without one is
// left alone, as a listing of a directory has colours of its own.
func clearFrameHighlighting(frame *Frame) {
	if frame == nil || frame.Highlighter == nil {
		return
	}
	for line := range frame.Lines() {
		line.SetHlRuns(nil)
		line.SetHlState(nil)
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

// newLudwigBuffer creates a LudwigBuffer for frame, of every line but the
// end-of-page line.
func newLudwigBuffer(frame *Frame) *ludwigBuffer {
	total := 0
	if eop := frame.LastLine(); eop != nil {
		total = eop.Number() - 1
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
	if line == nil || line.Used == 0 {
		return ""
	}
	return line.Str.Slice(1, line.Used)
}

func (b *ludwigBuffer) LinesNum() int { return b.numLines }

func (b *ludwigBuffer) state(n int) any {
	if line := b.lineAt(n); line != nil {
		return line.HlState()
	}
	return nil
}

func (b *ludwigBuffer) setState(n int, s any) {
	if line := b.lineAt(n); line != nil {
		line.SetHlState(s)
	}
}

func (b *ludwigBuffer) setRuns(n int, runs []text.StyleRun) {
	if line := b.lineAt(n); line != nil {
		line.SetHlRuns(runs)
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
	// A removal reaching past known can leave these past it, where no line
	// has been highlighted or drawn yet.
	if p.dirtyFrom > p.known {
		p.dirtyFrom, p.dirtyThrough = 0, 0
	}
	if p.redrawFrom > p.known {
		p.redrawFrom = 0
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
			line.SetHlRuns(nil)
			line.SetHlState(nil)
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
// a time. An interrupt stops it and turns the frame's option H off,
// since the redraw that follows an interrupt would otherwise start again.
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
		if terminal.Interrupted() {
			clearFrameHighlighting(frame)
			frame.Options.Clear(text.OptHighlight)
			return
		}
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
	runs := line.HlRuns()

	currentStyle := defaultStyle
	terminal.SetStyle(currentStyle)
	defer terminal.SetStyle(0)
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
			currentStyle = run.Style
			terminal.SetStyle(currentStyle)
		}
	}

	// Render the remaining tail
	if col < end {
		terminal.DisplayStr(line.Str.Slice(col+1, end-col), false)
	}
}
