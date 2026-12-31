package files

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// settingsFrom returns the settings that options, separated by spaces, make.
func settingsFrom(t *testing.T, options string) Settings {
	t.Helper()
	fileData := FileDefaults{Space: 1000, TabWidth: 8}
	args := append(strings.Fields(options), filepath.Join(t.TempDir(), "out.txt"))
	out := File{OutputFlag: true}
	require.True(t, Parse(args, ParseOutput, &fileData, nil, &out), options)
	require.NoError(t, out.OsFile.Close())
	return out.Settings
}

// savedWith returns content as it is written with s.
func savedWith(t *testing.T, content string, s Settings) string {
	t.Helper()
	in := newReadFyle(t, content)
	out := newWriteFyle(t, in)
	out.useSettings(s)
	for {
		line, n, ok := Read(in)
		if !ok {
			break
		}
		require.True(t, Write(out, line, n, in.BreakToKeep()))
	}
	require.NoError(t, out.finish())
	saved := written(t, out)
	_, reread := readAll(t, saved)
	require.Equal(t, reread.LCounter, out.LCounter, "the lines counted as written to %q", saved)
	return saved
}

func TestSettingsAreAppliedToWhatIsWritten(t *testing.T) {
	for _, tt := range []struct {
		options, content, want string
	}{
		{"-e lf", "a\r\nb\rc\nd", "a\nb\nc\nd"},
		{"-e CRLF", "a\nb\r\nc", "a\r\nb\r\nc"},
		{"-e cr", "a\nb\r\n", "a\rb\r"},
		{"-z", "a \t\n \n\tb\t\n", "a\n\n\tb\n"},
		{"-z", "a\n  ", "a\n"},
		{"-z", "a\r \nb\r\t\r\n", "a\r\rb\r\r\n"},
		{"-Z", "a \n", "a \n"},
		{"-n", "a\r\nb", "a\r\nb\r\n"},
		{"-n", "a\n", "a\n"},
		{"-n", "a\n\n", "a\n\n"},
		{"-n", "", ""},
		{"-n", "\n", ""},
		{"-zn", " \t\r\n", ""},
		{"-n", "\n\n", "\n\n"},
		{"-zn", "\n  ", ""},
		{"-n", "\r\na", "\r\na\r\n"},
		{"-n -e crlf", "a\nb", "a\r\nb\r\n"},
		{"-zn", "a\n  ", "a\n"},
		{"-N", "a\nb\n", "a\nb"},
		{"-N", "a\n\nb\n\n\n", "a\n\nb"},
		{"-N", "a\nb", "a\nb"},
		{"-N", "\n\n", ""},
		{"-N", "a\n \n", "a\n "},
		{"-zN", "a\n \n", "a"},
		{"-U", "caf\xe9\n", "caf\u00e9\n"},
		{"-tz", "        a\tb \n", "\ta\tb\n"},
		{"-T -e crlf", "\ta\n", "        a\r\n"},
	} {
		s := settingsFrom(t, tt.options)
		got := savedWith(t, tt.content, s)
		assert.Equal(t, tt.want, got, "%s: %q", tt.options, tt.content)
		if s.WriteEncoding == EncodingUndecided {
			assert.Equal(t, got, savedWith(t, got, s), "%s: %q saved again", tt.options, tt.content)
		}
	}
}

func TestSavingRandomFilesTwiceIsAsOnce(t *testing.T) {
	pieces := []string{"a", " ", "        ", "\t", "\n", "\n", "\r\n", "\r", "\u00e9"}
	for seed := range uint64(300) {
		r := rand.New(rand.NewPCG(seed, 5))
		var content strings.Builder
		for range r.IntN(30) {
			content.WriteString(pieces[r.IntN(len(pieces))])
		}
		s := Settings{
			WriteBreak: text.LineBreak(r.IntN(int(text.BreakNone))),
			Trim:       r.IntN(2) == 0,
			FinalBreak: FinalBreak(r.IntN(3)),
			Entab:      Entab(r.IntN(3)),
		}
		once := savedWith(t, content.String(), s)
		require.Equal(t, once, savedWith(t, once, s), "seed %d: %q, %+v", seed, content.String(), s)
		if s.FinalBreak == FinalNever {
			require.False(t, strings.HasSuffix(once, "\n") || strings.HasSuffix(once, "\r"), "seed %d: %q", seed, once)
		}
	}
}

func TestSettingsRememberWhereTheyCameFrom(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.txt")
	require.NoError(t, os.WriteFile(path, nil, 0o600))
	fileData := FileDefaults{Space: 1000, TabWidth: 8}
	open := func(kind ParseKind, options ...string) Settings {
		in, out := File{}, File{OutputFlag: true}
		require.True(t, Parse(append(options, path), kind, &fileData, &in, &out))
		require.NoError(t, in.OsFile.Close())
		require.NoError(t, Close(&out, 1, false))
		return out.Settings
	}

	first := open(ParseCommand, "-M", "-zU", "-e", "crlf")
	assert.Equal(t, EncodingUTF8, first.WriteEncoding)
	assert.Equal(t, [settingCount]Origin{SettingBreak: OriginStartUp, SettingTrim: OriginStartUp, SettingEncoding: OriginStartUp}, first.Origins)

	later := open(ParseEdit, "-Z", "-N")
	assert.Equal(t, EncodingUndecided, later.WriteEncoding, "-U is only for the first file")
	assert.Equal(t, text.BreakCRLF, later.WriteBreak)
	assert.False(t, later.Trim)
	assert.Equal(t, [settingCount]Origin{SettingBreak: OriginStartUp, SettingTrim: OriginCommand, SettingFinalBreak: OriginCommand}, later.Origins)
}

func TestSettingsThatCannotBeMade(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.txt")
	require.NoError(t, os.WriteFile(path, nil, 0o600))
	for _, tt := range []struct {
		kind ParseKind
		args []string
	}{
		{ParseOutput, []string{"-e", "dos", path}},
		{ParseOutput, []string{"-e"}},
		{ParseInput, []string{"-e", "lf", path}},
		{ParseInput, []string{"-z", path}},
		{ParseInput, []string{"-zt", path}},
		{ParseGlobalInput, []string{"-n", path}},
		{ParseExecute, []string{"-N", path}},
	} {
		messages := captureMessages(t)
		fileData := FileDefaults{Space: 1000, TabWidth: 8}
		assert.False(t, Parse(tt.args, tt.kind, &fileData, &File{}, &File{OutputFlag: true}), "%v", tt.args)
		require.Len(t, *messages, 1, "%v", tt.args)
		assert.Equal(t, fileUsage, (*messages)[0])
	}
	assert.LessOrEqual(t, len(fileUsage), 79)
}

func TestDescribeSaysWhereSettingsCameFrom(t *testing.T) {
	describe := func(out *File) (described []string) {
		for setting := range settingCount {
			value, origin := out.Describe(setting)
			assert.LessOrEqual(t, len(value), 14, value)
			assert.LessOrEqual(t, len(origin), 18, origin)
			described = append(described, value+": "+origin)
		}
		return described
	}
	assert.Equal(t, []string{"LF: Default", "Kept: Default", "As in frame: Default", "As in frame: Default", "UTF-8: Default"},
		describe(&File{OutputFlag: true}))

	_, latin1 := readAll(t, "caf\xe9\r\n")
	out := newWriteFyle(t, latin1)
	assert.Equal(t, []string{"CRLF: File as read", "Kept: Default", "As in frame: Default", "As in frame: Default", "Latin-1: File as read"},
		describe(out))

	given, err := ParseSettings("-e lf -zN -T -U")
	require.NoError(t, err)
	out.useSettings(out.Settings.With(given))
	assert.Equal(t, []string{"LF: FE, FO or FF", "Trimmed: FE, FO or FF", "No: FE, FO or FF", "None: FE, FO or FF", "UTF-8: FE, FO or FF"},
		describe(out))
}
