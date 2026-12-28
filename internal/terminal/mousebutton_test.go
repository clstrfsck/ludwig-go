package terminal

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestHoldingADrag(t *testing.T) {
	const rows = 5
	start := time.Unix(1000, 0)
	after := func(d time.Duration) time.Time { return start.Add(d) }
	for _, tc := range []struct {
		name string
		do   func(*MouseButton)
		held bool
	}{
		{"OnTheFirstRow", func(b *MouseButton) { b.Press(1, 3); b.Move(1, 1) }, true},
		{"OnTheLastRow", func(b *MouseButton) { b.Press(1, 3); b.Move(1, rows) }, true},
		{"BetweenThem", func(b *MouseButton) { b.Press(1, 1); b.Move(1, 2) }, false},
		{"NotDragged", func(b *MouseButton) { b.Press(1, 1) }, false},
		{"LetGo", func(b *MouseButton) { b.Press(1, 3); b.Release(1, 1) }, false},
		{"Stopped", func(b *MouseButton) { b.Press(1, 3); b.Move(1, 1); b.StopHolds() }, false},
		{"PressedAgain", func(b *MouseButton) { b.StopHolds(); b.Press(1, 3); b.Move(1, 1) }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			holds := 0
			b := MouseButton{Post: func(m Mouse) {
				if m.Drag == DragHold {
					holds++
				}
			}}
			tc.do(&b)

			next, held := b.Hold(start, rows)

			assert.Equal(t, tc.held, held)
			if !held {
				return
			}
			assert.Equal(t, after(holdDelay), next)
			b.Hold(after(holdDelay-1), rows)
			assert.Zero(t, holds, "it waits, so that the drag can end there")
			next, _ = b.Hold(after(holdDelay), rows)
			assert.Equal(t, 1, holds)
			assert.Equal(t, after(holdDelay+holdInterval), next)
			b.Hold(next, rows)
			assert.Equal(t, 2, holds)

			b.Move(1, 3)
			_, held = b.Hold(after(time.Second), rows)
			assert.False(t, held, "moving away stops it")
			b.Move(1, 1)
			next, _ = b.Hold(after(time.Second), rows)
			assert.Equal(t, after(time.Second+holdDelay), next, "and coming back waits again")
		})
	}
}
