package ludwig

import "ludwig-go/internal/text"

// tabStops is the columns with a tab stop, from 1 to text.MaxStrLen. The zero
// value has none.
type tabStops [text.MaxStrLenP]bool

// regularTabStops returns a stop at column 1 and every width columns after.
func regularTabStops(width int) tabStops {
	var t tabStops
	width = min(width, text.MaxStrLen)
	for col := 1; col <= text.MaxStrLen; col += width {
		t[col] = true
	}
	return t
}

// listedTabStops returns stops at cols, given in any order.
func listedTabStops(cols ...int) tabStops {
	var t tabStops
	for _, col := range cols {
		t[col] = true
	}
	return t
}

func (t *tabStops) has(col int) bool {
	return t[col]
}

func (t *tabStops) set(col int, on bool) {
	t[col] = on
}

// next returns the nearest stop to col, not counting col itself, to its right
// if step is 1 or to its left if step is -1. With none, it returns the column
// just beyond that end of the line: text.MaxStrLenP or 0.
func (t *tabStops) next(col, step int) int {
	for col += step; col > 0 && col < text.MaxStrLenP; col += step {
		if t[col] {
			return col
		}
	}
	return min(max(col, 0), text.MaxStrLenP)
}
