package ludwig

import (
	"path/filepath"
	"slices"
	"strings"
	"time"

	textmate "github.com/eugenioenko/textmate-go"
	"github.com/eugenioenko/textmate-go/grammars"
	"github.com/eugenioenko/textmate-go/oniguruma"

	"ludwig-go/internal/grammar"
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/text"
)

// textMateLimits keep one line from holding up the editor. A line over a
// limit is drawn plain from where tokenizing stopped.
var textMateLimits = textmate.TokenizeOptions{
	MaxLineRunes: 5000,
	TimeLimit:    20 * time.Millisecond,
}

// textMateTodoScope is the scope of textMateTodoGrammar, which marks TODO,
// XXX and FIXME in the comments of real grammars, as micro's syntax files
// do with their "todo" rules. Converted grammars keep those rules.
const textMateTodoScope = "text.todo.ludwig"

const textMateTodoGrammar = `{
	"scopeName": "` + textMateTodoScope + `",
	"injectionSelector": "L:comment",
	"patterns": [{"match": "\\b(?:TODO|XXX|FIXME)\\b:?", "name": "comment.todo.ludwig"}]
}`

var textMateRegistry *textmate.Registry

// loadTextMateGrammar loads a grammar converted from a syntax file or
// vendored, or else one of textmate-go's.
func loadTextMateGrammar(scope string) (*textmate.RawGrammar, error) {
	if scope == textMateTodoScope {
		return textmate.ParseRawGrammar([]byte(textMateTodoGrammar))
	}
	if data, err := grammar.Load(scope); err == nil {
		return textmate.ParseRawGrammar(data)
	}
	return grammars.Load(scope)
}

// hasTextMateGrammar reports whether loadTextMateGrammar has the grammar
// scope. Given it, the registry loads a grammar that another includes only
// when tokenizing first reaches the include. That spares loading every
// language Markdown can embed, and is the only way a grammar included from
// a capture's patterns is loaded at all.
func hasTextMateGrammar(scope string) bool {
	return scope == textMateTodoScope || grammar.Has(scope) || grammars.Has(scope)
}

// textMateInjections returns the grammars injected into the grammar scope:
// textMateTodoGrammar, unless scope's grammar is converted.
func textMateInjections(scope string) []string {
	for _, def := range allLanguageDefs() {
		if def.converted && def.grammar == scope {
			return nil
		}
	}
	if syntaxDefault != nil && syntaxDefault.grammar == scope {
		return nil
	}
	return []string{textMateTodoScope}
}

func textMateGrammar(scope string) *textmate.Grammar {
	if textMateRegistry == nil {
		textMateRegistry = textmate.NewRegistry(textmate.RegistryOptions{
			LoadGrammar:   loadTextMateGrammar,
			GetInjections: textMateInjections,
			HasGrammar:    hasTextMateGrammar,
		})
	}
	g, err := textMateRegistry.LoadGrammar(scope)
	if err != nil {
		return nil
	}
	return g
}

// textMateEngine colours the lines of a frame with a TextMate grammar. Each
// line keeps the grammar's *textmate.StateStack at its end, which only the
// engine reads, and its coloured runs.
type textMateEngine struct {
	fileType string
	grammar  *textmate.Grammar
}

// newTextMateEngine returns an engine for the language def, or nil if def
// has no grammar or its grammar cannot be loaded.
func newTextMateEngine(def *languageDef) *textMateEngine {
	if def.grammar == "" {
		return nil
	}
	g := textMateGrammar(def.grammar)
	if g == nil {
		return nil
	}
	// The first line compiles the grammar's root rules, which takes longer
	// than the per-line time limit allows.
	g.TokenizeLine("", nil)
	return &textMateEngine{fileType: def.fileType, grammar: g}
}

// textMateDetect returns the language whose grammar textmate-go's grammars
// package gives filename, or else the first whose grammar's firstLineMatch
// matches the first of lines, or nil if there is none.
func textMateDetect(filename string, lines [][]byte) *languageDef {
	if filename != "" {
		if def := languageForScope(grammars.ScopeForFilename(filepath.Base(filename))); def != nil {
			return def
		}
	}
	if len(lines) == 0 {
		return nil
	}
	first := oniguruma.NewString(string(lines[0]))
	for _, def := range allLanguageDefs() {
		if def.firstLine == "" {
			continue
		}
		if oniguruma.NewScanner([]string{def.firstLine}).FindNextMatch(first, 0, oniguruma.FindOptionNone) != nil {
			return def
		}
	}
	return nil
}

// languageForScope returns the language highlighted by the grammar scope.
// Where several are, such as Python and Sage, it prefers the one that the
// grammar's ID or one of its aliases names, and failing that, the first.
func languageForScope(scope string) *languageDef {
	if scope == "" {
		return nil
	}
	info, _ := grammars.InfoForScope(scope)
	names := append([]string{info.ID}, info.Aliases...)
	var first *languageDef
	for _, def := range allLanguageDefs() {
		if def.grammar != scope || def.converted {
			continue
		}
		if slices.ContainsFunc(names, func(name string) bool { return strings.EqualFold(name, def.fileType) }) {
			return def
		}
		if first == nil {
			first = def
		}
	}
	return first
}

func (e *textMateEngine) language() string {
	return e.fileType
}

// highlightLine sets the state and runs of the 0-based line n, starting
// from the state of the line before it, and reports whether the line's
// state is what it was.
func (e *textMateEngine) highlightLine(buf *ludwigBuffer, n int) (unchanged bool) {
	var prev *textmate.StateStack
	if n > 0 {
		prev, _ = buf.state(n - 1).(*textmate.StateStack)
	}
	old, _ := buf.state(n).(*textmate.StateStack)
	r := e.tokenizeLine(buf.lineString(n), prev)

	runs := make([]text.StyleRun, 0, len(r.Tokens))
	for _, token := range r.Tokens {
		if r.Stopped && token.Start >= r.StoppedAt {
			break
		}
		style := themeTokenStyle(token.Scopes)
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

// tokenizeLine tokenizes line within textMateLimits. A grammar compiles a
// rule's patterns when a line first reaches the rule, which for a large
// grammar such as C++'s can take longer than the time limit allows. So a
// line stopped by the time limit is tried once more, with the patterns it
// reached compiled.
func (e *textMateEngine) tokenizeLine(line string, prev *textmate.StateStack) textmate.LineResult {
	r := e.grammar.TokenizeLineWithOptions(line, prev, textMateLimits)
	if r.Stopped && r.StoppedReason == textmate.StopReasonTimeLimit {
		r = e.grammar.TokenizeLineWithOptions(line, prev, textMateLimits)
	}
	return r
}

// syntaxTheme is the theme that styles tokens. syntaxStyleNr gives the
// number that selects one of its styles, for terminal.SetStyle, and
// themeStyles records the style each number it has given selects.
var (
	syntaxTheme   *highlight.Theme
	syntaxStyleNr func(highlight.Style) int
	themeStyles   map[int]highlight.Style
	themePaths    map[themePathKey]*themePath
)

// themePath is a scope path that syntaxTheme has styled, with the number
// of the style that draws it.
type themePath struct {
	path  *highlight.ScopePath
	style int
}

// themePathKey is a scope nested in a path. The path is identified by its
// pointer, as themePaths holds only one themePath for each path.
type themePathKey struct {
	parent *themePath
	scope  string
}

func setSyntaxTheme(theme *highlight.Theme, styleNr func(highlight.Style) int) {
	syntaxTheme = theme
	themeStyles = map[int]highlight.Style{}
	syntaxStyleNr = func(s highlight.Style) int {
		nr := styleNr(s)
		themeStyles[nr] = s
		return nr
	}
	themePaths = map[themePathKey]*themePath{}
	tintedStyles = map[int]int{}
}

// themeTokenStyle returns how syntaxTheme draws a token with scopes,
// outermost first. A theme rule may name scopes a token's scope is nested
// in, so the style depends on the whole path, not only on the scope and the
// style of the path outside it.
func themeTokenStyle(scopes []string) int {
	var p *themePath
	for _, scope := range scopes {
		p = pushThemeScope(p, scope)
	}
	if p == nil {
		return defaultStyle
	}
	return p.style
}

func pushThemeScope(parent *themePath, scope string) *themePath {
	key := themePathKey{parent, scope}
	if p, ok := themePaths[key]; ok {
		return p
	}
	var parentPath *highlight.ScopePath
	if parent != nil {
		parentPath = parent.path
	}
	path := syntaxTheme.Push(parentPath, scope)
	p := &themePath{path: path, style: syntaxStyleNr(path.Style())}
	themePaths[key] = p
	return p
}
