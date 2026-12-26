// Tests for functions in line.go

package text

import (
	"slices"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// blocksFrame builds a frame of lines with no text, held in bottom nodes
// of the given sizes, followed by the end-of-page line in a node of its
// own, for tests where the boundaries between nodes matter. It returns the
// lines of each node, the end-of-page line's last.
func blocksFrame(sizes ...int) (*Frame, [][]*Line) {
	frame := &Frame{
		SpaceLeft:   maxTestSpace,
		SpaceLimit:  maxTestSpace,
		ScrWidth:    80,
		MarginLeft:  1,
		MarginRight: MaxStrLen,
	}
	eop := frame.CreateEOP()
	var chain LineChain
	var nodes []*indexNode
	var blocks [][]*Line
	for _, size := range sizes {
		n := &indexNode{frame: frame, lines: size}
		for range size {
			line := &Line{}
			chain.Append(line)
			n.leaf = append(n.leaf, line)
		}
		renumberSlots(n, 0)
		nodes = append(nodes, n)
		blocks = append(blocks, slices.Clone(n.leaf))
	}
	chain.Append(eop)
	nodes = append(nodes, frame.index)
	blocks = append(blocks, []*Line{eop})
	for len(nodes) > 1 {
		var parents []*indexNode
		for from := 0; from < len(nodes); from += indexFanout {
			parent := &indexNode{frame: frame, children: slices.Clone(nodes[from:min(from+indexFanout, len(nodes))])}
			for _, child := range parent.children {
				parent.lines += child.lines
			}
			renumberSlots(parent, 0)
			parents = append(parents, parent)
		}
		nodes = parents
	}
	frame.index = nodes[0]
	return frame, blocks
}

// oneLineFrame returns a frame holding one line with no text.
func oneLineFrame() (*Frame, *Line) {
	line, _ := LinesCreate(1)
	return newTestFrame([]*Line{line}), line
}

// createTestFrameWithEOP creates a frame holding only its end-of-page line.
func createTestFrameWithEOP() (*Frame, *Line) {
	frame := newTestFrame(nil)
	return frame, frame.LastLine()
}

// requireLines checks that frame is consistent and holds lines, in order,
// followed by its end-of-page line, with every line numbered and found by
// its number.
func requireLines(t *testing.T, frame *Frame, lines []*Line) {
	t.Helper()
	require.NoError(t, frame.Check())
	all := append(append([]*Line(nil), lines...), frame.LastLine())
	require.Equal(t, len(all), len(collect(frame.Lines())), "number of lines")
	for i, line := range collect(frame.Lines()) {
		require.Same(t, all[i], line, "line %d", i+1)
		require.Equal(t, i+1, line.Number(), "line %d's number", i+1)
		require.Same(t, line, frame.LineFromNumber(i+1), "line %d by number", i+1)
	}
}

// without returns lines less those from first to last.
func without(lines []*Line, first, last int) []*Line {
	return append(append([]*Line(nil), lines[:first]...), lines[last+1:]...)
}

func concat(blocks ...[]*Line) []*Line {
	var out []*Line
	for _, b := range blocks {
		out = append(out, b...)
	}
	return out
}

// Tests for Line.Number

func TestLineNumber(t *testing.T) {
	frame, blocks := blocksFrame(10, 10)

	t.Run("FirstLineInBlock", func(t *testing.T) {
		assert.Equal(t, 1, blocks[0][0].Number())
	})

	t.Run("LastLineInBlock", func(t *testing.T) {
		assert.Equal(t, 10, blocks[0][9].Number())
	})

	t.Run("MiddleLineInBlock", func(t *testing.T) {
		assert.Equal(t, 6, blocks[0][5].Number())
	})

	t.Run("LineInSecondBlock", func(t *testing.T) {
		assert.Equal(t, 11, blocks[1][0].Number())
	})

	t.Run("EndOfPageLine", func(t *testing.T) {
		assert.Equal(t, 21, frame.LastLine().Number())
	})
}

// Tests for Frame.LineFromNumber

func TestLineFromNumber(t *testing.T) {
	frame, blocks := blocksFrame(20, 30, 25)

	t.Run("FirstLine", func(t *testing.T) {
		assert.Same(t, blocks[0][0], frame.LineFromNumber(1))
	})

	t.Run("LastLineInBlock", func(t *testing.T) {
		assert.Same(t, blocks[0][19], frame.LineFromNumber(20))
	})

	t.Run("MiddleLine", func(t *testing.T) {
		assert.Same(t, blocks[0][4], frame.LineFromNumber(5))
	})

	t.Run("LineInSecondBlock", func(t *testing.T) {
		assert.Same(t, blocks[1][14], frame.LineFromNumber(35))
	})

	t.Run("LineInThirdBlock", func(t *testing.T) {
		assert.Same(t, blocks[2][9], frame.LineFromNumber(60))
	})

	t.Run("EndOfPageLine", func(t *testing.T) {
		assert.Same(t, frame.LastLine(), frame.LineFromNumber(76))
	})

	t.Run("LineNumberOutOfRange", func(t *testing.T) {
		assert.Nil(t, frame.LineFromNumber(77))
		assert.Nil(t, frame.LineFromNumber(0))
	})

	t.Run("EveryLine", func(t *testing.T) {
		requireLines(t, frame, concat(blocks[0], blocks[1], blocks[2]))
	})
}

// Tests for Line.ChangeLength

func TestChangeLength(t *testing.T) {
	t.Run("ExpandFromZero", func(t *testing.T) {
		frame, line := oneLineFrame()

		originalSpace := frame.SpaceLeft

		line.ChangeLength(15)

		assert.NotZero(t, line.Len(), "the line should have a buffer")
		// Should be quantized to 20
		assert.Equal(t, 20, line.Len(), "Expected length 20 (quantized)")
		assert.Equal(t, originalSpace-20, frame.SpaceLeft, "SpaceLeft not updated correctly")
	})

	t.Run("ExpandLength", func(t *testing.T) {
		frame, line := oneLineFrame()

		// Set initial length
		line.ChangeLength(10)
		space1 := frame.SpaceLeft

		// Expand to 25
		line.ChangeLength(25)

		// Should be quantized to 30
		assert.Equal(t, 30, line.Len(), "Expected length 30 (quantized)")
		// Space change: -30 + 20 = -10 from space1
		expectedSpace := space1 - 30 + 20
		assert.Equal(t, expectedSpace, frame.SpaceLeft, "SpaceLeft not updated correctly")
	})

	t.Run("ShrinkLength", func(t *testing.T) {
		frame, line := oneLineFrame()

		// Set initial length
		line.ChangeLength(100)
		oldLen := line.Len() // Will be 110 (quantized from 100)
		space1 := frame.SpaceLeft

		// Shrink to 20
		line.ChangeLength(20)

		// Should be quantized to 30 (20/10 + 1) * 10 = 30
		assert.Equal(t, 30, line.Len(), "Expected length 30 (quantized)")
		// Space freed: oldLen - 30
		expectedSpace := space1 + oldLen - 30
		assert.Equal(t, expectedSpace, frame.SpaceLeft, "SpaceLeft not updated correctly")
	})

	t.Run("SetToZero", func(t *testing.T) {
		frame, line := oneLineFrame()

		// Set initial length
		line.ChangeLength(50)
		space1 := frame.SpaceLeft

		// Set to zero
		line.ChangeLength(0)

		assert.Zero(t, line.Len(), "the line should have no buffer when its length is 0")
		assert.Equal(t, 0, line.Len(), "Expected length 0")
		// All space should be freed
		assert.Equal(t, space1+60, frame.SpaceLeft, "SpaceLeft not updated correctly")
	})

	t.Run("QuantizationBehavior", func(t *testing.T) {
		_, line := oneLineFrame()

		// Quantization formula: (newLength/10 + 1) * 10
		// This always rounds UP to next 10
		testCases := []struct {
			requested int
			expected  int
		}{
			{1, 10},                          // (1/10 + 1) * 10 = 10
			{5, 10},                          // (5/10 + 1) * 10 = 10
			{9, 10},                          // (9/10 + 1) * 10 = 10
			{10, 20},                         // (10/10 + 1) * 10 = 20
			{11, 20},                         // (11/10 + 1) * 10 = 20
			{19, 20},                         // (19/10 + 1) * 10 = 20
			{20, 30},                         // (20/10 + 1) * 10 = 30
			{21, 30},                         // (21/10 + 1) * 10 = 30
			{95, 100},                        // (95/10 + 1) * 10 = 100
			{MaxStrLen - 20, MaxStrLen - 10}, // still below threshold
			{MaxStrLen - 11, MaxStrLen - 10}, // still below threshold
			{MaxStrLen - 10, MaxStrLen},      // >= MaxStrLen - 10, caps to MaxStrLen
			{MaxStrLen - 5, MaxStrLen},       // >= MaxStrLen - 10
			{MaxStrLen, MaxStrLen},
			{MaxStrLen + 10, MaxStrLen}, // Should cap at MaxStrLen
		}

		for _, tc := range testCases {
			line.ChangeLength(tc.requested)
			assert.Equal(t, tc.expected, line.Len(), "ChangeLength(%d): expected %d", tc.requested, tc.expected)
		}
	})

	t.Run("LineWithoutGroup", func(t *testing.T) {
		// Line not attached to a group (no frame)
		line := &Line{
			Str: *EmptyStr(),
		}

		line.ChangeLength(20)

		// Should be quantized to 30
		assert.Equal(t, 30, line.Len(), "Expected length 30 (quantized)")
		// Should not panic even without a group
	})
}

// Tests for LinesCreate and LinesDestroy

func TestLinesCreate(t *testing.T) {
	t.Run("CreateSingleLine", func(t *testing.T) {
		firstLine, lastLine := LinesCreate(1)

		assert.NotNil(t, firstLine, "firstLine is nil")
		assert.NotNil(t, lastLine, "lastLine is nil")
		assert.Equal(t, lastLine, firstLine, "For single line, firstLine should equal lastLine")
		assert.Nil(t, firstLine.flink, "Single line FLink should be nil")
		assert.Nil(t, firstLine.blink, "Single line BLink should be nil")
	})

	t.Run("CreateMultipleLines", func(t *testing.T) {
		firstLine, lastLine := LinesCreate(5)

		assert.NotNil(t, firstLine, "firstLine is nil")
		assert.NotNil(t, lastLine, "lastLine is nil")

		// Count lines
		count := 0
		line := firstLine
		for line != nil {
			count++
			if line.flink == nil {
				assert.Equal(t, lastLine, line, "Last line in chain doesn't match lastLine")
				break
			}
			line = line.flink
		}

		assert.Equal(t, 5, count, "Expected 5 lines")
	})

	t.Run("VerifyLinkage", func(t *testing.T) {
		firstLine, _ := LinesCreate(10)

		// Verify forward and backward linkage
		line := firstLine
		var prevLine *Line
		count := 0

		for line != nil {
			assert.Equal(t, prevLine, line.blink, "Line %d: BLink mismatch", count)
			prevLine = line
			line = line.flink
			count++
		}

		assert.Equal(t, 10, count, "Expected 10 lines")
	})

	t.Run("ZeroLines", func(t *testing.T) {
		firstLine, lastLine := LinesCreate(0)

		assert.Nil(t, firstLine, "LinesCreate should return nil for zero lines")
		assert.Nil(t, lastLine, "LinesCreate should return nil for zero lines")
	})

	t.Run("VerifyInitialization", func(t *testing.T) {

		firstLine, _ := LinesCreate(3)

		line := firstLine
		for line != nil {
			assert.Nil(t, line.Frame(), "Line should be in no frame")
			assert.Nil(t, line.Marks(), "Line Marks should be nil")
			assert.Zero(t, line.Len(), "a new line should have no buffer")
			assert.Equal(t, 0, line.Len(), "Line Len should be 0")
			assert.Equal(t, 0, line.Used, "Line Used should be 0")
			assert.Equal(t, 0, line.ScrRowNr(), "Line ScrRowNr should be 0")
			line = line.flink
		}
	})
}

// Tests for Frame.CreateEOP and DestroyEOP

func TestCreateEOP(t *testing.T) {
	frame := &Frame{}
	eop := frame.CreateEOP()

	assert.Same(t, eop, frame.FirstLine())
	assert.Same(t, eop, frame.LastLine())
	assert.Same(t, frame, eop.Frame())
	assert.Equal(t, 1, eop.Number())
	assert.Same(t, eop, frame.LineFromNumber(1))
	assert.Nil(t, eop.Next())
	assert.Nil(t, eop.Prev())
	assert.Nil(t, eop.Marks())
	assert.Zero(t, eop.Len())
	assert.Equal(t, 0, eop.Used)
	assert.NoError(t, frame.Check())

	frame.DestroyEOP()
	assert.Nil(t, frame.FirstLine())
	assert.Nil(t, frame.LastLine())
	assert.Nil(t, frame.LineFromNumber(1))
}

// Tests for LinesInject

func TestLinesInject(t *testing.T) {
	t.Run("IntoAnEmptyFrame", func(t *testing.T) {
		frame, eop := createTestFrameWithEOP()
		first, last := LinesCreate(3)
		for line := range LinesBetween(first, last) {
			line.ChangeLength(10)
			line.Used = 10
		}
		originalSpace := frame.SpaceLeft

		LinesInject(first, last, eop)

		requireLines(t, frame, collect(LinesBetween(first, last)))
		assert.Equal(t, originalSpace-3*20, frame.SpaceLeft, "each line's length, quantized from 10 to 20, is used")
	})

	t.Run("SingleLine", func(t *testing.T) {
		frame, eop := createTestFrameWithEOP()
		first, last := LinesCreate(1)

		LinesInject(first, last, eop)

		requireLines(t, frame, []*Line{first})
		assert.Same(t, first, eop.Prev())
		assert.Same(t, eop, first.Next())
	})

	t.Run("IntoTheMiddleOfABlock", func(t *testing.T) {
		frame, blocks := blocksFrame(10)
		first, last := LinesCreate(5)
		injected := collect(LinesBetween(first, last))

		LinesInject(first, last, blocks[0][5])

		requireLines(t, frame, concat(blocks[0][:5], injected, blocks[0][5:]))
	})

	t.Run("BeforeTheFirstLine", func(t *testing.T) {
		frame, blocks := blocksFrame(10, 10)
		first, last := LinesCreate(3)
		injected := collect(LinesBetween(first, last))

		LinesInject(first, last, blocks[0][0])

		requireLines(t, frame, concat(injected, blocks[0], blocks[1]))
	})

	t.Run("BetweenBlocks", func(t *testing.T) {
		frame, blocks := blocksFrame(indexFanout, indexFanout)
		first, last := LinesCreate(7)
		injected := collect(LinesBetween(first, last))

		LinesInject(first, last, blocks[1][0])

		requireLines(t, frame, concat(blocks[0], injected, blocks[1]))
	})

	t.Run("MoreThanABlockHolds", func(t *testing.T) {
		for _, count := range []int{indexFanout - 1, indexFanout, indexFanout + 10, 2 * indexFanout, 10*indexFanout + 3} {
			frame, eop := createTestFrameWithEOP()
			first, last := LinesCreate(count)

			LinesInject(first, last, eop)

			requireLines(t, frame, collect(LinesBetween(first, last)))
		}
	})

	t.Run("ManyIntoAFullBlock", func(t *testing.T) {
		frame, blocks := blocksFrame(indexFanout)
		first, last := LinesCreate(3 * indexFanout)
		injected := collect(LinesBetween(first, last))

		LinesInject(first, last, blocks[0][10])

		requireLines(t, frame, concat(blocks[0][:10], injected, blocks[0][10:]))
	})
}

// Tests for LinesExtract

func TestLinesExtract(t *testing.T) {
	t.Run("SingleLine", func(t *testing.T) {
		frame, blocks := blocksFrame(10)
		line := blocks[0][5]
		line.ChangeLength(10)
		originalSpace := frame.SpaceLeft

		LinesExtract(line, line)

		requireLines(t, frame, without(blocks[0], 5, 5))
		assert.Nil(t, line.Next(), "an extracted line is unlinked")
		assert.Nil(t, line.Prev(), "an extracted line is unlinked")
		assert.Equal(t, originalSpace+line.Len(), frame.SpaceLeft, "its space is given back")
	})

	t.Run("SeveralLines", func(t *testing.T) {
		frame, blocks := blocksFrame(10)

		LinesExtract(blocks[0][2], blocks[0][4])

		requireLines(t, frame, without(blocks[0], 2, 4))
		assert.Equal(t, collect(LinesBetween(blocks[0][2], blocks[0][4])), blocks[0][2:5], "the extracted lines stay linked to each other")
		assert.Nil(t, blocks[0][4].Next())
	})

	t.Run("FirstLine", func(t *testing.T) {
		frame, blocks := blocksFrame(10)

		LinesExtract(blocks[0][0], blocks[0][0])

		requireLines(t, frame, blocks[0][1:])
	})

	t.Run("LineBeforeTheEndOfPage", func(t *testing.T) {
		frame, blocks := blocksFrame(10)

		LinesExtract(blocks[0][9], blocks[0][9])

		requireLines(t, frame, blocks[0][:9])
		assert.Same(t, frame.LastLine(), blocks[0][8].Next())
	})

	t.Run("AWholeBlock", func(t *testing.T) {
		frame, blocks := blocksFrame(10, 10, 10)

		LinesExtract(blocks[1][0], blocks[1][9])

		requireLines(t, frame, concat(blocks[0], blocks[2]))
		assert.Same(t, blocks[2][0], blocks[0][9].Next())
	})

	t.Run("AcrossTwoBlocks", func(t *testing.T) {
		frame, blocks := blocksFrame(20, 20)

		LinesExtract(blocks[0][14], blocks[1][4])

		requireLines(t, frame, concat(blocks[0][:14], blocks[1][5:]))
	})

	t.Run("AcrossSeveralBlocks", func(t *testing.T) {
		frame, blocks := blocksFrame(10, 10, 10, 10)

		LinesExtract(blocks[0][3], blocks[3][6])

		requireLines(t, frame, concat(blocks[0][:3], blocks[3][7:]))
	})

	t.Run("EverythingButTheEndOfPage", func(t *testing.T) {
		frame, blocks := blocksFrame(10, 10, 10)

		LinesExtract(blocks[0][0], blocks[2][9])

		requireLines(t, frame, nil)
	})
}

// Integration tests

func TestLinesInjectExtractIntegration(t *testing.T) {
	t.Run("InjectThenExtractSameLines", func(t *testing.T) {
		frame, eop := createTestFrameWithEOP()
		first, last := LinesCreate(5)
		LinesInject(first, last, eop)
		originalSpace := frame.SpaceLeft

		LinesExtract(first, last)

		requireLines(t, frame, nil)
		assert.Equal(t, originalSpace, frame.SpaceLeft)
	})

	t.Run("MultipleInjectExtractOperations", func(t *testing.T) {
		frame, eop := createTestFrameWithEOP()

		first1, last1 := LinesCreate(10)
		LinesInject(first1, last1, eop)
		ten := collect(LinesBetween(first1, last1))
		requireLines(t, frame, ten)

		first2, last2 := LinesCreate(5)
		LinesInject(first2, last2, first1)
		five := collect(LinesBetween(first2, last2))
		requireLines(t, frame, concat(five, ten))

		LinesExtract(ten[0], ten[4])
		requireLines(t, frame, concat(five, ten[5:]))
	})

	t.Run("MoveLinesWithinTheFrame", func(t *testing.T) {
		frame, blocks := blocksFrame(10, 10)
		lines := concat(blocks[0], blocks[1])

		LinesExtract(lines[2], lines[6])
		LinesInject(lines[2], lines[6], lines[15])

		requireLines(t, frame, concat(lines[:2], lines[7:15], lines[2:7], lines[15:]))
	})
}

func TestLineSize(t *testing.T) {
	// A frame holds one of these for every line of its file, so a field
	// that took it past 80 bytes would cost every line the next size class.
	assert.LessOrEqual(t, unsafe.Sizeof(Line{}), uintptr(80))
	assert.LessOrEqual(t, unsafe.Sizeof(Str{}), uintptr(32))
}
