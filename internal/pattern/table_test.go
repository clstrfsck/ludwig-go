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
