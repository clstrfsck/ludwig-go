package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/pattern"
	"ludwig-go/internal/text"
)

func TestPatternDFATableInitialize(t *testing.T) {
	def := pattern.Definition{Strng: *text.NewStrFrom("abc"), Length: 3}

	t.Run("AllocatesWhenNil", func(t *testing.T) {
		table := pattern.NewTable(nil, def)

		require.NotNil(t, table)
		assert.Equal(t, def, table.Definition)
		assert.Zero(t, table.StatesUsed)
	})

	t.Run("ReusesAndClears", func(t *testing.T) {
		table := pattern.NewTable(nil, def)
		table.StatesUsed = 2
		table.States[1].Transitions = &pattern.Transition{}

		other := pattern.Definition{Strng: *text.NewStrFrom("xyz"), Length: 3}
		got := pattern.NewTable(table, other)

		assert.Same(t, table, got, "an existing table should be reused")
		assert.Zero(t, got.StatesUsed, "state count should be reset")
		assert.Nil(t, got.States[1].Transitions, "transitions should be released")
		assert.Equal(t, other, got.Definition)
	})
}

func TestPatternDFATableKill(t *testing.T) {
	t.Run("ReleasesAndReturnsNil", func(t *testing.T) {
		table := pattern.NewTable(nil, pattern.Definition{})
		table.StatesUsed = 1
		table.States[0].Transitions = &pattern.Transition{}
		table.States[0].NFAAttributes.EquivList = &pattern.StateElt{}

		got := pattern.Release(table)

		assert.Nil(t, got, "the result should be assigned back as nil")
		assert.Nil(t, table.States[0].Transitions)
		assert.Nil(t, table.States[0].NFAAttributes.EquivList)
	})

	t.Run("NilIsIgnored", func(t *testing.T) {
		assert.Nil(t, pattern.Release(nil))
	})
}

func TestPatternBuildReusesTable(t *testing.T) {
	useFakeTerminal(t, 80, 24)
	frame, _ := contentLineInFrame("hello")
	tpar := text.TPar{Dlm: text.TpdSmart, Len: 3, Str: text.NewStrFrom("'a'")}

	first, ok := eqsgetrepPatternBuild(frame, tpar, nil)
	require.True(t, ok)
	require.NotNil(t, first)

	// Rebuilding clears the states and converts again, so mark the table and
	// check the mark survives: the same pattern must not be rebuilt.
	first.States[0].LeftContextCheck = true
	states := first.StatesUsed

	second, ok := eqsgetrepPatternBuild(frame, tpar, first)

	require.True(t, ok)
	assert.Same(t, first, second)
	assert.True(t, second.States[0].LeftContextCheck, "the table should not be rebuilt")
	assert.Equal(t, states, second.StatesUsed)
}
