package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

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
