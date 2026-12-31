package files

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseShowsUsage(t *testing.T) {
	for _, option := range []string{"-?", "-u"} {
		messages := captureMessages(t)
		fileData := FileDefaults{Space: 1000, TabWidth: 8}
		assert.True(t, Parse([]string{option}, ParseCommand, &fileData, &File{}, &File{OutputFlag: true}))
		assert.True(t, fileData.NoSession())
		require.Len(t, *messages, 1)
		assert.Equal(t, commandUsage(), (*messages)[0])
	}
}

func TestCommandUsageDescribesEveryOption(t *testing.T) {
	usage := commandUsage()
	for _, c := range "bBcCehHiILmMnNoOpPrstTUuwzZ" {
		value := ` +\S`
		if strings.ContainsRune(optionsWithValue, c) {
			value = ` \S+ +\S`
		} else if c == 'u' {
			value = `, -\? +\S`
		}
		assert.Regexp(t, `(?m)^  -`+string(c)+value, usage)
	}
	for line := range strings.SplitSeq(usage, "\n") {
		assert.LessOrEqual(t, utf8.RuneCountInString(line), 79, line)
	}
}

func TestCommandUsageIsInAlphabeticalOrder(t *testing.T) {
	oldOptions := ProgramOptions
	t.Cleanup(func() { ProgramOptions = oldOptions })
	ProgramOptions = []ProgramOption{{Letter: 'G', Usage: "size"}, {Letter: 'F', Usage: "font"}}

	var letters strings.Builder
	for line := range strings.SplitSeq(commandUsage(), "\n") {
		if option, ok := strings.CutPrefix(line, "  -"); ok {
			letters.WriteByte(option[0])
		}
	}
	assert.Equal(t, "bBcCeEFGhHiILmMnNoOpPrstTuUwzZ-", letters.String())
}
