package terminal

import (
	"fmt"
	"strings"
	"sync"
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

// unwatchedTcell is mockTcell for a test that hands the terminal its events
// itself: the goroutine that would read them is stopped, so that the test
// is the only caller of handleEvent, as that goroutine is in the editor.
func unwatchedTcell(t *testing.T, width, height int) (*tcellTerminal, vt.MockTerm) {
	t.Helper()
	term, mock := mockTcell(t, width, height)
	close(term.stop)
	term.watched.Wait()
	term.stop = make(chan struct{})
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
		"a\u00a0",              // a no-break space
		"a\u00ad",              // a soft hyphen
		"a\u2009",              // a thin space
		"a\u3000",              // an ideographic space, which is wide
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
	reclaim, err := term.Lend()
	require.NoError(t, err)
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

func TestTcellReadsKeys(t *testing.T) {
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

func TestTcellReadsControlShiftLetters(t *testing.T) {
	var reports []byte
	var want []int
	for i := range 26 {
		if 'A'+i == 'C' || 'A'+i == 'Z' {
			// The watcher takes these as the interrupt and suspend when no
			// key is wanted, as it does CTRL/C and CTRL/Z.
			continue
		}
		name := namedKey(t, "CONTROL-SHIFT-"+string(rune('A'+i)))
		// The CSI u form, as kitty sends it, and xterm's modifyOtherKeys form.
		reports = fmt.Appendf(reports, "\x1b[%d;6u\x1b[27;6;%d~", 'a'+i, 'A'+i)
		want = append(want, name, name)
	}
	term, mock := mockTcell(t, 10, 2)
	mock.SendRaw(reports)
	assert.Equal(t, want, readKeys(t, term, len(want)))
}

func TestTcellReadsModifiedReturnAndTab(t *testing.T) {
	term, mock := mockTcell(t, 10, 2)
	// Each in the CSI u form, then xterm's modifyOtherKeys form.
	mock.SendRaw([]byte("\x1b[13;2u\x1b[27;2;13~\x1b[13;5u\x1b[27;5;13~\x1b[9;5u\x1b[27;5;9~\x1b[13;3u"))
	shiftReturn, controlReturn, controlTab := namedKey(t, "SHIFT-RETURN"), namedKey(t, "CONTROL-RETURN"), namedKey(t, "CONTROL-TAB")
	assert.Equal(t, []int{
		shiftReturn, shiftReturn, controlReturn, controlReturn, controlTab, controlTab,
		ESC, '\r',
	}, readKeys(t, term, 8))
}

func TestTcellReturnAndTabStayPlain(t *testing.T) {
	term, mock := mockTcell(t, 10, 2)
	mock.SendRaw([]byte("\r\t\n\x1b[13u\x1b[105;5u\x1b[109;5u\x1b[27;5;105~\x1b[13;6u\x1b[9;2u"))
	assert.Equal(t, []int{
		'\r', '\t', '\n', '\r', '\t', '\r', '\t', '\r', namedKey(t, "BACK-TAB"),
	}, readKeys(t, term, 9), "CTRL with I and M is TAB and RETURN, and CTRL and Shift with RETURN is RETURN")
}

func TestTcellControlShiftReportedWithoutShift(t *testing.T) {
	term, mock := mockTcell(t, 10, 2)
	mock.SendRaw([]byte("\x01\x1b[97;5u\x1b[105;5u\x1b[97;7u\x1b[91;6u\x1b[45;5u"))
	assert.Equal(t, []int{1, 1, '\t', ESC, 1, ESC, 0x1f}, readKeys(t, term, 7),
		"CTRL alone, CTRL and Alt, and CTRL and Shift with a character that is not a letter, are as before")
}

func TestTcellReadsModifyOtherKeysAsLegacyKeys(t *testing.T) {
	// What xterm sends in modifyOtherKeys mode 2 for keys that send a byte
	// otherwise, and the byte. CTRL/C and CTRL/Z are left out, as the
	// watcher takes them as the interrupt and suspend when no key is wanted.
	cases := []struct {
		report string
		want   int
	}{
		{"\x1b[27;5;104~", BS}, {"\x1b[27;5;105~", '\t'},
		{"\x1b[27;5;106~", NL}, {"\x1b[27;5;109~", CR},
		{"\x1b[27;5;91~", ESC}, {"\x1b[27;5;32~", 0}, {"\x1b[27;6;64~", 0},
		{"\x1b[27;6;94~", 0x1e}, {"\x1b[27;6;95~", 0x1f}, {"\x1b[27;5;50~", 0},
		{"\x1b[27;5;54~", 0x1e}, {"\x1b[27;5;47~", 0x1f}, {"\x1b[27;5;45~", 0x1f},
		{"\x1b[27;5;49~", '1'},
		{"\x1b[27;5;27~", ESC}, {"\x1b[27;2;32~", ' '}, {"\x1b[27;2;127~", DEL},
		{"\x1b[27;6;9~", namedKey(t, "BACK-TAB")},
	}
	var reports []byte
	var want []int
	for _, c := range cases {
		reports = append(reports, c.report...)
		want = append(want, c.want)
	}
	term, mock := mockTcell(t, 10, 2)
	mock.SendRaw(reports)
	assert.Equal(t, want, readKeys(t, term, len(want)))
}

func TestTcellReadsKittyReportsAsLegacyKeys(t *testing.T) {
	// What a terminal sends with the Kitty protocol's disambiguation, for
	// keys that send a byte, or Escape and a byte, otherwise.
	cases := []struct {
		report string
		want   []int
	}{
		{"\x1b[27u", []int{ESC}}, {"\x1b[97;5u", []int{1}}, {"\x1b[105;5u", []int{'\t'}},
		{"\x1b[91;5u", []int{ESC}}, {"\x1b[127;5u", []int{BS}},
		{"\x1b[120;3u", []int{ESC, 'x'}}, {"\x1b[97;4u", []int{ESC, 'A'}},
		{"\x1b[233;4u", []int{ESC, 'É'}}, {"\x1b[97;7u", []int{ESC, 1}},
		{"\x1b[13;3u", []int{ESC, CR}}, {"\x1b[1;3A", []int{ESC, namedKey(t, "UP-ARROW")}},
		{"\x1b[1;5P", []int{namedKey(t, "CONTROL-FUNCTION-1")}},
	}
	var reports []byte
	var want []int
	for _, c := range cases {
		reports = append(reports, c.report...)
		want = append(want, c.want...)
	}
	term, mock := mockTcell(t, 10, 2)
	mock.SendRaw(reports)
	assert.Equal(t, want, readKeys(t, term, len(want)))
}

func TestTcellReadsSpecialKeysWithModifiers(t *testing.T) {
	cases := []struct{ report, name string }{
		{"\x1b[1;5A", "CONTROL-UP"}, {"\x1b[1;5B", "CONTROL-DOWN"},
		{"\x1b[1;5C", "CONTROL-RIGHT"}, {"\x1b[1;5D", "CONTROL-LEFT"},
		{"\x1b[1;5H", "CONTROL-HOME"}, {"\x1b[1;5F", "CONTROL-END"},
		{"\x1b[2;5~", "CONTROL-INSERT-CHAR"}, {"\x1b[3;5~", "CONTROL-DELETE-CHAR"},
		{"\x1b[5;5~", "CONTROL-PAGE-UP"}, {"\x1b[6;5~", "CONTROL-PAGE-DOWN"},
		{"\x1b[5;2~", "SHIFT-PAGE-UP"}, {"\x1b[6;2~", "SHIFT-PAGE-DOWN"},
		{"\x1b[5;6~", "SHIFT-PAGE-UP"}, {"\x1b[1;6D", "SHIFT-LEFT"},
		{"\x1b[57362u", "PAUSE"}, {"\x1b[57363u", "MENU"},
		{"\x1b[E", "KEYPAD-CENTER"}, {"\x1bOu", "KEYPAD-CENTER"}, {"\x1b[57427u", "KEYPAD-CENTER"},
	}
	term, mock := mockTcell(t, 10, 2)
	for _, c := range cases {
		mock.SendRaw([]byte(c.report))
		assert.Equal(t, []int{namedKey(t, c.name)}, readKeys(t, term, 1), "%q", c.report)
	}
}

func TestTcellIgnoresKittyKeysWithoutNames(t *testing.T) {
	term, mock := mockTcell(t, 10, 2)
	mock.SendRaw([]byte("\x1b[57428u\x1b[57439;3u\x1b[57454ua\ue0a0"))
	assert.Equal(t, []int{'a', 0xe0a0}, readKeys(t, term, 2),
		"media keys do nothing, but other private use characters can be typed")

	mock.SendRaw([]byte("\x1b[200~\ue054\x1b[201~"))
	assert.Equal(t, []int{PasteKey}, readKeys(t, term, 1))
	assert.Equal(t, "\ue054", term.Pasted().Text, "a paste keeps every character")
}

// recordingTty is a terminal that keeps what is written to it.
type recordingTty struct {
	tcell.Tty
	mu      sync.Mutex
	written strings.Builder
}

func (r *recordingTty) Write(b []byte) (int, error) {
	r.mu.Lock()
	r.written.Write(b)
	r.mu.Unlock()
	return r.Tty.Write(b)
}

func (r *recordingTty) take() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.written.String()
	r.written.Reset()
	return s
}

const kittyOn, kittyOff = "\x1b[=1u", "\x1b[=0u"

func TestTcellAsksForKeyReportsWhileItHasTheScreen(t *testing.T) {
	t.Setenv(keyboardProtocolEnv, "")
	tty := &recordingTty{Tty: vt.NewMockTerm(vt.MockOptSize{X: 10, Y: 2})}
	screen, err := newTcellScreen(tty)
	require.NoError(t, err)
	require.NoError(t, screen.Init())
	term := &tcellTerminal{}
	term.attach(screen)
	written := tty.take()
	assert.Contains(t, written, kittyOn, "both are asked for once the screen is up")
	assert.Contains(t, written, modifyOtherKeysOn)

	reclaim, err := term.Lend()
	require.NoError(t, err)
	written = tty.take()
	assert.Contains(t, written, kittyOff, "and neither while the terminal is lent")
	assert.Contains(t, written, modifyOtherKeysOff)
	reclaim()
	written = tty.take()
	assert.Contains(t, written, kittyOn, "and both again when it comes back")
	assert.Contains(t, written, modifyOtherKeysOn)

	term.Stop()
	written = tty.take()
	assert.Contains(t, written, kittyOff, "and neither once stopped")
	assert.Contains(t, written, modifyOtherKeysOff)
}

func TestTcellLeavesTheKeyboardProtocolToTheUsersChoice(t *testing.T) {
	for _, tc := range []struct {
		protocol string
		on, off  []string // asked for, once each, and ended
		never    []string
	}{
		{"legacy", nil, nil, []string{kittyOn, modifyOtherKeysOn}},
		{"kitty", []string{kittyOn}, []string{kittyOff}, []string{modifyOtherKeysOn}},
		// tcell asks for modifyOtherKeys itself, and Ludwig adds nothing.
		{"xterm", []string{modifyOtherKeysOn}, []string{modifyOtherKeysOff}, []string{kittyOn}},
	} {
		t.Run(tc.protocol, func(t *testing.T) {
			t.Setenv(keyboardProtocolEnv, tc.protocol)
			tty := &recordingTty{Tty: vt.NewMockTerm(vt.MockOptSize{X: 10, Y: 2})}
			screen, err := newTcellScreen(tty)
			require.NoError(t, err)
			require.NoError(t, screen.Init())
			term := &tcellTerminal{}
			term.attach(screen)
			check := func(written string, want []string, when string) {
				t.Helper()
				for _, request := range want {
					assert.Equal(t, 1, strings.Count(written, request), "%q %s", request, when)
				}
				for _, request := range tc.never {
					assert.NotContains(t, written, request, when)
				}
			}
			check(tty.take(), tc.on, "at start")
			reclaim, err := term.Lend()
			require.NoError(t, err)
			check(tty.take(), tc.off, "when lent")
			reclaim()
			check(tty.take(), tc.on, "when back")
			term.Stop()
			check(tty.take(), tc.off, "when stopped")
		})
	}
}

func TestTcellSuspendTypedWhileACommandRuns(t *testing.T) {
	term, _ := unwatchedTcell(t, 10, 2)
	old := Use(term)
	t.Cleanup(func() {
		Use(old)
		SetKeySuspends(nil)
		suspendRequested.Store(false)
	})
	typeControlZ := func() { term.handleEvent(tcell.NewEventKey(tcell.KeyCtrlZ, "", tcell.ModCtrl)) }

	typeControlZ()
	assert.True(t, suspendRequested.Load(), "until told what suspends, the suspend character does")
	assert.False(t, term.KeyPending(), "and is not a key")
	suspendRequested.Store(false)

	suspends := false
	SetKeySuspends(func(key int) bool { return key != suspendChar || suspends })
	term.keys.push('x')
	require.Equal(t, int('x'), GetKey())
	typeControlZ()
	assert.False(t, suspendRequested.Load(), "bound to another command, it does not suspend")
	require.True(t, term.KeyPending(), "but waits as a key")
	assert.Equal(t, suspendChar, GetKey(), "to be read once the command is done")

	suspends = true
	term.keys.push('y')
	require.Equal(t, int('y'), GetKey())
	typeControlZ()
	assert.True(t, suspendRequested.Load(), "bound back, it suspends again")
	assert.False(t, term.KeyPending())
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

func TestTcellControlShiftCInterruptsWhileACommandRuns(t *testing.T) {
	ClearInterrupt()
	t.Cleanup(ClearInterrupt)
	term, mock := mockTcell(t, 10, 2)
	mock.SendRaw([]byte("\x1b[27;6;67~"))
	assert.Eventually(t, Interrupted, 2*time.Second, time.Millisecond,
		"CTRL and Shift with C interrupts, as the byte it sends without reports does")
	assert.False(t, term.KeyPending())
}

func TestTcellKeys(t *testing.T) {
	for _, tc := range []struct {
		ev   *tcell.EventKey
		want []int
	}{
		{tcell.NewEventKey(tcell.KeyRune, "ж", tcell.ModNone), []int{'ж'}},
		{tcell.NewEventKey(tcell.KeyRune, "x", tcell.ModAlt), []int{ESC, 'x'}},
		{tcell.NewEventKey(tcell.KeyCtrlZ, "", tcell.ModCtrl), []int{26}},
		{tcell.NewEventKey(tcell.KeyRune, "]", tcell.ModCtrl), []int{0x1d}},
		{tcell.NewEventKey(tcell.KeyRune, "2", tcell.ModCtrl), []int{0}},
		{tcell.NewEventKey(tcell.KeyRune, "3", tcell.ModCtrl), []int{ESC}},
		{tcell.NewEventKey(tcell.KeyRune, "6", tcell.ModCtrl), []int{0x1e}},
		{tcell.NewEventKey(tcell.KeyRune, "7", tcell.ModCtrl), []int{0x1f}},
		{tcell.NewEventKey(tcell.KeyRune, "8", tcell.ModCtrl), []int{DEL}},
		{tcell.NewEventKey(tcell.KeyRune, "/", tcell.ModCtrl), []int{0x1f}},
		{tcell.NewEventKey(tcell.KeyRune, "-", tcell.ModCtrl), []int{0x1f}},
		{tcell.NewEventKey(tcell.KeyRune, "?", tcell.ModCtrl|tcell.ModShift), []int{DEL}},
		{tcell.NewEventKey(tcell.KeyRune, "1", tcell.ModCtrl), []int{'1'}},
		{tcell.NewEventKey(tcell.KeyRune, "é", tcell.ModCtrl), []int{'é'}},
		{tcell.NewEventKey(tcell.KeyBacktab, "", tcell.ModCtrl), []int{namedKey(t, "BACK-TAB")}},
		{tcell.NewEventKey(tcell.KeyRune, "q", tcell.ModCtrl|tcell.ModShift), []int{namedKey(t, "CONTROL-SHIFT-Q")}},
		{tcell.NewEventKey(tcell.KeyRune, "Q", tcell.ModCtrl|tcell.ModShift|tcell.ModAlt), []int{ESC, namedKey(t, "CONTROL-SHIFT-Q")}},
		{tcell.NewEventKey(tcell.KeyCtrlQ, "", tcell.ModCtrl|tcell.ModShift), []int{namedKey(t, "CONTROL-SHIFT-Q")}},
		{tcell.NewEventKey(tcell.KeyF5, "", tcell.ModCtrl), []int{namedKey(t, "CONTROL-FUNCTION-5")}},
		{tcell.NewEventKey(tcell.KeyF1, "", tcell.ModCtrl|tcell.ModShift), []int{namedKey(t, "CONTROL-SHIFT-FUNCTION-1")}},
		{tcell.NewEventKey(tcell.KeyLeft, "", tcell.ModShift), []int{namedKey(t, "SHIFT-LEFT")}},
		{tcell.NewEventKey(tcell.KeyLeft, "", tcell.ModCtrl), []int{namedKey(t, "CONTROL-LEFT")}},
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
	term.keys.push(keyResize)
	assert.Equal(t, namedKey(t, "WINDOW-RESIZE-EVENT"), GetKey())
	assert.True(t, TtWinChanged)

	assert.Equal(t, 3, waits)
	assert.Equal(t, []int{'x', interruptChar, keyResize}, read)
}

func TestGetKeyGivesAnUnboundReportedKeyAsThePlainKey(t *testing.T) {
	ClearInterrupt()
	t.Cleanup(ClearInterrupt)
	term, _ := mockTcell(t, 10, 2)
	old := Use(term)
	t.Cleanup(func() { Use(old) })
	shiftReturn, controlShiftA := namedKey(t, "SHIFT-RETURN"), namedKey(t, "CONTROL-SHIFT-A")

	term.keys.push(shiftReturn)
	assert.Equal(t, shiftReturn, GetKey(), "until told what is bound, keys are as typed")

	bound := map[int]bool{controlShiftA: true}
	SetKeyBound(func(key int) bool { return bound[key] })
	t.Cleanup(func() { SetKeyBound(nil) })
	term.keys.push(shiftReturn, namedKey(t, "CONTROL-RETURN"), namedKey(t, "CONTROL-TAB"), namedKey(t, "CONTROL-SHIFT-B"), controlShiftA)
	assert.Equal(t, []int{CR, CR, '\t', 2, controlShiftA}, []int{GetKey(), GetKey(), GetKey(), GetKey(), GetKey()})

	term.keys.push(namedKey(t, "CONTROL-SHIFT-C"))
	assert.Equal(t, 0, GetKey(), "unbound, CTRL and Shift with C is the interrupt character")
	assert.True(t, Interrupted())
}

func TestTcellMouse(t *testing.T) {
	term, _ := unwatchedTcell(t, 20, 5)

	term.handleEvent(tcell.NewEventMouse(3, 1, tcell.Button1, 0))
	assert.False(t, term.KeyPending(), "pressing the button is not yet a click")
	term.handleEvent(tcell.NewEventMouse(3, 1, tcell.ButtonNone, 0))
	term.handleEvent(tcell.NewEventMouse(1, 0, tcell.WheelDown, 0))
	term.handleEvent(tcell.NewEventMouse(1, 0, tcell.WheelUp, 0))
	term.handleEvent(tcell.NewEventMouse(4, 4, tcell.Button3, 0))
	term.handleEvent(tcell.NewEventMouse(4, 4, tcell.ButtonNone, 0))

	assert.Equal(t, []Mouse{{X: 4, Y: 2}, {X: 2, Y: 1, Wheel: 1}, {X: 2, Y: 1, Wheel: -1}}, takeMice(t, term),
		"a click comes when the button is let go, and other buttons are ignored")
}

func TestTcellSecondaryClick(t *testing.T) {
	term, _ := unwatchedTcell(t, 20, 5)
	send := func(x int, button tcell.ButtonMask) {
		term.handleEvent(tcell.NewEventMouse(x, 1, button, 0))
	}

	send(3, tcell.Button2)
	send(3, tcell.Button2)
	send(3, tcell.ButtonNone)
	assert.Equal(t, []Mouse{{X: 4, Y: 2, Secondary: true}}, takeMice(t, term))

	send(3, tcell.Button2)
	send(5, tcell.Button2)
	send(5, tcell.ButtonNone)
	assert.Empty(t, takeMice(t, term), "it has no drags")

	send(3, tcell.Button1)
	send(3, tcell.Button2)
	send(3, tcell.ButtonNone)
	assert.Equal(t, []Mouse{{X: 4, Y: 2}}, takeMice(t, term), "it is ignored while the primary button is down")
}

func takeMice(t *testing.T, term *tcellTerminal) []Mouse {
	t.Helper()
	var events []Mouse
	for term.KeyPending() {
		require.Equal(t, MouseKey, term.ReadKey())
		events = append(events, term.Mouse())
	}
	return events
}

func TestTcellDrag(t *testing.T) {
	term, _ := unwatchedTcell(t, 20, 5)
	start := Mouse{X: 4, Y: 2, Drag: DragStart}

	term.handleEvent(tcell.NewEventMouse(3, 1, tcell.Button1, 0))
	term.handleEvent(tcell.NewEventMouse(4, 1, tcell.Button1, 0))
	assert.Equal(t, []Mouse{start, {X: 5, Y: 2, Drag: DragTo}}, takeMice(t, term))

	term.handleEvent(tcell.NewEventMouse(5, 1, tcell.Button1, 0))
	term.handleEvent(tcell.NewEventMouse(6, 2, tcell.Button1, 0))
	term.handleEvent(tcell.NewEventMouse(7, 2, tcell.ButtonNone, 0))
	assert.Equal(t, []Mouse{{X: 8, Y: 3, Drag: DragTo}}, takeMice(t, term),
		"steps not yet read give way to the last, and letting go is not a click")

	term.handleEvent(tcell.NewEventMouse(3, 1, tcell.Button1, 0))
	term.handleEvent(tcell.NewEventMouse(7, 2, tcell.ButtonNone, 0))
	assert.Equal(t, []Mouse{start, {X: 8, Y: 3, Drag: DragTo}}, takeMice(t, term),
		"a terminal that does not report motion")
}

func TestTcellMouseKeyPutBackKeepsItsEvent(t *testing.T) {
	term, _ := unwatchedTcell(t, 20, 5)
	term.handleEvent(tcell.NewEventMouse(1, 1, tcell.WheelDown, 0))
	require.Equal(t, MouseKey, term.ReadKey())

	term.UngetKey(MouseKey)
	term.keys.mouse = Mouse{}

	require.Equal(t, MouseKey, term.ReadKey())
	assert.Equal(t, Mouse{X: 2, Y: 2, Wheel: 1}, term.Mouse())
}

func TestTcellIgnoresTheMouseDuringAPaste(t *testing.T) {
	term, _ := unwatchedTcell(t, 20, 5)
	term.handleEvent(tcell.NewEventPaste(true))
	term.handleEvent(tcell.NewEventMouse(1, 1, tcell.WheelDown, 0))
	term.handleEvent(tcell.NewEventPaste(false))

	require.Equal(t, PasteKey, term.ReadKey())
	assert.False(t, term.KeyPending())
}

func TestTcellSetsTheClipboard(t *testing.T) {
	term, mock := mockTcell(t, 20, 3)
	clipboard, ok := mock.Backend().(vt.Clipboard)
	require.True(t, ok, "the mock terminal should keep a clipboard")
	_, ok = term.Clipboard()
	assert.False(t, ok)
	term.SetClipboard("one\ntwo é")
	copied, ok := term.Clipboard()
	assert.True(t, ok)
	assert.Equal(t, "one\ntwo é", copied)
	term.Flush()
	assert.Eventually(t, func() bool { return string(clipboard.GetClipboard()) == "one\ntwo é" },
		time.Second, time.Millisecond, "the terminal should get the text through OSC 52")
}

func TestTcellItalicAndBoldUnderline(t *testing.T) {
	term, _ := mockTcell(t, 3, 1)
	term.SetAttr(attrItalic)
	term.Print("a")
	term.SetAttr(attrBoldUnderline)
	term.Print("b")
	term.SetAttr(AttrNormal)
	term.Print("c")

	_, a, _ := term.screen.Get(0, 0)
	_, b, _ := term.screen.Get(1, 0)
	_, c, _ := term.screen.Get(2, 0)
	assert.True(t, a.HasItalic() && !a.HasBold() && !a.HasUnderline())
	assert.True(t, b.HasBold() && b.HasUnderline() && !b.HasItalic())
	assert.False(t, c.HasBold() || c.HasUnderline() || c.HasItalic())
}
