package terminal

import "time"

// A drag held on the first or last row is reported again after holdDelay,
// long enough to let go there without it, and then every holdInterval.
const (
	holdDelay    = 300 * time.Millisecond
	holdInterval = 50 * time.Millisecond
)

// MouseButton turns what a button does into clicks and drags. It is told the
// cell the mouse is in, from 1, whenever that may have changed.
type MouseButton struct {
	// Post is given each event.
	Post func(Mouse)

	down, dragged bool
	x, y          int
	// holdAt is when a drag held where it is is next reported, or zero if it
	// is not on the first or last row.
	holdAt   time.Time
	holdsOff bool
}

// SecondaryButton returns the secondary button, which gives post its clicks. It
// has no drags.
func SecondaryButton(post func(Mouse)) MouseButton {
	return MouseButton{Post: func(m Mouse) {
		if m.Drag == NoDrag {
			m.Secondary = true
			post(m)
		}
	}}
}

// Press is called when the button is pressed.
func (b *MouseButton) Press(x, y int) {
	b.down, b.dragged, b.holdsOff = true, false, false
	b.x, b.y = x, y
}

// Move is called when the mouse moves. It is a drag if the button is down and
// the mouse has left the cell it was in.
func (b *MouseButton) Move(x, y int) {
	if !b.down || x == b.x && y == b.y {
		return
	}
	if !b.dragged {
		b.dragged = true
		b.Post(Mouse{X: b.x, Y: b.y, Drag: DragStart})
	}
	b.x, b.y = x, y
	b.Post(Mouse{X: x, Y: y, Drag: DragTo})
}

// Release is called when the button is let go, which is a click if the mouse
// never left the cell it was pressed in.
func (b *MouseButton) Release(x, y int) {
	b.Move(x, y)
	if b.down && !b.dragged {
		b.Post(Mouse{X: x, Y: y})
	}
	b.down = false
}

// Hold reports a drag again if it has been held on the first or last of a
// screen's rows for long enough, and returns when it is next to be called, if
// the drag is on one of them.
func (b *MouseButton) Hold(now time.Time, rows int) (next time.Time, held bool) {
	if !b.down || !b.dragged || b.holdsOff || b.y != 1 && b.y != rows {
		b.holdAt = time.Time{}
		return b.holdAt, false
	}
	switch {
	case b.holdAt.IsZero():
		b.holdAt = now.Add(holdDelay)
	case !now.Before(b.holdAt):
		b.Post(Mouse{X: b.x, Y: b.y, Drag: DragHold})
		b.holdAt = now.Add(holdInterval)
	}
	return b.holdAt, true
}

// StopHolds has Hold do nothing until the button is next pressed.
func (b *MouseButton) StopHolds() { b.holdsOff = true }

// Down reports whether the button was pressed and has not been let go.
func (b *MouseButton) Down() bool { return b.down }
