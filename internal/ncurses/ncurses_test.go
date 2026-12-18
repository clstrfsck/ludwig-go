package ncurses

import "testing"

func TestAttrPairsIsTheFirstPairThatSpillsIntoOtherAttributes(t *testing.T) {
	colorBits := ColorPair(AttrPairs() - 1)
	if colorBits == 0 {
		t.Fatalf("pair %d has no attribute value", AttrPairs()-1)
	}
	if got := ColorPair(AttrPairs()); got&^colorBits == 0 {
		t.Errorf("pair %d gives %#x, within the colour bits %#x", AttrPairs(), got, colorBits)
	}
}
