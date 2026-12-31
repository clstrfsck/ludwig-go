package window

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func messages(errs []error) []string {
	var out []string
	for _, err := range errs {
		out = append(out, err.Error())
	}
	return out
}

func TestParseSettings(t *testing.T) {
	with := func(change func(*Settings)) Settings {
		s := DefaultSettings()
		change(&s)
		return s
	}
	for _, tc := range []struct {
		name, file string
		want       Settings
		problems   []string
	}{
		{"Empty", "", DefaultSettings(), nil},
		{
			"Everything",
			"theme = \"nord\"\n[font]\nfamily = \"JetBrains Mono\"\nsize = 12.5\n[window]\nwidth = 120 # characters\nheight = 40\n",
			Settings{"nord", "JetBrains Mono", 12.5, 120, 40}, nil,
		},
		{
			"SizeIsAWholeNumber", "font.size = 18",
			with(func(s *Settings) { s.FontPoints = 18 }), nil,
		},
		{
			"UnknownSettingsLeaveTheRest", "colour = 1\n[font]\nsize = 18\nweight = 3\n[wondow]\nwidth = 90\n",
			with(func(s *Settings) { s.FontPoints = 18 }),
			[]string{
				"ludwig-gui.toml, line 1: there is no setting colour.",
				"ludwig-gui.toml, line 4: there is no setting font.weight.",
				"ludwig-gui.toml, line 5: there is no setting wondow.",
			},
		},
		{
			"WrongType", "theme = \"nord\"\n[font]\nsize = \"big\"\n", DefaultSettings(),
			[]string{"ludwig-gui.toml, line 3: font.size has the wrong type of value; using the default settings."},
		},
		{
			"NotTOML", "theme = \"nord\"\n[font\n", DefaultSettings(),
			[]string{"ludwig-gui.toml, line 2: expected ']' to close table name; using the default settings."},
		},
		{
			"OutOfRange", "font.size = 3\nwindow.width = 19\nwindow.height = 1001\ntheme = \"nord\"",
			with(func(s *Settings) { s.Theme = "nord" }),
			[]string{
				"ludwig-gui.toml: The font's size must be from 4 to 200 points.",
				"ludwig-gui.toml: The window's width must be from 20 to 1000 characters.",
				"ludwig-gui.toml: The window's height must be from 5 to 1000 lines.",
			},
		},
		{
			"SmallestOfEach", "font.size = 4\nwindow.width = 20\nwindow.height = 5",
			Settings{FontPoints: 4, Columns: 20, Rows: 5}, nil,
		},
		{
			"LargestOfEach", "font.size = 200\nwindow.width = 1000\nwindow.height = 1000",
			Settings{FontPoints: 200, Columns: 1000, Rows: 1000}, nil,
		},
		{
			"NotANumber", "font.size = nan", DefaultSettings(),
			[]string{"ludwig-gui.toml: The font's size must be from 4 to 200 points."},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, problems := parseSettings([]byte(tc.file))
			assert.Equal(t, tc.want, got)
			assert.Equal(t, tc.problems, messages(problems))
		})
	}
}

func TestLoadSettings(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	got, problems := LoadSettings()
	assert.Equal(t, DefaultSettings(), got)
	assert.Empty(t, problems, "there need be no file")

	path := filepath.Join(dir, "ludwig", "ludwig-gui.toml")
	require.NoError(t, os.Mkdir(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte("theme = 'nord'"), 0o644))
	got, problems = LoadSettings()
	assert.Equal(t, "nord", got.Theme)
	assert.Empty(t, problems)

	require.NoError(t, os.Remove(path))
	require.NoError(t, os.Mkdir(path, 0o755))
	got, problems = LoadSettings()
	assert.Equal(t, DefaultSettings(), got)
	assert.Len(t, problems, 1, "a file that cannot be read should be reported")

	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")
	t.Chdir(dir)
	require.NoError(t, os.WriteFile("ludwig-gui.toml", []byte("theme = 'nord'"), 0o644))
	got, problems = LoadSettings()
	assert.Equal(t, DefaultSettings(), got)
	assert.Empty(t, problems, "there need be nowhere to keep one")
}

func TestSetFont(t *testing.T) {
	for _, tc := range []struct {
		value, family string
		points        float64
	}{
		{"JetBrains Mono 14", "JetBrains Mono", 14},
		{"JetBrains Mono", "JetBrains Mono", 10},
		{"12.5", "Hack", 12.5},
		{"IBM 3270", "IBM 3270", 10},
		{"IBM 3270 16", "IBM 3270", 16},
	} {
		s := Settings{FontFamily: "Hack", FontPoints: 10}
		require.NoError(t, s.setFont(tc.value), tc.value)
		assert.Equal(t, Settings{FontFamily: tc.family, FontPoints: tc.points}, s, tc.value)
	}
	for _, bad := range []string{"", " ", "3", "201", "nan"} {
		s := DefaultSettings()
		assert.Error(t, s.setFont(bad), "%q", bad)
		assert.Equal(t, DefaultSettings(), s, "%q", bad)
	}
}

func TestSetSize(t *testing.T) {
	w := newWindow(80, 24)
	require.NoError(t, w.SetSize("120x40"))
	columns, rows := w.Terminal().Size()
	assert.Equal(t, [2]int{120, 40}, [2]int{columns, rows})
	assert.False(t, w.Terminal().KeyPending(), "it is not a resize to tell the editor of")

	for _, bad := range []string{"", "120", "120x", "x40", "120x40x2", "axb"} {
		assert.EqualError(t, w.SetSize(bad), "The window's size ("+bad+") must be like 120x40.")
	}
	for _, bad := range []string{"19x40", "120x4", "1001x40", "-120x40"} {
		assert.ErrorContains(t, w.SetSize(bad), " must be from ", "%q", bad)
	}
	columns, rows = w.Terminal().Size()
	assert.Equal(t, [2]int{120, 40}, [2]int{columns, rows}, "a bad size should change nothing")
}
