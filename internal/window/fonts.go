package window

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/fontscan"
	"github.com/go-text/typesetting/language"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/gomonobolditalic"
	"golang.org/x/image/font/gofont/gomonoitalic"
	"golang.org/x/text/unicode/norm"
)

// loadedFont is a font to draw with.
type loadedFont struct {
	source *text.GoTextFaceSource
	// chars is the font inside source, which says what characters it has.
	chars *font.Face
}

func newLoadedFont(source *text.GoTextFaceSource) (*loadedFont, error) {
	chars, ok := source.UnsafeInternal().(*font.Face)
	if !ok {
		return nil, fmt.Errorf("the font is held as a %T", source.UnsafeInternal())
	}
	return &loadedFont{source, chars}, nil
}

func (f *loadedFont) at(size float64) *text.GoTextFace {
	return &text.GoTextFace{Source: f.source, Size: size}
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

// fonts finds the font to draw each cluster in: Go Mono, or for what it
// lacks, one of the system's fonts. A whole cluster comes from one font, so
// that a letter and its marks fit each other.
type fonts struct {
	mono [4]*loadedFont // plain, bold, italic, and both
	// fallbacks are the fonts found for clusters that Go Mono lacks.
	fallbacks map[string]*loadedFont
	// system is the system's fonts loaded so far, in the order they were
	// needed.
	system []systemFont
}

// systemFont is one of the system's fonts, or nil if it could not be read.
type systemFont struct {
	at fontscan.Location
	*loadedFont
}

func newFonts() (*fonts, error) {
	f := &fonts{
		fallbacks: map[string]*loadedFont{},
	}
	for i, ttf := range [][]byte{gomono.TTF, gomonobold.TTF, gomonoitalic.TTF, gomonobolditalic.TTF} {
		source, err := text.NewGoTextFaceSource(bytes.NewReader(ttf))
		if err != nil {
			return nil, err
		}
		if f.mono[i], err = newLoadedFont(source); err != nil {
			return nil, err
		}
	}
	return f, nil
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
	if f.mono[i].has(cluster) {
		return cluster, f.mono[i]
	}
	fallback, ok := f.fallbacks[cluster]
	if !ok {
		fallback = f.findSystem(cluster)
		f.fallbacks[cluster] = fallback
	}
	if fallback == nil {
		return cluster, f.mono[i]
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
	finder := newFontMap()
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
	m := fontscan.NewFontMap(log.New(io.Discard, "", 0))
	var dir string
	if cache, err := os.UserCacheDir(); err == nil {
		dir = filepath.Join(cache, "ludwig")
	}
	_ = m.UseSystemFonts(dir)
	m.SetQuery(fontscan.Query{Families: []string{fontscan.Monospace}})
	return m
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
		err = fmt.Errorf("%s has no font %d", at.File, at.Index)
	}
	if err != nil {
		file.Close()
		return nil, err
	}
	return sources[at.Index], nil
}
