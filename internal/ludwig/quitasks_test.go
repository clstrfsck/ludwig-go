// Tests for asking before quitting loses edits.

package ludwig

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQuittingAsksAboutEditsThatWouldBeLost(t *testing.T) {
	for _, tc := range []struct {
		name     string
		commands string
		asks     bool
	}{
		{"ANewFile", "fo'new' fk i'a'", true},
		{"ANewFileEditedFirst", "fo'new' i'a' fk", true},
		{"ANewFileEmptiedAgain", "fo'new' fk i'a' -d", true},
		{"AnOldFile", "fe'old' fk i'a'", true},
		{"AnOldFileWithItsInputClosed", "fe'old' -fi fk i'a'", true},
		{"AnInputFileThatWasClosed", "fi'old' -fi i'a'", true},
		{"AFrameNotCalledLudwig", "ed'other' fo'new' fk i'a'", true},
		{"EditsSinceSaving", "fo'new' i'a' -fo i'b'", true},
		{"LudwigWithNoFile", "i'a'", true},
		{"LudwigFromAnotherFrame", "i'a' ed'other'", true},

		{"LudwigEmptiedAgain", "i'a' k", false},
		{"AFrameThatNeverHadAFile", "ed'other' i'a'", false},
		{"AnOutputFile", "fo'new' i'a'", false},
		{"NoEdits", "fe'old' fk", false},
		{"EditsUndone", "fo'new' fk i'a' uu", false},
		{"EditsSaved", "fo'new' i'a' -fo", false},
		{"AFileReadIntoHeap", "ed'heap' fi'old' i'a'", false},
		{"AProcedureRunFromAFile", "ed'other' fx'procedure'", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, dir, _ := openTest(t)
			t.Chdir(dir)
			frame, ed, ft := commandFrame(t)
			writeFile(t, filepath.Join(dir, "old"), "x\n")
			writeFile(t, filepath.Join(dir, "procedure"), "i'a'\n")
			for command := range strings.FieldsSeq(tc.commands) {
				var ok bool
				frame, ok = runStep(t, frame, ed, command)
				require.True(t, ok, "%s: %q", command, ft.Shown())
			}

			var asked []string
			for span := range spans.frames() {
				if span.Frame.losesEditsToKeep() {
					asked = append(asked, span.Name)
				}
			}
			if !tc.asks {
				assert.Empty(t, asked)
				return
			}
			require.Len(t, asked, 1)
			// Messages from the commands would have to be dismissed first.
			Screen.ClearMsgs(false)
			var question string
			ft.idle = func() { question = ft.Messages(); ft.idle = nil; ft.Type('n') }
			shown, quit := quitCommand(frame, ed.Files())
			assert.Contains(t, question, "no output file")
			assert.False(t, quit)
			assert.Equal(t, asked[0], shown.Span.Name, "the user is left in the frame asked about")
		})
	}
}
