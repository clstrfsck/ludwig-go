// Tests for functions in line.go

package text

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Helper functions for test setup

// createTestFrameWithEOP creates a frame holding only its end-of-page line.
func createTestFrameWithEOP() (*Frame, *Group) {
	frame := newTestFrame(nil)
	return frame, frame.FirstGroup
}

// groupsFrame builds a frame whose groups hold the given numbers of lines,
// with no text, followed by a group holding only the end-of-page line, for
// tests that need groups laid out other than as LinesInject fills them. It
// returns the groups, the end-of-page group last.
func groupsFrame(sizes ...int) (*Frame, []*Group) {
	frame := &Frame{
		SpaceLeft:   maxTestSpace,
		SpaceLimit:  maxTestSpace,
		ScrWidth:    80,
		MarginLeft:  1,
		MarginRight: MaxStrLen,
	}
	var groups []*Group
	var chain LineChain
	lineNr := 1
	for _, size := range sizes {
		group := &Group{Frame: frame, FirstLineNr: lineNr, NrLines: size}
		for offset := range size {
			line := &Line{Group: group, OffsetNr: offset}
			chain.Append(line)
			if offset == 0 {
				group.FirstLine = line
			}
			group.LastLine = line
		}
		lineNr += size
		groups = append(groups, group)
	}
	eop := LineEOPCreate(frame)
	eop.FirstLineNr = lineNr
	chain.Append(eop.FirstLine)
	groups = append(groups, eop)
	for i := 1; i < len(groups); i++ {
		linkGroups(groups[i-1], groups[i])
	}
	frame.FirstGroup, frame.LastGroup = groups[0], eop
	return frame, groups
}

// linkGroups links two groups together
func linkGroups(first, second *Group) {
	if first != nil {
		first.flink = second
	}
	if second != nil {
		second.blink = first
	}
}

// validateGroupStructure checks all invariants in a group
func validateGroupStructure(t *testing.T, group *Group, expectedFirstLineNr int) {
	t.Helper()

	assert.NotNil(t, group, "Group is nil")

	assert.Equal(t, expectedFirstLineNr, group.FirstLineNr, "Group FirstLineNr mismatch")

	// Count lines and verify linkage
	lineCount := 0
	line := group.FirstLine
	var prevLine *Line

	for line != nil && lineCount < group.NrLines {
		assert.Equal(t, group, line.Group, "Line %d: group pointer mismatch", lineCount)
		assert.Equal(t, lineCount, line.OffsetNr, "Line %d: OffsetNr mismatch", lineCount)
		// Only check BLink if not the first line in the entire structure
		if lineCount > 0 {
			assert.Equal(t, prevLine, line.blink, "Line %d: BLink mismatch", lineCount)
		}
		if prevLine != nil {
			assert.Equal(t, line, prevLine.flink, "Line %d: previous FLink mismatch", lineCount)
		}

		prevLine = line
		line = line.flink
		lineCount++
	}

	assert.Equal(t, group.NrLines, lineCount, "Group line count mismatch")
	assert.Equal(t, prevLine, group.LastLine, "Group LastLine mismatch")
}

// validateFrameStructure validates all groups in a frame
func validateFrameStructure(t *testing.T, frame *Frame) {
	t.Helper()

	if frame.FirstGroup == nil {
		return // Empty frame is valid
	}

	group := frame.FirstGroup
	expectedLineNr := 1
	var prevGroup *Group

	for group != nil {
		assert.Equal(t, prevGroup, group.blink, "Group BLink mismatch at line %d", expectedLineNr)
		if prevGroup != nil {
			assert.Equal(t, group, prevGroup.flink, "Previous group FLink mismatch at line %d", expectedLineNr)
		}

		validateGroupStructure(t, group, expectedLineNr)
		expectedLineNr += group.NrLines

		prevGroup = group
		group = group.flink
	}

	assert.Equal(t, prevGroup, frame.LastGroup, "Frame LastGroup mismatch")
}

// Tests for Line.Number

func TestLineNumber(t *testing.T) {
	frame, groups := groupsFrame(10, 10)

	t.Run("FirstLineInGroup", func(t *testing.T) {
		assert.Equal(t, 1, groups[0].FirstLine.Number())
	})

	t.Run("LastLineInGroup", func(t *testing.T) {
		assert.Equal(t, 10, groups[0].LastLine.Number())
	})

	t.Run("MiddleLineInGroup", func(t *testing.T) {
		line := groups[0].FirstLine
		for range 5 {
			line = line.flink
		}
		assert.Equal(t, 6, line.Number())
	})

	t.Run("LineInSecondGroup", func(t *testing.T) {
		assert.Equal(t, 11, groups[1].FirstLine.Number())
	})

	t.Run("EndOfPageLine", func(t *testing.T) {
		assert.Equal(t, 21, frame.LastLine().Number())
	})
}

// Tests for Frame.LineFromNumber

func TestLineFromNumber(t *testing.T) {
	frame, groups := groupsFrame(20, 30, 25)

	t.Run("FirstLine", func(t *testing.T) {
		assert.Same(t, groups[0].FirstLine, frame.LineFromNumber(1))
	})

	t.Run("LastLineInGroup", func(t *testing.T) {
		assert.Same(t, groups[0].LastLine, frame.LineFromNumber(20))
	})

	t.Run("MiddleLine", func(t *testing.T) {
		line := frame.LineFromNumber(5)
		assert.Same(t, groups[0], line.Group)
		assert.Equal(t, 4, line.OffsetNr)
	})

	t.Run("LineInSecondGroup", func(t *testing.T) {
		line := frame.LineFromNumber(35)
		assert.Same(t, groups[1], line.Group)
		assert.Equal(t, 14, line.OffsetNr)
	})

	t.Run("LineInThirdGroup", func(t *testing.T) {
		line := frame.LineFromNumber(60)
		assert.Same(t, groups[2], line.Group)
		assert.Equal(t, 9, line.OffsetNr)
	})

	t.Run("EndOfPageLine", func(t *testing.T) {
		assert.Same(t, frame.LastLine(), frame.LineFromNumber(76))
	})

	t.Run("LineNumberOutOfRange", func(t *testing.T) {
		assert.Nil(t, frame.LineFromNumber(77))
		assert.Nil(t, frame.LineFromNumber(0))
	})

	t.Run("EveryLine", func(t *testing.T) {
		nr := 1
		for line := range frame.Lines() {
			assert.Same(t, line, frame.LineFromNumber(nr), "line %d", nr)
			assert.Equal(t, nr, line.Number())
			nr++
		}
	})
}

// Tests for Line.ChangeLength

func TestChangeLength(t *testing.T) {
	t.Run("ExpandFromZero", func(t *testing.T) {
		frame, groups := groupsFrame(1)
		line := groups[0].FirstLine

		originalSpace := frame.SpaceLeft

		line.ChangeLength(15)

		assert.NotNil(t, line.Str, "Str should not be nil")
		// Should be quantized to 20
		assert.Equal(t, 20, line.Len(), "Expected length 20 (quantized)")
		assert.Equal(t, originalSpace-20, frame.SpaceLeft, "SpaceLeft not updated correctly")
	})

	t.Run("ExpandLength", func(t *testing.T) {
		frame, groups := groupsFrame(1)
		line := groups[0].FirstLine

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
		frame, groups := groupsFrame(1)
		line := groups[0].FirstLine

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
		frame, groups := groupsFrame(1)
		line := groups[0].FirstLine

		// Set initial length
		line.ChangeLength(50)
		space1 := frame.SpaceLeft

		// Set to zero
		line.ChangeLength(0)

		assert.Nil(t, line.Str, "Str should be nil when length is 0")
		assert.Equal(t, 0, line.Len(), "Expected length 0")
		// All space should be freed
		assert.Equal(t, space1+60, frame.SpaceLeft, "SpaceLeft not updated correctly")
	})

	t.Run("QuantizationBehavior", func(t *testing.T) {
		_, groups := groupsFrame(1)
		line := groups[0].FirstLine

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
			Str: EmptyStr(),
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
			assert.Nil(t, line.Group, "Line Group should be nil")
			assert.Equal(t, 0, line.OffsetNr, "Line OffsetNr should be 0")
			assert.Nil(t, line.Marks, "Line Marks should be nil")
			assert.Nil(t, line.Str, "Line Str should be nil")
			assert.Equal(t, 0, line.Len(), "Line Len should be 0")
			assert.Equal(t, 0, line.Used, "Line Used should be 0")
			assert.Equal(t, 0, line.ScrRowNr, "Line ScrRowNr should be 0")
			line = line.flink
		}
	})
}

// Tests for LineEOPCreate

func TestLineEOPCreate(t *testing.T) {
	t.Run("CreateEOPGroup", func(t *testing.T) {
		frame, _ := emptyTestFrame()
		group := LineEOPCreate(frame)

		assert.NotNil(t, group, "group is nil")
		assert.Same(t, frame, group.Frame, "Group frame mismatch")
		assert.NotNil(t, group.FirstLine, "FirstLine is nil")
		assert.NotNil(t, group.LastLine, "LastLine is nil")
		assert.Equal(t, group.LastLine, group.FirstLine, "FirstLine should equal LastLine for EOP")
		assert.Equal(t, 1, group.FirstLineNr, "Expected FirstLineNr=1")
		assert.Equal(t, 1, group.NrLines, "Expected NrLines=1")
	})

	t.Run("VerifyEOPLineInitialization", func(t *testing.T) {
		frame, _ := emptyTestFrame()
		group := LineEOPCreate(frame)

		line := group.FirstLine
		assert.Nil(t, line.flink, "EOP line FLink should be nil")
		assert.Nil(t, line.blink, "EOP line BLink should be nil")
		assert.Equal(t, group, line.Group, "EOP line Group mismatch")
		assert.Equal(t, 0, line.OffsetNr, "EOP line OffsetNr should be 0")
		assert.Nil(t, line.Marks, "EOP line Marks should be nil")
		assert.Nil(t, line.Str, "EOP line Str should be nil")
		assert.Equal(t, 0, line.Len(), "EOP line Len should be 0")
		assert.Equal(t, 0, line.Used, "EOP line Used should be 0")
	})
}

// Tests for LinesInject - Basic cases

func TestLinesInject_Basic(t *testing.T) {
	t.Run("InjectIntoEOPGroup", func(t *testing.T) {
		frame, eopGroup := createTestFrameWithEOP()
		beforeLine := eopGroup.FirstLine

		// Create lines to inject
		firstLine, lastLine := LinesCreate(3)

		// Set some content on lines for space tracking
		line := firstLine
		for range 3 {
			line.ChangeLength(10)
			line.Used = 10
			line = line.flink
		}

		originalSpace := frame.SpaceLeft

		LinesInject(firstLine, lastLine, beforeLine)

		// Verify structure
		validateFrameStructure(t, frame)

		// Check line numbers
		lineNr := firstLine.Number()
		assert.Equal(t, 1, lineNr, "First injected line should be line 1")

		lineNr = beforeLine.Number()
		assert.Equal(t, 4, lineNr, "EOP line should now be line 4")

		// Check space was updated
		expectedSpace := originalSpace - 3*20 // 3 lines with length 20 each (quantized from 10)
		assert.Equal(t, expectedSpace, frame.SpaceLeft, "SpaceLeft: expected %d", expectedSpace)
	})

	t.Run("InjectSingleLine", func(t *testing.T) {
		frame, eopGroup := createTestFrameWithEOP()
		beforeLine := eopGroup.FirstLine

		firstLine, lastLine := LinesCreate(1)

		LinesInject(firstLine, lastLine, beforeLine)

		validateFrameStructure(t, frame)

		// Verify the line is properly linked
		assert.Equal(t, firstLine, beforeLine.blink, "beforeLine.BLink should be firstLine")
		assert.Equal(t, beforeLine, firstLine.flink, "firstLine.FLink should be beforeLine")
	})

	t.Run("InjectWithinGroupCapacity", func(t *testing.T) {
		frame, groups := groupsFrame(10)
		group := groups[0]

		// Get a line in the middle to inject before
		beforeLine := group.FirstLine
		for range 5 {
			beforeLine = beforeLine.flink
		}

		originalGroupCount := 1
		originalNrLines := group.NrLines

		firstLine, lastLine := LinesCreate(5)

		LinesInject(firstLine, lastLine, beforeLine)

		validateFrameStructure(t, frame)

		// Should still be one group if within capacity
		groupCount := 0
		g := frame.FirstGroup
		for g != nil {
			groupCount++
			g = g.flink
		}

		// We started with 10 lines and added 5, total 15 which fits in one group
		if groupCount != originalGroupCount {
			t.Logf("Group count changed from %d to %d (may need new groups)", originalGroupCount, groupCount)
		}

		// Total lines should be correct
		totalLines := 0
		g = frame.FirstGroup
		for g != nil {
			totalLines += g.NrLines
			g = g.flink
		}
		expectedTotal := originalNrLines + 5 + 1 // and the end-of-page line
		assert.Equal(t, expectedTotal, totalLines, "Total lines: expected %d", expectedTotal)
	})
}

func TestLinesInject_RequiringNewGroups(t *testing.T) {
	t.Run("InjectExceedingGroupCapacity", func(t *testing.T) {
		frame, eopGroup := createTestFrameWithEOP()
		beforeLine := eopGroup.FirstLine

		// Create more lines than MaxGroupLines
		lineCount := MaxGroupLines + 10
		firstLine, lastLine := LinesCreate(lineCount)

		LinesInject(firstLine, lastLine, beforeLine)

		validateFrameStructure(t, frame)

		// Count total lines and groups
		totalLines := 0
		groupCount := 0
		g := frame.FirstGroup
		for g != nil {
			totalLines += g.NrLines
			groupCount++
			g = g.flink
		}

		expectedTotal := lineCount + 1 // +1 for EOP
		assert.Equal(t, expectedTotal, totalLines, "Total lines: expected %d", expectedTotal)

		// Should have created multiple groups
		assert.GreaterOrEqual(t, groupCount, 2, "Expected at least 2 groups")
	})

	t.Run("InjectTwoMaxGroupLines", func(t *testing.T) {
		frame, eopGroup := createTestFrameWithEOP()
		beforeLine := eopGroup.FirstLine

		// Create exactly 2 * MaxGroupLines
		lineCount := 2 * MaxGroupLines
		firstLine, lastLine := LinesCreate(lineCount)

		LinesInject(firstLine, lastLine, beforeLine)

		validateFrameStructure(t, frame)

		// Count groups
		groupCount := 0
		g := frame.FirstGroup
		for g != nil {
			groupCount++
			g = g.flink
		}

		// Should have at least 3 groups (2 full + EOP group)
		assert.GreaterOrEqual(t, groupCount, 3, "Expected at least 3 groups")
	})
}

// Tests for LinesExtract - Basic cases

func TestLinesExtract_Basic(t *testing.T) {
	t.Run("ExtractSingleLine", func(t *testing.T) {
		frame, groups := groupsFrame(10)
		group := groups[0]

		// Extract the middle line (offset 5)
		extractLine := group.FirstLine
		for range 5 {
			extractLine = extractLine.flink
		}

		// Add some content so space is tracked
		extractLine.ChangeLength(10)
		originalSpace := frame.SpaceLeft

		LinesExtract(extractLine, extractLine)

		validateFrameStructure(t, frame)

		// Should have 9 lines now
		assert.Equal(t, 9, group.NrLines, "Expected 9 lines in group")

		// Verify extracted line is unlinked
		assert.Nil(t, extractLine.flink, "Extracted line FLink should be nil")
		assert.Nil(t, extractLine.blink, "Extracted line BLink should be nil")

		// Space should be freed
		assert.Greater(t, frame.SpaceLeft, originalSpace, "SpaceLeft should have increased: was %d", originalSpace)
	})

	t.Run("ExtractMultipleLines", func(t *testing.T) {
		frame, groups := groupsFrame(10)
		group := groups[0]

		// Extract lines 3-5 (offsets 2-4)
		firstLine := group.FirstLine
		for range 2 {
			firstLine = firstLine.flink
		}
		lastLine := firstLine.flink.flink

		LinesExtract(firstLine, lastLine)

		validateFrameStructure(t, frame)

		// Should have 7 lines now
		assert.Equal(t, 7, group.NrLines, "Expected 7 lines in group")
	})

	t.Run("ExtractFirstLine", func(t *testing.T) {
		frame, groups := groupsFrame(10)
		group := groups[0]

		firstLine := group.FirstLine

		LinesExtract(firstLine, firstLine)

		validateFrameStructure(t, frame)

		assert.Equal(t, 9, group.NrLines, "Expected 9 lines")
		assert.NotEqual(t, firstLine, group.FirstLine, "FirstLine should have changed")
	})

	t.Run("ExtractLastLine", func(t *testing.T) {
		frame, groups := groupsFrame(10)
		group, eopGroup := groups[0], groups[1]

		lastLine := group.LastLine

		LinesExtract(lastLine, lastLine)

		validateFrameStructure(t, frame)

		assert.Equal(t, 9, group.NrLines, "Expected 9 lines")
		assert.NotEqual(t, lastLine, group.LastLine, "LastLine should have changed")
		// Verify the group's last line now links to EOP
		assert.Equal(t, eopGroup.FirstLine, group.LastLine.flink, "Group's last line should link to EOP")
	})

	t.Run("ExtractAllLinesInGroup", func(t *testing.T) {
		frame, groups := groupsFrame(10, 10, 10)
		group1, group2, group3 := groups[0], groups[1], groups[2]

		firstLine := group2.FirstLine
		lastLine := group2.LastLine

		LinesExtract(firstLine, lastLine)

		validateFrameStructure(t, frame)

		// group2 should be removed
		assert.Equal(t, group3, frame.FirstGroup.flink, "group2 should have been removed")

		// Verify line numbering in remaining groups
		assert.Equal(t, 11, group3.FirstLineNr, "group3 FirstLineNr should be 11")

		// Verify group1 now links directly to group3
		assert.Equal(t, group3.FirstLine, group1.LastLine.flink, "group1 should now link directly to group3")
	})
}

func TestLinesExtract_MultipleGroups(t *testing.T) {
	t.Run("ExtractSpanningTwoGroups", func(t *testing.T) {
		frame, groups := groupsFrame(20, 20)
		group1, group2 := groups[0], groups[1]

		// Extract from line 15 to line 25 (spans both groups)
		firstLine := group1.FirstLine
		for range 14 {
			firstLine = firstLine.flink
		}
		lastLine := group2.FirstLine
		for range 4 {
			lastLine = lastLine.flink
		}

		LinesExtract(firstLine, lastLine)

		validateFrameStructure(t, frame)

		// Count total remaining lines
		totalLines := 0
		g := frame.FirstGroup
		for g != nil {
			totalLines += g.NrLines
			g = g.flink
		}

		expectedTotal := 40 - 11 + 1 // Started with 40, removed 11 lines (15-25 inclusive), plus 1 EOP
		assert.Equal(t, expectedTotal, totalLines, "Total lines: expected %d", expectedTotal)
	})

	t.Run("ExtractLeavingEmptyGroups", func(t *testing.T) {
		frame, groups := groupsFrame(10, 10, 10)
		group2, group3, eopGroup := groups[1], groups[2], groups[3]

		// Extract all of group2
		firstLine := group2.FirstLine
		lastLine := group2.LastLine

		LinesExtract(firstLine, lastLine)

		validateFrameStructure(t, frame)

		// Count groups (should be 3 now: group1, group3, eopGroup)
		groupCount := 0
		g := frame.FirstGroup
		for g != nil {
			groupCount++
			g = g.flink
		}

		assert.Equal(t, 3, groupCount, "Expected 3 groups after removing empty group")

		// Verify group3 line numbering adjusted
		assert.Equal(t, 11, group3.FirstLineNr, "group3 FirstLineNr: expected 11")

		// Verify eopGroup line numbering adjusted
		assert.Equal(t, 21, eopGroup.FirstLineNr, "eopGroup FirstLineNr: expected 21")
	})
}

// Integration tests

func TestLinesInjectExtractIntegration(t *testing.T) {
	t.Run("InjectThenExtractSameLines", func(t *testing.T) {
		frame, eopGroup := createTestFrameWithEOP()
		beforeLine := eopGroup.FirstLine

		// Create and inject lines
		firstLine, lastLine := LinesCreate(5)
		LinesInject(firstLine, lastLine, beforeLine)

		originalSpace := frame.SpaceLeft

		// Extract the same lines
		LinesExtract(firstLine, lastLine)

		validateFrameStructure(t, frame)

		// Should be back to just EOP
		assert.Equal(t, 1, frame.FirstGroup.NrLines, "Expected 1 line (EOP)")

		// Space should be restored
		assert.Equal(t, originalSpace, frame.SpaceLeft, "SpaceLeft: expected %d", originalSpace)
	})

	t.Run("MultipleInjectExtractOperations", func(t *testing.T) {
		frame, eopGroup := createTestFrameWithEOP()
		beforeLine := eopGroup.FirstLine

		// Operation 1: Inject 10 lines
		first1, last1 := LinesCreate(10)
		LinesInject(first1, last1, beforeLine)

		validateFrameStructure(t, frame)

		// Operation 2: Inject 5 more lines at beginning
		first2, last2 := LinesCreate(5)
		LinesInject(first2, last2, first1)

		validateFrameStructure(t, frame)

		// Operation 3: Extract middle 5 lines
		extractFirst := first1
		extractLast := first1
		for range 4 {
			extractLast = extractLast.flink
		}
		LinesExtract(extractFirst, extractLast)

		validateFrameStructure(t, frame)

		// Count total lines
		totalLines := 0
		g := frame.FirstGroup
		for g != nil {
			totalLines += g.NrLines
			g = g.flink
		}

		expectedTotal := 5 + 5 + 1 // 5 from op2, 5 remaining from op1, 1 EOP
		assert.Equal(t, expectedTotal, totalLines, "Total lines: expected %d", expectedTotal)
	})
}
