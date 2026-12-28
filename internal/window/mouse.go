package window

import (
	"image"
	"math"
	"time"

	"ludwig-go/internal/terminal"
)

// mouseFrame is what the mouse did since the last frame.
type mouseFrame struct {
	now                time.Time
	at                 image.Point // in pixels from the first cell's corner
	primary, secondary buttonChange
	// wheel is how many lines the wheel turned, up if positive. A trackpad
	// gives fractions of a line.
	wheel float64
}

// buttonChange is whether a button was pressed and let go in a frame, which can
// both happen in one.
type buttonChange struct{ pressed, released bool }

// mouse turns what the mouse does into mouse events for the editor. newMouse
// makes one.
type mouse struct {
	post               func(terminal.Mouse)
	primary, secondary terminal.MouseButton
	holdAt             time.Time
	holding            bool
	// turned is the part of a line that the wheel has turned but that has not
	// been passed on, down if positive.
	turned float64
}

func newMouse(post func(terminal.Mouse)) *mouse {
	return &mouse{
		post:      post,
		primary:   terminal.MouseButton{Post: post},
		secondary: terminal.SecondaryButton(post),
	}
}

// nextHold returns when read next needs calling even if the mouse does not
// move, if a drag is being held.
func (m *mouse) nextHold() (time.Time, bool) {
	return m.holdAt, m.holding
}

// read passes on the mouse events of a frame, on a screen that shows columns
// and rows of cells. The screen, given like the mouse in pixels from the first
// cell's corner, may be a little larger than the cells fill; the mouse there
// is taken to be in the nearest cell, as it is where a drag leaves the screen.
// A button pressed outside the screen is ignored, and so is the secondary button
// pressed while the primary is down.
func (m *mouse) read(f mouseFrame, screen image.Rectangle, cell image.Point, columns, rows int) {
	event := terminal.Mouse{
		X: min(max(f.at.X/cell.X, 0), columns-1) + 1,
		Y: min(max(f.at.Y/cell.Y, 0), rows-1) + 1,
	}
	onScreen := f.at.In(screen)
	follow(&m.primary, f.primary, onScreen, event.X, event.Y)
	follow(&m.secondary, f.secondary, onScreen && !m.primary.Down(), event.X, event.Y)
	m.holdAt, m.holding = m.primary.Hold(f.now, rows)

	if f.wheel*m.turned > 0 {
		// It has changed direction.
		m.turned = 0
	}
	m.turned -= f.wheel
	// Ten tenths of a line do not quite add up to one.
	const roundingError = 1e-6
	lines := int(math.Abs(m.turned) + roundingError)
	if lines == 0 {
		return
	}
	event.Wheel = 1
	if m.turned < 0 {
		event.Wheel = -1
	}
	m.turned -= float64(lines * event.Wheel)
	for range lines {
		m.post(event)
	}
}

// follow tells button what it did in a frame that the mouse ended in cell
// (x, y), ignoring a press unless canPress is set.
func follow(button *terminal.MouseButton, change buttonChange, canPress bool, x, y int) {
	// Let go and pressed in one frame, a button that was down was let go first.
	releasedFirst := change.released && button.Down()
	if releasedFirst {
		button.Release(x, y)
	}
	if change.pressed && canPress {
		button.Press(x, y)
	}
	button.Move(x, y)
	if change.released && !releasedFirst {
		button.Release(x, y)
	}
}
