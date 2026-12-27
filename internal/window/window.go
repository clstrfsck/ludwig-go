// Package window shows the editor in a window of its own, drawn with
// Ebitengine. The window shows a terminal.GridTerminal, which the editor
// draws on, and turns what is typed into keys for it.
//
// Only a program with a window may import this package. On Linux, Ebitengine
// makes a program need glibc, which the terminal editor must run without.
package window

import (
	"fmt"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"ludwig-go/internal/terminal"
)

const defaultFontPoints = 14

// Window is a window that shows a grid terminal.
type Window struct {
	grid *terminal.GridTerminal
	show func() error // shows the window until it closes; tests replace it

	openAsked chan struct{}
	opened    chan error
	isOpen    sync.Once
	closing   atomic.Bool

	keyboard    *keyboard
	repeatTimer *time.Timer

	painter *painter
	scale   float64 // device pixels in each of the system's logical pixels
	drawn   *terminal.GridView
	drawnW  int
	drawnH  int
}

// New returns a window for a grid of the given size in characters. It opens
// when the editor starts its terminal, if Run is running.
func New(width, height int) *Window {
	w := &Window{
		openAsked: make(chan struct{}),
		opened:    make(chan error, 1),
	}
	w.show = w.runGame
	w.grid = terminal.NewGridTerminal(gridWindow{w}, width, height)
	w.keyboard = &keyboard{
		press:       w.grid.PressKey,
		optionTypes: runtime.GOOS == "darwin",
		repeatRate:  systemRepeatRate,
	}
	w.repeatTimer = time.AfterFunc(math.MaxInt64, gridWindow{w}.Redraw)
	w.repeatTimer.Stop()
	return w
}

// Terminal returns the terminal the window shows.
func (w *Window) Terminal() *terminal.GridTerminal {
	return w.grid
}

// Run calls edit on a goroutine of its own and shows the window while it
// runs. It must be called on the main goroutine, which the window system
// needs. It returns once edit has, or with an error if the window fails
// after it has opened. A window that cannot be opened is reported to the
// editor, as its terminal's error.
func (w *Window) Run(edit func()) error {
	done := make(chan struct{})
	go func() {
		defer close(done)
		edit()
	}()
	select {
	case <-w.openAsked:
	case <-done:
		return nil
	}
	err := w.show()
	w.isOpen.Do(func() {
		w.opened <- fmt.Errorf("Cannot open a window: %w", err)
		err = nil
	})
	if err != nil {
		return fmt.Errorf("The window failed: %w", err)
	}
	// The editor may still be writing its files out.
	<-done
	return nil
}

// noteOpen tells the editor, the first time, that the window is open.
func (w *Window) noteOpen() {
	w.isOpen.Do(func() { w.opened <- nil })
}

func (w *Window) runGame() error {
	scale := 1.0
	if m := ebiten.Monitor(); m != nil {
		scale = m.DeviceScaleFactor()
	}
	if err := w.setScale(scale); err != nil {
		return err
	}
	columns, rows := w.grid.Size()
	ebiten.SetWindowTitle("Ludwig")
	ebiten.SetWindowSize(
		int(math.Ceil(float64(columns*w.painter.cellW)/scale)),
		int(math.Ceil(float64(rows*w.painter.cellH)/scale)),
	)
	// The window does not close when asked to, as that would lose what has
	// been edited.
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetScreenClearedEveryFrame(false)
	//lint:ignore SA1019 Only this mode waits for an event before each frame, so that an idle editor uses no CPU.
	ebiten.SetFPSMode(ebiten.FPSModeVsyncOffMinimum)
	// One update for each frame. At a fixed rate, a frame soon after another
	// has none, and a key pressed then would wait for the next event.
	ebiten.SetTPS(ebiten.SyncWithFPS)
	return ebiten.RunGameWithOptions(game{w}, &ebiten.RunGameOptions{
		X11ClassName:    "Ludwig",
		X11InstanceName: "ludwig-gui",
	})
}

// setScale sizes the text for a screen with the given scale.
func (w *Window) setScale(scale float64) error {
	if w.painter != nil && scale == w.scale {
		return nil
	}
	size := defaultFontPoints * pixelsPerPoint(runtime.GOOS) * scale
	if w.painter == nil {
		fonts, err := newFonts()
		if err != nil {
			return err
		}
		w.painter = &painter{fonts: fonts}
	}
	w.painter.setSize(size)
	w.scale = scale
	w.drawn = nil
	return nil
}

// pixelsPerPoint returns how many logical pixels other applications on the
// system goos count as a point.
func pixelsPerPoint(goos string) float64 {
	if goos == "darwin" {
		return 1
	}
	return 4.0 / 3
}

// gridWindow is the window as its grid sees it. Its methods are called on
// the editor's goroutine.
type gridWindow struct{ w *Window }

func (g gridWindow) Open() error {
	close(g.w.openAsked)
	return <-g.w.opened
}

func (g gridWindow) Redraw() {
	//lint:ignore SA1019 It wakes the window in the mode that waits for events.
	ebiten.ScheduleFrame()
}

// Beep is silent, as Ebitengine has no way to ring the system's bell.
func (g gridWindow) Beep() {}

// SetClipboard does nothing: the window has no access to the clipboard.
func (g gridWindow) SetClipboard(string) {}

func (g gridWindow) Close() {
	g.w.closing.Store(true)
	g.Redraw()
}

// game is the window as Ebitengine sees it. Its methods are called on one
// goroutine.
type game struct{ w *Window }

func (g game) Update() error {
	g.w.noteOpen()
	if g.w.closing.Load() {
		return ebiten.Termination
	}
	now := time.Now()
	g.w.keyboard.read(keyFrame{
		now:      now,
		chars:    ebiten.AppendInputChars(nil),
		pressed:  inpututil.AppendJustPressedKeys(nil),
		down:     ebiten.IsKeyPressed,
		released: inpututil.IsKeyJustReleased,
		name:     ebiten.KeyName,
		numLock:  ebiten.IsNumLockOn(),
	})
	if repeat, ok := g.w.keyboard.nextRepeat(); ok {
		// No event comes while a key is held, so the frame that repeats it
		// has to be asked for.
		g.w.repeatTimer.Reset(repeat.Sub(now))
	} else {
		g.w.repeatTimer.Stop()
	}
	return nil
}

// Draw draws the grid only if it has changed, as Ebitengine keeps what was
// drawn before.
func (g game) Draw(screen *ebiten.Image) {
	view, size := g.w.grid.View(), screen.Bounds().Size()
	if view == g.w.drawn && size.X == g.w.drawnW && size.Y == g.w.drawnH {
		return
	}
	g.w.painter.draw(screen, view)
	g.w.drawn, g.w.drawnW, g.w.drawnH = view, size.X, size.Y
}

// LayoutF makes the screen's pixels the device's own, so that text is sharp.
func (g game) LayoutF(width, height float64) (float64, float64) {
	if m := ebiten.Monitor(); m != nil {
		// Only making the first painter can fail, and runGame has made it.
		_ = g.w.setScale(m.DeviceScaleFactor())
	}
	return math.Ceil(width * g.w.scale), math.Ceil(height * g.w.scale)
}

// Layout is not called, as there is a LayoutF.
func (g game) Layout(width, height int) (int, int) {
	return width, height
}
