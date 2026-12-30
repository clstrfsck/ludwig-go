// Tests for caseditto.go functions
package ludwig

import (
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// Helper functions for CaseDittoCommand tests

// setupTestFrame creates a frame of lineCount blank lines, with Dot on the
// middle one.
func setupTestFrame(lineCount int) (*Frame, []*text.Line) {
	lines := make([]*text.Line, lineCount)
	for i := range lines {
		lines[i] = &text.Line{
			Str: *text.NewBlankStr(text.MaxStrLen),
		}
	}
	frame := newTestFrame(lines)

	// Create dot mark on the middle line (or first line if only one)
	dotLine := lines[lineCount/2]
	frame.Dot = &text.Mark{
		Line: dotLine,
		Col:  1,
	}

	return frame, lines
}

// setLineContent sets the content of a line
func setLineContent(line *text.Line, content string) {
	line.Str.Assign(content)
	line.Used = utf8.RuneCountInString(content)
	line.Str.FillN(' ', line.Len()-line.Used, line.Used+1)
}

// getLineContent extracts the used content from a line
func getLineContent(line *text.Line) string {
	if line == nil {
		return ""
	}
	return line.Str.Slice(1, line.Used)
}

// TestDittoBackwardsIsRefusedInInsertMode starts where there is text to copy, so
// that only insert mode can be the reason for refusing it.
func TestDittoBackwardsIsRefusedInInsertMode(t *testing.T) {
	oldEditMode, oldPreviousMode := editMode, previousMode
	defer func() { editMode, previousMode = oldEditMode, oldPreviousMode }()

	const above, current, below = "abcdefghij", "ABCDEFGHIJ", "klmnopqrst"
	modes := []struct {
		name           string
		edit, previous keyboardMode
		insert         bool
	}{
		{"Insert", modeInsert, modeCommand, true},
		{"CommandFromInsert", modeCommand, modeInsert, true},
		{"Overtype", modeOvertype, modeCommand, false},
		{"CommandFromOvertype", modeCommand, modeOvertype, false},
	}
	tests := []struct {
		name     string
		command  Commands
		rept     LeadParam
		count    int
		overtype string
		col      int
	}{
		{"UpMinus", CmdDittoUp, LeadParamMinus, -1, "ABCDeFGHIJ", 5},
		{"UpNInt", CmdDittoUp, LeadParamNInt, -3, "ABcdeFGHIJ", 3},
		{"UpNIndef", CmdDittoUp, LeadParamNIndef, 0, "abcdeFGHIJ", 1},
		{"DownMinus", CmdDittoDown, LeadParamMinus, -1, "ABCDoFGHIJ", 5},
		{"DownNInt", CmdDittoDown, LeadParamNInt, -3, "ABmnoFGHIJ", 3},
		{"DownNIndef", CmdDittoDown, LeadParamNIndef, 0, "klmnoFGHIJ", 1},
	}
	for _, mode := range modes {
		for _, tc := range tests {
			t.Run(mode.name+"/"+tc.name, func(t *testing.T) {
				ft := useFakeTerminal(t, 40, 5)
				frame, lines := contentLinesInFrame([]string{above, current, below})
				frame.Dot = text.MarkCreate(lines[1], 6, frame.Dot)
				editMode, previousMode = mode.edit, mode.previous

				ok := caseDittoCommand(frame, tc.command, tc.rept, tc.count, true)

				wantText, wantCol, wantMessage := tc.overtype, tc.col, text.Error("")
				if mode.insert {
					wantText, wantCol, wantMessage = current, 6, MsgNotAllowedInInsertMode
				}
				assert.Equal(t, !mode.insert, ok)
				assert.Equal(t, wantText, getLineContent(lines[1]))
				assert.Equal(t, wantCol, frame.Dot.Col, "Dot's column")
				assert.Equal(t, wantMessage, ft.Shown())
			})
		}
	}
}

func TestDittoForwardsInsertsInInsertMode(t *testing.T) {
	oldEditMode, oldPreviousMode := editMode, previousMode
	defer func() { editMode, previousMode = oldEditMode, oldPreviousMode }()

	for _, mode := range [][2]keyboardMode{{modeInsert, modeCommand}, {modeCommand, modeInsert}} {
		useFakeTerminal(t, 40, 5)
		frame, lines := contentLinesInFrame([]string{"abcdefghij", "ABCDEFGHIJ"})
		frame.Dot = text.MarkCreate(lines[1], 6, frame.Dot)
		editMode, previousMode = mode[0], mode[1]

		assert.True(t, caseDittoCommand(frame, CmdDittoUp, LeadParamPInt, 2, true))

		assert.Equal(t, "ABCDEfgFGHIJ", getLineContent(lines[1]))
		assert.Equal(t, 8, frame.Dot.Col)
	}
}

// TestCaseDittoCommand_CaseCommands tests the case conversion commands
func TestCaseDittoCommand_CaseCommands(t *testing.T) {
	oldEditMode := editMode

	defer func() {
		editMode = oldEditMode
	}()

	t.Run("CaseUp_CommandSetup", func(t *testing.T) {
		frame, lines := setupTestFrame(1)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[0], "hello world")
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		result := caseDittoCommand(frame, CmdCaseUp, LeadParamNone, 5, true)
		assert.True(t, result, "CaseUp should succeed")

		// Verify the first 5 chars were converted to uppercase
		content := getLineContent(lines[0])
		assert.Equal(t, "HELLO world", content, "First 5 chars should be uppercase")
		assert.Equal(t, 6, frame.Dot.Col, "Dot should move to column 6")
	})

	t.Run("CaseLow_CommandSetup", func(t *testing.T) {
		frame, lines := setupTestFrame(1)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[0], "HELLO WORLD")
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		result := caseDittoCommand(frame, CmdCaseLow, LeadParamNone, 5, true)
		assert.True(t, result, "CaseLow should succeed")

		// Verify the first 5 chars were converted to lowercase
		content := getLineContent(lines[0])
		assert.Equal(t, "hello WORLD", content, "First 5 chars should be lowercase")
		assert.Equal(t, 6, frame.Dot.Col, "Dot should move to column 6")
	})

	t.Run("CaseEdit_CommandSetup", func(t *testing.T) {
		frame, lines := setupTestFrame(1)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[0], "HeLLo WoRLd")
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		result := caseDittoCommand(frame, CmdCaseEdit, LeadParamNone, 5, true)
		assert.True(t, result, "CaseEdit should succeed")

		// CaseEdit: uppercase after non-letter, lowercase after letter
		content := getLineContent(lines[0])
		assert.Equal(t, "Hello WoRLd", content, "CaseEdit should produce edit case")
	})

	t.Run("CaseUp_WithCount", func(t *testing.T) {
		frame, lines := setupTestFrame(1)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[0], "lowercase text here")
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		result := caseDittoCommand(frame, CmdCaseUp, LeadParamPInt, 10, true)
		assert.True(t, result, "CaseUp should succeed")

		content := getLineContent(lines[0])
		assert.Equal(t, "LOWERCASE text here", content, "Should uppercase first 10 chars")
	})

	t.Run("CaseLow_WithOffset", func(t *testing.T) {
		frame, lines := setupTestFrame(1)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[0], "UPPERCASE TEXT")
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 5 // Start from column 5

		result := caseDittoCommand(frame, CmdCaseLow, LeadParamNone, 4, true)
		assert.True(t, result, "CaseLow should succeed")

		content := getLineContent(lines[0])
		// Lowercase chars at positions 5-8: "RCAS" -> "rcas"
		assert.Equal(t, "UPPErcasE TEXT", content, "Should lowercase 4 chars starting from col 5")
	})

	t.Run("CaseEdit_AlternatingCase", func(t *testing.T) {
		frame, lines := setupTestFrame(1)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[0], "MiXeD CaSe text")
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		result := caseDittoCommand(frame, CmdCaseEdit, LeadParamPInt, 8, true)
		assert.True(t, result, "CaseEdit should succeed")

		content := getLineContent(lines[0])
		assert.Equal(t, "Mixed CaSe text", content, "Should edit case for first 8 chars")
	})

	t.Run("CaseEdit_BeyondLatinOne", func(t *testing.T) {
		frame, lines := setupTestFrame(1)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[0], "жУК ΣΟΦΙΑ éCLAIR")
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		result := caseDittoCommand(frame, CmdCaseEdit, LeadParamPIndef, 0, true)
		assert.True(t, result, "CaseEdit should succeed")
		assert.Equal(t, "Жук Σοφια Éclair", getLineContent(lines[0]),
			"letters in any script should count as letters")
	})
}

// TestCaseDittoCommand_SuccessfulDittoCases tests successful ditto operations
func TestCaseDittoCommand_SuccessfulDittoCases(t *testing.T) {
	oldEditMode, oldPreviousMode := editMode, previousMode

	defer func() {
		editMode, previousMode = oldEditMode, oldPreviousMode
	}()
	// These cases expect overtype behaviour. In command mode the ditto
	// commands use PreviousMode, so fix it rather than inheriting it from
	// whichever test ran last.
	previousMode = modeOvertype

	t.Run("DittoUp_ValidLineAbove", func(t *testing.T) {
		frame, lines := setupTestFrame(3)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[0], "SOURCE LINE")
		setLineContent(lines[1], "target line")
		frame.Dot.Line = lines[1]
		frame.Dot.Col = 1

		result := caseDittoCommand(frame, CmdDittoUp, LeadParamNone, 5, true)
		assert.True(t, result, "DittoUp should succeed")

		// Verify characters were copied from line above
		content := getLineContent(lines[1])
		assert.Contains(t, content, "SOURC", "Should copy first 5 chars from line above")
	})

	t.Run("DittoDown_ValidLineBelow", func(t *testing.T) {
		frame, lines := setupTestFrame(3)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[1], "target line")
		setLineContent(lines[2], "SOURCE LINE")
		frame.Dot.Line = lines[1]
		frame.Dot.Col = 1

		result := caseDittoCommand(frame, CmdDittoDown, LeadParamNone, 5, true)
		assert.True(t, result, "DittoDown should succeed")

		// Verify characters were copied from line below
		content := getLineContent(lines[1])
		assert.Contains(t, content, "SOURC", "Should copy first 5 chars from line below")
	})

	t.Run("DittoUp_WithLeadParamPlus", func(t *testing.T) {
		frame, lines := setupTestFrame(3)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[0], "ABCDEFGHIJ")
		setLineContent(lines[1], "1234567890")
		frame.Dot.Line = lines[1]
		frame.Dot.Col = 3

		result := caseDittoCommand(frame, CmdDittoUp, LeadParamPlus, 4, true)
		assert.True(t, result, "DittoUp should succeed")

		content := getLineContent(lines[1])
		assert.Equal(t, "12CDEF7890", content, "Should copy 4 chars from column 3")
	})

	t.Run("DittoDown_WithLeadParamPInt", func(t *testing.T) {
		frame, lines := setupTestFrame(3)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[1], "current")
		setLineContent(lines[2], "BELOW LINE TEXT")
		frame.Dot.Line = lines[1]
		frame.Dot.Col = 1

		result := caseDittoCommand(frame, CmdDittoDown, LeadParamPInt, 7, true)
		assert.True(t, result, "DittoDown should succeed")

		content := getLineContent(lines[1])
		assert.Equal(t, "BELOW L", content, "Should copy first 7 chars from line below")
	})

	t.Run("DittoUp_WithLeadParamPIndef", func(t *testing.T) {
		frame, lines := setupTestFrame(3)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[0], "COMPLETE LINE")
		setLineContent(lines[1], "short")
		frame.Dot.Line = lines[1]
		frame.Dot.Col = 3

		// LeadParamPIndef should copy from dot to end of other line
		result := caseDittoCommand(frame, CmdDittoUp, LeadParamPIndef, 0, true)
		assert.True(t, result, "DittoUp with PIndef should succeed")

		content := getLineContent(lines[1])
		// Copy from column 3 to end of source (chars 3-13 = "MPLETE LINE")
		assert.Equal(t, "shMPLETE LINE", content, "Should copy from dot to end of source line")
	})

	t.Run("DittoDown_FromMiddleOfLine", func(t *testing.T) {
		frame, lines := setupTestFrame(3)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[1], "1234567890")
		setLineContent(lines[2], "ABCDEFGHIJ")
		frame.Dot.Line = lines[1]
		frame.Dot.Col = 5 // Start from middle

		result := caseDittoCommand(frame, CmdDittoDown, LeadParamNone, 3, true)
		assert.True(t, result, "DittoDown should succeed")

		content := getLineContent(lines[1])
		assert.Equal(t, "1234EFG890", content, "Should copy 3 chars starting from column 5")
	})
}

// TestCaseDittoCommand_ParameterCalculations tests parameter handling
func TestCaseDittoCommand_ParameterCalculations(t *testing.T) {
	oldEditMode, oldPreviousMode := editMode, previousMode

	defer func() {
		editMode, previousMode = oldEditMode, oldPreviousMode
	}()
	// These cases expect overtype behaviour. In command mode the ditto
	// commands use PreviousMode, so fix it rather than inheriting it from
	// whichever test ran last.
	previousMode = modeOvertype

	t.Run("LeadParamNone_DefaultCount", func(t *testing.T) {
		frame, lines := setupTestFrame(2)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[0], "SOURCE")
		setLineContent(lines[1], "target")
		frame.Dot.Line = lines[1]
		frame.Dot.Col = 1

		result := caseDittoCommand(frame, CmdDittoUp, LeadParamNone, 3, true)
		assert.True(t, result, "LeadParamNone should succeed")

		content := getLineContent(lines[1])
		assert.Equal(t, "SOUget", content, "Should overtype first 3 chars with source")
		assert.Equal(t, 4, frame.Dot.Col, "Dot should move to newCol (1+3)")
	})

	t.Run("LeadParamPlus_PositiveCount", func(t *testing.T) {
		frame, lines := setupTestFrame(2)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[0], "UPPERCASE")
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		result := caseDittoCommand(frame, CmdCaseUp, LeadParamPlus, 5, true)
		assert.True(t, result, "LeadParamPlus should succeed")

		content := getLineContent(lines[0])
		assert.Equal(t, "UPPERCASE", content, "Should uppercase first 5 chars")
	})

	t.Run("ZeroCount_Handling", func(t *testing.T) {
		frame, lines := setupTestFrame(2)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[0], "SOURCE")
		setLineContent(lines[1], "target")
		frame.Dot.Line = lines[1]
		frame.Dot.Col = 1

		// Zero count should be handled
		result := caseDittoCommand(frame, CmdDittoUp, LeadParamNone, 0, true)
		assert.True(t, result, "Zero count should succeed")
	})

	t.Run("DittoUp_EmptySourceLine", func(t *testing.T) {
		frame, lines := setupTestFrame(2)
		editMode = modeCommand
		terminal.ClearInterrupt()

		lines[0].Used = 0 // Empty source line
		setLineContent(lines[1], "target")
		frame.Dot.Line = lines[1]
		frame.Dot.Col = 1

		result := caseDittoCommand(frame, CmdDittoUp, LeadParamNone, 3, true)
		// Validation fails: Dot.Col + count > otherLine.Used + 1 (1+3 > 0+1)
		assert.False(t, result, "Should fail when trying to copy beyond empty source")
	})

	t.Run("LeadParamMinus_BackwardCopy", func(t *testing.T) {
		frame, lines := setupTestFrame(2)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[0], "ABCDEFGHIJ")
		setLineContent(lines[1], "1234567890")
		frame.Dot.Line = lines[1]
		frame.Dot.Col = 6 // Position at '6'

		// LeadParamMinus with count=-3 at Dot.Col=6 means:
		// - count becomes 3
		// - firstCol = 6 - 3 = 3
		// - Copy 3 chars from source starting at column 3 ("CDE")
		// - Overtype current line starting at column 3
		result := caseDittoCommand(frame, CmdDittoUp, LeadParamMinus, -3, true)
		assert.True(t, result, "LeadParamMinus should succeed")

		content := getLineContent(lines[1])
		// Should overtype starting at column 3 with "CDE"
		assert.Equal(t, "12CDE67890", content, "Should copy 3 chars from source col 3")
		assert.Equal(t, 3, frame.Dot.Col, "Dot should be at firstCol (3)")
	})

	t.Run("LeadParamNInt_BackwardCopy", func(t *testing.T) {
		frame, lines := setupTestFrame(3)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[1], "abcdefghij")
		setLineContent(lines[2], "ZYXWVUTSRQ")
		frame.Dot.Line = lines[1]
		frame.Dot.Col = 8 // Position at 'h'

		// LeadParamNInt with count=-4 at Dot.Col=8 means:
		// - count becomes 4
		// - firstCol = 8 - 4 = 4
		// - Copy 4 chars from line below starting at column 4: "WVUT"
		result := caseDittoCommand(frame, CmdDittoDown, LeadParamNInt, -4, true)
		assert.True(t, result, "LeadParamNInt should succeed")

		content := getLineContent(lines[1])
		// Copy from line 2 column 4 for 4 chars: "WVUT"
		// Overtype line 1 starting at column 4
		assert.Equal(t, "abcWVUThij", content, "Should copy 4 chars from source col 4")
		assert.Equal(t, 4, frame.Dot.Col, "Dot should be at firstCol (4)")
	})

	t.Run("LeadParamNIndef_CopyFromStart", func(t *testing.T) {
		frame, lines := setupTestFrame(2)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[0], "PREFIXSUFFIX")
		setLineContent(lines[1], "lowercase text")
		frame.Dot.Line = lines[1]
		frame.Dot.Col = 7 // Position at 's' in "lowercase"

		// LeadParamNIndef copies from column 1 to (Dot.Col - 1)
		// So copy 6 chars from source line
		result := caseDittoCommand(frame, CmdDittoUp, LeadParamNIndef, 0, true)
		assert.True(t, result, "LeadParamNIndef should succeed")

		content := getLineContent(lines[1])
		assert.Equal(t, "PREFIXase text", content, "Should copy from start of source line")
		assert.Equal(t, 1, frame.Dot.Col, "Dot should move to column 1")
	})

	t.Run("LeadParamMinus_AtStartOfLine", func(t *testing.T) {
		frame, lines := setupTestFrame(2)
		editMode = modeCommand
		terminal.ClearInterrupt()

		setLineContent(lines[0], "SOURCE")
		setLineContent(lines[1], "target")
		frame.Dot.Line = lines[1]
		frame.Dot.Col = 3

		// LeadParamMinus with count=-3 would try to start at column 0 (invalid)
		result := caseDittoCommand(frame, CmdDittoUp, LeadParamMinus, -3, true)
		assert.False(t, result, "Should fail when going before column 1")
	})
}
