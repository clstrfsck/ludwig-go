package ludwig

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"ludwig-go/internal/text"
)

func TestResizeKeepsDotOnTheScreen(t *testing.T) {
	const width = 40
	var content []string
	for i := range 100 {
		content = append(content, fmt.Sprintf("line %03d", i+1))
	}
	for _, from := range []int{4, 9, 24, 36} {
		for _, to := range []int{1, 2, 5, 9, 22, 36} {
			for _, dot := range []int{1, 5, 35, 60, 96, 100} {
				t.Run(fmt.Sprintf("From%dTo%dAtLine%d", from, to, dot), func(t *testing.T) {
					frame, _, ft := commandFrame(t, content...)
					ft.resize(width, from)
					Screen.Fixup(frame)
					frame.Dot = text.MarkCreate(advance(frame.FirstLine(), dot-1), 3, frame.Dot)
					Screen.Fixup(frame)

					ft.resize(width, to)
					Screen.Fixup(frame)

					row := frame.Dot.Line.ScrRowNr()
					if assert.True(t, row >= 1 && row <= to, "Dot is on row %d", row) {
						assert.Equal(t, content[dot-1], ft.Row(row))
						assert.Equal(t, [2]int{3, row}, [2]int{ft.x, ft.y}, "the cursor is at Dot")
					}
				})
			}
		}
	}
}
