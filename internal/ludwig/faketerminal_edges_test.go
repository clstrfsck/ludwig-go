package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The expected screens are what the tcell terminal shows, as
// TestTcellDrawsAtTheEdges in package terminal checks, so that the fake
// terminal fails tests the way the real one would.
func TestFakeTerminalDrawsAtTheEdgesLikeTcell(t *testing.T) {
	const long = "abcdefghijklmn"
	tests := []struct {
		name   string
		x, y   int
		draw   func(ft *fakeTerminal)
		rows   []string
		cursor [2]int
	}{
		{"PrintPastTheEdgeIsDropped", 6, 2, func(ft *fakeTerminal) { ft.Print(long) },
			[]string{"", "     abcde", "", ""}, [2]int{11, 2}},
		{"PutCharPastTheEdgeIsDropped", 6, 2, func(ft *fakeTerminal) {
			for _, ch := range long {
				ft.PutChar(ch)
			}
		}, []string{"", "     abcde", "", ""}, [2]int{11, 2}},
		{"FillingTheBottomRowLeavesTheCursorPastTheEdge", 1, 4, func(ft *fakeTerminal) { ft.Print("0123456789") },
			[]string{"", "", "", "0123456789"}, [2]int{11, 4}},
		{"WideCharacterInTheLastColumnBlanksIt", 1, 2, func(ft *fakeTerminal) {
			ft.Print("0123456789")
			ft.MoveCursor(10, 2)
			ft.Print("字x")
		}, []string{"", "012345678", "", ""}, [2]int{11, 2}},
		{"WideCharacterFillingARow", 9, 2, func(ft *fakeTerminal) { ft.Print("字x") },
			[]string{"", "        字", "", ""}, [2]int{11, 2}},
		{"CombiningMarkPrintedAloneJoinsTheCharacterBefore", 3, 2, func(ft *fakeTerminal) {
			ft.Print("a")
			ft.Print("\u0301")
		}, []string{"", "  a\u0301", "", ""}, [2]int{4, 2}},
		{"CombiningMarkPrintedAloneJoinsAWideCharacter", 1, 1, func(ft *fakeTerminal) {
			ft.Print("字")
			ft.PutChar('\u0301')
		}, []string{"字\u0301", "", "", ""}, [2]int{3, 1}},
		{"CombiningMarkAtTheEdgeJoinsTheLastCharacter", 1, 1, func(ft *fakeTerminal) {
			ft.Print("0123456789")
			ft.Print("\u0301")
		}, []string{"0123456789\u0301", "", "", ""}, [2]int{11, 1}},
		{"DrawingOverTheRightHalfOfAWideCharacterBlanksTheLeft", 1, 1, func(ft *fakeTerminal) {
			ft.Print("字字")
			ft.MoveCursor(2, 1)
			ft.Print("x")
		}, []string{" x字", "", "", ""}, [2]int{3, 1}},
		{"DrawingOverTheLeftHalfOfAWideCharacterBlanksTheRight", 1, 1, func(ft *fakeTerminal) {
			ft.Print("字字")
			ft.MoveCursor(3, 1)
			ft.Print("x")
		}, []string{"字x", "", "", ""}, [2]int{4, 1}},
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
