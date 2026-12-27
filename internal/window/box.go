package window

import (
	"image"
	"strings"
)

// The weights of a box-drawing character's arms.
const (
	noArm = iota
	lightArm
	heavyArm
	doubleArm
)

// boxArms gives the weights of the arms that reach the middle of the cell
// from its top, right, bottom and left edges, for each character from
// U+2500. A character that is not made of such arms has none.
var boxArms = strings.Fields(
	"0101 0202 1010 2020 0000 0000 0000 0000 0000 0000 0000 0000 0110 0210 0120 0220 " + // ─━│┃┄┅┆┇┈┉┊┋┌┍┎┏
		"0011 0012 0021 0022 1100 1200 2100 2200 1001 1002 2001 2002 1110 1210 2110 1120 " + // ┐┑┒┓└┕┖┗┘┙┚┛├┝┞┟
		"2120 2210 1220 2220 1011 1012 2011 1021 2021 2012 1022 2022 0111 0112 0211 0212 " + // ┠┡┢┣┤┥┦┧┨┩┪┫┬┭┮┯
		"0121 0122 0221 0222 1101 1102 1201 1202 2101 2102 2201 2202 1111 1112 1211 1212 " + // ┰┱┲┳┴┵┶┷┸┹┺┻┼┽┾┿
		"2111 1121 2121 2112 2211 1122 1221 2212 1222 2122 2221 2222 0000 0000 0000 0000 " + // ╀╁╂╃╄╅╆╇╈╉╊╋╌╍╎╏
		"0303 3030 0310 0130 0330 0013 0031 0033 1300 3100 3300 1003 3001 3003 1310 3130 " + // ═║╒╓╔╕╖╗╘╙╚╛╜╝╞╟
		"3330 1013 3031 3033 0313 0131 0333 1303 3101 3303 1313 3131 3333 0000 0000 0000 " + // ╠╡╢╣╤╥╦╧╨╩╪╫╬╭╮╯
		"0000 0000 0000 0000 0001 1000 0100 0010 0002 2000 0200 0020 0201 1020 0102 2010") // ╰╱╲╳╴╵╶╷╸╹╺╻╼╽╾╿

// boxBars returns the bars that draw the box-drawing character r filling
// cell, with light lines of the given thickness, or nil if r is not one that
// bars can draw.
func boxBars(r rune, cell image.Rectangle, thickness int) []image.Rectangle {
	i := int(r - 0x2500)
	if i < 0 || i >= len(boxArms) || boxArms[i] == "0000" {
		return nil
	}
	var arms [4]int
	for side, weight := range boxArms[i] {
		arms[side] = int(weight - '0')
	}
	var bars []image.Rectangle
	for side, weight := range arms {
		// Each arm is worked out as if it pointed right, with the axes
		// swapped for up and down, and the direction reversed for up and
		// left.
		vertical, reversed := side%2 == 0, side == 0 || side == 3
		along, across := cell.Min.X+cell.Dx()/2, cell.Min.Y+cell.Dy()/2
		end := cell.Max.X
		if vertical {
			along, across = across, along
			end = cell.Max.Y
		}
		if reversed {
			end = cell.Min.X
			if vertical {
				end = cell.Min.Y
			}
		}
		before, after := arms[(side+3)%4], arms[(side+1)%4]
		if reversed != vertical {
			// So that before is the arm at the lower coordinate.
			before, after = after, before
		}
		for _, line := range armLines(weight, arms[(side+2)%4], before, after, thickness) {
			start := along + line.start
			if reversed {
				start = along - line.start
			}
			low, high := band(start, line.overlap)
			if reversed {
				low = end
			} else {
				high = end
			}
			top, bottom := band(across+line.offset, line.width)
			if vertical {
				bars = append(bars, image.Rect(top, low, bottom, high))
			} else {
				bars = append(bars, image.Rect(low, top, high, bottom))
			}
		}
	}
	return bars
}

// band returns the pixels that a line of the given width centred on c takes.
func band(c, width int) (low, high int) {
	return c - width/2, c - width/2 + width
}

// armLine is one line of an arm that points along an axis.
type armLine struct {
	offset int // of the line from the middle, across the arm
	start  int // of the line from the middle, along the arm
	// overlap is the width of the line it meets at its start, which it
	// covers so that the corner is filled.
	overlap int
	width   int
}

// armLines returns the lines of an arm. opposite is the weight of the arm
// that continues it, and before and after are those of the arms to its two
// sides, before being at the lower coordinate across it.
func armLines(weight, opposite, before, after, thickness int) []armLine {
	widths := [...]int{noArm: 0, lightArm: thickness, heavyArm: 2 * thickness, doubleArm: thickness}
	overlap := max(widths[before], widths[after])
	gap := max(3*thickness/2, 2)
	switch weight {
	case noArm:
		return nil
	case lightArm, heavyArm:
		start := 0
		if opposite == noArm {
			switch {
			case before == doubleArm && after == doubleArm:
				start = gap
			case before == doubleArm || after == doubleArm:
				start = -gap
			}
		}
		return []armLine{{0, start, overlap, widths[weight]}}
	}
	// Each line of a double arm turns into the nearer line of a double arm
	// on its own side. With one only on the other side, it goes around the
	// outside of the corner.
	start := func(near, far int) int {
		switch {
		case near == doubleArm:
			return gap
		case far == doubleArm && opposite == noArm:
			return -gap
		}
		return 0
	}
	return []armLine{
		{-gap, start(before, after), overlap, thickness},
		{gap, start(after, before), overlap, thickness},
	}
}

// arc is a rounded corner: a line from from towards corner that turns to to.
type arc struct {
	from, corner, to [2]float32
	radius           float32
}

// boxArc returns the arc that draws the box-drawing character r filling
// cell, if it is one of the four rounded corners. It meets the light lines of
// the cells beside it.
func boxArc(r rune, cell image.Rectangle, thickness int) (arc, bool) {
	left, _ := band(cell.Min.X+cell.Dx()/2, thickness)
	top, _ := band(cell.Min.Y+cell.Dy()/2, thickness)
	x, y := float32(left)+float32(thickness)/2, float32(top)+float32(thickness)/2
	toX, toY := float32(cell.Max.X), float32(cell.Max.Y)
	switch r {
	case '╭':
	case '╮':
		toX = float32(cell.Min.X)
	case '╯':
		toX, toY = float32(cell.Min.X), float32(cell.Min.Y)
	case '╰':
		toY = float32(cell.Min.Y)
	default:
		return arc{}, false
	}
	return arc{
		from:   [2]float32{x, toY},
		corner: [2]float32{x, y},
		to:     [2]float32{toX, y},
		radius: float32(min(cell.Dx(), cell.Dy())) / 2,
	}, true
}
