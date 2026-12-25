package pattern

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

func TestNewTable(t *testing.T) {
	def := Definition{Strng: *text.NewStrFrom("abc"), Length: 3}

	t.Run("AllocatesWhenNil", func(t *testing.T) {
		table := NewTable(nil, def)

		require.NotNil(t, table)
		assert.Equal(t, def, table.Definition)
		assert.Zero(t, table.StatesUsed)
		assert.Empty(t, table.States)
	})

	t.Run("ReusesAndClears", func(t *testing.T) {
		table := NewTable(nil, def)
		table.StatesUsed = 2
		table.States = make([]dfaState, 3)

		other := Definition{Strng: *text.NewStrFrom("xyz"), Length: 3}
		got := NewTable(table, other)

		assert.Same(t, table, got, "an existing table should be reused")
		assert.Zero(t, got.StatesUsed, "state count should be reset")
		assert.Empty(t, got.States, "the old states should go")
		assert.Equal(t, other, got.Definition)
	})
}

// compile parses and converts pat, returning the first error.
func compile(pat string) (*Table, error) {
	tpar := text.TPar{Str: text.NewStrFrom(pat), Len: utf8.RuneCountInString(pat), Dlm: text.TpdSmart}
	definition := Definition{Strng: *text.NewBlankStr(text.MaxStrLen)}
	var nfaTable NFATable
	nfa, err := Parse(noDeref, &tpar, &nfaTable, &definition)
	if err != nil {
		return nil, err
	}
	table := NewTable(nil, definition)
	return table, Convert(&nfaTable, table, nfa, func() bool { return false })
}

func TestConvertSizesTableToPattern(t *testing.T) {
	for _, pat := range []string{"'a'", "'hello'", "*'x'", "('ab'|'cd')*'e'"} {
		table, err := compile(pat)
		require.NoError(t, err, "compiling %q", pat)

		assert.Len(t, table.States, table.StatesUsed+1,
			"%q: States should hold exactly the states used", pat)
		assert.Equal(t, cap(table.States), len(table.States),
			"%q: no spare capacity should be retained", pat)
	}
}

// TestLargePatterns checks patterns that the fixed tables carried over
// from the original could not hold: 200 NFA states, 255 DFA states and a
// closure stack of 50.
func TestLargePatterns(t *testing.T) {
	var alternatives []string
	for i := range 40 {
		alternatives = append(alternatives, fmt.Sprintf("'word%c%c'", 'a'+i%26, 'a'+i/26))
	}
	ambiguous := "*('a'|'b')'a'" + strings.Repeat("('a'|'b')", 7)
	long := strings.Repeat("x", 1000)
	for _, c := range []struct{ name, pat, content string }{
		{"ALongLiteral", "'" + long + "'", "y" + long + "y"},
		{"ManyAlternatives", strings.Join(alternatives, "|"), "a wordnb here"},
		{"AmbiguousRepeats", ambiguous, "ccabbbbbbbcc"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := compile(c.pat)
			require.NoError(t, err)
			assert.True(t, matchPattern(t, c.pat, c.content, 1).found)
		})
	}

	t.Run("ABlowUpIsStillRefused", func(t *testing.T) {
		_, err := compile("*('a'|'b')'a'" + strings.Repeat("('a'|'b')", 20))
		assert.ErrorIs(t, err, msgPatPatternTooComplex)
	})
}
