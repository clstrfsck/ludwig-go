package pattern

import (
	"testing"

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
		assert.Len(t, table.States, maxDFAStateRange+1,
			"a fresh table holds the full state range for Convert to fill")
	})

	t.Run("ReusesAndClears", func(t *testing.T) {
		table := NewTable(nil, def)
		table.StatesUsed = 2
		table.States[1].Transitions = &transition{}

		other := Definition{Strng: *text.NewStrFrom("xyz"), Length: 3}
		got := NewTable(table, other)

		assert.Same(t, table, got, "an existing table should be reused")
		assert.Zero(t, got.StatesUsed, "state count should be reset")
		assert.Nil(t, got.States[1].Transitions, "transitions should be released")
		assert.Equal(t, other, got.Definition)
	})
}

func TestRelease(t *testing.T) {
	t.Run("ReleasesAndReturnsNil", func(t *testing.T) {
		table := NewTable(nil, Definition{})
		table.StatesUsed = 1
		table.States[0].Transitions = &transition{}
		table.States[0].NFAAttributes.EquivList = &stateElt{}

		got := Release(table)

		assert.Nil(t, got, "the result should be assigned back as nil")
		assert.Nil(t, table.States[0].Transitions)
		assert.Nil(t, table.States[0].NFAAttributes.EquivList)
	})

	t.Run("NilIsIgnored", func(t *testing.T) {
		assert.Nil(t, Release(nil))
	})
}

func TestConvertSizesTableToPattern(t *testing.T) {
	for _, pat := range []string{"'a'", "'hello'", "*'x'", "('ab'|'cd')*'e'"} {
		tpar := text.TPar{Str: text.NewStrFrom(pat), Len: len(pat), Dlm: text.TpdSmart}
		definition := Definition{Strng: *text.NewBlankStr(text.MaxStrLen)}
		var nfaTable NFATable
		nfa, err := Parse(noDeref, &tpar, &nfaTable, &definition)
		require.NoError(t, err, "parsing %q", pat)

		table := NewTable(nil, definition)
		require.NoError(t, Convert(&nfaTable, table, nfa, func() bool { return false }), "converting %q", pat)

		assert.Len(t, table.States, table.StatesUsed+1,
			"%q: States should hold exactly the states used", pat)
		assert.Less(t, cap(table.States), maxDFAStateRange,
			"%q: the full-range backing array should not be retained", pat)
		assert.Less(t, table.StatesUsed, maxDFAStateRange, "%q", pat)

		// Reusing the table for a new pattern restores the full range.
		reused := NewTable(table, definition)
		assert.Len(t, reused.States, maxDFAStateRange+1, "%q: reuse restores capacity", pat)
	}
}
