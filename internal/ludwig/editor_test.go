package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// TestEditorExecute checks that an editor runs commands through Execute, as
// the commands and the interpreter rely on when they run another command.
func TestEditorExecute(t *testing.T) {
	useFakeTerminal(t, 40, 10)
	frame, lines := contentLinesInFrame([]string{"one", "two"})
	frame.Dot = text.MarkCreate(lines[0], 1, frame.Dot)
	ed := NewEditor()

	got, ok := ed.Execute(frame, CmdAdvance, LeadParamPInt, 1, nil, false)

	require.True(t, ok, "advancing one line should succeed")
	assert.Same(t, frame, got, "the command stays in the same frame")
	assert.Same(t, lines[1], frame.Dot.Line, "Dot should have advanced a line")
}

// TestEditorExecuteDefault checks that an editor made without NewEditor has
// no handler installed, rather than one that silently does nothing.
func TestEditorExecuteDefault(t *testing.T) {
	ed := &Editor{}

	assert.Nil(t, ed.execute, "a bare Editor has no execute function")
}
