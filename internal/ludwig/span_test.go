// Tests for functions in span.go

package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"ludwig-go/internal/text"
)

// Helper functions for span tests

// createTestSpanStructure creates a basic frame and span structure for testing
func createTestSpanStructure() (*Frame, *text.Group, *text.Line) {
	frame := ownFrame(&Frame{
		Frame: &text.Frame{
			SpaceLeft:  MaxSpace,
			SpaceLimit: MaxSpace,
		},
	})

	// Create a group with some lines
	group := &text.Group{
		Frame:       frame.Frame,
		FirstLineNr: 1,
		NrLines:     5,
	}

	// Create lines
	firstLine, lastLine := text.LinesCreate(5)

	// Link lines to group
	line := firstLine
	for i := range 5 {
		line.Group = group
		line.OffsetNr = i
		line.ChangeLength(50)
		line.Used = 20
		if i < 5 {
			line = line.Next()
		}
	}

	group.FirstLine = firstLine
	group.LastLine = lastLine
	frame.FirstGroup = group
	frame.LastGroup = group

	return frame, group, firstLine
}

// saveAndClearSpans saves the current span state and clears it
func saveAndClearSpans(t *testing.T) {
	t.Helper()
	orig := spans
	spans.clear()
	t.Cleanup(func() { spans = orig })
}

// createTestSpan creates a span with the given name and marks
func createTestSpan(name string, markOne, markTwo *text.Mark) *Span {
	span := &Span{
		Name:    name,
		MarkOne: markOne,
		MarkTwo: markTwo,
		Frame:   nil,
		Code:    nil,
	}
	return span
}

// Tests for Find

func TestSpanLocate(t *testing.T) {
	saveAndClearSpans(t)

	t.Run("EmptySpanList", func(t *testing.T) {
		ptr, oldp, result := spans.locate("test")

		assert.False(t, result, "Find should return false for empty span list")
		assert.Nil(t, ptr, "ptr should be nil")
		assert.Nil(t, oldp, "oldp should be nil")
	})

	t.Run("FindSingleSpan", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		span := createTestSpan("test", mark1, mark2)
		spans.first = span

		ptr, oldp, result := spans.locate("test")

		assert.True(t, result, "Find should return true")
		assert.Equal(t, span, ptr, "ptr should point to the span")
		assert.Nil(t, oldp, "oldp should be nil for first span")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
	})

	t.Run("SpanNotFound", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		span := createTestSpan("test", mark1, mark2)
		spans.first = span

		ptr, oldp, result := spans.locate("notfound")
		assert.Equal(t, span, ptr, "ptr should be the span after the insertion point")
		assert.Nil(t, oldp, "oldp should be nil when inserting at start")

		assert.False(t, result, "Find should return false for non-existent span")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
	})

	t.Run("FindInMiddleOfList", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		// Create spans in alphabetical order
		span1 := createTestSpan("alpha", mark1, mark2)
		span2 := createTestSpan("beta", mark1, mark2)
		span3 := createTestSpan("gamma", mark1, mark2)

		// Link them
		span1.FLink = span2
		span2.BLink = span1
		span2.FLink = span3
		span3.BLink = span2

		spans.first = span1

		ptr, oldp, result := spans.locate("beta")

		assert.True(t, result, "Find should return true")
		assert.Equal(t, span2, ptr, "ptr should point to span2")
		assert.Equal(t, span1, oldp, "oldp should point to span1")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
	})

	t.Run("FindLastInList", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		span1 := createTestSpan("alpha", mark1, mark2)
		span2 := createTestSpan("beta", mark1, mark2)

		span1.FLink = span2
		span2.BLink = span1

		spans.first = span1

		ptr, oldp, result := spans.locate("beta")

		assert.True(t, result, "Find should return true")
		assert.Equal(t, span2, ptr, "ptr should point to span2")
		assert.Equal(t, span1, oldp, "oldp should point to span1")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
	})

	t.Run("SearchPastEnd", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		span1 := createTestSpan("alpha", mark1, mark2)
		span2 := createTestSpan("beta", mark1, mark2)

		span1.FLink = span2
		span2.BLink = span1

		spans.first = span1

		ptr, oldp, result := spans.locate("zulu")

		assert.False(t, result, "Find should return false for name after all spans")
		assert.Nil(t, ptr, "ptr should be nil")
		assert.Equal(t, span2, oldp, "oldp should point to last span in list")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
	})

	t.Run("FindFrameSpan", func(t *testing.T) {
		frame, group, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		lastLine := group.LastLine
		mark2 = text.MarkCreate(lastLine, 1, mark2)

		// Create a frame span
		span := createTestSpan("framespan", mark1, mark2)
		span.Frame = frame

		spans.first = span

		ptr, result := spans.find("framespan")

		assert.True(t, result, "Find should return true for frame span")
		assert.Equal(t, span, ptr, "ptr should point to the span")
		// When finding a frame span, it should reset the frame's marks
		// The marks are recreated in place, so the pointers stay the same
		// but the marks should now point to FirstLine and LastLine of the frame
		assert.Equal(t, frame.FirstGroup.FirstLine, span.MarkOne.Line, "MarkOne should point to frame's first line")
		assert.Equal(t, frame.LastGroup.LastLine, span.MarkTwo.Line, "MarkTwo should point to frame's last line")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
	})
}

// Tests for Create

func TestSpanFind(t *testing.T) {
	saveAndClearSpans(t)

	t.Run("Found", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		span := createTestSpan("test", mark1, mark2)
		spans.first = span

		ptr, found := spans.find("test")

		assert.True(t, found, "Find should return true")
		assert.Equal(t, span, ptr, "ptr should point to the span")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
	})

	t.Run("NotFound", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		spans.first = createTestSpan("test", mark1, mark2)

		ptr, found := spans.find("zulu")

		assert.False(t, found, "Find should return false")
		assert.Nil(t, ptr, "ptr should be nil when not found")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
	})
}

func TestSpanCreate(t *testing.T) {
	// Note: We can't easily mock ScreenMessage as it's a regular function,
	// not a variable. The tests will call it, but that's okay for unit tests.
	// In real usage, error messages would be displayed to the user.

	saveAndClearSpans(t)

	t.Run("CreateNewSpan", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		err := spans.create(newCompiler(), "newspan", mark1, mark2)

		assert.NoError(t, err)
		assert.NotNil(t, spans.first, "Spans.first should not be nil")
		assert.Equal(t, "newspan", spans.first.Name, "Span name should be 'newspan'")
		assert.Nil(t, spans.first.Frame, "Span Frame should be nil")
		assert.NotNil(t, spans.first.MarkOne, "MarkOne should be created")
		assert.NotNil(t, spans.first.MarkTwo, "MarkTwo should be created")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
		spans.first = nil
	})

	t.Run("CreateSpanWithCorrectOrder", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 5, mark1)
		mark2 = text.MarkCreate(firstLine, 15, mark2)

		err := spans.create(newCompiler(), "ordered", mark1, mark2)

		assert.NoError(t, err)
		assert.Equal(t, 5, spans.first.MarkOne.Col, "MarkOne col should be 5")
		assert.Equal(t, 15, spans.first.MarkTwo.Col, "MarkTwo col should be 15")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
		spans.first = nil
	})

	t.Run("CreateSpanWithReverseOrder", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 15, mark1)
		mark2 = text.MarkCreate(firstLine, 5, mark2)

		err := spans.create(newCompiler(), "reversed", mark1, mark2)

		assert.NoError(t, err)
		// Marks should be swapped to maintain correct order
		assert.Equal(t, 5, spans.first.MarkOne.Col, "MarkOne col should be 5 (swapped)")
		assert.Equal(t, 15, spans.first.MarkTwo.Col, "MarkTwo col should be 15 (swapped)")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
		spans.first = nil
	})

	t.Run("CreateSpanAcrossLines", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 10, mark1)
		secondLine := firstLine.Next()
		mark2 = text.MarkCreate(secondLine, 5, mark2)

		err := spans.create(newCompiler(), "multiline", mark1, mark2)

		assert.NoError(t, err)
		// Should keep marks in original order since first line < second line
		assert.Equal(t, firstLine, spans.first.MarkOne.Line, "MarkOne should be on first line")
		assert.Equal(t, secondLine, spans.first.MarkTwo.Line, "MarkTwo should be on second line")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
		spans.first = nil
	})

	t.Run("RedefineExistingSpan", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2, mark3, mark4 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		// Create initial span
		spans.create(newCompiler(), "redefine", mark1, mark2)

		assert.NotNil(t, spans.first, "Spans.first should not be nil")

		originalSpan := spans.first

		// Redefine with new marks
		mark3 = text.MarkCreate(firstLine, 5, mark3)
		mark4 = text.MarkCreate(firstLine, 15, mark4)

		err := spans.create(newCompiler(), "redefine", mark3, mark4)

		assert.NoError(t, err)
		assert.Equal(t, originalSpan, spans.first, "Should reuse the same span object")
		assert.Equal(t, 5, spans.first.MarkOne.Col, "MarkOne col should be updated to 5")
		assert.Equal(t, 15, spans.first.MarkTwo.Col, "MarkTwo col should be updated to 15")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
		spans.first = nil
	})

	t.Run("CannotRedefineFrame", func(t *testing.T) {
		frame, group, firstLine := createTestSpanStructure()

		var mark1, mark2, mark3, mark4 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		lastLine := group.LastLine
		mark2 = text.MarkCreate(lastLine, 1, mark2)

		// Create a frame span
		span := createTestSpan("framespan", mark1, mark2)
		span.Frame = frame
		spans.first = span

		// Try to redefine it
		mark3 = text.MarkCreate(firstLine, 5, mark3)
		mark4 = text.MarkCreate(firstLine, 15, mark4)

		err := spans.create(newCompiler(), "framespan", mark3, mark4)

		assert.ErrorIs(t, err, MsgFrameOfThatNameExists)

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
		spans.first = nil
	})

	t.Run("InsertSpanInAlphabeticalOrder", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		// Create spans in non-alphabetical order
		spans.create(newCompiler(), "charlie", mark1, mark2)
		spans.create(newCompiler(), "alpha", mark1, mark2)
		spans.create(newCompiler(), "bravo", mark1, mark2)

		// Verify alphabetical order
		assert.Equal(t, "alpha", spans.first.Name, "First span should be 'alpha'")
		assert.Equal(t, "bravo", spans.first.FLink.Name, "Second span should be 'bravo'")
		assert.Equal(t, "charlie", spans.first.FLink.FLink.Name, "Third span should be 'charlie'")

		// Verify back links
		assert.Nil(t, spans.first.BLink, "First span BLink should be nil")
		assert.Equal(t, spans.first, spans.first.FLink.BLink, "Second span BLink should point to first")
		assert.Equal(t, spans.first.FLink, spans.first.FLink.FLink.BLink, "Third span BLink should point to second")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
		spans.first = nil
	})

	t.Run("CreateSpanSameLineEqualMarks", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 10, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		err := spans.create(newCompiler(), "equal", mark1, mark2)

		assert.NoError(t, err)
		// When marks are equal, order doesn't matter but should still succeed
		assert.Equal(t, 10, spans.first.MarkOne.Col, "MarkOne col should be 10")
		assert.Equal(t, 10, spans.first.MarkTwo.Col, "MarkTwo col should be 10")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
		spans.first = nil
	})
}

// Tests for Destroy

// spanExists reports whether a span of the given name can be found.
func spanExists(name string) bool {
	_, found := spans.find(name)
	return found
}

func TestSpanDestroy(t *testing.T) {
	// Note: ScreenMessage will be called for frame destruction attempts,
	// but we can't easily mock it. That's okay for unit tests.

	saveAndClearSpans(t)

	t.Run("DestroySingleSpan", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		span := createTestSpan("test", mark1, mark2)
		spans.first = span

		err := spans.destroy(newCompiler(), span)

		assert.NoError(t, err)
		assert.False(t, spanExists("test"), "span should not be found after destroy")
		assert.Nil(t, spans.first, "Spans.first should be nil after destroying only span")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
	})

	t.Run("CannotDestroyFrame", func(t *testing.T) {
		frame, group, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		lastLine := group.LastLine
		mark2 = text.MarkCreate(lastLine, 1, mark2)

		span := createTestSpan("framespan", mark1, mark2)
		span.Frame = frame
		spans.first = span

		err := spans.destroy(newCompiler(), span)

		assert.ErrorIs(t, err, MsgCantKillFrame)
		assert.True(t, spanExists(span.Name), "span should still be found when destruction fails")
		// Note: ScreenMessage will be called, but we can't easily verify it

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
		spans.first = nil
	})

	t.Run("DestroyFirstSpanInList", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		span1 := createTestSpan("alpha", mark1, mark2)
		span2 := createTestSpan("beta", mark1, mark2)
		span3 := createTestSpan("gamma", mark1, mark2)

		span1.FLink = span2
		span2.BLink = span1
		span2.FLink = span3
		span3.BLink = span2

		spans.first = span1

		err := spans.destroy(newCompiler(), span1)

		assert.NoError(t, err)
		assert.False(t, spanExists("alpha"), "span1 should not be found after destroy")
		assert.Equal(t, span2, spans.first, "Spans.first should now be span2")
		assert.Nil(t, span2.BLink, "span2 BLink should be nil")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
		spans.first = nil
	})

	t.Run("DestroyMiddleSpanInList", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		span1 := createTestSpan("alpha", mark1, mark2)
		span2 := createTestSpan("beta", mark1, mark2)
		span3 := createTestSpan("gamma", mark1, mark2)

		span1.FLink = span2
		span2.BLink = span1
		span2.FLink = span3
		span3.BLink = span2

		spans.first = span1

		err := spans.destroy(newCompiler(), span2)

		assert.NoError(t, err)
		assert.False(t, spanExists("beta"), "span2 should not be found after destroy")
		assert.Equal(t, span3, span1.FLink, "span1 should link to span3")
		assert.Equal(t, span1, span3.BLink, "span3 should link back to span1")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
		spans.first = nil
	})

	t.Run("DestroyLastSpanInList", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		span1 := createTestSpan("alpha", mark1, mark2)
		span2 := createTestSpan("beta", mark1, mark2)

		span1.FLink = span2
		span2.BLink = span1

		spans.first = span1

		err := spans.destroy(newCompiler(), span2)

		assert.NoError(t, err)
		assert.False(t, spanExists("beta"), "span2 should not be found after destroy")
		assert.Nil(t, span1.FLink, "span1 FLink should be nil")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
		spans.first = nil
	})

	t.Run("DestroySpanWithCode", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		span := createTestSpan("withcode", mark1, mark2)
		// Attach code that something else also refers to, so destroying the
		// span drops a reference but does not release the code.
		code := &codeHeader{Ref: 2}
		span.Code = code
		spans.first = span

		err := spans.destroy(newCompiler(), span)

		assert.NoError(t, err)
		assert.Equal(t, 1, code.Ref, "the span's reference to the code should be dropped")
		assert.False(t, spanExists("withcode"), "span should not be found after destroy")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
	})
}

// Integration tests

func TestSpanCreateFindDestroyIntegration(t *testing.T) {
	saveAndClearSpans(t)

	t.Run("CreateFindAndDestroy", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		// Create a span
		err := spans.create(newCompiler(), "test", mark1, mark2)
		assert.NoError(t, err)

		// Find it
		ptr, result := spans.find("test")
		assert.True(t, result, "Find failed")
		assert.Equal(t, "test", ptr.Name, "Found wrong span")

		// Destroy it
		err = spans.destroy(newCompiler(), ptr)
		assert.NoError(t, err)

		// Verify it's gone
		_, result = spans.find("test")
		assert.False(t, result, "Span should not be found after destruction")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
	})

	t.Run("MultipleSpanOperations", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		// Create multiple spans
		spans.create(newCompiler(), "span1", mark1, mark2)
		spans.create(newCompiler(), "span2", mark1, mark2)
		spans.create(newCompiler(), "span3", mark1, mark2)

		// Find and verify middle span
		ptr, found := spans.find("span2")
		assert.True(t, found, "Find span2 failed")

		// Destroy middle span
		assert.NoError(t, spans.destroy(newCompiler(), ptr))

		// Verify span1 and span3 still exist
		assert.True(t, spanExists("span1"), "span1 should still exist")
		assert.True(t, spanExists("span3"), "span3 should still exist")

		// Verify span2 is gone
		assert.False(t, spanExists("span2"), "span2 should not exist")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
		spans.first = nil
	})

	t.Run("RedefineAndDestroy", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2, mark3, mark4 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		// Create span
		spans.create(newCompiler(), "redef", mark1, mark2)

		// Redefine it
		mark3 = text.MarkCreate(firstLine, 5, mark3)
		mark4 = text.MarkCreate(firstLine, 15, mark4)
		spans.create(newCompiler(), "redef", mark3, mark4)

		// Verify redefinition
		ptr, found := spans.find("redef")
		assert.True(t, found, "Find failed")
		assert.Equal(t, 5, ptr.MarkOne.Col, "Mark not updated, expected col 5")

		// Destroy it
		assert.NoError(t, spans.destroy(newCompiler(), ptr))

		// Verify destruction
		assert.False(t, spanExists("redef"), "Span should be destroyed")

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
	})
}

// Tests for span list ordering

func TestSpanListOrdering(t *testing.T) {
	saveAndClearSpans(t)

	t.Run("MaintainAlphabeticalOrder", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		// Create spans in random order
		names := []string{"zebra", "alpha", "mike", "charlie", "tango"}
		for _, name := range names {
			spans.create(newCompiler(), name, mark1, mark2)
		}

		// Verify alphabetical order
		span := spans.first
		var prevName string
		for span != nil {
			if prevName != "" {
				assert.GreaterOrEqual(t, span.Name, prevName, "Spans not in alphabetical order")
			}
			prevName = span.Name
			span = span.FLink
		}

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
		spans.first = nil
	})

	t.Run("VerifyBidirectionalLinks", func(t *testing.T) {
		frame, _, firstLine := createTestSpanStructure()

		var mark1, mark2 *text.Mark
		mark1 = text.MarkCreate(firstLine, 1, mark1)
		mark2 = text.MarkCreate(firstLine, 10, mark2)

		// Create several spans
		spans.create(newCompiler(), "a", mark1, mark2)
		spans.create(newCompiler(), "b", mark1, mark2)
		spans.create(newCompiler(), "c", mark1, mark2)
		spans.create(newCompiler(), "d", mark1, mark2)

		// Verify forward links
		span := spans.first
		var prev *Span
		for span != nil {
			assert.Equal(t, prev, span.BLink, "BLink mismatch for span %s", span.Name)
			prev = span
			span = span.FLink
		}

		// Clean up
		frame.FirstGroup = nil
		frame.LastGroup = nil
		spans.first = nil
	})
}

func TestSpanCommandReportsErrorOnce(t *testing.T) {
	// Create and Destroy return their error; Execute shows it. This
	// checks it is shown, and only once.
	t.Run("DestroyMissingSpan", func(t *testing.T) {
		frame, ed, ft := editorStructure(t)

		_, ok := Execute(frame, ed, CmdSpanDefine, LeadParamMinus, 0, literalTpar("NOSUCH"), true)

		assert.False(t, ok)
		assert.Equal(t, MsgNoSuchSpan, ft.Shown())
		assert.NotEqual(t, MsgNoSuchSpan, text.Error(ft.Row(ft.height-1)), "the message should be shown once")
	})

	t.Run("RedefineFrameAsSpan", func(t *testing.T) {
		frame, ed, ft := editorStructure(t)
		// SD takes its other end from mark 1.
		frame.Marks[1] = text.MarkCreate(frame.Dot.Line, 1, frame.Marks[1])

		_, ok := Execute(frame, ed, CmdSpanDefine, LeadParamMarker, 1, literalTpar("HEAP"), true)

		assert.False(t, ok)
		assert.Equal(t, MsgFrameOfThatNameExists, ft.Shown())
	})
}
