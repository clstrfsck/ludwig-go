package files

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompleteFileParam(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Chdir(home)
	for _, name := range []string{
		"main.go", "main.go~", "main.go~12", "my file.txt", "old.txt~", "out-lw", "out-lw3",
		".hidden", "-dash", "~tilde", " space", "trailing ",
		"sub/inner.txt", "sub/-dash", "sub/deep/x",
	} {
		require.NoError(t, os.MkdirAll(filepath.Dir(name), 0o755))
		require.NoError(t, os.WriteFile(name, nil, 0o644))
	}
	require.NoError(t, os.Symlink("sub", "zlink"))

	for _, tc := range []struct {
		name, param string
		want        []string
	}{
		{"Everything", "", []string{"main.go", "my file.txt", "sub/", "zlink/"}},
		{"Start", "ma", []string{"main.go"}},
		{"WholeName", "main.go", []string{"main.go"}},
		{"NoMatch", "nothing", nil},
		{"SpacesInTheName", "my f", []string{"my file.txt"}},
		{"BackupsWhenNothingElseMatches", "old", []string{"old.txt~"}},
		{"NumberedBackups", "main.go~", []string{"main.go~", "main.go~12"}},
		{"UnfinishedOutput", "out", []string{"out-lw", "out-lw3"}},
		{"Hidden", ".h", []string{".hidden"}},
		{"Directory", "su", []string{"sub/"}},
		{"InADirectory", "sub/", []string{"sub/-dash", "sub/deep/", "sub/inner.txt"}},
		{"ThroughALink", "zlink/i", []string{"zlink/inner.txt"}},
		{"Home", "~", []string{"~/"}},
		{"InHome", "~/ma", []string{"~/main.go"}},
		{"Parent", "sub/..", []string{"sub/../"}},
		{"Absolute", home + "/ma", []string{home + "/main.go"}},
		{"NoSuchDirectory", "nowhere/x", nil},
		{"AfterAnOption", "-U ma", []string{"-U main.go"}},
		{"AfterAnOptionWithAValue", "-L go  ma", []string{"-L go  main.go"}},
		{"AfterAnOptionAndASpace", "-U s", []string{"-U sub/"}},
		{"AnOption", "-U", nil},
		{"AnOptionsValue", "-L g", nil},
		{"AMissingValue", "-L ", nil},
		{"AfterTheOptionsEnd", "-- -d", []string{"-- -dash"}},
		{"LeadingSpaces", "  ma", []string{"  main.go"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var names FileNames

			assert.Equal(t, tc.want, names.Complete(tc.param))
		})
	}
}

func TestCheckFiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Chdir(home)
	require.NoError(t, os.Mkdir("sub", 0o755))
	for _, name := range []string{"main.go", "main.go~", "my file.txt", "secret"} {
		require.NoError(t, os.WriteFile(name, nil, 0o644))
	}
	require.NoError(t, os.Chmod("secret", 0))
	unreadable, unwritable := "That file cannot be read", "That file cannot be written"
	if os.Geteuid() == 0 {
		unreadable, unwritable = "", ""
	}

	for _, tc := range []struct {
		name, param string
		read, write string
	}{
		{"Exists", "main.go", "", ""},
		{"InHome", "~/main.go", "", ""},
		{"SpacesInTheName", " my file.txt ", "", ""},
		{"AfterOptions", "-L go main.go", "", ""},
		{"NoName", "", "", ""},
		{"OnlyOptions", "-m memory", "", ""},
		{"Missing", "zzz", "No such file", ""},
		{"MissingButLikeAnother", "mian.go", "No such file (main.go?)", ""},
		{"MissingDirectory", "nowhere/f", "No such file", "No such directory"},
		{"ADirectory", "sub", "That is a directory", ""},
		{"NotAllowed", "secret", unreadable, unwritable},
		{"UnknownHome", "~no-such-user/f", "No such home directory", "No such home directory"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.read, CheckFileToRead(tc.param))
			assert.Equal(t, tc.write, CheckFileToWrite(tc.param))
		})
	}
}

func TestKnownFileNames(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.Mkdir("sub", 0o755))
	require.NoError(t, os.WriteFile("main.go", nil, 0o644))
	require.NoError(t, os.WriteFile("sub/inner.txt", nil, 0o644))
	var files FileNames

	_, names, known := files.Known("")
	assert.True(t, known, "the current directory is read without being asked for")
	assert.Equal(t, []string{"main.go", "sub/"}, names)

	_, _, known = files.Known("sub/")
	assert.False(t, known, "another is not")

	files.Complete("sub/")
	require.NoError(t, os.WriteFile("late.go", nil, 0o644))
	prefix, names, known := files.Known("sub/i")
	assert.True(t, known)
	assert.Equal(t, "sub/", prefix)
	assert.Equal(t, []string{"inner.txt"}, names)

	_, names, _ = files.Known("")
	assert.Equal(t, []string{"main.go", "sub/"}, names, "a directory is not read again")
	assert.Contains(t, files.Complete(""), "late.go", "until it is completed in")
}

func TestCompleteLanguages(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile("go.txt", nil, 0o644))
	names := FileNames{Languages: func() []string { return []string{"go", "Groovy", "two words", "vim"} }}

	for _, tc := range []struct {
		name, param string
		want        []string
	}{
		{"Start", "-L g", []string{"-L go", "-L Groovy"}},
		{"AnyCase", "-L GR", []string{"-L Groovy"}},
		{"All", "-L ", []string{"-L go", "-L Groovy", "-L vim"}},
		{"AfterAnotherOption", "-t -L v", []string{"-t -L vim"}},
		{"WithAnotherOption", "-bL 3 v", []string{"-bL 3 vim"}},
		{"NotYetAValue", "-L", nil},
		{"AnotherOptionsValue", "-b g", nil},
		{"NotTheEndOfOptions", "-L -- -L v", []string{"-L -- -L vim"}},
		{"ThenAFile", "-L go g", []string{"-L go go.txt"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, names.Complete(tc.param))
		})
	}
	t.Run("OnlyIfTheCommandTakesThem", func(t *testing.T) {
		assert.Empty(t, new(FileNames).Complete("-L g"))
	})
}

func TestCompleteDirectories(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, dir := range []string{"sub/deep", "sum", ".git", "-dash"} {
		require.NoError(t, os.MkdirAll(dir, 0o755))
	}
	for _, name := range []string{"suffix", "sub/file"} {
		require.NoError(t, os.WriteFile(name, nil, 0o644))
	}
	require.NoError(t, os.Symlink("sub", "sulink"))

	for _, tc := range []struct {
		name, param string
		want        []string
	}{
		{"Everything", "", []string{"-dash/", "sub/", "sulink/", "sum/"}},
		{"Start", "su", []string{"sub/", "sulink/", "sum/"}},
		{"InADirectory", "sub/", []string{"sub/deep/"}},
		{"NotAnOption", "-d", []string{"-dash/"}},
		{"Hidden", ".g", []string{".git/"}},
		{"Dot", ".", []string{"./", ".git/"}},
		{"Parent", "..", []string{"../"}},
		{"Home", "~", []string{"~/"}},
		{"AFile", "suf", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			names := FileNames{DirectoriesOnly: true}
			assert.Equal(t, tc.want, names.Complete(tc.param))
		})
	}
}

func TestCheckDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.Mkdir("source", 0o755))
	require.NoError(t, os.WriteFile("file", nil, 0o644))
	for param, want := range map[string]string{
		"":              "",
		"source":        "",
		"source/":       "",
		"..":            "",
		"file":          "That is not a directory",
		"soruce":        "No such directory (source?)",
		"~nobody-known": "No such home directory",
	} {
		assert.Equal(t, want, CheckDirectory(param), "%q", param)
	}
}

func TestReadDirectoryDescribesLinks(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "file"), []byte("four"), 0o600))
	require.NoError(t, os.Symlink("file", filepath.Join(dir, "good")))
	require.NoError(t, os.Symlink("nowhere", filepath.Join(dir, "lost")))

	entries, err := ReadDirectory(dir, false)

	require.NoError(t, err)
	require.Len(t, entries, 3)
	assert.Empty(t, entries[0].Target)
	assert.Equal(t, "file", entries[1].Target)
	assert.True(t, entries[1].Regular)
	assert.Equal(t, int64(4), entries[1].Size)
	assert.Equal(t, DirEntry{Name: "lost", Target: "nowhere"}, entries[2])
}

func TestCompareNamesIgnoresCase(t *testing.T) {
	want := []string{".git", "_x", "bin", "CLAUDE.md", "cmd", "Émile", "émile", "Étude"}
	names := []string{"Étude", "cmd", "émile", "_x", "CLAUDE.md", "Émile", ".git", "bin"}

	slices.SortFunc(names, CompareNames)

	assert.Equal(t, want, names)
	assert.Negative(t, CompareNames("Makefile", "makefile"))
	assert.Zero(t, CompareNames("a", "a"))
}

func TestReadDirectoryIgnoresCaseInItsOrder(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"README.md", "Zoo", "bin", "revive.toml"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), nil, 0o600))
	}

	entries, err := ReadDirectory(dir, false)

	require.NoError(t, err)
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name)
	}
	assert.Equal(t, []string{"bin", "README.md", "revive.toml", "Zoo"}, names)
}
