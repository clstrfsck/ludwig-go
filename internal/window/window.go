// Package window shows the editor in a window of its own, drawn with
// Ebitengine. The window shows a terminal.GridTerminal, which the editor
// draws on, and turns what is typed into keys for it.
//
// Only a program with a window may import this package. On Linux, Ebitengine
// makes a program need glibc, which the terminal editor must run without.
package window

import (
	"fmt"
	"image"
	"math"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"ludwig-go/internal/terminal"
)

// frameRetry is how long to wait for a frame before asking for it again.
const frameRetry = 50 * time.Millisecond

// margin keeps the text clear of the rounded corners of a window on macOS, in
// logical pixels.
const margin = 6

// Window is a window that shows a grid terminal.
type Window struct {
	grid     *terminal.GridTerminal
	settings Settings     // not changed once the window has been asked to open
	show     func() error // shows the window until it closes; tests replace it

	openAsked chan struct{}
	opened    chan error
	isOpen    sync.Once
	closing   atomic.Bool
	closed    atomic.Bool

	scheduleFrame func() // asks for a frame; tests replace it
	frameTimer    *time.Timer
	updatesWanted atomic.Int32 // see wake

	started bool // the first update has come

	document      atomic.Pointer[document]
	documentShown *document

	keyboard    *keyboard
	mouse       *mouse
	clipboard   clipboard
	repeatTimer *time.Timer
	// holdTimer asks for a frame while a drag is held still.
	holdTimer *time.Timer

	painter *painter
	scale   float64     // device pixels in each of the system's logical pixels
	screen  image.Point // its size, in the device's pixels
	drawn   atomic.Pointer[terminal.GridView]
	drawnOn image.Point // the size of the screen drawn was drawn on
}

// New returns a window. It opens when the editor starts its terminal, if Run
// is running.
func New(settings Settings) *Window {
	w := &Window{
		settings:  settings,
		openAsked: make(chan struct{}),
		opened:    make(chan error, 1),
	}
	w.show = w.runGame
	//lint:ignore SA1019 It wakes the window in the mode that waits for events.
	w.scheduleFrame = ebiten.ScheduleFrame
	w.frameTimer = time.AfterFunc(math.MaxInt64, w.retryFrame)
	w.frameTimer.Stop()
	w.grid = terminal.NewGridTerminal(gridWindow{w}, settings.Columns, settings.Rows)
	w.keyboard = &keyboard{
		press:      w.grid.PressKey,
		paste:      w.paste,
		copy:       w.grid.Copy,
		cut:        w.grid.Cut,
		mac:        runtime.GOOS == "darwin",
		repeatRate: systemRepeatRate,
	}
	w.mouse = newMouse(w.grid.PostMouse)
	w.clipboard = systemClipboard()
	w.repeatTimer = w.newFrameTimer()
	w.holdTimer = w.newFrameTimer()
	return w
}

// newFrameTimer returns a timer, not yet running, that asks for a frame.
func (w *Window) newFrameTimer() *time.Timer {
	timer := time.AfterFunc(math.MaxInt64, w.scheduleFrame)
	timer.Stop()
	return timer
}

// setTimer has timer run out at next if wanted is set, and otherwise stops it.
func setTimer(timer *time.Timer, now, next time.Time, wanted bool) {
	if wanted {
		timer.Reset(next.Sub(now))
	} else {
		timer.Stop()
	}
}

// Terminal returns the terminal the window shows.
func (w *Window) Terminal() *terminal.GridTerminal {
	return w.grid
}

// SetFont overrides the font's family, its size in points, or both, as in
// "JetBrains Mono 14". It must be called before the editor starts its
// terminal.
func (w *Window) SetFont(value string) error {
	return w.settings.setFont(value)
}

// SetSize overrides the size the window opens at, in characters and lines, as
// in "120x40". It must be called before the editor starts its terminal.
func (w *Window) SetSize(value string) error {
	if err := w.settings.setSize(value); err != nil {
		return err
	}
	w.grid.SetSize(w.settings.Columns, w.settings.Rows)
	return nil
}

// FontProblem returns what is wrong with the font the settings name, to show
// the user, or nil. It may be called once the editor's terminal has started.
func (w *Window) FontProblem() error {
	return w.painter.fonts.problem
}

// Run calls edit on a goroutine of its own and shows the window while it
// runs. It must be called on the main goroutine, which the window system
// needs. It returns once edit has. A window that cannot be opened is reported
// to the editor, as its terminal's error. If the window fails after it has
// opened, which Run reports on standard error, the editor is told to wind up,
// so that what was edited is kept.
func (w *Window) Run(edit func()) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		edit()
	}()
	select {
	case <-w.openAsked:
	case <-done:
		return
	}
	err := w.show()
	w.closed.Store(true)
	w.isOpen.Do(func() {
		w.opened <- fmt.Errorf("Cannot open a window: %w", err)
		err = nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "The window failed:", err)
		w.grid.HangUp()
	}
	// The editor may still be writing its files out.
	<-done
}

// requestFrame asks for a frame, and keeps asking until it is no longer needed.
func (w *Window) requestFrame() {
	w.scheduleFrame()
	w.frameTimer.Reset(frameRetry)
}

// retryFrame asks again for a frame that has not come. Ebitengine loses a
// request made while it is still opening the window, or while files are being
// dropped on it, and would then wait for the next event, such as a key.
func (w *Window) retryFrame() {
	waiting := w.closing.Load() || w.updatesWanted.Load() > 0 || w.grid.View() != w.drawn.Load()
	if waiting && !w.closed.Load() {
		w.requestFrame()
	}
}

// wake has the window look at what the system has done to it.
func (w *Window) wake() {
	// One update may have begun already, before there was anything to see.
	w.updatesWanted.Store(2)
	w.requestFrame()
}

// noteUpdate counts an update towards those that wake wants.
func (w *Window) noteUpdate() {
	if n := w.updatesWanted.Load(); n > 0 {
		w.updatesWanted.CompareAndSwap(n, n-1)
	}
}

// noteOpen tells the editor, the first time, that the window is open.
func (w *Window) noteOpen() {
	w.isOpen.Do(func() { w.opened <- nil })
}

// paste gives the editor the text on the clipboard, if there is any. The
// window waits for it, so that keys typed after it come after it.
func (w *Window) paste() {
	if text, ok := w.clipboard.readText(); ok {
		w.grid.Paste(text)
	}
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
	ebiten.SetWindowTitle(document{}.title())
	width, height := w.logicalSize(columns, rows)
	if m := ebiten.Monitor(); m != nil {
		monitorWidth, monitorHeight := m.Size()
		width, height = min(width, monitorWidth), min(height, monitorHeight)
	}
	ebiten.SetWindowSize(width, height)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	minWidth, minHeight := w.logicalSize(minColumns, minRows)
	ebiten.SetWindowSizeLimits(minWidth, minHeight, -1, -1)
	// The editor may have edits to ask about, and closes the window itself.
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetScreenClearedEveryFrame(false)
	//lint:ignore SA1019 Only this mode waits for events, so that an idle editor uses no CPU.
	ebiten.SetFPSMode(ebiten.FPSModeVsyncOffMinimum)
	// One update for each frame. At a fixed rate, a frame soon after another
	// has none, and a key pressed then would wait for the next event.
	ebiten.SetTPS(ebiten.SyncWithFPS)
	return ebiten.RunGameWithOptions(game{w}, &ebiten.RunGameOptions{
		X11ClassName:    "Ludwig",
		X11InstanceName: "ludwig-gui",
	})
}

// logicalSize returns the size of a window that just holds a grid, in logical
// pixels.
func (w *Window) logicalSize(columns, rows int) (width, height int) {
	size := w.painter.screenSize(columns, rows)
	return int(math.Ceil(float64(size.X) / w.scale)), int(math.Ceil(float64(size.Y) / w.scale))
}

// setScale sizes the text for a screen with the given scale.
func (w *Window) setScale(scale float64) error {
	if w.painter != nil && scale == w.scale {
		return nil
	}
	size := w.settings.FontPoints * pixelsPerPoint(runtime.GOOS) * scale
	if w.painter == nil {
		fonts, err := newFonts(w.settings.FontFamily)
		if err != nil {
			return err
		}
		w.painter = &painter{fonts: fonts}
	}
	w.painter.setSize(size)
	w.painter.margin = roundInt(margin * scale)
	w.scale = scale
	w.drawn.Store(nil)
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
	g.w.requestFrame()
}

// Beep is silent, as Ebitengine has no way to ring the system's bell.
func (g gridWindow) Beep() {}

func (g gridWindow) SetDocument(name string, edited bool) {
	g.w.document.Store(&document{name, edited})
}

// SetClipboard ignores a failure, as the editor does not expect to hear of
// one: a terminal does not report it.
func (g gridWindow) SetClipboard(text string) {
	_ = g.w.clipboard.writeText(text)
}

func (g gridWindow) Clipboard() (string, bool) {
	return g.w.clipboard.readText()
}

func (g gridWindow) Close() {
	g.w.closing.Store(true)
	g.Redraw()
}

// game is the window as Ebitengine sees it. Its methods are called on one
// goroutine.
type game struct{ w *Window }

func (g game) Update() error {
	g.w.noteOpen()
	g.w.noteUpdate()
	if !g.w.started {
		g.w.started = true
		setIcon()
		// Without it, some changes only show at the next key or movement.
		_ = wakeForTheSystem(g.w.wake)
		// Without it, only quitting from outside the window is slow.
		_ = onQuitRequest(g.w.grid.RequestClose)
	}
	if doc := g.w.document.Load(); doc != g.w.documentShown {
		g.w.documentShown = doc
		ebiten.SetWindowTitle(doc.title())
		markEdited(doc.edited)
	}
	if g.w.closing.Load() {
		return ebiten.Termination
	}
	if ebiten.IsWindowBeingClosed() {
		g.w.grid.RequestClose()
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
	// No event comes while a key is held, so the frame that repeats it has to
	// be asked for.
	repeat, repeating := g.w.keyboard.nextRepeat()
	setTimer(g.w.repeatTimer, now, repeat, repeating)
	g.w.readMouse(now)
	if dropped := ebiten.DroppedFiles(); dropped != nil {
		if names := droppedNames(dropped); len(names) > 0 {
			g.w.grid.RequestOpen(names...)
		}
	}
	return nil
}

func changeOf(button ebiten.MouseButton) buttonChange {
	return buttonChange{
		pressed:  inpututil.IsMouseButtonJustPressed(button),
		released: inpututil.IsMouseButtonJustReleased(button),
	}
}

func (w *Window) readMouse(now time.Time) {
	x, y := ebiten.CursorPosition()
	_, wheel := ebiten.Wheel()
	columns, rows := w.grid.Size()
	origin := w.painter.cellRect(0, 0, 1).Min
	w.mouse.read(mouseFrame{
		now:       now,
		at:        image.Pt(x, y).Sub(origin),
		primary:   changeOf(ebiten.MouseButtonLeft),
		secondary: changeOf(ebiten.MouseButtonRight),
		wheel:     wheel,
	}, image.Rectangle{Max: w.screen}.Sub(origin), image.Pt(w.painter.cellW, w.painter.cellH), columns, rows)
	hold, holding := w.mouse.nextHold()
	setTimer(w.holdTimer, now, hold, holding)
}

// Draw draws the grid only if it has changed, as Ebitengine keeps what was
// drawn before.
func (g game) Draw(screen *ebiten.Image) {
	view, size := g.w.grid.View(), screen.Bounds().Size()
	if view == g.w.drawn.Load() && size == g.w.drawnOn {
		return
	}
	g.w.painter.draw(screen, view)
	g.w.drawn.Store(view)
	g.w.drawnOn = size
}

// LayoutF makes the screen's pixels the device's own, so that text is sharp.
func (g game) LayoutF(width, height float64) (float64, float64) {
	if m := ebiten.Monitor(); m != nil {
		// Only making the first painter can fail, and runGame has made it.
		_ = g.w.setScale(m.DeviceScaleFactor())
	}
	width, height = math.Ceil(width*g.w.scale), math.Ceil(height*g.w.scale)
	g.w.setScreen(image.Pt(int(width), int(height)))
	return width, height
}

// setScreen gives the grid as many whole cells as fit on a screen of the given
// size.
func (w *Window) setScreen(size image.Point) {
	w.screen = size
	w.grid.Resize(w.painter.gridSize(size))
}

// Layout is not called, as there is a LayoutF.
func (g game) Layout(width, height int) (int, int) {
	return width, height
}
