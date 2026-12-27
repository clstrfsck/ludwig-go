package window

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"ludwig-go/internal/config"
)

const settingsFile = "ludwig-gui.toml"

const (
	minFontPoints = 4
	maxFontPoints = 200

	// The smallest window leaves room for some text and a message.
	minColumns = 20
	minRows    = 5
	maxCells   = 1000 // each way
)

// Settings are what a user can choose about the window.
type Settings struct {
	// Theme names the theme for syntax highlighting, or is empty if none is
	// chosen.
	Theme string
	// FontFamily names a font that is built in or installed, or is empty for
	// Monaspace Neon.
	FontFamily string
	FontPoints float64
	// Columns and Rows are the size of the window when it opens, in
	// characters and lines.
	Columns, Rows int
}

// DefaultSettings returns the settings used where the user chooses none.
func DefaultSettings() Settings {
	return Settings{FontPoints: 14, Columns: 80, Rows: 24}
}

// LoadSettings reads ludwig-gui.toml in Ludwig's configuration directory, if
// there is one. What is wrong with it is returned in problems, to show the
// user, and the defaults are used instead: of every setting if the file cannot
// be read, or of the one that is out of range.
func LoadSettings() (s Settings, problems []error) {
	dir, ok := config.Dir()
	if !ok {
		return DefaultSettings(), nil
	}
	data, err := os.ReadFile(filepath.Join(dir, settingsFile))
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			problems = append(problems, fmt.Errorf("Cannot read the settings: %w", err))
		}
		return DefaultSettings(), problems
	}
	return parseSettings(data)
}

func parseSettings(data []byte) (s Settings, problems []error) {
	s = DefaultSettings()
	var file struct {
		Theme string `toml:"theme"`
		Font  struct {
			Family string  `toml:"family"`
			Size   float64 `toml:"size"`
		} `toml:"font"`
		Window struct {
			Width  int `toml:"width"`
			Height int `toml:"height"`
		} `toml:"window"`
	}
	file.Font.Size, file.Window.Width, file.Window.Height = s.FontPoints, s.Columns, s.Rows

	err := toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields().Decode(&file)
	var unknown *toml.StrictMissingError
	switch {
	case errors.As(err, &unknown):
		for i := range unknown.Errors {
			line, _ := unknown.Errors[i].Position()
			problems = append(problems, fmt.Errorf("%s, line %d: there is no setting %s.",
				settingsFile, line, strings.Join(unknown.Errors[i].Key(), ".")))
		}
	case err != nil:
		return s, []error{fmt.Errorf("%s, %w; using the default settings.", settingsFile, describeTOMLError(err))}
	}

	s.Theme, s.FontFamily = file.Theme, file.Font.Family
	use := func(err error, set func()) {
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", settingsFile, err))
			return
		}
		set()
	}
	use(checkFontPoints(file.Font.Size), func() { s.FontPoints = file.Font.Size })
	use(checkColumns(file.Window.Width), func() { s.Columns = file.Window.Width })
	use(checkRows(file.Window.Height), func() { s.Rows = file.Window.Height })
	return s, problems
}

func describeTOMLError(err error) error {
	var decodeErr *toml.DecodeError
	if !errors.As(err, &decodeErr) {
		return err
	}
	line, _ := decodeErr.Position()
	reason := strings.TrimPrefix(decodeErr.Error(), "toml: ")
	// The library's own words for this describe the Go types.
	if strings.HasPrefix(reason, "cannot decode") {
		reason = fmt.Sprintf("%s has the wrong type of value", strings.Join(decodeErr.Key(), "."))
	}
	return fmt.Errorf("line %d: %s", line, reason)
}

func checkFontPoints(points float64) error {
	if !(points >= minFontPoints && points <= maxFontPoints) {
		return fmt.Errorf("The font's size must be from %d to %d points.", minFontPoints, maxFontPoints)
	}
	return nil
}

func checkColumns(columns int) error {
	if columns < minColumns || columns > maxCells {
		return fmt.Errorf("The window's width must be from %d to %d characters.", minColumns, maxCells)
	}
	return nil
}

func checkRows(rows int) error {
	if rows < minRows || rows > maxCells {
		return fmt.Errorf("The window's height must be from %d to %d lines.", minRows, maxCells)
	}
	return nil
}

// setFont takes a font's family, its size in points, or both, such as
// "JetBrains Mono 14". A number that cannot be a size is part of the name if
// there is more to it, as in "IBM 3270".
func (s *Settings) setFont(value string) error {
	words := strings.Fields(value)
	if len(words) == 0 {
		return errors.New("There is no font named.")
	}
	last := len(words) - 1
	if points, err := strconv.ParseFloat(words[last], 64); err == nil {
		err := checkFontPoints(points)
		if err == nil {
			s.FontPoints = points
			words = words[:last]
		} else if last == 0 {
			return err
		}
	}
	if len(words) > 0 {
		s.FontFamily = strings.Join(words, " ")
	}
	return nil
}

// setSize takes a width in characters and a height in lines, such as
// "120x40".
func (s *Settings) setSize(value string) error {
	width, height, ok := strings.Cut(strings.ToLower(value), "x")
	columns, widthErr := strconv.Atoi(width)
	rows, heightErr := strconv.Atoi(height)
	if !ok || widthErr != nil || heightErr != nil {
		return fmt.Errorf("The window's size (%s) must be like 120x40.", value)
	}
	if err := errors.Join(checkColumns(columns), checkRows(rows)); err != nil {
		return err
	}
	s.Columns, s.Rows = columns, rows
	return nil
}
