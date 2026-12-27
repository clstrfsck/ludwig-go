package window

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFontsUseWhatIsBuiltInFirst(t *testing.T) {
	f, err := newFonts("")
	require.NoError(t, err)
	for _, tc := range []struct {
		cluster      string
		bold, italic bool
		drawn        string
		font         *loadedFont
	}{
		{"a", false, false, "a", f.chosen[0]},
		{"ж", true, false, "ж", f.chosen[1]},
		{"a", false, true, "a", f.chosen[2]},
		{"a", true, true, "a", f.chosen[3]},
		{"e\u0301", false, false, "é", f.chosen[0]},
		{"♠", false, false, "♠", f.goMono[0]},
		{"♠", true, true, "♠", f.goMono[3]},
	} {
		drawn, font := f.find(tc.cluster, tc.bold, tc.italic)
		assert.Equal(t, tc.drawn, drawn, "%+q", tc.cluster)
		assert.Same(t, tc.font, font, "%+q", tc.cluster)
	}
	assert.Empty(t, f.system, "no system font should be loaded until it is needed")
}

func TestMonaspaceStylesDifferInShapeButNotWidth(t *testing.T) {
	f, err := newFonts("")
	require.NoError(t, err)
	assert.True(t, f.chosen[0].chars.IsMonospace())
	const size = 1000
	bounds := func(style int) image.Rectangle {
		var path vector.Path
		text.AppendVectorPath(&path, "l", f.chosen[style].at(size), nil)
		return path.Bounds()
	}
	seen := map[image.Rectangle]bool{}
	for style := range f.chosen {
		assert.InDelta(t, 620, advanceOf("l", f.chosen[style].at(size)), 0.5)
		seen[bounds(style)] = true
	}
	assert.Len(t, seen, len(f.chosen), "each style should have its own shape")
}

func TestFontsAlwaysFindOne(t *testing.T) {
	f, err := newFonts("")
	require.NoError(t, err)
	// Which fonts the system has is not known, and may be none.
	for _, cluster := range []string{"日", "\ufdd0", "字\u0301"} {
		_, font := f.find(cluster, false, false)
		require.NotNil(t, font, "%+q", cluster)
		_, again := f.find(cluster, false, false)
		assert.Same(t, font, again, "%+q", cluster)
	}
}

func TestPainterMeasuresCells(t *testing.T) {
	f, err := newFonts("")
	require.NoError(t, err)
	p := &painter{fonts: f}
	p.setSize(14)
	assert.Equal(t, 9, p.cellW)
	small := *p
	p.setSize(28)
	assert.Equal(t, 17, p.cellW)
	assert.Greater(t, p.cellH, small.cellH)
	assert.Greater(t, p.baseline, p.cellH/2)
	assert.Less(t, p.baseline, p.cellH)
	assert.Equal(t, 2, p.thickness)
}

func TestFontsReportOneThatIsNotInstalled(t *testing.T) {
	f, err := newFonts("No Such Font")
	require.NoError(t, err)
	assert.EqualError(t, f.problem, "Cannot find the font (No Such Font); using Monaspace Neon Var.")
	assertMonaspace(t, f)
}

func TestFontsBuiltInCanBeNamed(t *testing.T) {
	for _, name := range []string{"", "Monaspace Neon Var", "monaspace neon var"} {
		f, err := newFonts(name)
		require.NoError(t, err)
		assert.NoError(t, f.problem, name)
		assertMonaspace(t, f)
	}
	for _, name := range []string{"Go Mono", "go mono"} {
		f, err := newFonts(name)
		require.NoError(t, err)
		assert.NoError(t, f.problem, name)
		assert.Equal(t, f.goMono, f.chosen, name)
	}
}

func assertMonaspace(t *testing.T, f *fonts) {
	t.Helper()
	assert.Equal(t, monaspaceFamily, f.chosen[0].chars.Describe().Family)
}

func TestFontsUseTheChosenFamilyFirst(t *testing.T) {
	names, err := MonospacedFonts()
	require.NoError(t, err)
	require.Subset(t, names, []string{goMonoFamily, monaspaceFamily})
	for _, name := range names {
		if name == goMonoFamily || name == monaspaceFamily {
			continue
		}
		f, err := newFonts(name)
		require.NoError(t, err)
		require.NoError(t, f.problem, "a font listed should be usable")
		_, plain := f.find("a", false, false)
		assert.Same(t, f.chosen[0], plain)
		assert.NotSame(t, f.goMono[0], plain)
		return
	}
	t.Skip("no monospaced font is installed")
}
