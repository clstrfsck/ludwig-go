package ncurses

import "testing"

func TestAttrPairsIsTheFirstPairWithoutAnAttributeOfItsOwn(t *testing.T) {
	colorBits := ColorPair(AttrPairs() - 1)
	if colorBits == 0 {
		t.Fatalf("pair %d has no attribute value", AttrPairs()-1)
	}
	got := ColorPair(AttrPairs())
	wraps := got == ColorPair(0)
	spills := got&^colorBits != 0
	if !wraps && !spills {
		t.Errorf("pair %d gives %#x, which looks like a pair's own value", AttrPairs(), got)
	}
}
