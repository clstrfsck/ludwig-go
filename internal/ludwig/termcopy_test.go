package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"ludwig-go/internal/text"
)

func TestCharRange(t *testing.T) {
	tests := []struct {
		name         string
		rept         LeadParam
		count        int
		from, length int
		ok           bool
	}{
		{"None", LeadParamNone, 1, 5, 1, true},
		{"Plus", LeadParamPlus, 1, 5, 1, true},
		{"Count", LeadParamPInt, 3, 5, 3, true},
		{"CountToTheLimit", LeadParamPInt, text.MaxStrLenP - 5, 5, text.MaxStrLenP - 5, true},
		{"CountPastTheLimit", LeadParamPInt, text.MaxStrLenP - 4, 5, text.MaxStrLenP - 4, false},
		{"Minus", LeadParamMinus, -1, 4, 1, true},
		{"NegativeCount", LeadParamNInt, -3, 2, 3, true},
		{"NegativeCountToColumnOne", LeadParamNInt, -4, 1, 4, true},
		{"NegativeCountPastColumnOne", LeadParamNInt, -5, 0, 5, false},
		{"ToTheEnd", LeadParamPIndef, 0, 5, text.MaxStrLenP - 5, true},
		{"ToTheStart", LeadParamNIndef, 0, 1, 4, true},
		{"Marker", LeadParamMarker, 1, 5, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, length, ok := charRange(5, tt.rept, tt.count)
			assert.Equal(t, tt.ok, ok)
			if ok {
				assert.Equal(t, tt.from, from, "from")
				assert.Equal(t, tt.length, length, "length")
			}
		})
	}
}

func TestLineText(t *testing.T) {
	_, line := contentLineInFrame("hello")
	assert.Equal(t, "ell", lineText(line, 2, 3))
	assert.Equal(t, "llo", lineText(line, 3, 10), "stops at the end of the text")
	assert.Equal(t, "", lineText(line, 6, 3), "past the end of the text")
	assert.Equal(t, "", lineText(line, 2, 0))
}

func TestTextBetween(t *testing.T) {
	frame, lines := contentLinesInFrame([]string{"first line", "", "middle", "last line"})
	at := func(line *text.Line, col int) *text.Mark { return text.MarkCreate(line, col, nil) }

	t.Run("OneLine", func(t *testing.T) {
		assert.Equal(t, "rst", textBetween(at(lines[0], 3), at(lines[0], 6)))
	})
	t.Run("EitherOrder", func(t *testing.T) {
		assert.Equal(t, "rst", textBetween(at(lines[0], 6), at(lines[0], 3)))
		assert.Equal(t, "line\n\nmid", textBetween(at(lines[2], 4), at(lines[0], 7)))
	})
	t.Run("SameColumn", func(t *testing.T) {
		assert.Equal(t, "", textBetween(at(lines[0], 3), at(lines[0], 3)))
	})
	t.Run("AcrossLines", func(t *testing.T) {
		assert.Equal(t, "line\n\nmiddle\nlast", textBetween(at(lines[0], 7), at(lines[3], 5)))
	})
	t.Run("ToTheStartOfALine", func(t *testing.T) {
		assert.Equal(t, "line\n", textBetween(at(lines[0], 7), at(lines[1], 1)))
	})
	t.Run("PastTheEndOfALine", func(t *testing.T) {
		assert.Equal(t, "\n\nmid", textBetween(at(lines[0], 20), at(lines[2], 4)))
		assert.Equal(t, "dle", textBetween(at(lines[2], 4), at(lines[2], 30)))
	})
	t.Run("ToTheEndOfThePage", func(t *testing.T) {
		assert.Equal(t, "line\n", textBetween(at(lines[3], 6), at(frame.LastLine(), 1)))
	})
	t.Run("WideCharacters", func(t *testing.T) {
		_, wide := contentLinesInFrame([]string{"αβγ δ", "ε"})
		assert.Equal(t, "γ δ\nε", textBetween(at(wide[0], 3), at(wide[1], 2)))
	})
}
