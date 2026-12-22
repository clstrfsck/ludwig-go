package highlight

import (
	"bytes"
	"compress/gzip"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"ludwig-go/internal/config"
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

// themeAliases gives the theme that each of micro's colour schemes with an
// equivalent is replaced by, so that their old names keep working. Schemes
// whose theme has the same name, such as catppuccin-mocha, need none.
var themeAliases = map[string]string{
	"dracula-tc":   "dracula",
	"gruvbox":      "gruvbox-dark-medium",
	"gruvbox-tc":   "gruvbox-dark-medium",
	"material-tc":  "material-theme",
	"monokai-dark": "monokai",
	"one-dark":     "one-dark-pro",
	"solarized":    "solarized-dark",
	"solarized-tc": "solarized-dark",
}

// ThemeNames returns the names of the themes that [LoadTheme] reads, sorted
// and each once: those Ludwig ships and the user's. The old names that it
// also accepts are not among them.
func ThemeNames() []string {
	names := append(shippedThemeNames(), userThemeNames(userThemeDir())...)
	slices.Sort(names)
	return slices.Compact(names)
}

func shippedThemeNames() []string {
	entries, _ := themeData.ReadDir("data")
	var names []string
	for _, e := range entries {
		if name, ok := strings.CutSuffix(e.Name(), ".json.gz"); ok {
			names = append(names, name)
		}
	}
	return names
}

// userThemeDir returns the directory of the user's themes, or "" if there
// is no configuration directory.
func userThemeDir() string {
	dir, ok := config.Dir()
	if !ok {
		return ""
	}
	return filepath.Join(dir, "themes")
}

// userThemeNames returns the names of the theme files in dir that -C can
// name. A missing directory has none.
func userThemeNames(dir string) []string {
	if dir == "" {
		return nil
	}
	entries, _ := os.ReadDir(dir)
	var names []string
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || !usableThemeName(name) {
			continue
		}
		if isFile, _ := isUserThemeFile(filepath.Join(dir, e.Name())); isFile {
			names = append(names, name)
		}
	}
	return names
}

// isUserThemeFile reports whether path is a regular file, or a link to one.
// Nothing at the path, or something other than a file, such as a
// directory, leaves the name to the shipped themes, as does a themes
// directory that is not one. Any other error is returned.
func isUserThemeFile(path string) (bool, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return info.Mode().IsRegular(), nil
}

// usableThemeName reports whether -C can name a theme called name: "list"
// asks for the names instead, and an empty name for the default.
func usableThemeName(name string) bool {
	return name != "" && name != "list" && !strings.ContainsAny(name, `/\`)
}

// ErrUnknownTheme is the error [LoadTheme] gives for a name that is no
// theme's.
var ErrUnknownTheme = errors.New("unknown theme")

// LoadTheme reads the theme called name, with Ludwig's own rules: the
// user's theme of that name, from the themes directory of Ludwig's
// configuration directory, or else the one Ludwig ships. Where neither
// exists, name is taken as the old name of one of micro's colour schemes,
// such as solarized-tc, and the theme that replaced the scheme is read in
// the same way. A user theme may name another theme by "include", whose
// rules come before its own and whose colours it overrides.
//
// The error wraps [ErrUnknownTheme] if there is no such theme. Otherwise it
// says why the theme could not be read, such as a syntax error, an include
// that is missing or loops, or a theme with no "tokenColors".
func LoadTheme(name string) (*Theme, error) {
	return loadTheme(name, userThemeDir())
}

func loadTheme(name, userDir string) (*Theme, error) {
	unknown := fmt.Errorf("%w (%s)", ErrUnknownTheme, name)
	if !usableThemeName(name) {
		return nil, unknown
	}
	r := themeReader{userDir: userDir}
	file, err := r.read(name)
	if alias, ok := themeAliases[name]; errors.Is(err, errNoTheme) && ok {
		file, err = r.read(alias)
	}
	if errors.Is(err, errNoTheme) {
		return nil, unknown
	}
	if err != nil {
		return nil, err
	}
	if file.TokenColors == nil {
		return nil, errors.New("no tokenColors")
	}
	return file.build(ludwigRules)
}

var errNoTheme = errors.New("no such theme")

// themeReader reads themes by name, the user's before those Ludwig ships,
// resolving the user's includes.
type themeReader struct {
	userDir string
	// reading holds the user themes being read, outermost first. A theme
	// that includes one of them gets the shipped theme of that name, so
	// that a user theme can replace a shipped one by building on it.
	reading []string
}

func (r *themeReader) read(name string) (themeFile, error) {
	if r.userDir != "" && !slices.Contains(r.reading, name) {
		path := filepath.Join(r.userDir, name+".json")
		isFile, err := isUserThemeFile(path)
		if err != nil {
			return themeFile{}, err
		}
		if isFile {
			data, err := os.ReadFile(path)
			if err != nil {
				return themeFile{}, err
			}
			r.reading = append(r.reading, name)
			defer func() { r.reading = r.reading[:len(r.reading)-1] }()
			return r.readUserTheme(data)
		}
	}
	data, err := shippedTheme(name)
	if err != nil {
		return themeFile{}, errNoTheme
	}
	file, err := parseThemeFile(data)
	file.Include = ""
	return file, err
}

func (r *themeReader) readUserTheme(data []byte) (themeFile, error) {
	file, err := parseThemeFile(data)
	if err != nil || file.Include == "" {
		return file, err
	}
	include := file.Include
	name, ok := strings.CutSuffix(strings.TrimPrefix(include, "./"), ".json")
	if !ok || !usableThemeName(name) {
		return file, fmt.Errorf("include (%s) is not a theme file in the same directory", include)
	}
	base, err := r.read(name)
	switch {
	case errors.Is(err, errNoTheme) && slices.Contains(r.reading, name):
		return file, fmt.Errorf("include loop (%s)", include)
	case errors.Is(err, errNoTheme):
		return file, fmt.Errorf("include (%s) not found", include)
	case err != nil:
		return file, fmt.Errorf("include (%s): %w", include, err)
	}
	return file.includedIn(base)
}

func shippedTheme(name string) ([]byte, error) {
	compressed, err := themeData.ReadFile(path.Join("data", name+".json.gz"))
	if err != nil {
		return nil, err
	}
	r, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}
