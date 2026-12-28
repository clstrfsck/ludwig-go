package terminal

// MouseButton turns what the primary button does into clicks and drags. It is
// told the cell the mouse is in, from 1, whenever that may have changed.
type MouseButton struct {
	// Post is given each event.
	Post func(Mouse)

	down, dragged bool
	x, y          int
}

// Press is called when the button is pressed.
func (b *MouseButton) Press(x, y int) {
	b.down, b.dragged = true, false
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

// Down reports whether the button was pressed and has not been let go.
func (b *MouseButton) Down() bool { return b.down }
