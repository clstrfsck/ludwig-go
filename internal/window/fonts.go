package window

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/fontscan"
	"github.com/go-text/typesetting/language"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/gomonobolditalic"
	"golang.org/x/image/font/gofont/gomonoitalic"
	"golang.org/x/text/unicode/norm"
)

// The families built in.
const (
	monaspaceFamily = "Monaspace Neon Var" // the default
	goMonoFamily    = "Go Mono"
)

//go:embed fonts/MonaspaceNeonVar.ttf
var monaspaceTTF []byte

// monaspaceItalic is the greatest slant Monaspace has.
const monaspaceItalic = -11

var (
	weightAxis = text.MustParseTag("wght")
	slantAxis  = text.MustParseTag("slnt")
)

// loadedFont is a font to draw with.
type loadedFont struct {
	source *text.GoTextFaceSource
	// chars is the font inside source, which says what characters it has.
	chars *font.Face
	// weight is the weight to draw a variable font at, or 0 for its default.
	weight font.Weight
	// slant is the slant to draw a variable font at, in degrees
	// anticlockwise, or 0 for upright.
	slant float32
}

func newLoadedFont(source *text.GoTextFaceSource) (*loadedFont, error) {
	chars, ok := source.UnsafeInternal().(*font.Face)
	if !ok {
		return nil, fmt.Errorf("the font is held as a %T", source.UnsafeInternal())
	}
	return &loadedFont{source: source, chars: chars}, nil
}

func (f *loadedFont) at(size float64) *text.GoTextFace {
	face := &text.GoTextFace{Source: f.source, Size: size}
	if f.weight != 0 {
		face.SetVariation(weightAxis, float32(f.weight))
	}
	if f.slant != 0 {
		face.SetVariation(slantAxis, f.slant)
	}
	return face
}

// has reports whether the font has every character of cluster. A variation
// selector chooses between a character's glyphs, and needs none itself.
func (f *loadedFont) has(cluster string) bool {
	for _, r := range cluster {
		if r == 0xfe0e || r == 0xfe0f {
			continue
		}
		if _, ok := f.chars.NominalGlyph(r); !ok {
			return false
		}
	}
	return true
}

// fonts finds the font to draw each cluster in: the chosen font, or for what
// it lacks, Go Mono or else one of the system's fonts. A whole cluster comes
// from one font, so that a letter and its marks fit each other.
type fonts struct {
	chosen  fontStyles
	goMono  fontStyles
	problem error // with the font the user chose, for them to see
	// fallbacks are the fonts found for clusters that neither has.
	fallbacks map[string]*loadedFont
	// system is the system's fonts loaded so far, in the order they were
	// needed.
	system []systemFont
	// systemMap returns a new map of the system's fonts.
	systemMap func() *fontscan.FontMap
}

// fontStyles are a family's plain, bold, italic, and bold italic fonts, any of
// which may be the same as another if the family has fewer.
type fontStyles [4]*loadedFont

// systemFont is one of the system's fonts, or nil if it could not be read.
type systemFont struct {
	at fontscan.Location
	*loadedFont
}

// newFonts chooses the font family, which is built in or installed, or
// Monaspace Neon if family is empty or cannot be found.
func newFonts(family string) (*fonts, error) {
	f := &fonts{
		fallbacks: map[string]*loadedFont{},
		systemMap: newFontMap,
	}
	var err error
	if f.goMono, err = loadGoMono(); err != nil {
		return nil, err
	}
	switch font.NormalizeFamily(family) {
	case font.NormalizeFamily(goMonoFamily):
		f.chosen = f.goMono
		return f, nil
	case "", font.NormalizeFamily(monaspaceFamily):
	default:
		if chosen, ok := f.loadFamily(family); ok {
			f.chosen = chosen
			if !chosen[0].chars.IsMonospace() {
				f.problem = fmt.Errorf("The font (%s) is not monospaced.", family)
			}
			return f, nil
		}
		f.problem = fmt.Errorf("Cannot find the font (%s); using %s.", family, monaspaceFamily)
	}
	f.chosen, err = loadMonaspace()
	return f, err
}

func loadGoMono() (styles fontStyles, err error) {
	for i, ttf := range [][]byte{gomono.TTF, gomonobold.TTF, gomonoitalic.TTF, gomonobolditalic.TTF} {
		if styles[i], err = loadBuiltIn(ttf); err != nil {
			return styles, err
		}
	}
	return styles, nil
}

func loadMonaspace() (styles fontStyles, err error) {
	loaded, err := loadBuiltIn(monaspaceTTF)
	if err != nil {
		return styles, err
	}
	for i := range styles {
		style := *loaded
		// The font's own default is extra light.
		style.weight = font.WeightNormal
		if i&1 != 0 {
			style.weight = font.WeightBold
		}
		if i&2 != 0 {
			style.slant = monaspaceItalic
		}
		styles[i] = &style
	}
	return styles, nil
}

func loadBuiltIn(ttf []byte) (*loadedFont, error) {
	source, err := text.NewGoTextFaceSource(bytes.NewReader(ttf))
	if err != nil {
		return nil, err
	}
	return newLoadedFont(source)
}

func (f *fonts) loadFamily(family string) (fontStyles, bool) {
	defer debug.FreeOSMemory()
	var styles fontStyles
	finder := f.systemMap()
	for i := range styles {
		aspect := font.Aspect{Style: font.StyleNormal, Weight: font.WeightNormal, Stretch: font.StretchNormal}
		if i&1 != 0 {
			aspect.Weight = font.WeightBold
		}
		if i&2 != 0 {
			aspect.Style = font.StyleItalic
		}
		finder.SetQuery(fontscan.Query{Families: []string{family}, Aspect: aspect})
		face := finder.ResolveFace('M')
		if face == nil {
			return styles, false
		}
		// The map gives another font if it has none of this family.
		if found, _ := finder.FontMetadata(face.Font); found != font.NormalizeFamily(family) {
			return styles, false
		}
		loaded := f.load(finder.FontLocation(face.Font))
		if loaded == nil {
			return styles, false
		}
		styles[i] = &loadedFont{source: loaded.source, chars: loaded.chars, weight: aspect.Weight}
	}
	return styles, true
}

// find returns the font to draw cluster in, and the form of cluster to draw,
// with letters and marks combined into one character where there is one, as
// more fonts have it.
func (f *fonts) find(cluster string, bold, italic bool) (string, *loadedFont) {
	cluster = norm.NFC.String(cluster)
	i := 0
	if bold {
		i++
	}
	if italic {
		i += 2
	}
	for _, font := range []*loadedFont{f.chosen[i], f.goMono[i]} {
		if font.has(cluster) {
			return cluster, font
		}
	}
	fallback, ok := f.fallbacks[cluster]
	if !ok {
		fallback = f.findSystem(cluster)
		f.fallbacks[cluster] = fallback
	}
	if fallback == nil {
		return cluster, f.goMono[i]
	}
	return cluster, fallback
}

// findSystem returns a system font that has all of cluster, or failing that
// its first character, or nil if there is none.
func (f *fonts) findSystem(cluster string) *loadedFont {
	for _, known := range f.system {
		if known.loadedFont != nil && known.has(cluster) {
			return known.loadedFont
		}
	}
	var partial *loadedFont
	// The map keeps every font it resolves, and an emoji font takes 200 MB,
	// so it is not kept itself. Making another is quick.
	finder := f.systemMap()
	finder.SetQuery(fontscan.Query{Families: []string{fontscan.Monospace}})
	for i, r := range cluster {
		finder.SetScript(language.LookupScript(r))
		face := finder.ResolveFace(r)
		if face == nil {
			continue
		}
		if _, ok := face.NominalGlyph(r); !ok {
			continue
		}
		found := f.load(finder.FontLocation(face.Font))
		if found == nil {
			continue
		}
		if found.has(cluster) {
			partial = found
			break
		}
		if i == 0 {
			partial = found
		}
	}
	debug.FreeOSMemory()
	return partial
}

// newFontMap returns a map of the system's fonts, or an empty one if they
// cannot be found. They are searched for once, and kept in a cache on disk,
// as the search can take seconds.
func newFontMap() *fontscan.FontMap {
	m := fontscan.NewFontMap(noLog())
	_ = m.UseSystemFonts(fontCacheDir())
	return m
}

func noLog() fontscan.Logger {
	return log.New(io.Discard, "", 0)
}

// fontCacheDir returns where to remember the system's fonts, or an empty
// string if there is nowhere.
func fontCacheDir() string {
	cache, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(cache, "ludwig")
}

// MonospacedFonts returns the families of the monospaced fonts that the
// settings can name, in alphabetical order.
func MonospacedFonts() ([]string, error) {
	installed, err := fontscan.SystemFonts(noLog(), fontCacheDir())
	if err != nil {
		return nil, err
	}
	return monospacedFamilies(installed), nil
}

// monospacedFamilies returns the families built in and the monospaced ones of
// installed, in alphabetical order.
func monospacedFamilies(installed []fontscan.Footprint) []string {
	names := map[string]string{
		font.NormalizeFamily(monaspaceFamily): monaspaceFamily,
		font.NormalizeFamily(goMonoFamily):    goMonoFamily,
	}
	seen := map[string]bool{}
	for _, footprint := range installed {
		// The names of the system's own hidden fonts start with a dot.
		if seen[footprint.Family] || strings.HasPrefix(footprint.Family, ".") || !footprint.Runes.Contains('M') {
			continue
		}
		if name, monospaced, err := describeFont(footprint.Location); err == nil {
			seen[footprint.Family] = true
			if monospaced && names[footprint.Family] == "" {
				names[footprint.Family] = name
			}
		}
	}
	return slices.SortedFunc(maps.Values(names), func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
}

func describeFont(at fontscan.Location) (family string, monospaced bool, err error) {
	file, err := os.Open(at.File)
	if err != nil {
		return "", false, err
	}
	defer file.Close()
	loaders, err := opentype.NewLoaders(file)
	if err != nil {
		return "", false, err
	}
	if int(at.Index) >= len(loaders) {
		return "", false, noSuchFont(at)
	}
	f, err := font.NewFont(loaders[at.Index])
	if err != nil {
		return "", false, err
	}
	return f.Describe().Family, f.IsMonospace(), nil
}

func noSuchFont(at fontscan.Location) error {
	return fmt.Errorf("%s has no font %d", at.File, at.Index)
}

// load returns the font at a location, or nil if it cannot be read.
func (f *fonts) load(at fontscan.Location) *loadedFont {
	for _, known := range f.system {
		if known.at == at {
			return known.loadedFont
		}
	}
	var found *loadedFont
	if source, err := openSource(at); err == nil {
		found, _ = newLoadedFont(source)
	}
	f.system = append(f.system, systemFont{at, found})
	return found
}

// openSource leaves the file open, as the font's glyphs are read from it when
// they are first drawn.
func openSource(at fontscan.Location) (*text.GoTextFaceSource, error) {
	file, err := os.Open(at.File)
	if err != nil {
		return nil, err
	}
	sources, err := text.NewGoTextFaceSourcesFromCollection(file)
	if err == nil && int(at.Index) >= len(sources) {
		err = noSuchFont(at)
	}
	if err != nil {
		file.Close()
		return nil, err
	}
	return sources[at.Index], nil
}
