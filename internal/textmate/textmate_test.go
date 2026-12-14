package textmate

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTranslate(t *testing.T) {
	tests := []struct{ in, want string }{
		{`a*+b`, `(?>a*)b`},
		{`(ab)++`, `(?>(ab)+)`},
		{`\s+{0,1}x`, `(?:\s+){0,1}x`},
		{`\s+{1,0}x`, `(?>(?:\s+){0,1})x`},
		{`[[:alpha:]_]`, `[\p{L}\p{M}_]`},
		{`\h+`, `[0-9a-fA-F]+`},
		{`[\h_]`, `[0-9a-fA-F_]`},
		{`\p{upper}`, `[\p{Lu}]`},
		{`(?<q>['"]).*?\k<q>`, `(['"]).*?(?:\1)`},
		{`(?m:.)`, `(?s:.)`},
		{`\x{1F600}`, "\U0001F600"},
		{`[a[^\x00-\x7F]]`, `[a\u0080-` + "\U0010FFFF" + `]`},
	}
	for _, tc := range tests {
		got, err := translate(tc.in)
		require.NoError(t, err, tc.in)
		assert.Equal(t, tc.want, got, tc.in)
	}
}

func TestSubexpressionCallsAreExpanded(t *testing.T) {
	re, err := newRegex(`(?<b>\[(?:[^\[\]]|\g<b>)*\])(x)`).get(true, true)
	require.NoError(t, err)
	m, err := re.FindStringMatch("[a[b[c]]]x")
	require.NoError(t, err)
	require.NotNil(t, m)
	assert.Equal(t, "[a[b[c]]]x", m.String())
	assert.Equal(t, "x", m.GroupByNumber(2).String(), "a copied group must not shift the numbers after it")
}

const testGrammar = `{
  "scopeName": "source.test",
  "patterns": [
    {"include": "#heredoc"},
    {"include": "#quote"},
    {"match": "\\b(let)\\s+(\\w+)", "name": "meta.let.test",
     "captures": {"1": {"name": "keyword.test"}, "2": {"name": "variable.test"}}},
    {"begin": "\\(", "end": "\\)", "name": "meta.paren.test", "patterns": [{"include": "$self"}]}
  ],
  "repository": {
    "heredoc": {"begin": "<<(\\w+)", "end": "^\\1$", "contentName": "string.heredoc.test"},
    "quote": {"begin": "^>", "while": "^>", "name": "markup.quote.test",
              "patterns": [{"match": "\\Gx", "name": "anchored.test"}]}
  }
}`

func tokenizeAll(t *testing.T, text string) [][]string {
	t.Helper()
	reg := NewRegistry(func(scope string) ([]byte, error) {
		if scope == "source.test" {
			return []byte(testGrammar), nil
		}
		return nil, nil
	})
	g, err := reg.Grammar("source.test")
	require.NoError(t, err)
	var out [][]string
	var state *State
	for _, line := range strings.Split(text, "\n") {
		var tokens []Token
		tokens, state = g.TokenizeLine([]rune(line), state)
		var row []string
		for _, tok := range tokens {
			row = append(row, line[tok.Start:tok.End]+"="+strings.Join(tok.Scopes[1:], ","))
		}
		out = append(out, row)
	}
	return out
}

func TestTokenizeLine(t *testing.T) {
	got := tokenizeAll(t, "(let x)\n<<EOT\nlet y\nEOT\n>x\n>a\nb")
	assert.Equal(t, [][]string{
		{"(=meta.paren.test", "let=meta.paren.test,meta.let.test,keyword.test",
			" =meta.paren.test,meta.let.test", "x=meta.paren.test,meta.let.test,variable.test", ")=meta.paren.test"},
		{"<<EOT="},
		{"let y=string.heredoc.test"},
		{"EOT="},
		{">=markup.quote.test", "x=markup.quote.test,anchored.test"},
		{">=markup.quote.test", "a=markup.quote.test"},
		{"b="},
	}, got)
}

func TestStatesCompareByContent(t *testing.T) {
	reg := NewRegistry(func(string) ([]byte, error) { return []byte(testGrammar), nil })
	g, err := reg.Grammar("source.test")
	require.NoError(t, err)
	_, a := g.TokenizeLine([]rune("<<EOT"), nil)
	_, b := g.TokenizeLine([]rune("<<EOT"), nil)
	_, c := g.TokenizeLine([]rune("<<END"), nil)
	assert.True(t, a.Equal(b), "the same text gives equal states")
	assert.False(t, a.Equal(c), "a different heredoc end is a different state")
}
