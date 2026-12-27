package files

import (
	"os"
	"path/filepath"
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
			assert.Equal(t, tc.want, CompleteFileParam(tc.param))
		})
	}
}
