package files

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// closedHelp makes the next HelpOpen open a help file afresh, and restores
// the open help file when the test ends.
func closedHelp(t *testing.T) {
	t.Helper()
	oldSeeker, oldReader, oldTable, oldKey := helpSeeker, helpReader, table, currentKey
	t.Cleanup(func() {
		helpSeeker, helpReader, table, currentKey = oldSeeker, oldReader, oldTable, oldKey
	})
	helpSeeker, helpReader, table, currentKey = nil, nil, nil, keyName{}
}

// writeHelpFile writes a help file in the indexed format: a line giving the
// number of keys and of contents lines, the index of keys with each entry's
// offsets after the contents, the contents, and then the entries.
func writeHelpFile(t *testing.T, contents []string, keys []string, entries map[string][]string) string {
	t.Helper()
	var index, body strings.Builder
	for _, k := range keys {
		start := body.Len()
		for _, l := range entries[k] {
			body.WriteString(l + "\n")
		}
		fmt.Fprintf(&index, "%4s %8d %8d\n", k, start, body.Len())
	}
	data := fmt.Sprintf("%d %d\n", len(keys), len(contents)) + index.String() +
		strings.Join(contents, "\n") + "\n" + body.String()
	path := filepath.Join(t.TempDir(), "help.idx")
	require.NoError(t, os.WriteFile(path, []byte(data), 0o644))
	return path
}

// helpEntry reads the whole of the entry for key.
func helpEntry(t *testing.T, key string) []string {
	t.Helper()
	var rec HelpRecord
	require.True(t, HelpRead(key, &rec), "read %q", key)
	lines := []string{rec.Txt}
	for HelpNext(&rec) {
		assert.Equal(t, key, rec.Key)
		lines = append(lines, rec.Txt)
	}
	return lines
}

func TestHelpEmbedded(t *testing.T) {
	t.Setenv(oldHelpfileEnv, "")
	t.Setenv(newHelpfileEnv, "")

	t.Run("ReadsAnEntryToItsEnd", func(t *testing.T) {
		closedHelp(t)
		require.True(t, HelpOpen(true))

		entry := helpEntry(t, "A")

		assert.Equal(t, "A       ADVANCE", entry[0])
		assert.Equal(t, "LEADING PARAMETER: [none, + , - , +n , -n , > , < , @ ] A", entry[len(entry)-1])
	})

	t.Run("KeyZeroIsTheContents", func(t *testing.T) {
		closedHelp(t)
		require.True(t, HelpOpen(true))

		entry := helpEntry(t, "0")

		assert.Contains(t, entry, "        Help for Ludwig users")
	})

	t.Run("NewCommandsHaveTheirOwnFile", func(t *testing.T) {
		closedHelp(t)
		require.True(t, HelpOpen(false))

		entry := helpEntry(t, "A")

		assert.Equal(t, "PREFIX A COMMANDS", entry[0])
	})

	t.Run("BothFilesDescribeUT", func(t *testing.T) {
		for _, oldCmds := range []bool{true, false} {
			closedHelp(t)
			require.True(t, HelpOpen(oldCmds))

			entry := helpEntry(t, "UT")

			assert.Equal(t, "UT      TERMINAL COPY", entry[0], "old commands %t", oldCmds)
			assert.Equal(t, "LEADING PARAMETER: [none, + , - , +n , -n , > , < , @ ] UT", entry[len(entry)-1],
				"old commands %t", oldCmds)
		}
	})

	t.Run("BothFilesDescribeES", func(t *testing.T) {
		for _, oldCmds := range []bool{true, false} {
			closedHelp(t)
			require.True(t, HelpOpen(oldCmds))

			entry := helpEntry(t, "ES")

			assert.Equal(t, "ES      EDIT STATUS", entry[0], "old commands %t", oldCmds)
			assert.Equal(t, "LEADING PARAMETER: [none,   ,   ,    ,    ,   ,   ,   ] ES", entry[len(entry)-1],
				"old commands %t", oldCmds)
		}
	})

	t.Run("BothFilesDescribeOptionG", func(t *testing.T) {
		for _, oldCmds := range []bool{true, false} {
			closedHelp(t)
			require.True(t, HelpOpen(oldCmds))

			entry := helpEntry(t, "EP")

			assert.Contains(t, entry, "         =G     Search matches: after G, and while R asks, the other", "old commands %t", oldCmds)
			assert.Contains(t, entry, "         =F     Find as typed: G goes to its target as it is typed", "old commands %t", oldCmds)
		}
	})

	t.Run("UnknownKeyIsNotFound", func(t *testing.T) {
		closedHelp(t)
		require.True(t, HelpOpen(true))

		var rec HelpRecord
		assert.False(t, HelpRead("NOSUCH", &rec))
	})
}

func TestHelpFromFile(t *testing.T) {
	contents := []string{"Contents", "  A  first", "  B  second"}
	keys := []string{"A", "B"}
	entries := map[string][]string{"A": {"Entry A", "more A"}, "B": {"Entry B"}}

	t.Run("EnvironmentNamesTheFile", func(t *testing.T) {
		closedHelp(t)
		t.Setenv(oldHelpfileEnv, writeHelpFile(t, contents, keys, entries))

		require.True(t, HelpOpen(true))

		assert.Equal(t, contents, helpEntry(t, "0"))
		assert.Equal(t, entries["A"], helpEntry(t, "A"))
		assert.Equal(t, entries["B"], helpEntry(t, "B"))
	})

	t.Run("NewCommandsUseTheirOwnVariable", func(t *testing.T) {
		closedHelp(t)
		t.Setenv(oldHelpfileEnv, "")
		t.Setenv(newHelpfileEnv, writeHelpFile(t, contents, keys, entries))

		require.True(t, HelpOpen(false))

		assert.Equal(t, entries["B"], helpEntry(t, "B"))
	})

	t.Run("OpensOnlyOnce", func(t *testing.T) {
		closedHelp(t)
		t.Setenv(oldHelpfileEnv, writeHelpFile(t, contents, keys, entries))
		require.True(t, HelpOpen(true))
		t.Setenv(oldHelpfileEnv, "")

		require.True(t, HelpOpen(true))

		assert.Equal(t, entries["A"], helpEntry(t, "A"), "the file first opened should still be in use")
	})

	t.Run("MissingFileFallsBackToTheEmbeddedOne", func(t *testing.T) {
		closedHelp(t)
		t.Setenv(oldHelpfileEnv, filepath.Join(t.TempDir(), "none.idx"))

		require.True(t, HelpOpen(true))

		assert.Equal(t, "A       ADVANCE", helpEntry(t, "A")[0])
	})

	malformed := []struct {
		name string
		data string
	}{
		{"Empty", ""},
		{"HeaderNotTwoNumbers", "1\n"},
		{"KeyCountNotANumber", "x 0\n"},
		{"ContentsCountNotANumber", "0 x\n"},
		{"IndexShort", "2 0\n   A 0 1\n"},
		{"IndexLineNotThreeFields", "1 0\n   A 0\n"},
		{"StartNotANumber", "1 0\n   A x 1\n"},
		{"EndNotANumber", "1 0\n   A 0 x\n"},
		{"ContentsShort", "0 2\nonly one\n"},
	}
	for _, tc := range malformed {
		t.Run("Rejects"+tc.name, func(t *testing.T) {
			closedHelp(t)
			path := filepath.Join(t.TempDir(), "bad.idx")
			require.NoError(t, os.WriteFile(path, []byte(tc.data), 0o644))
			t.Setenv(oldHelpfileEnv, path)

			assert.False(t, HelpOpen(true))
		})
	}
}

func TestHelpTopics(t *testing.T) {
	closedHelp(t)

	topics := HelpTopics(true)

	assert.Contains(t, topics, HelpTopic{Key: "SD", Title: "SPAN DEFINE"})
	assert.Contains(t, topics, HelpTopic{Key: "0", Title: "Help for Ludwig users"})
	assert.True(t, slices.IsSortedFunc(topics, func(a, b HelpTopic) int { return strings.Compare(a.Key, b.Key) }))
}
