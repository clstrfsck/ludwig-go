package window

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	assert.True(t, w.closed.Load())
}

func TestRunTellsTheEditorIfTheWindowCannotOpen(t *testing.T) {
	w := newWindow(10, 2)
	noDisplay := errors.New("no display")
	var startErr error
	runWith(t, w, func() error { return noDisplay }, func() {
		_, _, startErr = w.Terminal().Start()
	})
	assert.ErrorIs(t, startErr, noDisplay)
	assert.False(t, w.Terminal().KeyPending(), "an editor that did not start need not wind up")
}

func TestAWindowThatFailsLaterWindsTheEditorUp(t *testing.T) {
	defer terminal.ClearInterrupt()
	reported := standardError(t)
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
	assert.Equal(t, "The window failed: lost\n", reported())
}

// standardError has standard error kept until the test ends, and returns a
// function that gives what has been written to it.
func standardError(t *testing.T) func() string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stderr")
	file, err := os.Create(path)
	require.NoError(t, err)
	old := os.Stderr
	os.Stderr = file
	t.Cleanup(func() {
		os.Stderr = old
		assert.NoError(t, file.Close())
	})
	return func() string {
		written, err := os.ReadFile(path)
		require.NoError(t, err)
		return string(written)
	}
}

func TestWhatTheWindowReadsReachesTheEditor(t *testing.T) {
	w := newWindow(10, 2)
	require.NotNil(t, w.clipboard.read)
	w.clipboard = clipboardOf("one", 0)
	w.Terminal().SetMouse(true)
	paste := []ebiten.Key{ctrl, shift}
	if runtime.GOOS == "darwin" {
		paste = []ebiten.Key{ebiten.KeyMeta}
	}
	typist := typist{keyboard: *w.keyboard, grid: w.Terminal(), now: time.Now()}

	assert.Equal(t, []int{'a'}, typist.tap("a", ebiten.KeyA))
	assert.Equal(t, []int{keyCodes()["UP-ARROW"]}, typist.tap("", ebiten.KeyArrowUp))
	assert.Equal(t, []int{terminal.PasteKey}, typist.tap("", ebiten.KeyV, paste...))
	assert.Equal(t, []int{terminal.CopyKey}, typist.tap("", ebiten.KeyC, paste...))
	assert.Equal(t, []int{terminal.CutKey}, typist.tap("", ebiten.KeyX, paste...))

	w.mouse.read(mouseFrame{at: image.Pt(9, 17), wheel: 1}, image.Rect(0, 0, 80, 32), image.Pt(8, 16), 10, 2)
	require.Equal(t, terminal.MouseKey, w.Terminal().ReadKey())
	assert.Equal(t, terminal.Mouse{X: 2, Y: 2, Wheel: -1}, w.Terminal().Mouse())
}

func TestSettingAWindowsFont(t *testing.T) {
	w := newWindow(10, 2)
	require.NoError(t, w.SetFont("No Such Font 28"))
	require.NoError(t, w.setScale(1))
	assert.InDelta(t, 28*pixelsPerPoint(runtime.GOOS), w.painter.size, 1e-9)
	assert.ErrorContains(t, w.FontProblem(), "No Such Font")
	assert.Error(t, w.SetFont(""))
}

func TestScalingTheText(t *testing.T) {
	w := newWindow(10, 4)
	require.NoError(t, w.setScale(1))
	size, painter := w.painter.size, w.painter
	assert.Equal(t, margin, painter.margin)
	width, height := w.logicalSize(10, 4)
	assert.Equal(t, painter.screenSize(10, 4), image.Pt(width, height))

	w.drawn.Store(w.grid.View())
	require.NoError(t, w.setScale(1))
	assert.NotNil(t, w.drawn.Load(), "nothing has changed")

	require.NoError(t, w.setScale(2.5))
	assert.True(t, painter == w.painter, "its fonts are kept")
	assert.InDelta(t, 2.5*size, painter.size, 1e-9)
	assert.Equal(t, 15, painter.margin)
	assert.Nil(t, w.drawn.Load(), "it is to be drawn again")

	painter.cellW, painter.cellH, painter.margin = 8, 16, 3
	width, height = w.logicalSize(10, 4)
	assert.Equal(t, [2]int{35, 27}, [2]int{width, height}, "86 by 67 pixels, with no part of one lost")
}

func TestSetDocument(t *testing.T) {
	w := newWindow(10, 2)
	w.Terminal().SetDocument("f.txt", true)
	assert.Equal(t, document{"f.txt", true}, *w.document.Load())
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
		assert.Equal(t, tc.screen, w.screen)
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
	assert.Equal(t, image.Rect(19, 48, 35, 64), p.cellRect(2, 3, 2))
	assert.Equal(t, size.Sub(image.Pt(3, 3)), p.cellRect(9, 3, 1).Max)
}

func TestPixelsPerPoint(t *testing.T) {
	assert.InDelta(t, 1, pixelsPerPoint("darwin"), 0)
	assert.InDelta(t, 96.0/72, pixelsPerPoint("linux"), 1e-9)
	assert.InDelta(t, 96.0/72, pixelsPerPoint("windows"), 1e-9)
}

// frameAsker returns a window with nothing to draw, and a function that gives how
// many frames have been asked for since it was last called. It is to be used in a
// synctest bubble.
func frameAsker() (w *Window, asked func() int) {
	w = newWindow(10, 2)
	w.drawn.Store(w.grid.View())
	var frames atomic.Int32
	w.scheduleFrame = func() { frames.Add(1) }
	return w, func() int {
		synctest.Wait()
		return int(frames.Swap(0))
	}
}

func TestAFrameIsAskedForUntilItComes(t *testing.T) {
	for _, tc := range []struct {
		name string
		ask  func(*Window)
		come func(*Window)
	}{
		{"ToDrawTheGrid", func(w *Window) { w.grid.Flush() }, func(w *Window) { w.drawn.Store(w.grid.View()) }},
		{"ToLookAtWhatTheSystemDid", (*Window).wake, func(w *Window) {
			w.noteUpdate()
			w.noteUpdate()
		}},
		{"ToClose", func(w *Window) { gridWindow{w}.Close() }, func(w *Window) { w.closed.Store(true) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w, asked := frameAsker()
				tc.ask(w)
				assert.Equal(t, 1, asked())
				time.Sleep(frameRetry - 1)
				assert.Zero(t, asked(), "it is given time to come")
				time.Sleep(time.Nanosecond)
				assert.Equal(t, 1, asked(), "one that was lost is asked for again")
				time.Sleep(3 * frameRetry)
				assert.Equal(t, 3, asked())

				tc.come(w)
				time.Sleep(time.Hour)
				assert.Zero(t, asked())
			})
		})
	}
}

func TestOneUpdateIsNotEnoughAfterTheSystemWakesTheWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, asked := frameAsker()
		w.wake()
		w.noteUpdate()
		asked()
		time.Sleep(frameRetry)
		assert.Equal(t, 1, asked())
		w.noteUpdate()
	})
}

func TestTimersAskForAFrame(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, asked := frameAsker()
		assert.NotNil(t, w.repeatTimer)
		assert.NotNil(t, w.holdTimer)
		timer := w.newFrameTimer()
		now := time.Now()

		setTimer(timer, now, now.Add(time.Second), true)
		time.Sleep(time.Second - 1)
		assert.Zero(t, asked())
		time.Sleep(time.Hour)
		assert.Equal(t, 1, asked())

		now = time.Now()
		setTimer(timer, now, now.Add(time.Second), true)
		setTimer(timer, now, now.Add(time.Second), false)
		time.Sleep(time.Hour)
		assert.Zero(t, asked())
	})
}
