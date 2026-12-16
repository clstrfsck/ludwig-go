package ludwig

import (
	"os"
	"strings"
	"time"

	textmate "github.com/eugenioenko/textmate-go"
	"github.com/eugenioenko/textmate-go/grammars"

	"ludwig-go/internal/grammar"
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/text"
)

// textMateEnvVar, when set to anything, makes the languages in
// textMateScopes, and those with converted grammars, highlight with
// TextMate grammars instead of micro's syntax files.
const textMateEnvVar = "LUD_TEXTMATE"

var textMateEnabled = os.Getenv(textMateEnvVar) != ""

// textMateScopes maps a language, as -L names it, to the scope of the
// TextMate grammar that highlights it.
var textMateScopes = map[string]string{
	"go": "source.go",
}

// textMateLimits keep one line from holding up the editor. A line over a
// limit is drawn plain from where tokenizing stopped.
var textMateLimits = textmate.TokenizeOptions{
	MaxLineRunes: 5000,
	TimeLimit:    20 * time.Millisecond,
}

// textMateGroups maps a scope prefix to the micro group whose style the
// colour schemes give it. A scope takes the group of its longest prefix in
// the table, counted in dot-separated segments.
var textMateGroups = map[string]string{
	"comment":                     "comment",
	"string":                      "constant.string",
	"constant.character.escape":   "constant.specialChar",
	"constant.other.placeholder":  "constant.specialChar",
	"constant.numeric":            "constant.number",
	"keyword.other.unit":          "constant.number",
	"constant.language":           "constant.bool",
	"keyword":                     "statement",
	"keyword.control":             "statement",
	"keyword.operator":            "symbol.operator",
	"storage.type":                "type",
	"entity.name.type":            "type",
	"support.type":                "type",
	"storage.modifier":            "type.keyword",
	"entity.name.function":        "identifier",
	"support.function":            "identifier",
	"entity.name.tag":             "symbol.tag",
	"entity.other.attribute-name": "identifier.var",
	"meta.preprocessor":           "preproc",
	"keyword.control.directive":   "preproc",
	"markup.heading":              "special",
	"markup.bold":                 "special",
	"markup.italic":               "special",
	"invalid":                     "error",
}

var textMateRegistry *textmate.Registry

// loadTextMateGrammar loads a grammar converted from a syntax file, or else
// one of textmate-go's.
func loadTextMateGrammar(scope string) (*textmate.RawGrammar, error) {
	if data, err := grammar.Converted(scope); err == nil {
		return textmate.ParseRawGrammar(data)
	}
	return grammars.Load(scope)
}

func textMateGrammar(scope string) *textmate.Grammar {
	if textMateRegistry == nil {
		textMateRegistry = textmate.NewRegistry(textmate.RegistryOptions{LoadGrammar: loadTextMateGrammar})
	}
	g, err := textMateRegistry.LoadGrammar(scope)
	if err != nil {
		return nil
	}
	return g
}

// textMateEngine highlights with a TextMate grammar. Each line keeps the
// grammar's *textmate.StateStack at its end.
type textMateEngine struct {
	fileType string
	grammar  *textmate.Grammar
	// converted is the scope of the grammar if it was converted from a
	// syntax file, whose other scopes are micro's groups, or else empty.
	converted string
	// scopeStyles caches the style of each scope name, or -1 for a scope
	// the table does not know.
	scopeStyles map[string]int
}

// newTextMateEngine returns an engine for the language fileType, or nil if
// TextMate highlighting is off or has no grammar for it. converted is the
// scope of the grammar converted from its syntax file, if any, which is
// used if textMateScopes has none.
func newTextMateEngine(fileType, converted string) syntaxEngine {
	if !textMateEnabled {
		return nil
	}
	scope, ok := textMateScopes[fileType]
	if ok {
		converted = ""
	} else if scope = converted; scope == "" {
		return nil
	}
	g := textMateGrammar(scope)
	if g == nil {
		return nil
	}
	// The first line compiles the grammar's root rules, which takes longer
	// than the per-line time limit allows.
	g.TokenizeLine("", nil)
	return &textMateEngine{fileType: fileType, grammar: g, converted: converted, scopeStyles: map[string]int{}}
}

func (e *textMateEngine) language() string {
	return e.fileType
}

func (e *textMateEngine) highlightLine(buf *ludwigBuffer, n int) bool {
	var prev *textmate.StateStack
	if n > 0 {
		prev, _ = buf.state(n - 1).(*textmate.StateStack)
	}
	old, _ := buf.state(n).(*textmate.StateStack)
	r := e.grammar.TokenizeLineWithOptions(buf.lineString(n), prev, textMateLimits)

	runs := make([]text.StyleRun, 0, len(r.Tokens))
	for _, token := range r.Tokens {
		if r.Stopped && token.Start >= r.StoppedAt {
			break
		}
		style := e.tokenStyle(token.Scopes)
		if len(runs) == 0 || runs[len(runs)-1].Style != style {
			runs = append(runs, text.StyleRun{Start: token.Start, Style: style})
		}
	}
	if r.Stopped {
		runs = append(runs, text.StyleRun{Start: r.StoppedAt, Style: defaultStyle})
	}
	buf.setRuns(n, runs)

	if r.RuleStack == nil {
		buf.setState(n, nil)
	} else {
		buf.setState(n, r.RuleStack)
	}
	return r.RuleStack.Equal(old)
}

// tokenStyle returns the style of the innermost of scopes that the table
// knows, or defaultStyle if it knows none of them.
func (e *textMateEngine) tokenStyle(scopes []string) int {
	for i := len(scopes) - 1; i >= 0; i-- {
		if style := e.scopeStyle(scopes[i]); style >= 0 {
			return style
		}
	}
	return defaultStyle
}

func (e *textMateEngine) scopeStyle(scope string) int {
	if style, ok := e.scopeStyles[scope]; ok {
		return style
	}
	style := -1
	if group, ok := e.scopeGroup(scope); ok {
		style = defaultStyle
		if s, ok := highlight.GroupStyle(syntaxGroupStyles, group); ok && s != 0 {
			style = s
		}
	}
	e.scopeStyles[scope] = style
	return style
}

// scopeGroup returns the micro group for scope. A converted grammar's
// scopes are groups, apart from its own; a real grammar's are mapped to a
// group by their longest prefix in textMateGroups.
func (e *textMateEngine) scopeGroup(scope string) (string, bool) {
	if e.converted != "" {
		return scope, scope != e.converted
	}
	for prefix := scope; ; {
		if group, ok := textMateGroups[prefix]; ok {
			return group, true
		}
		i := strings.LastIndexByte(prefix, '.')
		if i < 0 {
			return "", false
		}
		prefix = prefix[:i]
	}
}
