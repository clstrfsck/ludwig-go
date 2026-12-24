package terminal

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"ludwig-go/internal/highlight"
)

func fgStyle(index int) highlight.Style {
	return highlight.Style{FG: highlight.Color{Index: index}, BG: highlight.DefaultColor}
}

func TestStylesBeyondTheLastPairUsePairZero(t *testing.T) {
	var initialised []int
	a := &pairAllocator{
		colors:   256,
		maxPairs: 4,
		initPair: func(pair, _, _ int) bool { initialised = append(initialised, pair); return true },
		pairs:    map[colorPair]int{},
	}
	var got []int
	for fg := range 5 {
		got = append(got, a.pair(fgStyle(fg)))
	}
	assert.Equal(t, []int{1, 2, 3, 0, 0}, got)
	assert.Equal(t, []int{1, 2, 3}, initialised)
	assert.Equal(t, 2, a.pair(fgStyle(1)), "a pair is reused")
}

func TestStylesWhosePairCannotBeInitialisedUsePairZero(t *testing.T) {
	a := &pairAllocator{
		colors:   256,
		maxPairs: 256,
		initPair: func(int, int, int) bool { return false },
		pairs:    map[colorPair]int{},
	}
	assert.Equal(t, 0, a.pair(fgStyle(1)))
}
