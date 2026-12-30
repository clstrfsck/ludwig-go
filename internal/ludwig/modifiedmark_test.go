// Tests that a modified frame always has a Modified mark.

package ludwig

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

func TestQuittingShowsAFrameModifiedWithoutAnEdit(t *testing.T) {
	for name, commands := range map[string][]string{
		"by a file setting":    {"ff'-e crlf'"},
		"by undoing past save": {"a", "a", "i'x'", "fs", "uu"},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, dir, _ := openTest(t)
			frame, ed, ft := commandFrame(t)
			path := filepath.Join(dir, "f.txt")
			writeFile(t, path, "a\nb\nc\n")
			for _, command := range append([]string{"fe'" + path + "'"}, commands...) {
				_, ok := runStep(t, frame, ed, command)
				require.True(t, ok, command)
			}

			require.True(t, frame.TextModified)
			require.NotNil(t, frame.Marks[text.MarkModified])
			assert.NoError(t, validateCommand(frame, ed))

			_, ok := runStep(t, frame, ed, "fk")
			require.True(t, ok)
			var asked string
			ft.idle = func() {
				asked = ft.Messages()
				ft.Type('n')
			}
			shown, quit := quitCommand(frame, ed.Files())
			assert.False(t, quit)
			assert.Same(t, frame, shown)
			assert.Contains(t, asked, "no output file")
			assert.Same(t, frame.Marks[text.MarkModified].Line, frame.Dot.Line)
		})
	}
}
