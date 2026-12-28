package ludwig

import (
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/require"

	"ludwig-go/internal/text"
)

// TestTabStopsAgainstFlags makes random changes to tab stops and to a plain
// list of flags, one a column, and checks that they agree.
func TestTabStopsAgainstFlags(t *testing.T) {
	requireSame := func(t *testing.T, flags []bool, tabs *tabStops, cols []int) {
		t.Helper()
		next := func(col, step int) int {
			for col += step; col > 0 && col < text.MaxStrLenP; col += step {
				if flags[col] {
					break
				}
			}
			return min(max(col, 0), text.MaxStrLenP)
		}
		for _, col := range cols {
			if col >= 1 && col <= text.MaxStrLen {
				require.Equal(t, flags[col], tabs.has(col), "column %d", col)
			}
			for _, step := range []int{1, -1} {
				require.Equal(t, next(col, step), tabs.next(col, step), "from column %d by %d", col, step)
			}
		}
	}

	cols := []int{0, text.MaxStrLenP}
	for col := 1; col <= 60; col++ {
		cols = append(cols, col, text.MaxStrLenP-col)
	}
	for seed := range uint64(20) {
		r := rand.New(rand.NewPCG(seed, 3))
		flags := make([]bool, text.MaxStrLenP)
		var tabs tabStops
		switch width := r.IntN(12); {
		case width > 1:
			tabs = regularTabStops(width)
			for col := 1; col <= text.MaxStrLen; col += width {
				flags[col] = true
			}
		case width == 1:
			tabs = listedTabStops(40, 3, 40, text.MaxStrLen)
			flags[3], flags[40], flags[text.MaxStrLen] = true, true, true
		}
		requireSame(t, flags, &tabs, cols)
		for range 60 {
			col, on := cols[2+r.IntN(len(cols)-2)], r.IntN(2) == 0
			before, copied := append([]bool{}, flags...), tabs
			tabs.set(col, on)
			flags[col] = on
			requireSame(t, flags, &tabs, cols)
			requireSame(t, before, &copied, cols)
		}
	}
}
