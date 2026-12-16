package ludwig

import (
	"strings"
	"testing"

	textmate "github.com/eugenioenko/textmate-go"
	"github.com/eugenioenko/textmate-go/grammars"
	"github.com/eugenioenko/textmate-go/oniguruma"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

func useTextMate(t *testing.T) {
	t.Helper()
	enabled := textMateEnabled
	textMateEnabled = true
	t.Cleanup(func() { textMateEnabled = enabled })
}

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
	useTextMate(t)
	SyntaxInit(textMateTestStyles)
	t.Cleanup(func() { SyntaxInit(map[string]int{}) })
	h := syntaxDetectFilename("x.go")
	require.IsType(t, &textMateEngine{}, h)
	assert.Equal(t, "go", h.language())

	frame, lines := contentLinesInFrame([]string{
		"package main",
		"",
		"/* block",
		"   comment */",
		"func f(n int) bool {",
		"\tx := n + 0x1F // note",
		"\treturn fmt.Sprintf(\"%d\\n\", x) == `raw` || nil != true",
		"}",
	})
	syntaxHighlightFrame(frame, h)

	want := [][]string{
		{"statement package", "-  ", "type main"},
		{"- "},
		{"comment /* block"},
		{"comment    comment */"},
		{"statement func", "-  ", "identifier f", "- (n ", "type int", "- ) ", "type bool", "-  {"},
		{"- \tx ", "symbol.operator :=", "-  n ", "symbol.operator +", "-  ", "constant 0x1F", "-  ", "comment // note"},
		{"- \t", "statement return", "-  fmt.", "identifier Sprintf", "- (",
			"constant.string \"", "constant.specialChar %d\\n", "constant.string \"",
			"- , x) ", "symbol.operator ==", "-  ", "constant.string `raw`", "-  ", "symbol.operator ||",
			"-  ", "constant nil", "-  ", "symbol.operator !=", "-  ", "constant true"},
		{"- }"},
	}
	for i, line := range lines {
		assert.Equal(t, want[i], textMateSpans(line), "line %d", i+1)
	}
}

// A grammar converted from a syntax file names its tokens with micro's
// groups, which the colour scheme styles directly.
func TestTextMateHighlightsWithAConvertedGrammar(t *testing.T) {
	useTextMate(t)
	SyntaxInit(textMateTestStyles)
	t.Cleanup(func() { SyntaxInit(map[string]int{}) })
	h := syntaxDetectFilename("x.gp")
	require.IsType(t, &textMateEngine{}, h)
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

func TestLanguagesWithoutTextMateUseMicro(t *testing.T) {
	useTextMate(t)
	SyntaxInit(map[string]int{})
	assert.IsType(t, &microEngine{}, syntaxDetectFilename("x.py"))

	textMateEnabled = false
	assert.IsType(t, &microEngine{}, syntaxDetectFilename("x.go"), "without the switch, Go uses micro")
	assert.IsType(t, &microEngine{}, syntaxDetectFilename("x.gp"), "and so do converted grammars")
}

func TestTextMateLineOverTheLimitIsPlain(t *testing.T) {
	useTextMate(t)
	SyntaxInit(textMateTestStyles)
	t.Cleanup(func() { SyntaxInit(map[string]int{}) })

	long := "x := " + strings.Repeat("1", textMateLimits.MaxLineRunes)
	frame, lines := contentLinesInFrame([]string{"/*", long, "*/", "y := 1"})
	syntaxHighlightFrame(frame, syntaxDetectFilename("x.go"))

	assert.Equal(t, []text.StyleRun{{Start: 0, Style: defaultStyle}}, lines[1].HlRuns)
	assert.Equal(t, []string{"comment */"}, textMateSpans(lines[2]), "the comment carries on past the long line")
	assert.Equal(t, []string{"- y ", "symbol.operator :=", "-  ", "constant 1"}, textMateSpans(lines[3]))
}

func TestTextMateKeepsHighlightingUpToDate(t *testing.T) {
	useTextMate(t)
	SyntaxInit(map[string]int{})
	require.IsType(t, &textMateEngine{}, syntaxDetectFilename("x.go"))

	t.Run("edit above the screen", TestEditAboveTheScreenRecoloursLinesOnIt)
	t.Run("inserted lines", TestInsertedLinesAreAllHighlighted)
	t.Run("removing a comment start", TestRemovingACommentStartRecoloursTheLinesAfter)
	t.Run("lines moved out", TestLinesMovedToAFrameWithoutHighlightingLoseTheirColours)
}

// textMateExpectedDiagnostics counts, for each grammar Ludwig uses, the
// patterns whose recursive subroutine calls textmate-go can only follow to
// a fixed depth. No other diagnostic is expected.
var textMateExpectedDiagnostics = map[string]int{
	"source.go": 2,
}

func TestTextMateGrammarsCompile(t *testing.T) {
	for _, scope := range textMateScopes {
		t.Run(scope, func(t *testing.T) {
			raw, err := grammars.Load(scope)
			require.NoError(t, err)
			require.NotNil(t, raw)

			subroutines := 0
			for _, pattern := range grammarPatterns(raw) {
				for _, d := range oniguruma.NewScanner([]string{pattern}).Diagnostics() {
					if d.Kind == oniguruma.DiagnosticUnsupportedSyntax && strings.Contains(d.Message, "subroutine call") {
						subroutines++
						continue
					}
					t.Errorf("%s: %s in %q", d.Kind, d.Message, pattern)
				}
			}
			assert.Equal(t, textMateExpectedDiagnostics[scope], subroutines, "patterns with subroutine calls")
		})
	}
}

// grammarPatterns returns every regular expression in raw.
func grammarPatterns(raw *textmate.RawGrammar) []string {
	var patterns []string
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
		for _, re := range []*string{rule.Match, rule.Begin, rule.End, rule.While} {
			if re != nil {
				patterns = append(patterns, *re)
			}
		}
		for _, captures := range []textmate.RawCaptures{rule.Captures, rule.BeginCaptures, rule.EndCaptures, rule.WhileCaptures} {
			addMap(captures)
		}
		addRules(rule.Patterns)
		addMap(rule.Repository)
	}
	addRules(raw.Patterns)
	addMap(raw.Repository)
	addMap(raw.Injections)
	return patterns
}
