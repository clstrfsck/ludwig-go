package window

import (
	"image"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// boxPicture draws a box-drawing character as rows of pixels.
func boxPicture(t *testing.T, r rune, cell image.Rectangle, thickness int) []string {
	t.Helper()
	bars := boxBars(r, cell, thickness)
	require.NotNil(t, bars, "%c", r)
	var rows []string
	for y := cell.Min.Y; y < cell.Max.Y; y++ {
		var row strings.Builder
		for x := cell.Min.X; x < cell.Max.X; x++ {
			pixel := byte('.')
			for _, bar := range bars {
				if image.Pt(x, y).In(bar) {
					pixel = '#'
				}
			}
			row.WriteByte(pixel)
		}
		rows = append(rows, row.String())
	}
	return rows
}

func TestBoxBars(t *testing.T) {
	for _, tc := range []struct {
		r    rune
		want string
	}{
		{'─', "....... ....... ....... ....... ####### ....... ....... ....... ......."},
		{'╷', "....... ....... ....... ....... ...#... ...#... ...#... ...#... ...#..."},
		{'┌', "....... ....... ....... ....... ...#### ...#... ...#... ...#... ...#..."},
		{'┘', "...#... ...#... ...#... ...#... ####... ....... ....... ....... ......."},
		{'┼', "...#... ...#... ...#... ...#... ####### ...#... ...#... ...#... ...#..."},
		{'━', "....... ....... ....... ####### ####### ....... ....... ....... ......."},
		{'┏', "....... ....... ....... ..##### ..##### ..##... ..##... ..##... ..##..."},
		{'═', "....... ....... ####### ....... ....... ....... ####### ....... ......."},
		{'╔', "....... ....... .###### .#..... .#..... .#..... .#...## .#...#. .#...#."},
		{'╝', ".#...#. .#...#. ##...#. .....#. .....#. .....#. ######. ....... ......."},
		{'╬', ".#...#. .#...#. ##...## ....... ....... ....... ##...## .#...#. .#...#."},
		{'╤', "....... ....... ####### ....... ....... ....... ####### ...#... ...#..."},
		{'╒', "....... ....... ...#### ...#... ...#... ...#... ...#### ...#... ...#..."},
		{'╓', "....... ....... ....... ....... .###### .#...#. .#...#. .#...#. .#...#."},
		{'╪', "...#... ...#... ####### ...#... ...#... ...#... ####### ...#... ...#..."},
		{'╕', "....... ....... ####... ...#... ...#... ...#... ####... ...#... ...#..."},
		{'╧', "...#... ...#... ####### ....... ....... ....... ####### ....... ......."},
	} {
		assert.Equal(t, strings.Fields(tc.want), boxPicture(t, tc.r, image.Rect(70, 90, 77, 99), 1), "%c", tc.r)
	}
	for _, tc := range []struct {
		r    rune
		want string
	}{
		{'┏', "........ ........ ........ ........ ........ ..###### ..###### ..###### ..###### ..####.. ..####.. ..####.. ..####.. ..####.."},
		{'╔', "........ ........ ........ ######## ######## ##...... ##...... ##...... ##...... ##....## ##....## ##....## ##....## ##....##"},
	} {
		assert.Equal(t, strings.Fields(tc.want), boxPicture(t, tc.r, image.Rect(70, 90, 78, 104), 2), "%c with thicker lines", tc.r)
	}
}

// edges returns the pixels a character draws on each edge of its cell, from
// the top clockwise, in the order of boxArms.
func edges(t *testing.T, r rune, width, height, thickness int) [4]string {
	t.Helper()
	rows := boxPicture(t, r, image.Rect(0, 0, width, height), thickness)
	var left, right strings.Builder
	for _, row := range rows {
		left.WriteByte(row[0])
		right.WriteByte(row[width-1])
	}
	return [4]string{rows[0], right.String(), rows[height-1], left.String()}
}

func TestEveryBoxCharacterReachesTheEdgesItsArmsDo(t *testing.T) {
	require.Len(t, boxArms, 0x80)
	for _, size := range [][3]int{{8, 16, 1}, {17, 32, 2}, {25, 49, 3}} {
		horizontal := map[byte]string{'0': strings.Repeat(".", size[1])}
		vertical := map[byte]string{'0': strings.Repeat(".", size[0])}
		for weight, lines := range map[byte][2]rune{'1': {'─', '│'}, '2': {'━', '┃'}, '3': {'═', '║'}} {
			horizontal[weight] = edges(t, lines[0], size[0], size[1], size[2])[1]
			vertical[weight] = edges(t, lines[1], size[0], size[1], size[2])[0]
		}
		for i, arms := range boxArms {
			if arms == "0000" {
				continue
			}
			cell := image.Rect(70, 90, 70+size[0], 90+size[1])
			for _, bar := range boxBars(rune(0x2500+i), cell, size[2]) {
				assert.True(t, bar.In(cell), "%c at %v draws %v, outside its cell", 0x2500+i, size, bar)
			}
			want := [4]string{vertical[arms[0]], horizontal[arms[1]], vertical[arms[2]], horizontal[arms[3]]}
			assert.Equal(t, want, edges(t, rune(0x2500+i), size[0], size[1], size[2]), "%c at %v", 0x2500+i, size)
		}
	}
}

func TestBoxBarsLeavesTheRestToFonts(t *testing.T) {
	for _, r := range "a┄╱╭▀█" {
		assert.Nil(t, boxBars(r, image.Rect(0, 0, 8, 16), 1), "%c", r)
	}
}

func TestBoxArcs(t *testing.T) {
	cell := image.Rect(16, 32, 24, 48)
	for _, tc := range []struct {
		r        rune
		from, to [2]float32
	}{
		{'╭', [2]float32{20.5, 48}, [2]float32{24, 40.5}},
		{'╮', [2]float32{20.5, 48}, [2]float32{16, 40.5}},
		{'╯', [2]float32{20.5, 32}, [2]float32{16, 40.5}},
		{'╰', [2]float32{20.5, 32}, [2]float32{24, 40.5}},
	} {
		got, ok := boxArc(tc.r, cell, 1)
		require.True(t, ok)
		assert.Equal(t, arc{from: tc.from, corner: [2]float32{20.5, 40.5}, to: tc.to, radius: 4}, got, "%c", tc.r)
	}
	_, ok := boxArc('┌', cell, 1)
	assert.False(t, ok)
}
