package window

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"

	"ludwig-go/internal/terminal"
)

// mouseEvents returns the events that frames give on a screen of 10 by 4
// cells of 8 by 16 pixels, with 2 pixels over on the left, 3 on
// the right and 5 below.
func mouseEvents(frames ...mouseFrame) []terminal.Mouse {
	var events []terminal.Mouse
	m := &mouse{post: func(event terminal.Mouse) { events = append(events, event) }}
	for _, f := range frames {
		m.read(f, image.Rect(-2, 0, 83, 69), image.Pt(8, 16), 10, 4)
	}
	return events
}

func TestClicks(t *testing.T) {
	for _, tc := range []struct {
		name string
		x, y int
		want []terminal.Mouse
	}{
		{"FirstCell", 0, 0, []terminal.Mouse{{X: 1, Y: 1}}},
		{"LastPixelOfACell", 7, 15, []terminal.Mouse{{X: 1, Y: 1}}},
		{"NextCell", 8, 16, []terminal.Mouse{{X: 2, Y: 2}}},
		{"PastTheLastCell", 82, 68, []terminal.Mouse{{X: 10, Y: 4}}},
		{"RightOfTheScreen", 83, 20, nil},
		{"BelowTheScreen", 20, 69, nil},
		{"BeforeTheFirstCell", -2, 20, []terminal.Mouse{{X: 1, Y: 2}}},
		{"LeftOfTheScreen", -3, 20, nil},
		{"AboveTheScreen", 20, -1, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			at := image.Pt(tc.x, tc.y)
			assert.Equal(t, tc.want, mouseEvents(mouseFrame{at: at, clicked: true}))
			assert.Empty(t, mouseEvents(mouseFrame{at: at}))
		})
	}
}

func TestWheel(t *testing.T) {
	const up, down = -1, 1
	for _, tc := range []struct {
		name  string
		turns []float64
		want  []int
	}{
		{"Up", []float64{1}, []int{up}},
		{"Down", []float64{-1}, []int{down}},
		{"SeveralLines", []float64{-3}, []int{down, down, down}},
		{"NotYetALine", []float64{0.4, 0.5}, nil},
		{"FractionsAddUp", []float64{-0.4, -0.4, -0.4, -0.9}, []int{down, down}},
		{"TenTenths", []float64{0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1}, []int{up}},
		{"AStillFrameKeepsTheFraction", []float64{0.6, 0, 0.6}, []int{up}},
		{"TurningBackStartsAgain", []float64{0.9, -0.9, -0.2}, []int{down}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var frames []mouseFrame
			for _, turn := range tc.turns {
				frames = append(frames, mouseFrame{at: image.Pt(20, 20), wheel: turn})
			}
			var want []terminal.Mouse
			for _, wheel := range tc.want {
				want = append(want, terminal.Mouse{X: 3, Y: 2, Wheel: wheel})
			}
			assert.Equal(t, want, mouseEvents(frames...))
		})
	}
}
