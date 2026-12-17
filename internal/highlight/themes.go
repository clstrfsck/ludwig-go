package highlight

import (
	"bytes"
	"compress/gzip"
	"embed"
	"fmt"
	"io"
	"os"
	"path"
	"sort"
	"strings"
)

// themeData holds the themes Ludwig ships, each gzipped and named after
// its ID, as cmd/ludwiggrambld writes them from themes/ at the top of the
// repository.
//
//go:embed data/*.json.gz
var themeData embed.FS

// ludwigRules are added before every theme's own rules. They set no
// colour, so what they style keeps the colour the theme gives it.
var ludwigRules = []any{
	// Few themes style TODO, and without this the TODO, XXX and FIXME
	// that grammars mark in comments would look like the rest of the
	// comment.
	map[string]any{"scope": "comment.todo", "settings": map[string]any{"fontStyle": "bold"}},
}

// ThemesEnabled reports whether a colour scheme's name names a TextMate
// theme rather than one of micro's colour schemes, as it does when the
// environment variable LUD_THEMES is set and not empty.
func ThemesEnabled() bool {
	return os.Getenv("LUD_THEMES") != ""
}

// ThemeNames returns the names of the themes Ludwig ships, sorted.
func ThemeNames() []string {
	entries, _ := themeData.ReadDir("data")
	var names []string
	for _, e := range entries {
		if name, ok := strings.CutSuffix(e.Name(), ".json.gz"); ok {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// LoadTheme reads the theme Ludwig ships called name, with Ludwig's own
// rules. It fails if there is no such theme.
func LoadTheme(name string) (*Theme, error) {
	unknown := fmt.Errorf("unknown theme (%s)", name)
	if strings.ContainsAny(name, `/\`) {
		return nil, unknown
	}
	compressed, err := themeData.ReadFile(path.Join("data", name+".json.gz"))
	if err != nil {
		return nil, unknown
	}
	r, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return parseTheme(data, ludwigRules)
}
