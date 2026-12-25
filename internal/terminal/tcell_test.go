package terminal

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockTcell returns a tcell terminal drawing on a mock terminal of the
// given size, and the mock, to send it input.
func mockTcell(t *testing.T, width, height int) (*tcellTerminal, vt.MockTerm) {
	t.Helper()
	mock := vt.NewMockTerm(vt.MockOptSize{X: vt.Col(width), Y: vt.Row(height)})
	screen, err := newTcellScreen(mock)
	require.NoError(t, err)
	require.NoError(t, screen.Init())
	// Grapheme cluster mode, so that the mock adds a combining mark to the
	// character before it, as terminals do, rather than giving it a cell.
	_, err = mock.Write([]byte("\x1b[?2027h"))
	require.NoError(t, err)
	term := &tcellTerminal{}
	term.attach(screen)
	t.Cleanup(term.Stop)
	return term, mock
}

// rows returns what the terminal's cells hold, a string for each row with
// its trailing spaces removed.
func (t *tcellTerminal) rows() []string {
	width, height := t.screen.Size()
	var rows []string
	for y := range height {
		var b strings.Builder
		for x := 0; x < width; {
			str, _, w := t.screen.Get(x, y)
			b.WriteString(str)
			x += max(w, 1)
		}
		rows = append(rows, strings.TrimRight(b.String(), " "))
	}
	return rows
}

func TestTcellPrintsAtTheCursor(t *testing.T) {
	term, _ := mockTcell(t, 10, 3)
	term.MoveCursor(3, 2)
	term.Print("ab字c")
	assert.Equal(t, []string{"", "  ab字c", ""}, term.rows())
	x, y := term.CursorPos()
	assert.Equal(t, []int{8, 2}, []int{x, y}, "the wide character takes two columns")

	term.MoveCursor(9, 3)
	term.Print("xyz")
	assert.Equal(t, "        xy", term.rows()[2], "output stops at the edge")
}

func TestTcellMovesTheCursorByLudwigsWidths(t *testing.T) {
	for _, str := range []string{
		"e\u0301",              // a combining accent
		"\u2764\ufe0f",         // a heart with the emoji variation selector
		"\U0001F44D\U0001F3FD", // thumbs up with a skin tone
		"\U0001F1E6\U0001F1FA", // the flag of Australia, two regional indicators
		"\U0001F1E6",           // a regional indicator alone
		"a\u0897",              // a combining mark newer than tcell's tables
	} {
		term, _ := mockTcell(t, 20, 1)
		term.Print(str + "z")
		x, _ := term.CursorPos()
		assert.Equal(t, StringWidth(str)+2, x, "%+q", str)
		assert.Equal(t, "z", term.rows()[0][len(term.rows()[0])-1:], "%+q: the next character is drawn", str)
	}
}

func shown(term *tcellTerminal, mock vt.MockTerm) []string {
	term.Flush()
	size := mock.Backend().GetSize()
	var rows []string
	for y := range size.Y {
		var b strings.Builder
		wide := false
		for x := range size.X {
			c := mock.Backend().GetCell(vt.Coord{X: x, Y: y})
			switch {
			case c.W > 0:
				b.WriteString(c.C)
			case !wide:
				b.WriteString(" ") // a cell never written to
			}
			wide = c.W == 2
		}
		rows = append(rows, strings.TrimRight(b.String(), " "))
	}
	return rows
}

// The fake terminal of package ludwig draws the same cases alike; see
// TestFakeTerminalDrawsAtTheEdgesLikeTcell.
func TestTcellDrawsAtTheEdges(t *testing.T) {
	const long = "abcdefghijklmn"
	tests := []struct {
		name   string
		x, y   int
		draw   func(term *tcellTerminal)
		rows   []string
		cursor [2]int
	}{
		{"PrintPastTheEdgeIsDropped", 6, 2, func(term *tcellTerminal) { term.Print(long) },
			[]string{"", "     abcde", "", ""}, [2]int{11, 2}},
		{"PutCharPastTheEdgeIsDropped", 6, 2, func(term *tcellTerminal) {
			for _, ch := range long {
				term.PutChar(ch)
			}
		}, []string{"", "     abcde", "", ""}, [2]int{11, 2}},
		{"FillingTheBottomRowLeavesTheCursorPastTheEdge", 1, 4, func(term *tcellTerminal) { term.Print("0123456789") },
			[]string{"", "", "", "0123456789"}, [2]int{11, 4}},
		{"WideCharacterInTheLastColumnBlanksIt", 1, 2, func(term *tcellTerminal) {
			term.Print("0123456789")
			term.MoveCursor(10, 2)
			term.Print("字x")
		}, []string{"", "012345678", "", ""}, [2]int{11, 2}},
		{"WideCharacterFillingARow", 9, 2, func(term *tcellTerminal) { term.Print("字x") },
			[]string{"", "        字", "", ""}, [2]int{11, 2}},
		{"CombiningMarkPrintedAloneJoinsTheCharacterBefore", 3, 2, func(term *tcellTerminal) {
			term.Print("a")
			term.Print("\u0301")
		}, []string{"", "  a\u0301", "", ""}, [2]int{4, 2}},
		{"CombiningMarkPrintedAloneJoinsAWideCharacter", 1, 1, func(term *tcellTerminal) {
			term.Print("字")
			term.PutChar('\u0301')
		}, []string{"字\u0301", "", "", ""}, [2]int{3, 1}},
		{"CombiningMarkAtTheEdgeJoinsTheLastCharacter", 1, 1, func(term *tcellTerminal) {
			term.Print("0123456789")
			term.Print("\u0301")
		}, []string{"0123456789\u0301", "", "", ""}, [2]int{11, 1}},
		{"DrawingOverTheRightHalfOfAWideCharacterBlanksTheLeft", 1, 1, func(term *tcellTerminal) {
			term.Print("字字")
			term.MoveCursor(2, 1)
			term.Print("x")
		}, []string{" x字", "", "", ""}, [2]int{3, 1}},
		{"DrawingOverTheLeftHalfOfAWideCharacterBlanksTheRight", 1, 1, func(term *tcellTerminal) {
			term.Print("字字")
			term.MoveCursor(3, 1)
			term.Print("x")
		}, []string{"字x", "", "", ""}, [2]int{4, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			term, mock := mockTcell(t, 10, 4)
			term.MoveCursor(tt.x, tt.y)
			tt.draw(term)
			assert.Equal(t, tt.rows, shown(term, mock))
			x, y := term.CursorPos()
			assert.Equal(t, tt.cursor, [2]int{x, y}, "cursor")
		})
	}
}

func TestTcellClears(t *testing.T) {
	term, _ := mockTcell(t, 6, 3)
	for y := 1; y <= 3; y++ {
		term.MoveCursor(1, y)
		term.Print("abcdef")
	}
	term.MoveCursor(3, 2)
	term.ClearToEOL()
	assert.Equal(t, []string{"abcdef", "ab", "abcdef"}, term.rows())
	term.MoveCursor(2, 1)
	term.ClearToEOS()
	assert.Equal(t, []string{"a", "", ""}, term.rows())
}

func TestTcellInsertsAndDeletesLines(t *testing.T) {
	term, _ := mockTcell(t, 6, 4)
	for y, s := range []string{"one", "two字", "three", "four"} {
		term.MoveCursor(1, y+1)
		term.Print(s)
	}
	term.MoveCursor(1, 2)
	term.InsertLines(1)
	assert.Equal(t, []string{"one", "", "two字", "three"}, term.rows())
	term.DeleteLines(2)
	assert.Equal(t, []string{"one", "three", "", ""}, term.rows())
	term.Scroll(1)
	assert.Equal(t, []string{"three", "", "", ""}, term.rows())
}

func TestTcellInsertsCharacters(t *testing.T) {
	term, _ := mockTcell(t, 8, 1)
	term.Print("abc字de")
	term.MoveCursor(2, 1)
	term.InsertChars(2)
	assert.Equal(t, "a  bc字d", term.rows()[0], "a wide character cut in two at the edge is left out")
}

func TestTcellLentTerminalComesBackAsItWas(t *testing.T) {
	term, mock := mockTcell(t, 10, 2)
	term.Print("ab字")
	term.Flush()
	reclaim := term.Lend()
	reclaim()
	assert.Equal(t, []string{"ab字", ""}, shown(term, mock))
}

func TestTcellStyles(t *testing.T) {
	term, _ := mockTcell(t, 8, 1)
	term.styles = append(term.styles, tcell.StyleDefault.Foreground(tcell.PaletteColor(2)).Italic(true))
	term.SetStyle(1)
	term.Print("a")
	term.SetAttr(attrReverse)
	term.Print("b")
	term.SetAttr(AttrNormal)
	term.SetStyle(0)
	term.Print("c")

	_, a, _ := term.screen.Get(0, 0)
	_, b, _ := term.screen.Get(1, 0)
	_, c, _ := term.screen.Get(2, 0)
	assert.Equal(t, tcell.PaletteColor(2), a.GetForeground())
	assert.True(t, a.HasItalic())
	assert.True(t, b.HasReverse() && b.HasItalic(), "reverse is added to the style, so a stand-in keeps its colour")
	assert.Equal(t, term.blank, c)
}

// readKeys returns the next n keys the terminal reads.
func readKeys(t *testing.T, term *tcellTerminal, n int) []int {
	t.Helper()
	var keys []int
	done := make(chan struct{})
	go func() {
		for range n {
			keys = append(keys, term.keys.wait())
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("read only %v", keys)
	}
	return keys
}

func TestTcellReadsKeysAsNcursesReportsThem(t *testing.T) {
	term, mock := mockTcell(t, 10, 2)
	mock.SendRaw([]byte("a\x08\x7f\x01\t\r\x1b[A\x1b[1;2P\x1b[6~é"))
	assert.Equal(t, []int{
		'a', BS, DEL, 1, '\t', '\r',
		namedKey(t, "UP-ARROW"),
		namedKey(t, "SHIFT-FUNCTION-1"),
		namedKey(t, "PAGE-DOWN"),
		'é',
	}, readKeys(t, term, 10))
}

func TestTcellInterruptTypedWhileACommandRuns(t *testing.T) {
	ClearInterrupt()
	t.Cleanup(ClearInterrupt)
	term, mock := mockTcell(t, 10, 2)
	mock.SendRaw([]byte{byte(interruptChar)})
	assert.Eventually(t, Interrupted, 2*time.Second, time.Millisecond,
		"with nothing waiting for a key, the interrupt character interrupts at once")
	assert.False(t, term.KeyPending(), "and is not a key")

	ClearInterrupt()
	go func() {
		for !term.keys.waiting.Load() {
			time.Sleep(time.Millisecond)
		}
		mock.SendRaw([]byte{byte(interruptChar)})
	}()
	assert.Equal(t, []int{interruptChar}, readKeys(t, term, 1), "typed at a prompt, it is a key")
	assert.False(t, Interrupted())
}

func TestTcellKeys(t *testing.T) {
	for _, tc := range []struct {
		ev   *tcell.EventKey
		want []int
	}{
		{tcell.NewEventKey(tcell.KeyRune, "ж", tcell.ModNone), []int{'ж'}},
		{tcell.NewEventKey(tcell.KeyRune, "x", tcell.ModAlt), []int{escapeKey, 'x'}},
		{tcell.NewEventKey(tcell.KeyCtrlZ, "", tcell.ModCtrl), []int{26}},
		{tcell.NewEventKey(tcell.KeyRune, "]", tcell.ModCtrl), []int{0x1d}},
		{tcell.NewEventKey(tcell.KeyF5, "", tcell.ModCtrl), []int{namedKey(t, "FUNCTION-29")}},
		{tcell.NewEventKey(tcell.KeyLeft, "", tcell.ModShift), []int{namedKey(t, "SHIFT-LEFT")}},
		{tcell.NewEventKey(tcell.KeyLeft, "", tcell.ModCtrl), nil},
		{tcell.NewEventKey(tcell.KeyF64, "", tcell.ModNone), nil},
	} {
		assert.Equal(t, tc.want, tcellKeys(tc.ev), "%s", tc.ev.Name())
	}
}

func TestGetKey(t *testing.T) {
	ClearInterrupt()
	t.Cleanup(ClearInterrupt)
	term, mock := mockTcell(t, 10, 2)
	old := Use(term)
	t.Cleanup(func() { Use(old) })
	var waits int
	var read []int
	SetKeyHooks(KeyHooks{BeforeWait: func() { waits++ }, AfterRead: func(key int) { read = append(read, key) }})
	t.Cleanup(func() { SetKeyHooks(KeyHooks{}) })

	term.Print("ab")
	mock.SendRaw([]byte("x"))
	assert.Equal(t, int('x'), GetKey())
	assert.Equal(t, []string{"ab", ""}, shown(term, mock), "what was drawn is shown before waiting")

	term.keys.push(interruptChar)
	assert.Equal(t, 0, GetKey(), "the interrupt character is not returned")
	assert.True(t, Interrupted(), "but interrupts")
	waitsSoFar := waits
	assert.Equal(t, 0, GetKey(), "with an interrupt pending, GetKey returns at once")
	assert.Equal(t, waitsSoFar, waits, "without waiting")
	ClearInterrupt()

	TtWinChanged = false
	t.Cleanup(func() { TtWinChanged = false })
	term.keys.push(specialKey(cursesKeyResize))
	assert.Equal(t, namedKey(t, "WINDOW-RESIZE-EVENT"), GetKey())
	assert.True(t, TtWinChanged)

	assert.Equal(t, 3, waits)
	assert.Equal(t, []int{'x', interruptChar, specialKey(cursesKeyResize)}, read)
}

func TestTcellMouse(t *testing.T) {
	term, _ := mockTcell(t, 20, 5)

	term.handleEvent(tcell.NewEventMouse(3, 1, tcell.Button1, 0))
	assert.False(t, term.KeyPending(), "pressing the button is not yet a click")
	term.handleEvent(tcell.NewEventMouse(7, 2, tcell.ButtonNone, 0))
	term.handleEvent(tcell.NewEventMouse(1, 0, tcell.WheelDown, 0))
	term.handleEvent(tcell.NewEventMouse(1, 0, tcell.WheelUp, 0))
	term.handleEvent(tcell.NewEventMouse(4, 4, tcell.Button2, 0))
	term.handleEvent(tcell.NewEventMouse(4, 4, tcell.ButtonNone, 0))

	var events []Mouse
	for term.KeyPending() {
		require.Equal(t, MouseKey, term.ReadKey())
		events = append(events, term.Mouse())
	}
	assert.Equal(t, []Mouse{{X: 8, Y: 3}, {X: 2, Y: 1, Wheel: 1}, {X: 2, Y: 1, Wheel: -1}}, events,
		"a click is where the button is let go, and other buttons are ignored")
}

func TestTcellMouseKeyPutBackKeepsItsEvent(t *testing.T) {
	term, _ := mockTcell(t, 20, 5)
	term.handleEvent(tcell.NewEventMouse(1, 1, tcell.WheelDown, 0))
	require.Equal(t, MouseKey, term.ReadKey())

	term.UngetKey(MouseKey)
	term.keys.mouse = Mouse{}

	require.Equal(t, MouseKey, term.ReadKey())
	assert.Equal(t, Mouse{X: 2, Y: 2, Wheel: 1}, term.Mouse())
}

func TestTcellIgnoresTheMouseDuringAPaste(t *testing.T) {
	term, _ := mockTcell(t, 20, 5)
	term.handleEvent(tcell.NewEventPaste(true))
	term.handleEvent(tcell.NewEventMouse(1, 1, tcell.WheelDown, 0))
	term.handleEvent(tcell.NewEventPaste(false))

	require.Equal(t, PasteKey, term.ReadKey())
	assert.False(t, term.KeyPending())
}
