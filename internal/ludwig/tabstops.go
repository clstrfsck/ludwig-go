package ludwig

import (
	"fmt"
	"slices"

	"ludwig-go/internal/text"
)

// tabStops is the columns with a tab stop, from 1 to text.MaxStrLen. The zero
// value has none. It holds a rule and its exceptions, not every column, as
// stops at a regular width run to the end of the longest line.
type tabStops struct {
	// every is the width of regular stops, the first at column 1, or 0.
	every int
	// flipped is the columns, in order, that have a stop where the rule gives
	// none or none where it gives one. Copies of a tabStops share it, so it is
	// replaced, never changed in place.
	flipped []int
}

// regularTabStops returns a stop at column 1 and every width columns after.
func regularTabStops(width int) tabStops {
	return tabStops{every: min(width, text.MaxStrLen)}
}

// listedTabStops returns stops at cols, given in any order.
func listedTabStops(cols ...int) tabStops {
	return tabStops{flipped: slices.Compact(slices.Sorted(slices.Values(cols)))}
}

// areRegular reports whether the stops are at a regular width with no exceptions.
func (t *tabStops) areRegular() bool {
	return t.every > 0 && len(t.flipped) == 0
}

// String says where the stops are, if that is short.
func (t *tabStops) String() string {
	if t.areRegular() {
		return fmt.Sprintf("Every %d columns", t.every)
	}
	return "As in ruler"
}

func (t *tabStops) has(col int) bool {
	_, flipped := slices.BinarySearch(t.flipped, col)
	regular := t.every > 0 && (col-1)%t.every == 0
	return regular != flipped
}

func (t *tabStops) set(col int, on bool) {
	if t.has(col) == on {
		return
	}
	i, flipped := slices.BinarySearch(t.flipped, col)
	if flipped {
		t.flipped = slices.Delete(slices.Clone(t.flipped), i, i+1)
	} else {
		t.flipped = slices.Insert(slices.Clone(t.flipped), i, col)
	}
}

// next returns the nearest stop to col, not counting col itself, to its right
// if step is 1 or to its left if step is -1. With none, it returns the column
// just beyond that end of the line: text.MaxStrLenP or 0.
func (t *tabStops) next(col, step int) int {
	for {
		regular, flipped := t.nextRegular(col, step), t.nextFlipped(col, step)
		switch {
		case (regular-flipped)*step > 0:
			return flipped
		case regular != flipped || regular <= 0 || regular >= text.MaxStrLenP:
			return regular
		}
		// The nearest regular stop has been taken away, so look beyond it.
		col = regular
	}
}

// nextRegular is next for the rule alone.
func (t *tabStops) nextRegular(col, step int) int {
	switch {
	case step > 0 && t.every > 0:
		return min((col-1+t.every)/t.every*t.every+1, text.MaxStrLenP)
	case step > 0:
		return text.MaxStrLenP
	case t.every > 0 && col > 1:
		return (col-2)/t.every*t.every + 1
	}
	return 0
}

// nextFlipped is next for the flipped columns alone.
func (t *tabStops) nextFlipped(col, step int) int {
	i, found := slices.BinarySearch(t.flipped, col)
	if step < 0 {
		if i == 0 {
			return 0
		}
		return t.flipped[i-1]
	}
	if found {
		i++
	}
	if i == len(t.flipped) {
		return text.MaxStrLenP
	}
	return t.flipped[i]
}
