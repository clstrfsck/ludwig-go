package text

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// indentedFrame returns a frame holding lines, with each ^ in them a tab.
func indentedFrame(t *testing.T, lines ...string) *Frame {
	t.Helper()
	frame, made := contentLinesFrame(slices.Repeat([]string{""}, len(lines)))
	for i, content := range lines {
		dot := MarkCreate(made[i], 1, nil)
		for _, part := range strings.SplitAfter(content, "^") {
			str, tab := strings.CutSuffix(part, "^")
			require.True(t, Insert(true, 1, NewStrFrom(str), len(str), dot))
			if tab {
				require.True(t, InsertTabs(1, dot))
			}
		}
		MarkDestroy(dot)
	}
	return frame
}

func useTabWidth(t *testing.T, width int) {
	t.Helper()
	old := testTabWidth
	t.Cleanup(func() { testTabWidth = old })
	testTabWidth = width
}

func useLanguageWithTabs(t *testing.T, tabs bool) {
	t.Helper()
	old := LanguageUsesTabs
	t.Cleanup(func() { LanguageUsesTabs = old })
	LanguageUsesTabs = func(*Frame) bool { return tabs }
}

func TestAutomaticIndentation(t *testing.T) {
	for _, tt := range []struct {
		name     string
		lines    []string
		at       int
		language bool
		want     bool
	}{
		{"the nearest line above", []string{"    a", "^b", "c", "", "    d"}, 4, false, true},
		{"even if one below is nearer", []string{"^a", "b", "c", "d", "    e"}, 4, false, true},
		{"the line itself", []string{"^a", "    b"}, 2, true, false},
		{"failing them, the nearest below", []string{"a", "b", "^c", "    d"}, 1, false, true},
		{"spaces before a tab are tabs", []string{"  ^a", "b"}, 2, false, true},
		{"a tab in the text is not", []string{"    a^b", "c"}, 2, true, false},
		{"blank lines say nothing", []string{"    a", "^", "b"}, 3, true, false},
		{"nor does a single space", []string{"^a", "/*", " * b", " */", "c"}, 5, false, true},
		{"the language comes last", []string{"a", "b"}, 1, true, true},
		{"and is spaces for most", []string{"a", "b"}, 1, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			useLanguageWithTabs(t, tt.language)
			frame := indentedFrame(t, tt.lines...)

			assert.Equal(t, tt.want, frame.IndentsWithTabs(frame.LineFromNumber(tt.at)))
		})
	}
}

func TestIndentationThatIsChosenIgnoresTheText(t *testing.T) {
	useLanguageWithTabs(t, true)
	frame := indentedFrame(t, "^a", "b")
	frame.Indent = IndentSpaces
	assert.False(t, frame.IndentsWithTabs(frame.FirstLine()))

	useLanguageWithTabs(t, false)
	frame = indentedFrame(t, "    a", "b")
	frame.Indent = IndentTabs
	assert.True(t, frame.IndentsWithTabs(frame.FirstLine()))
}

func TestAutomaticIndentationLooksOnlySoFar(t *testing.T) {
	useLanguageWithTabs(t, false)
	for distance, want := range map[int]bool{indentSearchLimit - 1: true, indentSearchLimit: false} {
		lines := append([]string{"^a"}, slices.Repeat([]string{"b"}, distance)...)
		frame := indentedFrame(t, lines...)
		assert.Equal(t, want, frame.IndentsWithTabs(frame.LastLine().Prev()), "%d lines down", distance)
	}
}

func TestAutomaticIndentationAtTheEndOfTheFrame(t *testing.T) {
	useLanguageWithTabs(t, false)
	frame := indentedFrame(t, "^a")
	assert.True(t, frame.IndentsWithTabs(frame.LastLine()))
}

func TestInsertBlanksTo(t *testing.T) {
	useTabWidth(t, 8)
	for _, tt := range []struct {
		name     string
		line     string
		from, to int
		want     string
	}{
		{"up to a stop", "x", 1, 9, "^x"},
		{"tabs then spaces", "x", 1, 20, "^^   x"},
		{"less than a tab", "x", 1, 5, "    x"},
		{"after spaces in the indentation", "    x", 5, 9, "^x"},
		{"but only back to the last stop", "            x", 13, 17, "        ^x"},
		{"after tabs", "^x", 9, 13, "^    x"},
		{"after spaces and a tab", "  ^x", 9, 17, "  ^^x"},
		{"after text", "ab  x", 5, 9, "ab  ^x"},
		{"inside a tab", "^x", 4, 9, "^^x"},
		{"past the end of an empty line", "", 9, 17, "^^"},
		{"past the end of a blank one", "  ", 5, 9, "^"},
		{"past the end of the text", "ab", 5, 9, "ab^"},
		{"past the end of the text to a later tab stop", "ab", 12, 17, "ab^^"},
		{"past the end of the text and a bit", "ab", 6, 11, "ab^  "},
		{"past the end of the text but short of a tab stop", "ab", 5, 7, "ab    "},
		{"past the end of the spaces after the text", "ab ", 6, 9, "ab ^"},
		{"past the end of the tab after the text", "ab^", 12, 17, "ab^^"},
		{"nowhere", "    x", 5, 5, "    x"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for indent, want := range map[Indentation]string{IndentTabs: tt.want, IndentSpaces: ""} {
				frame := indentedFrame(t, tt.line)
				frame.Indent = indent
				frame.History = NewHistory()
				line := frame.FirstLine()
				before := line.tabbed()
				BeginStep(frame)
				frame.Dot = MarkCreate(line, tt.from, frame.Dot)

				require.True(t, InsertBlanksTo(tt.to, frame.Dot))
				EndStep()

				assert.Equal(t, tt.to, frame.Dot.Col)
				if indent == IndentTabs {
					assert.Equal(t, want, line.tabbed())
				} else {
					assert.Equal(t, strings.Count(before, "^"), strings.Count(line.tabbed(), "^"), "no tab is made of spaces")
				}
				if tt.from != tt.to {
					require.True(t, frame.Undo())
				}
				assert.Equal(t, before, frame.FirstLine().tabbed())
			}
		})
	}
}

func TestInsertBlanksOnTheNullLine(t *testing.T) {
	useTabWidth(t, 8)
	frame := indentedFrame(t, "a")
	frame.Indent = IndentTabs
	frame.Dot = MarkCreate(frame.LastLine(), 1, frame.Dot)

	require.True(t, InsertBlanksTo(17, frame.Dot))

	assert.Equal(t, "^^", frame.Dot.Line.tabbed())
	assert.Equal(t, 2, frame.Dot.Line.Number())
}

func TestInsertBlanksWithNoRoom(t *testing.T) {
	frame := indentedFrame(t, "abc")
	frame.Dot = MarkCreate(frame.FirstLine(), 1, frame.Dot)

	assert.False(t, InsertBlanksTo(MaxStrLen, frame.Dot))

	assert.Equal(t, "abc", frame.FirstLine().tabbed())
}

// tabbed returns the text of line with each tab as ^.
func (line *Line) tabbed() string {
	var sb strings.Builder
	from := 1
	for start, width := range line.Str.Tabs(1, line.Used) {
		sb.WriteString(line.Str.Slice(from, start-from) + "^")
		from = start + width
	}
	return sb.String() + line.Str.Slice(from, line.Used+1-from)
}

// TestSplitLineIndents splits a line each of the two ways, one moving the text
// after the split to a new line and the other the text before it.
func TestSplitLineIndents(t *testing.T) {
	useTabWidth(t, 8)
	long := strings.Repeat("c", 60)
	for _, tt := range []struct {
		name       string
		line       string
		col        int
		indent     Indentation
		autoIndent bool
		newCol     int
		want       []string
	}{
		{"tabs", "^ab" + long, 11, IndentTabs, true, 0, []string{"^ab", "^" + long}},
		{"spaces", "^ab" + long, 11, IndentSpaces, true, 0, []string{"^ab", "        " + long}},
		{"as many tabs as fit", "^    ab" + long, 15, IndentTabs, true, 0, []string{"^    ab", "^    " + long}},
		{"tabs for a line of spaces", "          ab" + long, 13, IndentTabs, true, 0, []string{"          ab", "^  " + long}},
		{"as the line has", "        ab" + long, 11, IndentAuto, true, 0, []string{"        ab", "        " + long}},
		{"not without auto-indent", "          ab" + long, 13, IndentTabs, false, 0, []string{"          ab", "        " + long}},
		{"nor at a column given", "ab" + long, 3, IndentTabs, true, 9, []string{"ab", "        " + long}},
		{"nothing after the split", "^ab", 11, IndentTabs, true, 0, []string{"^ab", ""}},
	} {
		for name, row := range map[string]int{"new line after": 0, "new line before": 1} {
			t.Run(tt.name+"/"+name, func(t *testing.T) {
				frame := indentedFrame(t, tt.line)
				frame.Options.Put(OptAutoIndent, tt.autoIndent)
				if !tt.autoIndent {
					frame.MarginLeft = 9
				}
				frame.Indent = tt.indent
				frame.History = NewHistory()
				first := frame.FirstLine()
				frame.Dot = MarkCreate(first, tt.col, frame.Dot)
				first.SetScrRowNr(row)
				BeginStep(frame)

				_, err := SplitLine(frame.Dot, tt.newCol, nil)
				require.NoError(t, err)
				EndStep()

				var got []string
				for line := range frame.Lines() {
					if line != frame.LastLine() {
						got = append(got, line.tabbed())
					}
				}
				assert.Equal(t, tt.want, got)
				require.True(t, frame.Undo())
				assert.Equal(t, tt.line, frame.FirstLine().tabbed())
				require.True(t, frame.Redo())
				assert.Equal(t, tt.want[1], frame.FirstLine().Next().tabbed())
			})
		}
	}
}

func TestPaddingOfTypedText(t *testing.T) {
	useTabWidth(t, 8)
	for _, tt := range []struct {
		name       string
		line       string
		col        int
		indent     Indentation
		autoIndent bool
		want       string
	}{
		{"tabs", "", 11, IndentTabs, true, "^  x"},
		{"spaces", "", 9, IndentSpaces, true, "        x"},
		{"without auto-indent", "", 9, IndentTabs, false, "        x"},
		{"after blanks", "  ", 9, IndentTabs, true, "^x"},
		{"after text", "ab", 17, IndentTabs, true, "ab              x"},
		{"where the blanks are there", "        ", 9, IndentTabs, true, "        x"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			frame := indentedFrame(t, tt.line)
			frame.Options.Put(OptAutoIndent, tt.autoIndent)
			frame.Indent = tt.indent
			frame.Dot = MarkCreate(frame.FirstLine(), tt.col, frame.Dot)

			padding := PaddingAt(frame.Dot)
			require.True(t, Insert(true, 1, NewStrFrom("x"), 1, frame.Dot))
			padding.Indent(frame.Dot.Line)

			assert.Equal(t, tt.want, frame.FirstLine().tabbed())
			assert.Equal(t, tt.col+1, frame.Dot.Col)
		})
	}
}
