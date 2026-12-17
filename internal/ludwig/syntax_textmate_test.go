package ludwig

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	textmate "github.com/eugenioenko/textmate-go"
	"github.com/eugenioenko/textmate-go/grammars"
	"github.com/eugenioenko/textmate-go/oniguruma"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/grammar"
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/text"
)

// textMateTestStyles gives each group the table maps to a style of its own,
// named by the group for the spans textMateSpans describes.
var textMateTestStyles = map[string]int{
	"comment":              1,
	"constant.string":      2,
	"constant.specialChar": 3,
	"constant":             4,
	"statement":            5,
	"symbol.operator":      6,
	"type":                 7,
	"identifier":           8,
	"symbol":               9,
	"symbol.brackets":      10,
	"todo":                 11,
	"special":              12,
	"underlined":           13,
}

// textMateSpans describes the runs of line as its text, split where the
// style changes, each part preceded by its group, or "-" for the default.
func textMateSpans(line *text.Line) []string {
	names := map[int]string{0: "-"}
	for group, style := range textMateTestStyles {
		names[style] = group
	}
	src := []rune(line.Str.Slice(1, line.Used))
	var spans []string
	for i, run := range line.HlRuns {
		end := len(src)
		if i+1 < len(line.HlRuns) {
			end = line.HlRuns[i+1].Start
		}
		spans = append(spans, names[run.Style]+" "+string(src[run.Start:end]))
	}
	return spans
}

func TestTextMateHighlightsGo(t *testing.T) {
	SyntaxInit(textMateTestStyles)
	t.Cleanup(func() { SyntaxInit(map[string]int{}) })
	h := syntaxDetectFilename("x.go")
	require.NotNil(t, h)
	assert.Equal(t, "go", h.language())

	frame, lines := contentLinesInFrame([]string{
		"package main",
		"",
		"/* block",
		"   comment */",
		"func f(n int) bool {",
		"\tx := n + 0x1F // TODO: note",
		"\treturn fmt.Sprintf(\"%d\\n\", x) == `raw` || nil != true",
		"}",
	})
	syntaxHighlightFrame(frame, h)

	want := [][]string{
		{"statement package", "-  ", "type main"},
		{"- "},
		{"comment /* block"},
		{"comment    comment */"},
		{"statement func", "-  ", "identifier f", "symbol.brackets (", "- n ", "type int", "symbol.brackets )",
			"-  ", "type bool", "-  ", "symbol.brackets {"},
		{"- \tx ", "symbol.operator :=", "-  n ", "symbol.operator +", "-  ", "constant 0x1F", "-  ",
			"comment // ", "todo TODO:", "comment  note"},
		{"- \t", "statement return", "-  fmt", "symbol .", "identifier Sprintf", "symbol.brackets (",
			"constant.string \"", "constant.specialChar %d\\n", "constant.string \"",
			"symbol ,", "-  x", "symbol.brackets )", "-  ", "symbol.operator ==", "-  ", "constant.string `raw`",
			"-  ", "symbol.operator ||", "-  ", "constant nil", "-  ", "symbol.operator !=", "-  ", "constant true"},
		{"symbol.brackets }"},
	}
	for i, line := range lines {
		assert.Equal(t, want[i], textMateSpans(line), "line %d", i+1)
	}
}

// A grammar converted from a syntax file names its tokens with micro's
// groups, which the colour scheme styles directly.
func TestTextMateHighlightsWithAConvertedGrammar(t *testing.T) {
	SyntaxInit(textMateTestStyles)
	t.Cleanup(func() { SyntaxInit(map[string]int{}) })
	h := syntaxDetectFilename("x.gp")
	require.NotNil(t, h)
	assert.Equal(t, "gnuplot", h.language())

	frame, lines := contentLinesInFrame([]string{
		"set xrange [0:10] # note",
		"plot sin(x) * 2",
	})
	syntaxHighlightFrame(frame, h)

	assert.Equal(t, []string{"statement set", "-  xrange [", "constant 0", "symbol.operator :", "constant 10",
		"- ] ", "comment # note"}, textMateSpans(lines[0]))
	assert.Equal(t, []string{"statement plot", "-  sin(x) ", "symbol.operator *", "-  ", "constant 2"},
		textMateSpans(lines[1]))
}

func TestTextMateLineOverTheLimitIsPlain(t *testing.T) {
	SyntaxInit(textMateTestStyles)
	t.Cleanup(func() { SyntaxInit(map[string]int{}) })

	long := "x := " + strings.Repeat("1", textMateLimits.MaxLineRunes)
	frame, lines := contentLinesInFrame([]string{"/*", long, "*/", "y := 1"})
	syntaxHighlightFrame(frame, syntaxDetectFilename("x.go"))

	assert.Equal(t, []text.StyleRun{{Start: 0, Style: defaultStyle}}, lines[1].HlRuns)
	assert.Equal(t, []string{"comment */"}, textMateSpans(lines[2]), "the comment carries on past the long line")
	assert.Equal(t, []string{"- y ", "symbol.operator :=", "-  ", "constant 1"}, textMateSpans(lines[3]))
}

// textMateExpectedDiagnostics counts, for each grammar that reports any,
// the patterns textmate-go cannot compile exactly. Most use recursive
// subroutine calls, which it follows only to a fixed depth. C# also uses
// the absent operator, (?~...), Swift a capture name twice in one pattern,
// and Stata a character-class intersection, [a&&[b]], which regexp2 cannot
// express; those patterns never match.
var textMateExpectedDiagnostics = map[string]int{
	"source.cpp":                53,
	"source.cpp.embedded.macro": 22,
	"source.cs":                 36,
	"source.cuda-cpp":           43,
	"source.stata":              1,
	"source.go":                 2,
	"source.haskell":            3,
	"source.kotlin":             6,
	"source.powershell":         1,
	"source.swift":              4,
	"text.html.markdown":        7,
}

func TestTextMateGrammarsCompile(t *testing.T) {
	table, err := grammar.Languages()
	require.NoError(t, err)
	scopes := grammars.Scopes()
	for _, lang := range slices.Concat(table.Languages, table.TextMateOnly) {
		if !lang.Converted && !grammars.Has(lang.Grammar) {
			scopes = append(scopes, lang.Grammar)
		}
	}
	scopes = append(scopes, "source.cpp.embedded.macro")
	for _, scope := range slices.Compact(slices.Sorted(slices.Values(scopes))) {
		t.Run(scope, func(t *testing.T) {
			raw, err := loadTextMateGrammar(scope)
			require.NoError(t, err)
			require.NotNil(t, raw)

			diagnostics := 0
			for _, pattern := range grammarPatterns(raw) {
				for _, d := range oniguruma.NewScanner([]string{pattern}).Diagnostics() {
					diagnostics++
					t.Logf("%s: %s in %.200q", d.Kind, d.Message, pattern)
				}
			}
			assert.Equal(t, textMateExpectedDiagnostics[scope], diagnostics, "patterns that do not compile exactly")
		})
	}
}

// backReference is how vscode-textmate finds the references in an end or
// while pattern to what its begin pattern captured, which it replaces with
// the captured text before compiling the pattern.
var backReference = regexp.MustCompile(`\\(\d+)`)

// grammarPatterns returns every regular expression in raw.
func grammarPatterns(raw *textmate.RawGrammar) []string {
	var patterns []string
	walkGrammarRules(raw, func(rule *textmate.RawRule) {
		for _, re := range []*string{rule.Match, rule.Begin} {
			if re != nil {
				patterns = append(patterns, *re)
			}
		}
		for _, re := range []*string{rule.End, rule.While} {
			if re != nil {
				patterns = append(patterns, backReference.ReplaceAllString(*re, "x"))
			}
		}
	})
	return patterns
}

// walkGrammarRules calls visit with every rule in raw, captures included.
func walkGrammarRules(raw *textmate.RawGrammar, visit func(rule *textmate.RawRule)) {
	var addRule func(rule *textmate.RawRule)
	addRules := func(rules []*textmate.RawRule) {
		for _, rule := range rules {
			addRule(rule)
		}
	}
	addMap := func(rules map[string]*textmate.RawRule) {
		for _, rule := range rules {
			addRule(rule)
		}
	}
	addRule = func(rule *textmate.RawRule) {
		if rule == nil {
			return
		}
		visit(rule)
		for _, captures := range []textmate.RawCaptures{rule.Captures, rule.BeginCaptures, rule.EndCaptures, rule.WhileCaptures} {
			addMap(captures)
		}
		addRules(rule.Patterns)
		addMap(rule.Repository)
	}
	addRules(raw.Patterns)
	addMap(raw.Repository)
	addMap(raw.Injections)
}

func TestEveryLanguageHighlightsWithItsGrammar(t *testing.T) {
	SyntaxInit(map[string]int{})
	require.Greater(t, len(languageDefs), 200)
	require.NotNil(t, syntaxDefault)
	fileTypes := map[string]bool{}
	for _, def := range append([]*languageDef{syntaxDefault}, allLanguageDefs()...) {
		assert.False(t, fileTypes[def.fileType], "%s is defined twice", def.fileType)
		fileTypes[def.fileType] = true
		h := newTextMateEngine(def)
		require.NotNil(t, h, "%s has the grammar %q", def.fileType, def.grammar)
		assert.Equal(t, def.fileType, h.language())
	}
}

// micro's rules decide a file's language. Only when none fits do the file
// names textmate-go knows, and then its grammars' first-line patterns,
// have a say, which also finds the languages only TextMate highlights.
func TestTextMateDetectsWhatMicroDoesNot(t *testing.T) {
	SyntaxInit(map[string]int{})
	tests := []struct {
		filename string
		lines    []string
		want     string
	}{
		{"x.cob", nil, "cobol"},
		{"x.typ", nil, "typst"},
		{"x.hs-boot", nil, "haskell"},
		{"story", []string{"Feature: Logging in"}, "gherkin"},
		{"story", []string{"  Fonctionnalité: Connexion"}, "gherkin"},
		{"notes", []string{"Feature flags: see below"}, "unknown"},
		{"notes", []string{"Ideas for the next Feature: none"}, "unknown"},
		{"page", []string{"{% extends 'base.html' %}"}, "jinja2"},
		{"page", []string{"{{ title }}"}, "twig"},
		{"page", []string{"<p>{{ title }}</p>"}, "unknown"},
		{"page", []string{"<html><body>"}, "unknown"},
		{"run", []string{"#!/usr/bin/env crystal"}, "crystal"},
		{"x.h", []string{"int f(void);"}, "c"},
		{"x.go", []string{"Feature: Logging in"}, "go"},
		{"notes.txt", []string{"see https://example.com"}, "unknown"},
		{"", nil, "unknown"},
	}
	for _, tc := range tests {
		assert.Equal(t, tc.want, detectedFileType(tc.filename, tc.lines...), "%q %q", tc.filename, tc.lines)
	}
}

func TestLanguageForAScopeIsTheOneTheGrammarNames(t *testing.T) {
	SyntaxInit(map[string]int{})
	for scope, want := range map[string]string{
		"source.cpp":    "c++",
		"source.cs":     "csharp",
		"source.python": "python",
		"source.shell":  "shell",
		"source.cobol":  "cobol",
	} {
		def := languageForScope(scope)
		require.NotNil(t, def, scope)
		assert.Equal(t, want, def.fileType, scope)
	}
	assert.Nil(t, languageForScope(""))
	assert.Nil(t, languageForScope("source.micro.crontab"), "converted grammars are found by micro's rules")
}

func TestTextMateOnlyLanguagesCanBeChosen(t *testing.T) {
	SyntaxInit(map[string]int{})
	names := SyntaxLanguages()
	assert.Contains(t, names, "cobol")
	assert.Contains(t, names, "c++")
	assert.True(t, slices.IsSortedFunc(names, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	}), "in alphabetical order, whatever the case")
	assert.Len(t, names, len(slices.Compact(slices.Clone(names))), "no name twice")
	name, ok := syntaxLanguage("COBOL")
	assert.True(t, ok)
	assert.Equal(t, "cobol", name)

	frame := openHighlightedWith(t, "-L cobol ", "payroll", []string{"       IDENTIFICATION DIVISION."})
	assert.Equal(t, "cobol", frame.Highlighter.language())
}

// Fixed-form Fortran is a language of its own, which shares free form's
// file names. The columns a file's lines start in decide between them, and
// fixed form wins for a new file whose name both fit.
func TestFixedFormFortranIsToldApartByItsColumns(t *testing.T) {
	SyntaxInit(map[string]int{})
	fixed := []string{"C     SAY HELLO", "      PROGRAM HELLO", "      INTEGER I", "      DO 10 I = 1, 3",
		"        PRINT *, 'Hello'", "   10 CONTINUE", "      END"}
	free := []string{"program shapes", "  implicit none", "  type :: point",
		"    real :: x, y", "  end type point", "  integer :: i", "  print *, 'hi'", "end program shapes"}
	assert.Equal(t, "fortran-fixed-form", detectedFileType("x.f", fixed...))
	assert.Equal(t, "fortran-fixed-form", detectedFileType("X.FOR", fixed...))
	assert.Equal(t, "fortran", detectedFileType("x.f", free...))
	assert.Equal(t, "fortran-fixed-form", detectedFileType("x.f"))
	assert.Equal(t, "fortran", detectedFileType("x.f90", fixed...), "only free form is .f90")
}

// Grammars name brackets in many ways, all of which take the brackets'
// style, while quotes and comment markers keep their string's or comment's.
func TestTextMateScopesOfPunctuation(t *testing.T) {
	for scope, want := range map[string]string{
		"punctuation.definition.begin.bracket.round.go":     "symbol.brackets",
		"punctuation.section.parens.begin.bracket.round.c":  "symbol.brackets",
		"punctuation.section.block.begin.bracket.curly.cpp": "symbol.brackets",
		"meta.brace.square.js":                              "symbol.brackets",
		"punctuation.parenthesis.begin.python":              "symbol.brackets",
		"punctuation.separator.delimiter.comma.c":           "symbol",
		"punctuation.terminator.statement.js":               "symbol",
		"punctuation.other.period.go":                       "symbol",
		"comment.todo.ludwig":                               "todo",
		"markup.deleted.diff":                               "brightred",
		"meta.diff.header.to-file":                          "green",
		"meta.diff.range.unified":                           "brightyellow",
		"meta.diff.header.git":                              "magenta",
		"entity.name.section.toml":                          "special",
		"variable.other.key.toml":                           "identifier",
	} {
		group, ok := scopeGroup(scope)
		assert.True(t, ok, scope)
		assert.Equal(t, want, group, scope)
	}
	for _, scope := range []string{"punctuation.definition.string.begin.go", "punctuation.definition.comment.c", "meta.block.go"} {
		_, ok := scopeGroup(scope)
		assert.False(t, ok, "%s takes the group of a scope around it", scope)
	}
}

func TestGrammarsIncludedFromCapturesAreLoaded(t *testing.T) {
	line := "$ echo $EDITOR"
	r := textMateGrammar("text.shell-session").TokenizeLine(line, nil)
	var scopes []string
	for _, token := range r.Tokens {
		scopes = append(scopes, token.Scopes[len(token.Scopes)-1])
	}
	assert.Contains(t, scopes, "variable.other.normal.shell",
		"the command after the prompt should be tokenized as shell")
}

// Converted grammars keep micro's own todo rules, so only real grammars
// have TODO marked by injection.
func TestTodoIsInjectedOnlyIntoRealGrammars(t *testing.T) {
	SyntaxInit(map[string]int{})
	assert.Equal(t, []string{textMateTodoScope}, textMateInjections("source.go"))
	assert.Equal(t, []string{textMateTodoScope}, textMateInjections("source.nim"))
	assert.Empty(t, textMateInjections("source.micro.crontab"))
	assert.Empty(t, textMateInjections(syntaxDefault.grammar))
}

const textMateSampleDir = "../../grammars/testdata"

// Each real grammar a language uses has a sample of the language, which it
// tokenizes within the limits on a line, colouring some of it.
func TestEveryRealGrammarHighlightsItsSample(t *testing.T) {
	SyntaxInit(map[string]int{})
	scopes := map[string]bool{}
	for _, def := range allLanguageDefs() {
		if !def.converted {
			scopes[def.grammar] = true
		}
	}
	samples, err := filepath.Glob(filepath.Join(textMateSampleDir, "*.sample"))
	require.NoError(t, err)
	for _, sample := range samples {
		scope := strings.TrimSuffix(filepath.Base(sample), ".sample")
		assert.True(t, scopes[scope], "%s: no language uses the grammar %s", sample, scope)
	}
	for _, scope := range slices.Sorted(maps.Keys(scopes)) {
		t.Run(scope, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(textMateSampleDir, scope+".sample"))
			require.NoError(t, err, "every real grammar needs a sample")
			def := languageForScope(scope)
			require.NotNil(t, def)
			e := newTextMateEngine(def)
			require.NotNil(t, e)
			coloured := 0
			var state *textmate.StateStack
			for i, line := range strings.Split(string(data), "\n") {
				r := e.tokenizeLine(line, state)
				assert.False(t, r.Stopped, "line %d is over a limit", i+1)
				state = r.RuleStack
				for _, token := range r.Tokens {
					if e.tokenStyleKnown(token.Scopes) {
						coloured++
					}
				}
			}
			assert.Positive(t, coloured, "no token has a group")
		})
	}
}

func (e *textMateEngine) tokenStyleKnown(scopes []string) bool {
	return slices.ContainsFunc(scopes, func(scope string) bool {
		_, ok := scopeGroup(scope)
		return ok
	})
}

// schemeGaps are the groups text can be drawn in that a scheme gives no
// style, so that the text looks plain; each stands for the groups within
// it too. basic has only eight colours to share out.
var schemeGaps = map[string][]string{
	"basic":        {"identifier", "symbol"},
	"cmc-16":       {"underlined"},
	"cmc-tc":       {"underlined"},
	"geany":        {"underlined"},
	"monokai":      {"symbol"},
	"monokai-dark": {"symbol"},
	"simple":       {"underlined"},
}

// drawnGroups returns each group text can be drawn in, with what draws in
// it: the scope table for a real grammar's tokens, or the converted
// grammars with a scope that the table maps onto it.
func drawnGroups(t *testing.T) map[string][]string {
	t.Helper()
	users := map[string][]string{}
	for _, group := range textMateGroups {
		users[group] = []string{"the scope table"}
	}
	users[textMateBracketGroup] = []string{"the scope table"}
	table, err := grammar.Languages()
	require.NoError(t, err)
	for _, lang := range append([]grammar.Language{table.Default}, table.Languages...) {
		if !lang.Converted {
			continue
		}
		raw, err := loadTextMateGrammar(lang.Grammar)
		require.NoError(t, err, lang.Grammar)
		walkGrammarRules(raw, func(rule *textmate.RawRule) {
			for _, name := range []*string{rule.Name, rule.ContentName} {
				if name == nil {
					continue
				}
				group, ok := scopeGroup(*name)
				if ok && !slices.Contains(users[group], lang.FileType) {
					users[group] = append(users[group], lang.FileType)
				}
			}
		})
	}
	return users
}

func TestEveryDrawnGroupHasAStyle(t *testing.T) {
	users := drawnGroups(t)
	require.Contains(t, users, "comment")
	for _, name := range highlight.SchemeNames() {
		scheme, err := highlight.LoadScheme(name)
		require.NoError(t, err)
		styles := scheme.Styles()
		gaps := map[string]bool{}
		var used []string
		for group, drawers := range users {
			if _, ok := highlight.GroupStyle(styles, group); !ok && group != "default" {
				top, _, _ := strings.Cut(group, ".")
				gaps[top] = true
				used = append(used, group+" in "+strings.Join(drawers, ", "))
			}
		}
		slices.Sort(used)
		assert.ElementsMatch(t, schemeGaps[name], slices.Collect(maps.Keys(gaps)), "%s: plain text for\n%s", name, strings.Join(used, "\n"))
	}
}

// themeTestAttrs gives each style of a theme an attribute value of its own,
// and names it by its foreground and font styles.
type themeTestAttrs struct {
	ids   map[highlight.Style]int
	names map[int]string
}

func newThemeTestAttrs() *themeTestAttrs {
	return &themeTestAttrs{ids: map[highlight.Style]int{}, names: map[int]string{}}
}

func (a *themeTestAttrs) attr(s highlight.Style) int {
	if id, ok := a.ids[s]; ok {
		return id
	}
	id := len(a.ids) + 100
	a.ids[s] = id
	name := fmt.Sprintf("#%02x%02x%02x", s.FG.R, s.FG.G, s.FG.B)
	if s.Bold {
		name += "/b"
	}
	if s.Italic {
		name += "/i"
	}
	a.names[id] = name
	return id
}

func (a *themeTestAttrs) spans(line *text.Line) []string {
	src := []rune(line.Str.Slice(1, line.Used))
	var spans []string
	for i, run := range line.HlRuns {
		end := len(src)
		if i+1 < len(line.HlRuns) {
			end = line.HlRuns[i+1].Start
		}
		spans = append(spans, a.names[run.Style]+" "+string(src[run.Start:end]))
	}
	return spans
}

const themeTestTheme = `{"type": "dark", "tokenColors": [
	{"scope": "string", "settings": {"foreground": "#ff0000"}},
	{"scope": "string constant.other.placeholder", "settings": {"foreground": "#00ff00"}},
	{"scope": "keyword.operator", "settings": {"foreground": "#ffff00"}},
	{"scope": "comment", "settings": {"foreground": "#808080", "fontStyle": "italic"}}
]}`

func initTestTheme(t *testing.T) *themeTestAttrs {
	t.Helper()
	theme, err := highlight.ParseTheme([]byte(themeTestTheme))
	require.NoError(t, err)
	attrs := newThemeTestAttrs()
	SyntaxInitTheme(theme, attrs.attr)
	t.Cleanup(func() { SyntaxInit(map[string]int{}) })
	return attrs
}

func TestTextMateHighlightsGoWithATheme(t *testing.T) {
	attrs := initTestTheme(t)
	h := syntaxDetectFilename("x.go")
	require.NotNil(t, h)

	frame, lines := contentLinesInFrame([]string{"\ts := fmt.Sprintf(\"%d\", x) // TODO: y"})
	syntaxHighlightFrame(frame, h)

	assert.Equal(t, []string{"#bbbbbb \ts ", "#ffff00 :=", "#bbbbbb  fmt.Sprintf(", "#ff0000 \"",
		"#00ff00 %d", "#ff0000 \"", "#bbbbbb , x) ", "#808080/i // TODO: y"}, attrs.spans(lines[0]))
}

// A rule with parent scopes styles a scope only in paths that match them,
// so the style of a scope is cached by the path it is nested in.
func TestThemeStylesAreCachedByPath(t *testing.T) {
	attrs := initTestTheme(t)
	inString := themeTokenStyle([]string{"source.go", "string.quoted.double.go", "constant.other.placeholder.go"})
	alone := themeTokenStyle([]string{"source.go", "constant.other.placeholder.go"})
	assert.Equal(t, "#00ff00", attrs.names[inString])
	assert.Equal(t, "#bbbbbb", attrs.names[alone])
	assert.Equal(t, defaultStyle, themeTokenStyle(nil))

	root := pushThemeScope(nil, "source.go")
	assert.Same(t, root, pushThemeScope(nil, "source.go"))
	assert.Same(t, pushThemeScope(root, "string.quoted.double.go"), pushThemeScope(root, "string.quoted.double.go"))
}

// A converted grammar names its tokens with TextMate scopes, which a theme
// styles as it styles a real grammar's.
func TestThemeStylesConvertedGrammars(t *testing.T) {
	attrs := initTestTheme(t)
	h := syntaxDetectFilename("x.gp")
	require.NotNil(t, h)
	assert.Equal(t, "gnuplot", h.language())

	frame, lines := contentLinesInFrame([]string{"set xrange [0:10] # note"})
	syntaxHighlightFrame(frame, h)

	assert.Equal(t, []string{"#bbbbbb set xrange [0", "#ffff00 :", "#bbbbbb 10] ", "#808080/i # note"},
		attrs.spans(lines[0]))
}
