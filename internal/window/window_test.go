package window

import (
	"errors"
	"image"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"ludwig-go/internal/terminal"
)

func newWindow(columns, rows int) *Window {
	settings := DefaultSettings()
	settings.Columns, settings.Rows = columns, rows
	return New(settings)
}

// runWith runs edit on a window whose showing is replaced by show.
func runWith(t *testing.T, w *Window, show func() error, edit func()) {
	t.Helper()
	w.show = show
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.Run(edit)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return")
	}
}

func TestRunWithoutATerminalOpensNoWindow(t *testing.T) {
	show := func() error {
		t.Error("the window was opened")
		return nil
	}
	runWith(t, newWindow(10, 2), show, func() {})
}

func TestRunWaitsForTheEditorOnceTheWindowCloses(t *testing.T) {
	w := newWindow(10, 2)
	closed, written := make(chan struct{}), false
	show := func() error {
		w.noteOpen()
		for !w.closing.Load() {
			time.Sleep(time.Millisecond)
		}
		close(closed)
		return nil
	}
	runWith(t, w, show, func() {
		info, opened, err := w.Terminal().Start()
		assert.NoError(t, err)
		assert.True(t, opened)
		assert.Equal(t, 10, info.Width)
		w.Terminal().Stop()
		<-closed
		time.Sleep(20 * time.Millisecond)
		written = true
	})
	assert.True(t, written)
}

func TestRunTellsTheEditorIfTheWindowCannotOpen(t *testing.T) {
	w := newWindow(10, 2)
	noDisplay := errors.New("no display")
	var startErr error
	runWith(t, w, func() error { return noDisplay }, func() {
		_, _, startErr = w.Terminal().Start()
	})
	assert.ErrorIs(t, startErr, noDisplay)
}

func TestAWindowThatFailsLaterWindsTheEditorUp(t *testing.T) {
	defer terminal.ClearInterrupt()
	w := newWindow(10, 2)
	failed := make(chan struct{})
	runWith(t, w, func() error {
		w.noteOpen()
		<-failed
		return errors.New("lost")
	}, func() {
		_, _, err := w.Terminal().Start()
		assert.NoError(t, err)
		close(failed)
		assert.Equal(t, 0, w.Terminal().ReadKey())
		assert.True(t, terminal.WindingUp())
	})
}

func TestTheGridFillsTheScreen(t *testing.T) {
	w := newWindow(10, 4)
	w.painter = &painter{cellW: 8, cellH: 16, margin: 3}
	for _, tc := range []struct {
		screen        image.Point
		columns, rows int
	}{
		{image.Pt(86, 67), 10, 4},
		{image.Pt(93, 82), 10, 4},
		{image.Pt(94, 83), 11, 5},
		{image.Pt(46, 35), 5, 2},
		{image.Pt(2, 2), 1, 1},
	} {
		w.setScreen(tc.screen)
		columns, rows := w.grid.NewSize()
		assert.Equal(t, [2]int{tc.columns, tc.rows}, [2]int{columns, rows}, "on a screen of %v", tc.screen)
	}
}

func TestCellsKeepClearOfTheMargin(t *testing.T) {
	p := &painter{cellW: 8, cellH: 16, margin: 3}
	size := p.screenSize(10, 4)
	columns, rows := p.gridSize(size)
	assert.Equal(t, [2]int{10, 4}, [2]int{columns, rows})
	assert.Equal(t, image.Pt(3, 0), p.cellRect(0, 0, 1).Min)
	assert.Equal(t, size.Sub(image.Pt(3, 3)), p.cellRect(9, 3, 1).Max)
}

func TestPixelsPerPoint(t *testing.T) {
	assert.InDelta(t, 1, pixelsPerPoint("darwin"), 0)
	assert.InDelta(t, 96.0/72, pixelsPerPoint("linux"), 1e-9)
	assert.InDelta(t, 96.0/72, pixelsPerPoint("windows"), 1e-9)
}

func TestAFrameIsAskedForUntilItComes(t *testing.T) {
	w := newWindow(10, 2)
	asked := make(chan struct{}, 100)
	w.scheduleFrame = func() { asked <- struct{}{} }
	expectAsked := func(why string) {
		t.Helper()
		select {
		case <-asked:
		case <-time.After(5 * time.Second):
			t.Fatal(why)
		}
	}

	w.grid.Flush()
	expectAsked("a flush should ask for a frame")
	expectAsked("a frame that was lost should be asked for again")

	w.drawn.Store(w.grid.View())
	time.Sleep(3 * frameRetry)
	for len(asked) > 0 {
		<-asked
	}
	time.Sleep(3 * frameRetry)
	assert.Empty(t, asked, "nothing should be asked for once the view is drawn")

	w.wake()
	expectAsked("waking should ask for a frame")
	expectAsked("waking should ask again until there is an update")
	w.noteUpdate()
	w.noteUpdate()
	time.Sleep(3 * frameRetry)
	for len(asked) > 0 {
		<-asked
	}
	time.Sleep(3 * frameRetry)
	assert.Empty(t, asked, "nothing should be asked for once the updates have come")

	gridWindow{w}.Close()
	expectAsked("closing should ask for a frame")
	expectAsked("closing should ask again too")
	w.closed.Store(true)
}
