package window

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/terminal"
)

// runWith runs edit on a window whose showing is replaced by show, and
// returns what Run does.
func runWith(t *testing.T, w *Window, show func() error, edit func()) error {
	t.Helper()
	w.show = show
	result := make(chan error, 1)
	go func() { result <- w.Run(edit) }()
	select {
	case err := <-result:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return")
		return nil
	}
}

func TestRunWithoutATerminalOpensNoWindow(t *testing.T) {
	show := func() error {
		t.Error("the window was opened")
		return nil
	}
	assert.NoError(t, runWith(t, New(10, 2), show, func() {}))
}

func TestRunWaitsForTheEditorOnceTheWindowCloses(t *testing.T) {
	w := New(10, 2)
	closed, written := make(chan struct{}), false
	show := func() error {
		w.noteOpen()
		for !w.closing.Load() {
			time.Sleep(time.Millisecond)
		}
		close(closed)
		return nil
	}
	require.NoError(t, runWith(t, w, show, func() {
		info, opened, err := w.Terminal().Start()
		assert.NoError(t, err)
		assert.True(t, opened)
		assert.Equal(t, 10, info.Width)
		w.Terminal().Stop()
		<-closed
		time.Sleep(20 * time.Millisecond)
		written = true
	}))
	assert.True(t, written)
}

func TestRunTellsTheEditorIfTheWindowCannotOpen(t *testing.T) {
	w := New(10, 2)
	noDisplay := errors.New("no display")
	var startErr error
	require.NoError(t, runWith(t, w, func() error { return noDisplay }, func() {
		_, _, startErr = w.Terminal().Start()
	}), "the editor reports it")
	assert.ErrorIs(t, startErr, noDisplay)
}

func TestRunReportsAWindowThatFailsLater(t *testing.T) {
	w := New(10, 2)
	lost := errors.New("lost")
	stop := make(chan struct{})
	t.Cleanup(func() { close(stop) })
	err := runWith(t, w, func() error {
		w.noteOpen()
		return lost
	}, func() {
		_, _, _ = w.Terminal().Start()
		<-stop
	})
	assert.ErrorIs(t, err, lost)
}

func TestTypedKeys(t *testing.T) {
	for _, tc := range []struct {
		name    string
		chars   string
		pressed []ebiten.Key
		want    []int
	}{
		{"Nothing", "", nil, nil},
		{"Characters", `é\字`, nil, []int{'é', '\\', '字'}},
		{"NoControlCharacters", "a\x01\r\x7fb", nil, []int{'a', 'b'}},
		{"Return", "", []ebiten.Key{ebiten.KeyEnter}, []int{terminal.CR}},
		{"KeypadEnter", "", []ebiten.Key{ebiten.KeyNumpadEnter}, []int{terminal.CR}},
		{"Backspace", "", []ebiten.Key{ebiten.KeyBackspace}, []int{terminal.DEL}},
		{"CharactersThenReturn", "ab", []ebiten.Key{ebiten.KeyB, ebiten.KeyEnter}, []int{'a', 'b', terminal.CR}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			justPressed := func(key ebiten.Key) bool { return slices.Contains(tc.pressed, key) }
			assert.Equal(t, tc.want, typedKeys([]rune(tc.chars), justPressed))
		})
	}
}

func TestPixelsPerPoint(t *testing.T) {
	assert.InDelta(t, 1, pixelsPerPoint("darwin"), 0)
	assert.InDelta(t, 96.0/72, pixelsPerPoint("linux"), 1e-9)
	assert.InDelta(t, 96.0/72, pixelsPerPoint("windows"), 1e-9)
}
