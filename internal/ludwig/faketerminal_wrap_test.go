package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The expected screens are what ncurses, versions 5.7 and 6.6 alike, was seen
// to do on a 10x4 window with scrolling off, so that the fake terminal fails
// tests the way the real one would.
func TestFakeTerminalWrapsLikeNcurses(t *testing.T) {
	const long = "abcdefghijklmn"
	putEach := func(ft *fakeTerminal, s string) {
		for _, ch := range s {
			ft.PutChar(ch)
		}
	}
	tests := []struct {
		name   string
		x, y   int
		draw   func(ft *fakeTerminal)
		rows   []string
		cursor [2]int
	}{
		{"PrintPastTheEdgeWraps", 6, 2, func(ft *fakeTerminal) { ft.Print(long) },
			[]string{"", "     abcde", "fghijklmn", ""}, [2]int{10, 3}},
		{"PutCharPastTheEdgeWraps", 6, 2, func(ft *fakeTerminal) { putEach(ft, long) },
			[]string{"", "     abcde", "fghijklmn", ""}, [2]int{10, 3}},
		{"PrintPastTheBottomRightCornerIsDropped", 6, 4, func(ft *fakeTerminal) { ft.Print(long) },
			[]string{"", "", "", "     abcde"}, [2]int{10, 4}},
		{"PutCharPastTheBottomRightCornerOverwritesIt", 6, 4, func(ft *fakeTerminal) { putEach(ft, long) },
			[]string{"", "", "", "     abcdn"}, [2]int{10, 4}},
		{"FillingARowMovesToTheNext", 1, 2, func(ft *fakeTerminal) { ft.Print("0123456789") },
			[]string{"", "0123456789", "", ""}, [2]int{1, 3}},
		{"FillingTheBottomRowStaysInTheLastColumn", 1, 4, func(ft *fakeTerminal) { ft.Print("0123456789") },
			[]string{"", "", "", "0123456789"}, [2]int{10, 4}},
		{"WideCharacterInTheLastColumnWraps", 10, 2, func(ft *fakeTerminal) { ft.Print("字x") },
			[]string{"", "", "字x", ""}, [2]int{4, 3}},
		{"WideCharacterInTheBottomRightCornerIsNotDrawn", 10, 4, func(ft *fakeTerminal) { ft.Print("字x") },
			[]string{"", "", "", ""}, [2]int{10, 4}},
		{"WideCharacterFillingARowMovesToTheNext", 9, 2, func(ft *fakeTerminal) { ft.Print("字x") },
			[]string{"", "        字", "x", ""}, [2]int{2, 3}},
		{"WideCharacterFillingTheBottomRowStaysInTheLastColumn", 9, 4, func(ft *fakeTerminal) { ft.Print("字x") },
			[]string{"", "", "", "        字"}, [2]int{10, 4}},
		{"EachPrintAtTheBottomRightCornerOverwritesIt", 10, 4, func(ft *fakeTerminal) { ft.Print("a"); ft.Print("b") },
			[]string{"", "", "", "         b"}, [2]int{10, 4}},
		{"CombiningMarkAfterAWrapJoinsItsCharacter", 10, 2, func(ft *fakeTerminal) { ft.Print("a"); ft.Print("e\u0301") },
			[]string{"", "         a", "e\u0301", ""}, [2]int{2, 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ft := newFakeTerminal(10, 4)
			ft.MoveCursor(tt.x, tt.y)

			tt.draw(ft)

			assert.Equal(t, tt.rows, ft.Rows())
			x, y := ft.CursorPos()
			assert.Equal(t, tt.cursor, [2]int{x, y}, "cursor")
		})
	}
}
