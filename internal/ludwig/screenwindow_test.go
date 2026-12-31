// Tests for which lines the screen shows, and where, as it scrolls and as
// lines come and go.

package ludwig

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// windowOn shows lines first to last of a frame of nrLines lines, each holding
// its own number, from row down on a terminal of the given height. The number
// after nrLines is that of the null line, which holds "end".
func windowOn(t *testing.T, height, nrLines, first, last, row int) (*Frame, *fakeTerminal) {
	t.Helper()
	ft := useFakeTerminal(t, 20, height)
	frame, _ := screenFrame(t, 20, height, numberedLines(nrLines))
	frame.LastLine().Str.Assign("end")
	frame.Dot = text.MarkCreate(frame.LineFromNumber(first), 1, frame.Dot)
	Screen.Frame = frame
	Screen.TopLine, Screen.BotLine = frame.LineFromNumber(first), frame.LineFromNumber(last)
	for line := range text.LinesBetween(Screen.TopLine, Screen.BotLine) {
		line.SetScrRowNr(row)
		row++
	}
	Screen.redraw()
	return frame, ft
}

// shownRows returns the rows of the screen with a dot for each blank one, and
// checks that each line knows the row it is on.
func shownRows(t *testing.T, ft *fakeTerminal, frame *Frame) string {
	t.Helper()
	rows := ft.Rows()
	shown := map[*text.Line]bool{}
	if Screen.Frame != nil {
		row := Screen.TopLine.ScrRowNr()
		for line := range text.LinesBetween(Screen.TopLine, Screen.BotLine) {
			shown[line] = true
			assert.Equal(t, row, line.ScrRowNr(), "the row of line %d", line.Number())
			if row >= 1 && row <= len(rows) {
				assert.Equal(t, strings.TrimRight(line.Str.Slice(1, line.Len()), " "), rows[row-1], "row %d", row)
			}
			row++
		}
	}
	for line := frame.FirstLine(); line != nil; line = line.Next() {
		if !shown[line] {
			assert.Zero(t, line.ScrRowNr(), "line %d is not shown", line.Number())
		}
	}
	return joinedRows(ft)
}

// joinedRows returns the rows of the screen with a dot for each blank one.
func joinedRows(ft *fakeTerminal) string {
	rows := ft.Rows()
	for i, row := range rows {
		if row == "" {
			rows[i] = "."
		}
	}
	return strings.Join(rows, " ")
}

func TestScrollingTheScreen(t *testing.T) {
	type window struct{ first, last, row int }
	for _, tc := range []struct {
		name   string
		window window
		count  int
		want   string
	}{
		{"Forward", window{5, 10, 1}, 1, "6 7 8 9 10 11"},
		{"ForwardAWindow", window{5, 10, 1}, 6, "11 12 13 14 15 16"},
		{"ForwardMoreThanAWindow", window{5, 10, 1}, 7, "12 13 14 15 16 17"},
		{"ForwardToTheEnd", window{13, 18, 1}, 3, "16 17 18 19 20 end"},
		{"ForwardPastTheEnd", window{13, 18, 1}, 5, "16 17 18 19 20 end"},
		{"ForwardFarPastTheEnd", window{5, 10, 1}, 100, "16 17 18 19 20 end"},
		{"ForwardIntoSomeOfTheRoomBelow", window{5, 8, 1}, 1, "5 6 7 8 9 ."},
		{"ForwardIntoTheRoomBelow", window{5, 8, 1}, 2, "5 6 7 8 9 10"},
		{"ForwardPastTheRoomBelow", window{5, 8, 1}, 3, "6 7 8 9 10 11"},
		{"ForwardAllButOffTheScreen", window{5, 8, 1}, 6, "9 10 11 12 13 14"},
		{"ForwardOffTheScreen", window{5, 8, 1}, 7, "10 11 12 13 14 15"},
		{"Nowhere", window{5, 10, 1}, 0, "5 6 7 8 9 10"},
		{"Back", window{10, 15, 1}, -1, "9 10 11 12 13 14"},
		{"BackAWindow", window{10, 15, 1}, -6, "4 5 6 7 8 9"},
		{"BackMoreThanAWindow", window{10, 15, 1}, -7, "3 4 5 6 7 8"},
		{"BackToTheStart", window{4, 9, 1}, -3, "1 2 3 4 5 6"},
		{"BackPastTheStart", window{4, 9, 1}, -5, "1 2 3 4 5 6"},
		{"BackFarPastTheStart", window{15, 20, 1}, -100, "1 2 3 4 5 6"},
		{"BackIntoSomeOfTheRoomAbove", window{10, 13, 3}, -1, ". 9 10 11 12 13"},
		{"BackIntoTheRoomAbove", window{10, 13, 3}, -2, "8 9 10 11 12 13"},
		{"BackPastTheRoomAbove", window{10, 13, 3}, -3, "7 8 9 10 11 12"},
		{"BackAllButOffTheScreen", window{10, 13, 3}, -6, "4 5 6 7 8 9"},
		{"BackOffTheScreen", window{10, 13, 3}, -7, "3 4 5 6 7 8"},
		{"BackIntoTheRoomBelow", window{10, 12, 1}, -2, "8 9 10 11 12 ."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ft := windowOn(t, 6, 20, tc.window.first, tc.window.last, tc.window.row)

			Screen.scroll(tc.count, true)

			assert.Equal(t, tc.want, shownRows(t, ft, frame))
		})
	}
}

func TestScrollingWithoutShowingMoreLines(t *testing.T) {
	frame, ft := windowOn(t, 6, 20, 5, 10, 1)

	Screen.scroll(2, false)
	assert.Equal(t, "7 8 9 10 . .", shownRows(t, ft, frame))

	Screen.scroll(5, false)
	assert.Equal(t, ". . . . . .", shownRows(t, ft, frame))
	assert.Nil(t, Screen.Frame)
}

func TestMessagesMoveWithTheScreen(t *testing.T) {
	for _, tc := range []struct {
		name          string
		msgRow, count int
		want          int
	}{
		{"Forward", 6, 2, 4},
		{"Back", 4, -2, 6},
		{"ForwardWithNone", 7, 2, 7},
		{"BackWithNone", 7, -2, 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			windowOn(t, 6, 20, 5, 10, 1)
			Screen.MsgRow = tc.msgRow

			Screen.scroll(tc.count, true)

			assert.Equal(t, tc.want, Screen.MsgRow)
		})
	}
}

func TestExpandingTheWindow(t *testing.T) {
	for _, tc := range []struct {
		name               string
		frameHeight        int
		nrLines            int
		first, last, row   int
		upwards, downwards bool
		want               string
	}{
		{"BothWays", 6, 20, 10, 10, 3, true, true, "8 9 10 11 12 13"},
		{"Upwards", 6, 20, 10, 10, 6, true, false, "5 6 7 8 9 10"},
		{"Downwards", 6, 20, 10, 10, 1, false, true, "10 11 12 13 14 15"},
		{"UpwardsPastTheTopRow", 6, 20, 10, 12, 1, true, false, "7 8 9 10 11 12"},
		{"DownwardsPastTheLastRow", 6, 20, 10, 12, 4, false, true, "10 11 12 13 14 15"},
		{"UpwardsAtTheEnd", 6, 20, 19, 21, 1, true, true, "16 17 18 19 20 end"},
		{"DownwardsAtTheStart", 6, 20, 1, 2, 5, true, true, "1 2 3 4 5 6"},
		{"AShortFrame", 6, 3, 1, 1, 1, true, true, "1 2 3 end . ."},
		{"AShortWindow", 3, 20, 10, 10, 3, false, true, ". <TOP> 10 11 12 <BOTTOM>"},
		{"AShortWindowFromTheTopRow", 3, 20, 10, 10, 1, false, true, "10 11 12 <BOTTOM> . ."},
		{"AShortWindowToTheLastRow", 3, 20, 10, 10, 6, true, false, ". . <TOP> 8 9 10"},
		{"ATallEnoughWindow", 3, 20, 10, 12, 2, true, true, "<TOP> 10 11 12 <BOTTOM> ."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ft := windowOn(t, 6, tc.nrLines, tc.first, tc.last, tc.row)
			frame.ScrHeight = tc.frameHeight

			Screen.expand(tc.upwards, tc.downwards)

			assert.Equal(t, tc.want, shownRows(t, ft, frame))
			for i, row := range ft.Rows() {
				if row != "end" {
					_, marked := ft.marked[[2]int{1, i + 1}]
					assert.Equal(t, strings.HasPrefix(row, "<"), marked, row)
				}
			}
			assert.Equal(t, terminal.AttrNormal, ft.attr)
		})
	}
}

func TestTheBottomMarkerTakesTheRowOfAMessage(t *testing.T) {
	frame, _ := windowOn(t, 6, 20, 10, 12, 1)
	frame.ScrHeight = 3
	Screen.MsgRow = 4

	Screen.expand(true, true)

	assert.Equal(t, 5, Screen.MsgRow)
}

// TestTheWindowFollowsDot moves Dot in a window of lines 10 to 17, with
// margins of two lines above and below.
func TestTheWindowFollowsDot(t *testing.T) {
	for _, tc := range []struct {
		dot  int
		want string
	}{
		{12, "10 11 12 13 14 15 16 17"},
		{15, "10 11 12 13 14 15 16 17"},
		{11, "9 10 11 12 13 14 15 16"},
		{10, "8 9 10 11 12 13 14 15"},
		{4, "2 3 4 5 6 7 8 9"},
		{3, "1 2 3 4 5 6 7 8"},
		{1, "1 2 3 4 5 6 7 8"},
		{16, "11 12 13 14 15 16 17 18"},
		{17, "12 13 14 15 16 17 18 19"},
		{23, "18 19 20 21 22 23 24 25"},
		{24, "21 22 23 24 25 26 27 28"},
		{39, "34 35 36 37 38 39 40 end"},
		{41, "34 35 36 37 38 39 40 end"},
	} {
		t.Run(strconv.Itoa(tc.dot), func(t *testing.T) {
			frame, ft := windowOn(t, 8, 40, 10, 17, 1)
			frame.MarginTop, frame.MarginBottom = 2, 2
			frame.Dot = text.MarkCreate(frame.LineFromNumber(tc.dot), 1, frame.Dot)

			Screen.Fixup(frame)

			assert.Equal(t, tc.want, shownRows(t, ft, frame))
			_, y := ft.CursorPos()
			assert.Equal(t, frame.Dot.Line.ScrRowNr(), y)
		})
	}
}

func TestTheMarginsGiveWayAtTheEnds(t *testing.T) {
	for _, tc := range []struct {
		name             string
		first, last, dot int
		want             string
	}{
		{"FirstLine", 1, 8, 1, "1 2 3 4 5 6 7 8"},
		{"FirstLineFromBelow", 3, 10, 1, "1 2 3 4 5 6 7 8"},
		{"SecondLineFromBelow", 2, 9, 2, "1 2 3 4 5 6 7 8"},
		{"LastLine", 34, 41, 41, "34 35 36 37 38 39 40 end"},
		{"LastLineFromAbove", 32, 39, 41, "34 35 36 37 38 39 40 end"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ft := windowOn(t, 8, 40, tc.first, tc.last, 1)
			frame.MarginTop, frame.MarginBottom = 2, 2

			Screen.position(frame.LineFromNumber(tc.dot), 1)

			assert.Equal(t, tc.want, shownRows(t, ft, frame))
		})
	}
}

func lettered(n int) []*text.Line {
	lines := text.LinesCreate(n)
	for i, line := range lines {
		line.Str.Assign(string(rune('a' + i)))
		line.Used = 1
	}
	return lines
}

func TestInsertingLinesOnTheScreen(t *testing.T) {
	type window struct{ first, last, row int }
	for _, tc := range []struct {
		name          string
		window        window
		count, before int
		want          string
	}{
		{"AFullScreen", window{5, 10, 1}, 2, 7, "5 6 a b 7 8"},
		{"BeforeTheLastRow", window{5, 10, 1}, 1, 10, "5 6 7 8 9 a"},
		{"MoreThanFitBeforeTheLastRow", window{5, 10, 1}, 4, 10, "5 6 7 8 9 a"},
		{"UpToTheLastRow", window{5, 10, 1}, 4, 6, "5 a b c d 6"},
		{"MoreThanFit", window{5, 10, 1}, 6, 6, "5 a b c d e"},
		{"AboveTheScreen", window{5, 10, 1}, 2, 3, "5 6 7 8 9 10"},
		{"BeforeTheTopLine", window{5, 10, 1}, 2, 5, "5 6 7 8 9 10"},
		{"BelowTheScreen", window{5, 10, 1}, 2, 11, "5 6 7 8 9 10"},
		{"RoomBelow", window{5, 7, 1}, 2, 6, "5 a b 6 7 ."},
		{"NotEnoughRoomBelow", window{5, 7, 1}, 4, 6, "5 a b c d 6"},
		{"RoomAbove", window{5, 8, 3}, 1, 7, ". 5 6 a 7 8"},
		{"AllTheRoomAbove", window{5, 8, 3}, 2, 7, "5 6 a b 7 8"},
		{"NotEnoughRoomAbove", window{5, 8, 3}, 3, 7, "5 6 a b c 7"},
		{"NotEnoughRoomAboveSeveralLines", window{5, 8, 3}, 3, 6, "5 a b c 6 7"},
		{"RoomAboveTheLastRow", window{5, 8, 3}, 1, 8, ". 5 6 7 a 8"},
		{"RoomBelowIsUsedFirst", window{5, 8, 2}, 1, 7, ". 5 6 a 7 8"},
		{"RoomBothSides", window{5, 8, 2}, 2, 7, "5 6 a b 7 8"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ft := windowOn(t, 6, 20, tc.window.first, tc.window.last, tc.window.row)

			text.LinesInject(lettered(tc.count), frame.LineFromNumber(tc.before))

			assert.Equal(t, tc.want, shownRows(t, ft, frame))
		})
	}
}

func TestRemovingLinesOnTheScreen(t *testing.T) {
	for _, tc := range []struct {
		name        string
		first, last int
		want        string
	}{
		{"FromTheMiddle", 7, 8, "5 6 9 10 . ."},
		{"FromTheTop", 5, 6, "7 8 9 10 . ."},
		{"FromAboveTheTop", 3, 6, "7 8 9 10 . ."},
		{"FromTheBottom", 9, 10, "5 6 7 8 . ."},
		{"PastTheBottom", 9, 12, "5 6 7 8 . ."},
		{"TheTopLine", 4, 5, "6 7 8 9 10 ."},
		{"TheBottomLine", 10, 11, "5 6 7 8 9 ."},
		{"TheWholeScreen", 5, 10, ". . . . . ."},
		{"MoreThanTheScreen", 3, 12, ". . . . . ."},
		{"AboveTheScreen", 3, 4, "5 6 7 8 9 10"},
		{"BelowTheScreen", 11, 12, "5 6 7 8 9 10"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ft := windowOn(t, 6, 20, 5, 10, 1)
			frame.Dot = text.MarkCreate(frame.LastLine(), 1, frame.Dot)

			removed := text.LinesExtract(frame.LineFromNumber(tc.first), frame.LineFromNumber(tc.last))

			assert.Equal(t, tc.want, shownRows(t, ft, frame))
			for _, line := range removed {
				assert.Zero(t, line.ScrRowNr(), "a removed line is on no row")
			}
		})
	}
}

func TestMessagesMoveWithTheLinesAboveThem(t *testing.T) {
	insert := func(n int) func(*Frame) {
		return func(frame *Frame) { text.LinesInject(lettered(n), frame.LineFromNumber(6)) }
	}
	remove := func(first, last int) func(*Frame) {
		return func(frame *Frame) {
			text.LinesExtract(frame.LineFromNumber(first), frame.LineFromNumber(last))
		}
	}
	for _, tc := range []struct {
		name         string
		msgRow, want int
		change       func(*Frame)
	}{
		{"Inserted", 5, 6, insert(1)},
		{"InsertedAtTheLastRow", 6, 7, insert(1)},
		{"PushedOffTheScreen", 5, 7, insert(4)},
		{"InsertedWithNone", 7, 7, insert(1)},
		{"Removed", 6, 4, remove(6, 7)},
		{"RemovedWithNone", 7, 7, remove(6, 7)},
		{"RemovedFromTheBottom", 6, 7, remove(7, 8)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, _ := windowOn(t, 6, 20, 5, 8, 1)
			Screen.MsgRow = tc.msgRow

			tc.change(frame)

			assert.Equal(t, tc.want, Screen.MsgRow)
		})
	}
}

// TestTheWindowMovesSidewaysWithDot starts with lines 3 to 6 in a window that
// starts at column offset+1, on lines that hold their number and then a
// different letter in each column.
func TestTheWindowMovesSidewaysWithDot(t *testing.T) {
	for _, tc := range []struct {
		name       string
		offset     int
		line, col  int
		wantOffset int
		wantFirst  int
	}{
		{"NotAtAll", 3, 4, 4, 3, 3},
		{"LeftToTheStart", 3, 4, 3, 0, 3},
		{"LeftToTheStartAndDown", 3, 7, 1, 0, 4},
		{"LeftToTheStartAndFurtherDown", 3, 10, 1, 0, 7},
		{"LeftToTheStartAndUp", 3, 2, 1, 0, 2},
		{"LeftToTheStartAndFurtherUp", 3, 1, 1, 0, 1},
		{"LeftHalfAWindow", 12, 4, 9, 2, 3},
		{"RightHalfAWindow", 0, 4, 21, 10, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ft := useFakeTerminal(t, 20, 4)
			var content []string
			for i := range 12 {
				content = append(content, string(rune('A'+i))+"bcdefghijklmnopqrstuvwxyz0123456789")
			}
			frame, lines := screenFrame(t, 20, 4, content)
			frame.ScrDotLine = 1
			frame.Dot = text.MarkCreate(lines[2], tc.offset+1, frame.Dot)
			frame.ScrOffset = tc.offset
			Screen.Fixup(frame)
			frame.Dot = text.MarkCreate(lines[tc.line-1], tc.col, frame.Dot)

			Screen.Fixup(frame)

			assert.Equal(t, tc.wantOffset, frame.ScrOffset)
			var want []string
			for i := range 4 {
				want = append(want, content[tc.wantFirst-1+i][tc.wantOffset:][:20])
			}
			assert.Equal(t, want, ft.Rows())
		})
	}
}

func TestLoadingAFrame(t *testing.T) {
	for _, tc := range []struct {
		name         string
		dotRow, line int
		want         string
	}{
		{"WhereDotWas", 3, 10, "8 9 10 11 12 13"},
		{"OnTheLastRow", 6, 10, "5 6 7 8 9 10"},
		{"NearTheStart", 3, 2, "1 2 3 4 5 6"},
		{"NearTheEnd", 3, 20, "16 17 18 19 20 end"},
		{"WhereTheScreenNoLongerReaches", 9, 10, "7 8 9 10 11 12"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ft := useFakeTerminal(t, 20, 6)
			frame, _ := screenFrame(t, 20, 6, numberedLines(20))
			frame.LastLine().Str.Assign("end")
			frame.MarginBottom = 2
			frame.ScrDotLine = tc.dotRow
			frame.Dot = text.MarkCreate(frame.LineFromNumber(tc.line), 1, frame.Dot)
			ft.Print("stale")
			Screen.MsgRow = 5

			Screen.load(frame.Dot.Line)

			assert.Equal(t, tc.want, shownRows(t, ft, frame))
			assert.Equal(t, 7, Screen.MsgRow)
		})
	}
}

func TestLoadingAnotherFrameTakesTheLastOneOff(t *testing.T) {
	old, ft := windowOn(t, 6, 20, 5, 10, 1)
	frame, lines := screenFrame(t, 20, 6, []string{"x", "y"})

	Screen.load(lines[0])

	assert.Equal(t, "x y . . . .", shownRows(t, ft, frame))
	for line := old.FirstLine(); line != nil; line = line.Next() {
		assert.Zero(t, line.ScrRowNr())
	}
}

func TestUnloadingRemembersTheRowOfDot(t *testing.T) {
	for _, tc := range []struct {
		name             string
		dot, frameHeight int
		want             int
	}{
		{"OnTheScreen", 8, 10, 4},
		{"OffTheScreen", 20, 10, 5},
		{"OffTheScreenOfAShortFrame", 20, 6, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ft := windowOn(t, 10, 30, 5, 14, 1)
			frame.ScrHeight = tc.frameHeight
			frame.MarginTop, frame.MarginBottom = 1, 2
			frame.Dot = text.MarkCreate(frame.LineFromNumber(tc.dot), 1, frame.Dot)
			Screen.MsgRow = 9

			Screen.unload()

			assert.Equal(t, tc.want, frame.ScrDotLine)
			assert.Equal(t, ". . . . . . . . . .", shownRows(t, ft, frame))
			assert.Equal(t, 11, Screen.MsgRow)
			assert.Nil(t, Screen.TopLine)
			assert.Nil(t, Screen.BotLine)
		})
	}
}

func TestRedrawingLinesThatAreShown(t *testing.T) {
	for _, tc := range []struct {
		name     string
		from, to int
		want     string
	}{
		{"SomeLines", 6, 7, ". 6 7 . . ."},
		{"InEitherOrder", 7, 6, ". 6 7 . . ."},
		{"FromAboveTheScreen", 2, 6, "5 6 . . . ."},
		{"PastTheScreen", 9, 15, ". . . . 9 10"},
		{"NoneOfThem", 1, 4, ". . . . . ."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ft := windowOn(t, 6, 20, 5, 10, 1)
			ft.ClearScreen()

			Screen.redrawShown(frame.LineFromNumber(tc.from), frame.LineFromNumber(tc.to))

			assert.Equal(t, tc.want, joinedRows(ft))
		})
	}

	t.Run("NothingOnTheScreen", func(t *testing.T) {
		frame, ft := windowOn(t, 6, 20, 5, 10, 1)
		Screen.unload()

		Screen.redrawShown(frame.FirstLine(), frame.LastLine())

		assert.Equal(t, ". . . . . .", shownRows(t, ft, frame))
	})
}

func TestSlidingTheWindow(t *testing.T) {
	ft := useFakeTerminal(t, 6, 4)
	frame, _ := screenFrame(t, 6, 4, []string{"abcdefgh", "ABCDEFGH"})
	frame.LastLine().Str.Assign("end")
	Screen.Fixup(frame)

	Screen.slide(2)
	assert.Equal(t, []string{"cdefgh", "CDEFGH", "end", ""}, ft.Rows())

	Screen.slide(-1)
	assert.Equal(t, []string{"bcdefg", "BCDEFG", "end", ""}, ft.Rows())
}

// TestTheScreenIsRightAfterAnyChanges makes random changes to frames of
// random sizes, and checks that the screen shows what drawing it again would.
func TestTheScreenIsRightAfterAnyChanges(t *testing.T) {
	for seed := range uint64(1000) {
		random := rand.New(rand.NewPCG(seed, 0))
		from1 := func(n int) int { return 1 + random.IntN(n) }
		height := 2 + from1(8)
		ft := useFakeTerminal(t, 20, height)
		var content []string
		for i := range from1(30) {
			content = append(content, fmt.Sprintf("%dbcdefghijklmnopqrstuvwxyz0123456789", i+1))
		}
		frame, _ := screenFrame(t, 20, height, content)
		frame.ScrHeight = from1(height)
		margin := random.IntN((frame.ScrHeight + 1) / 2)
		frame.MarginTop, frame.MarginBottom = margin, margin
		frame.ScrOffset = random.IntN(8)
		history := fmt.Sprintf("seed %d:", seed)
		Screen.Fixup(frame)

		for range 12 {
			last := frame.LastLine().Number()
			switch random.IntN(4) {
			case 0:
				line, col := from1(last), from1(30)
				history += fmt.Sprintf(" move to %d,%d;", line, col)
				frame.Dot = text.MarkCreate(frame.LineFromNumber(line), col, frame.Dot)
			case 1:
				count, before := from1(4), from1(last)
				history += fmt.Sprintf(" insert %d before %d;", count, before)
				text.LinesInject(lettered(count), frame.LineFromNumber(before))
			case 2:
				first := from1(last)
				end := min(first+random.IntN(4), last)
				history += fmt.Sprintf(" remove %d to before %d;", first, end)
				if first < end {
					if dot := frame.Dot.Line.Number(); dot >= first && dot < end {
						frame.Dot = text.MarkCreate(frame.LineFromNumber(end), frame.Dot.Col, frame.Dot)
					}
					text.LinesExtract(frame.LineFromNumber(first), frame.LineFromNumber(end-1))
				}
			case 3:
				count := random.IntN(2*height) - height
				history += fmt.Sprintf(" scroll %d;", count)
				Screen.scroll(count, true)
			}
			require.NotPanics(t, func() { Screen.Fixup(frame) }, history)

			shown := ft.Rows()
			row := Screen.TopLine.ScrRowNr()
			for line := range text.LinesBetween(Screen.TopLine, Screen.BotLine) {
				require.Equal(t, row, line.ScrRowNr(), history)
				row++
			}
			require.NotZero(t, frame.Dot.Line.ScrRowNr(), history)
			Screen.redraw()
			Screen.expand(true, true)
			require.Equal(t, ft.Rows(), shown, history)
		}
	}
}
