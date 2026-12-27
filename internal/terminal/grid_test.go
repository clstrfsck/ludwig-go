package terminal

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/highlight"
)

// recordingWindow is a window that keeps what a grid asks of it, in order.
type recordingWindow struct {
	asked []string
}

func (w *recordingWindow) Redraw()                  { w.asked = append(w.asked, "redraw") }
func (w *recordingWindow) Beep()                    { w.asked = append(w.asked, "beep") }
func (w *recordingWindow) SetClipboard(text string) { w.asked = append(w.asked, "clipboard "+text) }
func (w *recordingWindow) Close()                   { w.asked = append(w.asked, "close") }

func testGrid(width, height int) (*gridTerminal, *recordingWindow) {
	window := &recordingWindow{}
	return newGridTerminal(window, width, height), window
}

// gridOf returns a grid of the given width with a row for each string.
func gridOf(width int, rows ...string) *gridTerminal {
	term, _ := testGrid(width, len(rows))
	for y, row := range rows {
		term.MoveCursor(1, y+1)
		term.Print(row)
	}
	return term
}

// gridRows returns what the grid's cells hold, a string for each row with
// its trailing spaces removed, having checked that the cells are whole: each
// wide one is followed by its right half, and no right half is alone.
func gridRows(t *testing.T, term *gridTerminal) []string {
	t.Helper()
	require.Len(t, term.cells, term.height)
	var rows []string
	for y, row := range term.cells {
		require.Len(t, row, term.width)
		var b strings.Builder
		for x, c := range row {
			b.WriteString(c.text)
			rightHalf := x > 0 && row[x-1].width == 2
			require.Equal(t, rightHalf, c.width == 0, "row %d column %d", y, x)
			require.Equal(t, rightHalf, c.text == "", "row %d column %d", y, x)
		}
		require.NotEqual(t, 2, row[term.width-1].width, "row %d ends in half a character", y)
		rows = append(rows, strings.TrimRight(b.String(), " "))
	}
	return rows
}

func cursorOf(term *gridTerminal) [2]int {
	x, y := term.CursorPos()
	return [2]int{x, y}
}

func TestGridStart(t *testing.T) {
	term, _ := testGrid(20, 5)
	info, opened, err := term.Start()
	require.NoError(t, err)
	assert.True(t, opened)
	assert.Equal(t, TermInfo{Name: "ludwig-gui", Width: 20, Height: 5}, info)
}

func TestGridAsksTheWindow(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func(term *gridTerminal)
		want []string
	}{
		{"Print", func(term *gridTerminal) { term.Print("a") }, nil},
		{"Flush", (*gridTerminal).Flush, []string{"redraw"}},
		{"Beep", (*gridTerminal).Beep, []string{"redraw", "beep"}},
		{"SetClipboard", func(term *gridTerminal) { term.SetClipboard("one\ntwo é") }, []string{"clipboard one\ntwo é"}},
		{"Stop", (*gridTerminal).Stop, []string{"close"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term, window := testGrid(10, 2)
			tc.call(term)
			assert.Equal(t, tc.want, window.asked)
		})
	}
}

func TestGridLendLeavesTheScreenAlone(t *testing.T) {
	term := gridOf(5, "ab", "字")
	reclaim := term.Lend()
	reclaim()
	assert.Equal(t, []string{"ab", "字"}, gridRows(t, term))
	assert.Equal(t, [2]int{3, 2}, cursorOf(term))
}

func TestGridMoveCursorStaysOnTheGrid(t *testing.T) {
	term, _ := testGrid(10, 4)
	for _, tc := range []struct{ to, want [2]int }{
		{[2]int{3, 2}, [2]int{3, 2}},
		{[2]int{11, 4}, [2]int{11, 4}},
		{[2]int{0, 0}, [2]int{1, 1}},
		{[2]int{50, 50}, [2]int{11, 4}},
	} {
		term.MoveCursor(tc.to[0], tc.to[1])
		assert.Equal(t, tc.want, cursorOf(term), "moved to %v", tc.to)
	}
}

func TestGridDraws(t *testing.T) {
	for _, tc := range []struct {
		name   string
		x, y   int
		draw   func(term *gridTerminal)
		rows   []string
		cursor [2]int
	}{
		{"AtTheCursor", 3, 2, func(term *gridTerminal) { term.Print("ab字c") },
			[]string{"", "  ab字c"}, [2]int{8, 2}},
		{"NothingPastTheEdge", 6, 1, func(term *gridTerminal) { term.Print("abcdefghij") },
			[]string{"     abcde", ""}, [2]int{11, 1}},
		{"CharactersPastTheEdge", 9, 1, func(term *gridTerminal) {
			for _, ch := range "abcd" {
				term.PutChar(ch)
			}
		}, []string{"        ab", ""}, [2]int{11, 1}},
		{"TheBottomRowWithoutScrolling", 1, 2, func(term *gridTerminal) { term.Print("0123456789") },
			[]string{"", "0123456789"}, [2]int{11, 2}},
		{"AWideCharacterFillingTheRow", 9, 1, func(term *gridTerminal) { term.Print("字x") },
			[]string{"        字", ""}, [2]int{11, 1}},
		{"ABlankForAWideCharacterInTheLastColumn", 1, 1, func(term *gridTerminal) {
			term.Print("0123456789")
			term.MoveCursor(10, 1)
			term.Print("字x")
		}, []string{"012345678", ""}, [2]int{11, 1}},
		{"OverTheRightHalfOfAWideCharacter", 1, 1, func(term *gridTerminal) {
			term.Print("字字")
			term.MoveCursor(2, 1)
			term.Print("x")
		}, []string{" x字", ""}, [2]int{3, 1}},
		{"OverTheLeftHalfOfAWideCharacter", 1, 1, func(term *gridTerminal) {
			term.Print("字字")
			term.MoveCursor(3, 1)
			term.Print("x")
		}, []string{"字x", ""}, [2]int{4, 1}},
		{"AWideCharacterOverHalvesOfTwo", 1, 1, func(term *gridTerminal) {
			term.Print("字字z")
			term.MoveCursor(2, 1)
			term.Print("漢")
		}, []string{" 漢 z", ""}, [2]int{4, 1}},
		{"ACombiningMarkAloneOnTheCharacterBefore", 3, 1, func(term *gridTerminal) {
			term.Print("a")
			term.PutChar('\u0301')
			term.Print("\u0323b")
		}, []string{"  a\u0301\u0323b", ""}, [2]int{5, 1}},
		{"ACombiningMarkAloneOnAWideCharacter", 1, 1, func(term *gridTerminal) {
			term.Print("字")
			term.PutChar('\u0301')
		}, []string{"字\u0301", ""}, [2]int{3, 1}},
		{"ACombiningMarkAtTheEdgeOnTheLastCharacter", 1, 1, func(term *gridTerminal) {
			term.Print("0123456789")
			term.Print("\u0301")
		}, []string{"0123456789\u0301", ""}, [2]int{11, 1}},
		{"NoCombiningMarkAtTheStartOfARow", 1, 2, func(term *gridTerminal) { term.Print("\u0301a") },
			[]string{"", "a"}, [2]int{2, 2}},
		{"BackspaceAsAMoveLeft", 1, 1, func(term *gridTerminal) {
			term.PutChar(BS)
			term.Print("ab")
			term.PutChar(BS)
			term.PutChar('c')
		}, []string{"ac", ""}, [2]int{3, 1}},
		{"StandInsForWhatCannotBeDrawn", 1, 1, func(term *gridTerminal) {
			term.Print("a\x01b\u200b\xff")
			term.PutChar(DEL)
		}, []string{"a␁b\uFFFD\uFFFD␡", ""}, [2]int{7, 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term, _ := testGrid(10, 2)
			term.MoveCursor(tc.x, tc.y)
			tc.draw(term)
			assert.Equal(t, tc.rows, gridRows(t, term))
			assert.Equal(t, tc.cursor, cursorOf(term))
		})
	}
}

func TestGridKeepsClustersWhole(t *testing.T) {
	for _, tc := range []struct {
		str   string
		cells []string
	}{
		{"e\u0301z", []string{"e\u0301", "z"}},
		{"\u2764\ufe0fz", []string{"\u2764\ufe0f", "z"}},
		{"\U0001F1E6\U0001F1FAz", []string{"\U0001F1E6\U0001F1FA", "", "z"}},
		// Four columns by Ludwig's widths, so a cell for each character.
		{"\U0001F44D\U0001F3FDz", []string{"\U0001F44D", "", "\U0001F3FD", "", "z"}},
	} {
		term, _ := testGrid(8, 1)
		term.Print(tc.str)
		assert.Equal(t, [2]int{StringWidth(tc.str) + 1, 1}, cursorOf(term), "%+q", tc.str)
		gridRows(t, term)
		var cells []string
		for _, c := range term.cells[0][:len(tc.cells)] {
			cells = append(cells, c.text)
		}
		assert.Equal(t, tc.cells, cells, "%+q", tc.str)
	}
}

func TestGridClears(t *testing.T) {
	for _, tc := range []struct {
		name   string
		x, y   int
		clear  func(term *gridTerminal)
		rows   []string
		cursor [2]int
	}{
		{"ToEOL", 3, 2, (*gridTerminal).ClearToEOL, []string{"abcdef", "ab", "a字def"}, [2]int{3, 2}},
		{"ToEOLFromHalfAWideCharacter", 3, 3, (*gridTerminal).ClearToEOL, []string{"abcdef", "abcdef", "a"}, [2]int{3, 3}},
		{"ToEOLFromPastTheEdge", 7, 1, (*gridTerminal).ClearToEOL, []string{"abcdef", "abcdef", "a字def"}, [2]int{7, 1}},
		{"ToEOS", 2, 1, (*gridTerminal).ClearToEOS, []string{"a", "", ""}, [2]int{2, 1}},
		{"ToEOSFromTheLastRow", 2, 3, (*gridTerminal).ClearToEOS, []string{"abcdef", "abcdef", "a"}, [2]int{2, 3}},
		{"Screen", 4, 2, (*gridTerminal).ClearScreen, []string{"", "", ""}, [2]int{1, 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term := gridOf(6, "abcdef", "abcdef", "a字def")
			term.MoveCursor(tc.x, tc.y)
			tc.clear(term)
			assert.Equal(t, tc.rows, gridRows(t, term))
			assert.Equal(t, tc.cursor, cursorOf(term))
		})
	}
}

func TestGridMovesLines(t *testing.T) {
	for _, tc := range []struct {
		name string
		move func(term *gridTerminal)
		rows []string
	}{
		{"InsertLines", func(term *gridTerminal) { term.InsertLines(1) }, []string{"one", "", "two字", "three"}},
		{"InsertMoreLinesThanFit", func(term *gridTerminal) { term.InsertLines(9) }, []string{"one", "", "", ""}},
		{"DeleteLines", func(term *gridTerminal) { term.DeleteLines(2) }, []string{"one", "four", "", ""}},
		{"DeleteMoreLinesThanThereAre", func(term *gridTerminal) { term.DeleteLines(9) }, []string{"one", "", "", ""}},
		{"Scroll", func(term *gridTerminal) { term.Scroll(1) }, []string{"two字", "three", "four", ""}},
		{"ScrollEverythingOff", func(term *gridTerminal) { term.Scroll(9) }, []string{"", "", "", ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term := gridOf(6, "one", "two字", "three", "four")
			term.MoveCursor(3, 2)
			tc.move(term)
			assert.Equal(t, tc.rows, gridRows(t, term))
			assert.Equal(t, [2]int{3, 2}, cursorOf(term))

			term.MoveCursor(1, 4)
			term.Print("new")
			assert.Equal(t, append(tc.rows[:3:3], "new"+strings.TrimPrefix(tc.rows[3], "thr")), gridRows(t, term),
				"each row should have cells of its own")
		})
	}
}

func TestGridInsertsCharacters(t *testing.T) {
	for _, tc := range []struct {
		name string
		x, n int
		want string
	}{
		{"CuttingAWideCharacterAtTheEdge", 1, 4, "    abc"},
		{"Between", 2, 2, "a  bc字d"},
		{"InsideAWideCharacter", 5, 1, "abc   de"},
		{"MoreThanFit", 3, 20, "ab"},
		{"PastTheEdge", 9, 1, "abc字de"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term := gridOf(8, "abc字de")
			term.MoveCursor(tc.x, 1)
			term.InsertChars(tc.n)
			assert.Equal(t, []string{tc.want}, gridRows(t, term))
			assert.Equal(t, [2]int{tc.x, 1}, cursorOf(term))
		})
	}
}

func TestGridAttributesAndStyles(t *testing.T) {
	term, _ := testGrid(8, 1)
	term.styles = append(term.styles, highlight.Style{Italic: true})
	term.SetAttr(attrBold)
	term.Print("a")
	term.SetStyle(1)
	term.SetAttr(attrReverse)
	term.Print("字")
	term.SetAttr(attrDim)
	term.Print("c")
	term.SetStyle(2)
	term.SetStyle(-1)
	term.SetAttr(AttrNormal)
	term.Print("d")
	term.SetStyle(0)
	term.Print("e")

	assert.Equal(t, []gridCell{
		{text: "a", width: 1, attr: attrBold},
		{text: "字", width: 2, attr: attrBold, reverse: true, style: 1},
		{text: "", width: 0, attr: attrBold, reverse: true, style: 1},
		{text: "c", width: 1, attr: attrDim, style: 1},
		{text: "d", width: 1, style: 1},
		{text: "e", width: 1},
		blankCell,
		blankCell,
	}, term.cells[0], "reverse is added to the attribute, and an unknown style is ignored")
}

func TestGridClearsToBlankWhateverIsSet(t *testing.T) {
	term := gridOf(3, "abc")
	term.styles = append(term.styles, highlight.Style{Italic: true})
	term.SetAttr(attrReverse)
	term.SetStyle(1)
	term.MoveCursor(1, 1)
	term.InsertChars(1)
	assert.Equal(t, blankCell, term.cells[0][0])
	term.ClearToEOL()
	assert.Equal(t, blankCells(3), term.cells[0])
}

func TestGridInitColors(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	theme, err := highlight.LoadTheme("catppuccin-mocha")
	require.NoError(t, err)
	cursor, ok := theme.CursorColor()
	require.True(t, ok)

	term, _ := testGrid(4, 1)
	colors, err := term.InitColors("")
	require.NoError(t, err)
	assert.Equal(t, theme.DefaultStyle(), term.styles[0], "the default theme is the one for a terminal of many colours")
	assert.Equal(t, cursor, term.cursorColor)

	red := highlight.Style{FG: highlight.Color{Index: -1, RGB: true, R: 250, G: 1, B: 2}, Bold: true}
	nr := colors.StyleNr(red)
	assert.NotZero(t, nr)
	assert.Equal(t, nr, colors.StyleNr(red), "a style keeps its number")
	assert.NotEqual(t, nr, colors.StyleNr(highlight.Style{Italic: true}))
	assert.Equal(t, red, term.styles[nr], "with its colours exact")
	term.SetStyle(nr)
	term.Print("a")
	assert.Equal(t, nr, term.cells[0][0].style)

	colors, err = term.InitColors("no-such-theme")
	require.Error(t, err)
	require.NotNil(t, colors, "the default theme is used instead of an unknown one")
	assert.Equal(t, theme.DefaultStyle(), term.styles[0])
}

func TestGridResizes(t *testing.T) {
	term := gridOf(6, "abcdef", "ab字ef", "third")
	term.MoveCursor(7, 3)

	term.resize(3, 2)
	assert.Equal(t, []int{specialKey(cursesKeyResize)}, takeKeys(term))
	width, height := term.Size()
	assert.Equal(t, [2]int{6, 3}, [2]int{width, height}, "the grid keeps its size until the editor asks for the new one")

	width, height = term.NewSize()
	assert.Equal(t, [2]int{3, 2}, [2]int{width, height})
	width, height = term.Size()
	assert.Equal(t, [2]int{3, 2}, [2]int{width, height})
	assert.Equal(t, []string{"abc", "ab"}, gridRows(t, term), "a wide character cut in two is left out")
	assert.Equal(t, [2]int{4, 2}, cursorOf(term), "the cursor stays on the grid")

	term.resize(3, 2)
	assert.Empty(t, takeKeys(term), "the same size again is no change")

	term.resize(5, 3)
	term.NewSize()
	assert.Equal(t, []string{"abc", "ab", ""}, gridRows(t, term))

	term.resize(0, -1)
	width, height = term.NewSize()
	assert.Equal(t, [2]int{1, 1}, [2]int{width, height}, "there is always a cell")
}

// takeKeys returns the keys already waiting.
func takeKeys(term *gridTerminal) []int {
	var keys []int
	for term.KeyPending() {
		keys = append(keys, term.ReadKey())
	}
	return keys
}

func TestGridKeys(t *testing.T) {
	term, _ := testGrid(10, 2)
	assert.False(t, term.KeyPending())
	term.keys.push('a', 'b')
	assert.True(t, term.KeyPending())
	assert.Equal(t, int('a'), term.ReadKey())
	term.UngetKey('z')
	assert.Equal(t, []int{'z', 'b'}, takeKeys(term))
}

func TestGridReadKeyWaits(t *testing.T) {
	term, _ := testGrid(10, 2)
	read := make(chan int, 1)
	go func() { read <- term.ReadKey() }()
	require.Eventually(t, term.keys.waiting.Load, 2*time.Second, time.Millisecond)
	term.keys.push('x')
	select {
	case key := <-read:
		assert.Equal(t, int('x'), key)
	case <-time.After(2 * time.Second):
		t.Fatal("the key was not read")
	}
}

func TestGridPasted(t *testing.T) {
	term, _ := testGrid(10, 2)
	term.keys.pushPaste(Paste{Text: "first"})
	term.keys.pushPaste(Paste{Text: "second"})
	require.Equal(t, PasteKey, term.ReadKey())
	assert.Equal(t, Paste{Text: "first"}, term.Pasted())
	term.UngetKey(PasteKey)
	require.Equal(t, PasteKey, term.ReadKey())
	assert.Equal(t, Paste{Text: "first"}, term.Pasted())
	require.Equal(t, PasteKey, term.ReadKey())
	assert.Equal(t, Paste{Text: "second"}, term.Pasted())
}

func TestGridMouse(t *testing.T) {
	term, _ := testGrid(10, 2)
	click := Mouse{X: 3, Y: 2}
	term.postMouse(click)
	assert.False(t, term.KeyPending(), "mouse events are dropped until asked for")

	term.SetMouse(true)
	term.postMouse(click)
	require.Equal(t, []int{MouseKey}, takeKeys(term))
	assert.Equal(t, click, term.Mouse())

	term.SetMouse(false)
	term.postMouse(Mouse{X: 1, Y: 1, Wheel: 1})
	assert.False(t, term.KeyPending())
}
