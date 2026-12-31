package window

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/fontscan"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/gomonobolditalic"
	"golang.org/x/image/font/gofont/gomonoitalic"
	"golang.org/x/image/font/gofont/goregular"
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
	proportional, err := loadBuiltIn(goregular.TTF)
	require.NoError(t, err)
	for _, tc := range []struct {
		name string
		font *loadedFont
		want painter
	}{
		{"Small", f.chosen[0], painter{size: 14, cellW: 9, cellH: 17, baseline: 14, thickness: 1}},
		{"Medium", f.chosen[0], painter{size: 28, cellW: 17, cellH: 35, baseline: 28, thickness: 2}},
		{"Large", f.chosen[0], painter{size: 60, cellW: 37, cellH: 75, baseline: 60, thickness: 4}},
		{"AsWideAsTheWidestCharacter", proportional, painter{size: 100, cellW: 102, cellH: 116, baseline: 94, thickness: 7}},
		{"NeverNothing", f.chosen[0], painter{size: 0.1, cellW: 1, cellH: 1, thickness: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := painter{fonts: &fonts{chosen: fontStyles{tc.font}}}
			p.setSize(tc.want.size)
			// If they were compared, a failure would take minutes to print them.
			p.fonts = nil
			assert.Equal(t, tc.want, p)
		})
	}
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
		// assert.Equal would take minutes to print the fonts if this failed.
		assert.True(t, f.goMono == f.chosen, name)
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

// fontFile writes a font to a file of its own.
func fontFile(t *testing.T, ttf []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "font.ttf")
	require.NoError(t, os.WriteFile(path, ttf, 0o600))
	return path
}

// installedFont is a font for a test to take as one of the system's. If it is
// lost, its file is not there when it is to be read.
type installedFont struct {
	ttf  []byte
	lost bool
}

// withInstalled returns the built-in fonts, with installed as the system's.
func withInstalled(t *testing.T, installed ...installedFont) *fonts {
	t.Helper()
	paths := make([]string, len(installed))
	for i, font := range installed {
		if paths[i] = fontFile(t, font.ttf); font.lost {
			require.NoError(t, os.Remove(paths[i]))
		}
	}
	f, err := newFonts("")
	require.NoError(t, err)
	f.systemMap = func() *fontscan.FontMap {
		m := fontscan.NewFontMap(noLog())
		for i, font := range installed {
			require.NoError(t, m.AddFont(bytes.NewReader(font.ttf), paths[i], ""))
		}
		return m
	}
	return f
}

func family(f *loadedFont) string {
	if f == nil {
		return ""
	}
	return f.chars.Describe().Family
}

func TestFontHasEveryCharacter(t *testing.T) {
	f, err := newFonts("")
	require.NoError(t, err)
	for cluster, want := range map[string]bool{
		"a": true, "♠": true, "a♠": true, "a\ufe0e": true, "a\ufe0f": true, "日": false, "a日": false, "日a": false, "a\ufe0f日": false,
	} {
		assert.Equal(t, want, f.goMono[0].has(cluster), "%+q", cluster)
	}
}

func TestMonaspaceStyles(t *testing.T) {
	styles, err := loadMonaspace()
	require.NoError(t, err)
	for i, want := range []struct {
		weight font.Weight
		slant  float32
	}{{font.WeightNormal, 0}, {font.WeightBold, 0}, {font.WeightNormal, monaspaceItalic}, {font.WeightBold, monaspaceItalic}} {
		assert.Equal(t, want.weight, styles[i].weight, "style %d", i)
		assert.Equal(t, want.slant, styles[i].slant, "style %d", i)
	}
}

func TestInstalledFamilyStyles(t *testing.T) {
	all := []installedFont{{ttf: gomonobolditalic.TTF}, {ttf: gomonoitalic.TTF}, {ttf: gomonobold.TTF}, {ttf: gomono.TTF}}
	f := withInstalled(t, append(all, installedFont{ttf: goregular.TTF})...)

	styles, ok := f.loadFamily("go mono")

	require.True(t, ok)
	for i, want := range []font.Aspect{
		{Style: font.StyleNormal, Weight: font.WeightNormal},
		{Style: font.StyleNormal, Weight: font.WeightBold},
		{Style: font.StyleItalic, Weight: font.WeightNormal},
		{Style: font.StyleItalic, Weight: font.WeightBold},
	} {
		got := styles[i].chars.Describe()
		assert.Equal(t, goMonoFamily, got.Family)
		assert.Equal(t, want.Style, got.Aspect.Style, "style %d", i)
		assert.Equal(t, want.Weight, styles[i].weight, "style %d", i)
		assert.Equal(t, f.goMono[i].chars.Describe(), got, "style %d", i)
	}
}

func TestInstalledFamilyThatCannotBeUsed(t *testing.T) {
	for name, installed := range map[string][]installedFont{
		"none":    nil,
		"another": {{ttf: goregular.TTF}},
		"lost":    {{ttf: gomono.TTF, lost: true}},
	} {
		t.Run(name, func(t *testing.T) {
			_, ok := withInstalled(t, installed...).loadFamily(goMonoFamily)
			assert.False(t, ok)
		})
	}
}

func TestSystemFontForACluster(t *testing.T) {
	// Go Mono is taken first if it will do, but only Monaspace has ạ.
	both := []installedFont{{ttf: monaspaceTTF}, {ttf: gomono.TTF}}
	for _, tt := range []struct {
		name      string
		installed []installedFont
		cluster   string
		want      string
	}{
		{"AllOfIt", both, "a", goMonoFamily},
		{"FromAnother", both, "ạ", monaspaceFamily},
		{"OneFontForAllOfIt", both, "aạ", monaspaceFamily},
		{"OneFontForAllOfItFirst", both, "ạa", monaspaceFamily},
		{"NotTheSecondCharacter", both, "a日", goMonoFamily},
		{"NotBothInOneFont", both, "♠ạ", goMonoFamily},
		{"NotTheFirstCharacter", both, "日a", ""},
		{"NoneOfIt", both, "日", ""},
		{"NotFromALostFont", []installedFont{{ttf: monaspaceTTF}, {ttf: gomono.TTF, lost: true}}, "aạ", monaspaceFamily},
		{"NoFonts", nil, "a", ""},
		{"ALostFont", []installedFont{{ttf: gomono.TTF, lost: true}}, "a", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, family(withInstalled(t, tt.installed...).findSystem(tt.cluster)))
		})
	}
}

func TestSystemFontsAreLoadedOnce(t *testing.T) {
	f := withInstalled(t)
	maps := 0
	systemMap := f.systemMap
	f.systemMap = func() *fontscan.FontMap { maps++; return systemMap() }
	require.Nil(t, f.load(fontscan.Location{File: "no such file"}))

	first := f.load(fontscan.Location{File: fontFile(t, goregular.TTF)})
	require.NotNil(t, first)
	assert.Same(t, first, f.findSystem("a"))
	assert.Same(t, first, f.findSystem("b"))
	assert.Zero(t, maps, "a font loaded already is used if it will do")
	assert.Len(t, f.system, 2)

	require.Nil(t, f.load(fontscan.Location{File: "no such file"}))
	assert.Len(t, f.system, 2, "one that cannot be read is not tried again")

	for range 2 {
		drawn, font := f.find("日", true, false)
		assert.Equal(t, "日", drawn)
		assert.Same(t, f.goMono[1], font)
	}
	assert.Equal(t, 1, maps, "what is found for a cluster is kept")
}

func TestFontsFallBackToTheSystem(t *testing.T) {
	f := withInstalled(t, installedFont{ttf: gomono.TTF})
	f.goMono = f.chosen

	_, font := f.find("♠", false, false)

	assert.Equal(t, goMonoFamily, family(font))
}

func TestReadingFontFiles(t *testing.T) {
	proportional, monospaced := fontFile(t, goregular.TTF), fontFile(t, gomono.TTF)
	for _, tt := range []struct {
		name       string
		at         fontscan.Location
		family     string
		monospaced bool
		err        string
	}{
		{"Proportional", fontscan.Location{File: proportional}, "Go", false, ""},
		{"Monospaced", fontscan.Location{File: monospaced}, goMonoFamily, true, ""},
		{"NoSuchFont", fontscan.Location{File: monospaced, Index: 1}, "", false, monospaced + " has no font 1"},
		{"NotAFont", fontscan.Location{File: fontFile(t, []byte("not a font"))}, "", false, "unsupported font format"},
		{"NoSuchFile", fontscan.Location{File: monospaced + "x"}, "", false, "no such file"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			name, monospaced, err := describeFont(tt.at)
			assert.Equal(t, tt.family, name)
			assert.Equal(t, tt.monospaced, monospaced)
			source, openErr := openSource(tt.at)
			if tt.err == "" {
				assert.NoError(t, err)
				assert.NoError(t, openErr)
				return
			}
			assert.ErrorContains(t, err, tt.err)
			assert.ErrorContains(t, openErr, tt.err)
			assert.Nil(t, source)
		})
	}
}

func TestMonospacedFamilies(t *testing.T) {
	proportional := fontscan.Location{File: fontFile(t, goregular.TTF)}
	monospaced := fontscan.Location{File: fontFile(t, gomono.TTF)}
	lost := fontscan.Location{File: monospaced.File + "x"}
	builtIn := []string{goMonoFamily, monaspaceFamily}
	added := []string{goMonoFamily, goMonoFamily, monaspaceFamily}
	installed := func(family string, at fontscan.Location, chars ...rune) fontscan.Footprint {
		f := fontscan.Footprint{Family: family, Location: at}
		for _, r := range chars {
			f.Runes.Add(r)
		}
		return f
	}
	for _, tt := range []struct {
		name      string
		installed []fontscan.Footprint
		want      []string
	}{
		{"None", nil, builtIn},
		{"Monospaced", []fontscan.Footprint{installed("test", monospaced, 'M')}, added},
		{"Proportional", []fontscan.Footprint{installed("test", proportional, 'M')}, builtIn},
		{"Hidden", []fontscan.Footprint{installed(".test", monospaced, 'M')}, builtIn},
		{"WithoutLetters", []fontscan.Footprint{installed("test", monospaced, '♠')}, builtIn},
		{"Lost", []fontscan.Footprint{installed("test", lost, 'M')}, builtIn},
		{"LostInOneStyle", []fontscan.Footprint{installed("test", lost, 'M'), installed("test", monospaced, 'M')}, added},
		{"AfterOneLeftOut", []fontscan.Footprint{installed(".other", monospaced, 'M'), installed("test", monospaced, 'M')}, added},
		{"TheFirstStyleDecides", []fontscan.Footprint{installed("test", proportional, 'M'), installed("test", monospaced, 'M')}, builtIn},
		{"BuiltInToo", []fontscan.Footprint{installed(font.NormalizeFamily(monaspaceFamily), monospaced, 'M')}, builtIn},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, monospacedFamilies(tt.installed))
		})
	}
}

func TestWhereTheSystemFontsAreRemembered(t *testing.T) {
	cache, err := os.UserCacheDir()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(cache, "ludwig"), fontCacheDir())

	for _, name := range []string{"HOME", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(name, "")
	}
	assert.Empty(t, fontCacheDir())
}
