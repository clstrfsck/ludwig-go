package window

import (
	"image"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/terminal"
)

// mouseEvents returns the events that frames give on a screen of 10 by 4
// cells of 8 by 16 pixels, with 2 pixels over on the left, 3 on
// the right and 5 below.
func mouseEvents(frames ...mouseFrame) []terminal.Mouse {
	var events []terminal.Mouse
	m := newMouse(func(event terminal.Mouse) { events = append(events, event) })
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
			assert.Equal(t, tc.want, mouseEvents(mouseFrame{at: at, primary: buttonChange{pressed: true, released: true}}))
			assert.Empty(t, mouseEvents(mouseFrame{at: at}))
		})
	}
}

func TestDrags(t *testing.T) {
	press := mouseFrame{at: image.Pt(9, 17), primary: buttonChange{pressed: true}}
	moveTo := func(x, y int) mouseFrame { return mouseFrame{at: image.Pt(x, y)} }
	releaseAt := func(x, y int) mouseFrame {
		return mouseFrame{at: image.Pt(x, y), primary: buttonChange{released: true}}
	}
	start := terminal.Mouse{X: 2, Y: 2, Drag: terminal.DragStart}
	to := func(x, y int) terminal.Mouse { return terminal.Mouse{X: x, Y: y, Drag: terminal.DragTo} }
	for _, tc := range []struct {
		name   string
		frames []mouseFrame
		want   []terminal.Mouse
	}{
		{"WithinACellIsAClick", []mouseFrame{press, moveTo(12, 20), releaseAt(15, 31)}, []terminal.Mouse{{X: 2, Y: 2}}},
		{"ToOtherCells", []mouseFrame{press, moveTo(16, 17), moveTo(17, 17), moveTo(24, 33), releaseAt(24, 33)},
			[]terminal.Mouse{start, to(3, 2), to(4, 3)}},
		{"BackToTheFirstCell", []mouseFrame{press, moveTo(16, 17), releaseAt(9, 17)}, []terminal.Mouse{start, to(3, 2), to(2, 2)}},
		{"OffTheScreen", []mouseFrame{press, moveTo(500, 500), releaseAt(-90, -90)}, []terminal.Mouse{start, to(10, 4), to(1, 1)}},
		{"FromOffTheScreen", []mouseFrame{{at: image.Pt(-90, 3), primary: buttonChange{pressed: true}}, moveTo(16, 17), releaseAt(16, 17)}, nil},
		{"LetGoAndPressedInAFrame", []mouseFrame{press, {at: image.Pt(9, 17), primary: buttonChange{pressed: true, released: true}}, releaseAt(9, 17)},
			[]terminal.Mouse{{X: 2, Y: 2}, {X: 2, Y: 2}}},
		{"PressedAgainInTheFrameThatLetsGo", []mouseFrame{press, {at: image.Pt(9, 17), primary: buttonChange{pressed: true, released: true}}, moveTo(16, 17)},
			[]terminal.Mouse{{X: 2, Y: 2}, start, to(3, 2)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, mouseEvents(tc.frames...))
		})
	}
}

func TestSecondaryClicks(t *testing.T) {
	press, release := buttonChange{pressed: true}, buttonChange{released: true}
	at := image.Pt(9, 17)
	for _, tc := range []struct {
		name   string
		frames []mouseFrame
		want   []terminal.Mouse
	}{
		{"Click", []mouseFrame{{at: at, secondary: press}, {at: at, secondary: release}}, []terminal.Mouse{{X: 2, Y: 2, Secondary: true}}},
		{"LetGoElsewhere", []mouseFrame{{at: at, secondary: press}, {at: image.Pt(30, 17)}, {at: at, secondary: release}}, nil},
		{"FromOffTheScreen", []mouseFrame{{at: image.Pt(-90, 3), secondary: press}, {at: at, secondary: release}}, nil},
		{"OffTheScreen", []mouseFrame{{at: image.Pt(-90, 3), secondary: press}, {at: image.Pt(-90, 3), secondary: release}}, nil},
		{"WhileThePrimaryIsDown", []mouseFrame{{at: at, primary: press}, {at: at, secondary: press}, {at: at, secondary: release}, {at: at, primary: release}},
			[]terminal.Mouse{{X: 2, Y: 2}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, mouseEvents(tc.frames...))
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
		{"ALineIsCountedOnce", []float64{-1, -0.4, -0.5}, []int{down}},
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

func TestADragHeldBeyondTheScreen(t *testing.T) {
	var last terminal.Mouse
	m := newMouse(func(event terminal.Mouse) { last = event })
	now := time.Unix(1000, 0)
	read := func(f mouseFrame) {
		f.now = now
		m.read(f, image.Rect(0, 0, 80, 64), image.Pt(8, 16), 10, 4)
	}
	read(mouseFrame{at: image.Pt(9, 17), primary: buttonChange{pressed: true}})
	assert.False(t, m.holding)
	read(mouseFrame{at: image.Pt(9, 900)})
	require.True(t, m.holding)

	now, _ = m.nextHold()
	read(mouseFrame{at: image.Pt(9, 900)})
	assert.Equal(t, terminal.Mouse{X: 2, Y: 4, Drag: terminal.DragHold}, last)

	read(mouseFrame{at: image.Pt(9, 900), primary: buttonChange{released: true}})
	assert.False(t, m.holding)
}
