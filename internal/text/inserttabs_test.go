package text

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInsertTabs(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		col     int
		count   int
		want    string
		wantCol int
	}{
		{"before text", "ab", 1, 1, "...>ab", 5},
		{"in text", "abcd", 3, 1, "ab.>cd", 5},
		{"at a stop", "abcdef", 5, 1, "abcd...>ef", 9},
		{"several", "abcd", 3, 3, "ab.>...>...>cd", 13},
		{"none", "ab", 2, 0, "ab", 2},
		{"inside a tab", "\tx", 3, 1, "  .>...>x", 5},
		{"at the end", "ab", 3, 1, "ab.>", 5},
		{"past the end", "ab", 6, 1, "ab   ..>", 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Cleanup(EndStep)
			frame := loadedFrame(tt.text)
			frame.Dot.Col = tt.col
			BeginStep(frame)

			require.True(t, InsertTabs(tt.count, frame.Dot))
			EndStep()

			assert.Equal(t, []string{tt.want}, shown(frame))
			assert.Equal(t, tt.wantCol, frame.Dot.Col)
		})
	}

	t.Run("no room", func(t *testing.T) {
		frame := loadedFrame("ab")
		assert.False(t, InsertTabs(MaxStrLen/4+1, frame.Dot))
		assert.False(t, InsertTabs(1<<60, frame.Dot))
		frame.Dot.Col = MaxStrLenP
		assert.False(t, InsertTabs(1, frame.Dot))
		assert.Equal(t, []string{"ab"}, shown(frame))
	})
}
