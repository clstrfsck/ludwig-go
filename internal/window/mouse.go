package window

import (
	"image"
	"math"

	"ludwig-go/internal/terminal"
)

// mouseFrame is what the mouse did since the last frame.
type mouseFrame struct {
	at      image.Point // in pixels from the first cell's corner
	clicked bool        // the primary button was let go
	// wheel is how many lines the wheel turned, up if positive. A trackpad
	// gives fractions of a line.
	wheel float64
}

// mouse turns what the mouse does into mouse events for the editor.
type mouse struct {
	post func(terminal.Mouse)
	// turned is the part of a line that the wheel has turned but that has not
	// been passed on, down if positive.
	turned float64
}

// read passes on the mouse events of a frame, on a screen that shows columns
// and rows of cells. The screen, given like the mouse in pixels from the first
// cell's corner, may be a little larger than the cells fill; the mouse there
// is taken to be in the nearest cell. A button let go outside the screen is
// not a click.
func (m *mouse) read(f mouseFrame, screen image.Rectangle, cell image.Point, columns, rows int) {
	event := terminal.Mouse{
		X: min(max(f.at.X/cell.X, 0), columns-1) + 1,
		Y: min(max(f.at.Y/cell.Y, 0), rows-1) + 1,
	}
	if f.clicked && f.at.In(screen) {
		m.post(event)
	}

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
