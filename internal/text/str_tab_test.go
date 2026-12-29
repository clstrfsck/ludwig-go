// Tests for the tabs a Str holds.

package text

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tabbedStr returns a Str holding s with its tabs expanded to stops every 4
// columns, and one holding spaces where that has tabs.
func tabbedStr(s string) (tabbed, spaced *Str) {
	tabbed = EmptyStr()
	col := 1
	for _, r := range s {
		width := 1
		if r == '\t' {
			width = 4 - (col-1)%4
			tabbed.SetGrowing(col+width-1, ' ')
			tabbed.SetTab(col, width)
		} else {
			tabbed.SetGrowing(col, r)
		}
		col += width
	}
	return tabbed, NewStrFrom(tabbed.String())
}

var tabbedTexts = []string{"\t", "a\tb", "abc\td", "\t\tab \t c", "ж\tb日\t", "\u0100\t\t"}

func TestTabsReadAsSpaces(t *testing.T) {
	for _, s := range tabbedTexts {
		tabbed, spaced := tabbedStr(s)
		length := spaced.Len()
		require.Equal(t, length, tabbed.Len(), "%q", s)
		require.NotContains(t, tabbed.String(), "\t")
		require.NotContains(t, tabbed.String(), "\n")

		for i := 1; i <= length; i++ {
			assert.Equal(t, spaced.Get(i), tabbed.Get(i), "%q at %d", s, i)
			assert.Equal(t, spaced.TrimmedLen(' ', i), tabbed.TrimmedLen(' ', i), "%q from %d", s, i)
			assert.Equal(t, spaced.Slice(1, i), tabbed.Slice(1, i), "%q to %d", s, i)
			assert.Equal(t, spaced.Runes(i, length-i+1), tabbed.Runes(i, length-i+1), "%q from %d", s, i)
			assert.True(t, tabbed.EqualAt(spaced, length-i+1, i, i), "%q from %d", s, i)
		}
		assert.Equal(t, spaced.TrimmedString(), tabbed.TrimmedString())
		assert.True(t, tabbed.Equal(spaced))
		assert.True(t, spaced.Equal(tabbed))
		assert.Zero(t, tabbed.Compare(spaced))
	}
}

func TestSearchFindsTabsAsSpaces(t *testing.T) {
	targets := []string{" ", "  ", "a ", "a   b", " b", "b", "    ab", "\u0436 ", "a b", "b  ", "ab c"}
	for _, s := range append(tabbedTexts, "a   b\tb", "a\ta   b", "a a b\ta b", "ab\tb\tab  c", "\ta\ta\ta") {
		tabbed, spaced := tabbedStr(s)
		for _, want := range targets {
			target := NewStrFrom(want)
			for from := 1; from <= spaced.Len(); from++ {
				for _, exact := range []bool{true, false} {
					if !exact {
						target.ApplyN(FoldCase, target.Len(), 1)
					}
					for _, backwards := range []bool{true, false} {
						length := spaced.Len() - from + 1
						at, found := SearchStr(target, 1, target.Len(), tabbed, from, length, exact, backwards)
						wantAt, wantFound := SearchStr(target, 1, target.Len(), spaced, from, length, exact, backwards)
						assert.Equal(t, wantFound, found, "%q in %q from %d", want, s, from)
						if found {
							assert.Equal(t, wantAt, at, "%q in %q from %d", want, s, from)
						}
					}
				}
			}
		}
	}

	t.Run("InTheTarget", func(t *testing.T) {
		target, _ := tabbedStr("a\tb")
		target.ExpandTabs()

		at, found := SearchStr(target, 1, target.Len(), NewStrFrom("xa   b"), 1, 6, true, false)

		assert.True(t, found)
		assert.Equal(t, 1, at)
	})
}

func TestCompareStrTakesTabsAsSpaces(t *testing.T) {
	tabbed, spaced := tabbedStr("a\tb")

	diff, same := CompareStr(spaced, 1, spaced.Len(), tabbed, 1, tabbed.Len(), true)

	assert.Zero(t, diff)
	assert.Equal(t, spaced.Len(), same)
}

func TestNextTab(t *testing.T) {
	for _, first := range []string{"a", "\u0436"} {
		str, _ := tabbedStr(first + "\tb\t\tc")
		tests := []struct{ from, to, start, width int }{
			{1, 13, 2, 3},
			{3, 13, 3, 2},
			{2, 3, 0, 0},
			{5, 13, 6, 3},
			{9, 13, 9, 4},
			{13, 13, 0, 0},
			{5, 4, 0, 0},
		}
		for _, tt := range tests {
			start, width := str.NextTab(tt.from, tt.to)
			assert.Equal(t, []int{tt.start, tt.width}, []int{start, width}, "from %d to %d", tt.from, tt.to)
		}
	}
}

func TestCopyingKeepsTabs(t *testing.T) {
	for _, s := range tabbedTexts {
		tabbed, _ := tabbedStr(s)
		length := tabbed.Len()
		raw := tabbed.encodeRaw(0, length)

		assert.Equal(t, raw, tabbed.Clone().encodeRaw(0, length), "%q", s)
		assert.Equal(t, raw, NewStrCopy(tabbed, 1, length, length+2).encodeRaw(0, length), "%q", s)

		line := NewLine()
		line.LoadText(tabbed, length, &Blocks{})
		assert.Equal(t, raw, line.text(), "%q", s)

		mixed := NewStrFrom("\u4e2d" + strings.Repeat(" ", length))
		mixed.Copy(tabbed, 1, length, 2)
		assert.Equal(t, raw, mixed.encodeRaw(1, length+1), "%q", s)
	}
}

func TestCaseChangesLeaveTabs(t *testing.T) {
	str, _ := tabbedStr("a\tb")
	want := strings.ToUpper(str.encodeRaw(0, str.Len()))

	str.ApplyN(FoldCase, str.Len(), 1)

	assert.Equal(t, want, str.encodeRaw(0, str.Len()))
}

// TestCharactersAreNeverTakenAsTabs gives a Str LF and TAB as text, as the
// value of an environment variable can.
func TestCharactersAreNeverTakenAsTabs(t *testing.T) {
	for _, s := range []string{"a\n\tb", "\u0436\n\tb"} {
		want := strings.NewReplacer("\n", " ", "\t", " ").Replace(s)
		assigned, filled, set := NewBlankStr(4), NewBlankStr(4), NewBlankStr(4)
		assigned.Assign(s)
		filled.FillCopyString(s, 1, 4, ' ')
		for i, r := range []rune(s) {
			set.Set(i+1, r)
		}
		for _, str := range []*Str{NewStrFrom(s), assigned, filled, set} {
			assert.Equal(t, want, str.encodeRaw(0, 4))
		}
	}
}

func TestUndoPutsTabsBack(t *testing.T) {
	t.Cleanup(EndStep)
	frame := loadedFrame("x", "")
	str, _ := tabbedStr("ab\tc\t\td")
	line := NewLine()
	line.LoadText(str, str.Len(), &Blocks{})
	LinesInject([]*Line{line}, frame.FirstLine())
	frame.ClearHistory()
	want := line.text()

	steps := map[string]func(){
		"typing":   func() { Overtype(false, 1, NewStrFrom("wxyz"), 4, &Mark{Line: line, Col: 1}) },
		"deleting": func() { DeleteChars(&Mark{Line: line, Col: 1}, 8) },
		"taking the line out": func() {
			LinesExtract(line, line)
		},
	}
	for name, edit := range steps {
		BeginStep(frame)
		edit()
		EndStep()
		line = frame.FirstLine()
		require.NotEqual(t, want, line.text(), name)
		after := line.text()

		require.True(t, frame.Undo(), name)
		assert.Equal(t, want, frame.FirstLine().text(), name)
		require.True(t, frame.Redo(), name)
		assert.Equal(t, after, frame.FirstLine().text(), name)
		require.True(t, frame.Undo(), name)
		line = frame.FirstLine()
	}
}

func TestRawEncodingLosesNothing(t *testing.T) {
	chars := []rune{'a', tabFill, tabEnd, 0xE9, 0x4E2D, 0xFFFD, 0x1F600}
	for r := rune(0xD800); r <= 0xDFFF; r++ {
		chars = append(chars, r)
	}
	str := NewBlankStr(len(chars))
	str.putChars(chars, 1, len(chars))

	assert.Equal(t, chars, decodeRaw(str.encodeRaw(0, str.Len())))
}

func TestAppendASCII(t *testing.T) {
	tabbed, _ := tabbedStr("ab\tc\u00e9")
	tests := []struct {
		str      *Str
		from, to int
		want     string
		ok       bool
	}{
		{tabbed, 1, 2, ">ab", true},
		{tabbed, 5, 5, ">c", true},
		{tabbed, 3, 2, ">", true},
		{tabbed, 1, 3, ">", false},
		{tabbed, 5, 6, ">", false},
		{NewStrFrom("a\u4e2d"), 1, 1, ">", false},
	}
	for _, tt := range tests {
		got, ok := tt.str.AppendASCII([]byte(">"), tt.from, tt.to)
		assert.Equal(t, tt.want, string(got), "%d to %d", tt.from, tt.to)
		assert.Equal(t, tt.ok, ok, "%d to %d", tt.from, tt.to)
	}
}
