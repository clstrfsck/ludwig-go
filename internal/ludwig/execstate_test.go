// Tests for how command handlers report their results.

package ludwig

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/files"
	"ludwig-go/internal/text"
)

func TestCommandsThatFailWithAnError(t *testing.T) {
	lines := slices.Repeat([]string{strings.Repeat(" ", text.MaxStrLen/2) + strings.Repeat("x", text.MaxStrLen/4)}, 2)
	for _, tc := range []struct {
		name    string
		command string
		dot     markPlace
		want    error
	}{
		{"SplitLineWithNoRoom", "SL", markPlace{1, 1}, text.MsgNoRoomOnLine},
		{"SwapTheLastLine", "SW", markPlace{2, 1}, text.ErrQuiet},
		{"FileSettingsWithNoFile", "FF'B'", markPlace{1, 1}, files.MsgNoOutput},
		{"KillAFrameThereIsNot", "EK'NONE'", markPlace{1, 1}, MsgNoSuchFrame},
		{"DeleteTheSpanOfAFrame", "-SD'OOPS'", markPlace{1, 1}, MsgCantKillFrame},
		{"CopyASpanWithNoRoom", "SC'LONG'", markPlace{2, 1}, text.MsgNoRoomOnLine},
		{"TransferASpanWithNoRoom", "ST'LONG'", markPlace{2, 1}, text.MsgNoRoomOnLine},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, lines...)
			frame.Options.Set(text.OptAutoIndent)
			frame.Marks[1] = text.MarkCreate(frame.FirstLine(), 1, nil)
			putDot(frame, markPlace{1, len(lines[0]) + 1})
			_, ok := runCommands(t, frame, ed, "@1SD'LONG'")
			require.True(t, ok, ft.Messages())
			putDot(frame, tc.dot)

			_, ok = runCommands(t, frame, ed, tc.command)

			assert.False(t, ok)
			if tc.want == text.ErrQuiet {
				assert.Empty(t, ft.Messages())
			} else {
				assert.Equal(t, tc.want.Error(), ft.Messages())
			}
			assert.True(t, slices.Equal(lines, frameText(frame)), "the text should be as it was")
			assert.Equal(t, tc.dot, placeOf(frame.Dot))
		})
	}
}
