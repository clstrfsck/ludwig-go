package ludwig

import (
	"bytes"
	"strings"
	"sync"

	"ludwig-go/internal/highlight"
	"ludwig-go/internal/text"
	"ludwig-go/syntax"
)

// microEngine highlights with micro's highlighter.
type microEngine struct {
	h *highlight.Highlighter
}

// newMicroEngine returns an engine for the language fileType, or nil if
// its syntax file cannot be parsed.
func newMicroEngine(fileType string) syntaxEngine {
	def := microDefinition(fileType)
	if def == nil {
		return nil
	}
	return &microEngine{h: highlight.NewHighlighter(def)}
}

// microSyntaxFile is one of micro's syntax files. Only its header is read
// to find it; its rules are parsed the first time a file needs them.
type microSyntaxFile struct {
	header *highlight.Header
	data   []byte
	def    *highlight.Def
}

// microSyntaxFiles returns micro's syntax files by file type.
var microSyntaxFiles = sync.OnceValue(func() map[string]*microSyntaxFile {
	files := map[string]*microSyntaxFile{}
	entries, err := syntax.Files.ReadDir(".")
	if err != nil {
		return files
	}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		data, err := syntax.Files.ReadFile(entry.Name())
		if err != nil {
			continue
		}
		hdr, err := highlight.MakeHeaderYaml(syntaxHeaderPart(data))
		if err != nil {
			continue
		}
		files[hdr.FileType] = &microSyntaxFile{header: hdr, data: data}
	}
	return files
})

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

// microDefinition returns the parsed rules of the syntax file for fileType,
// with the rules of the files they include, parsing them the first time,
// or nil if there is no such file or it cannot be parsed.
func microDefinition(fileType string) *highlight.Def {
	sf := microSyntaxFiles()[fileType]
	if sf == nil {
		return nil
	}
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
		sf := microSyntaxFiles()[fileType]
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

func (e *microEngine) language() string {
	return e.h.Def.FileType
}

func (e *microEngine) highlightLine(buf *ludwigBuffer, n int) bool {
	lines := microLines{buf}
	old := lines.State(n)
	e.h.ReHighlightLine(lines, n)
	return lines.State(n) == old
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
