package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPatternDFATableInitialize(t *testing.T) {
	def := PatternDefType{Strng: *NewStrObjectFrom("abc"), Length: 3}

	t.Run("AllocatesWhenNil", func(t *testing.T) {
		table := PatternDFATableInitialize(nil, def)

		require.NotNil(t, table)
		assert.Equal(t, def, table.Definition)
		assert.Zero(t, table.DFAStatesUsed)
	})

	t.Run("ReusesAndClears", func(t *testing.T) {
		table := PatternDFATableInitialize(nil, def)
		table.DFAStatesUsed = 2
		table.DFATable[1].Transitions = &TransitionObject{}

		other := PatternDefType{Strng: *NewStrObjectFrom("xyz"), Length: 3}
		got := PatternDFATableInitialize(table, other)

		assert.Same(t, table, got, "an existing table should be reused")
		assert.Zero(t, got.DFAStatesUsed, "state count should be reset")
		assert.Nil(t, got.DFATable[1].Transitions, "transitions should be released")
		assert.Equal(t, other, got.Definition)
	})
}

func TestPatternDFATableKill(t *testing.T) {
	t.Run("ReleasesAndReturnsNil", func(t *testing.T) {
		table := PatternDFATableInitialize(nil, PatternDefType{})
		table.DFAStatesUsed = 1
		table.DFATable[0].Transitions = &TransitionObject{}
		table.DFATable[0].NFAAttributes.EquivList = &StateEltObject{}

		got := PatternDFATableKill(table)

		assert.Nil(t, got, "the result should be assigned back as nil")
		assert.Nil(t, table.DFATable[0].Transitions)
		assert.Nil(t, table.DFATable[0].NFAAttributes.EquivList)
	})

	t.Run("NilIsIgnored", func(t *testing.T) {
		assert.Nil(t, PatternDFATableKill(nil))
	})
}

func TestPatternBuildReusesTable(t *testing.T) {
	useFakeTerminal(t, 80, 24)
	frame, _ := contentLineInFrame("hello")
	tpar := TParObject{Dlm: TpdSmart, Len: 3, Str: NewStrObjectFrom("'a'")}

	first, ok := eqsgetrepPatternBuild(frame, tpar, nil)
	require.True(t, ok)
	require.NotNil(t, first)

	// Rebuilding clears the states and converts again, so mark the table and
	// check the mark survives: the same pattern must not be rebuilt.
	first.DFATable[0].LeftContextCheck = true
	states := first.DFAStatesUsed

	second, ok := eqsgetrepPatternBuild(frame, tpar, first)

	require.True(t, ok)
	assert.Same(t, first, second)
	assert.True(t, second.DFATable[0].LeftContextCheck, "the table should not be rebuilt")
	assert.Equal(t, states, second.DFAStatesUsed)
}
