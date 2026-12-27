package window

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFontsChooseGoMonoForWhatItHas(t *testing.T) {
	f, err := newFonts("")
	require.NoError(t, err)
	for _, tc := range []struct {
		cluster      string
		bold, italic bool
		drawn        string
		font         int
	}{
		{"a", false, false, "a", 0},
		{"ж", true, false, "ж", 1},
		{"a", false, true, "a", 2},
		{"a", true, true, "a", 3},
		{"e\u0301", false, false, "é", 0},
	} {
		drawn, font := f.find(tc.cluster, tc.bold, tc.italic)
		assert.Equal(t, tc.drawn, drawn, "%+q", tc.cluster)
		assert.Same(t, f.goMono[tc.font], font, "%+q", tc.cluster)
	}
	assert.Empty(t, f.system, "no system font should be loaded until it is needed")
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
	assert.Equal(t, 8, p.cellW)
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
	assert.EqualError(t, f.problem, "Cannot find the font (No Such Font); using Go Mono.")
	assert.Equal(t, f.goMono, f.chosen)
}

func TestGoMonoCanBeNamed(t *testing.T) {
	for _, name := range []string{"", "Go Mono", "go mono"} {
		f, err := newFonts(name)
		require.NoError(t, err)
		assert.NoError(t, f.problem, name)
		assert.Equal(t, f.goMono, f.chosen, name)
	}
}

func TestFontsUseTheChosenFamilyFirst(t *testing.T) {
	names, err := MonospacedFonts()
	require.NoError(t, err)
	require.Contains(t, names, "Go Mono")
	for _, name := range names {
		if name == "Go Mono" {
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
