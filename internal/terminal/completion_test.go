package terminal

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// amongWords completes replies to those of words that start with them.
func amongWords(words ...string) Completer {
	return func(reply string) []string {
		var matches []string
		for _, word := range words {
			if strings.HasPrefix(word, reply) {
				matches = append(matches, word)
			}
		}
		return matches
	}
}

func TestCompletionPress(t *testing.T) {
	const tab, backTab = false, true
	type press struct {
		back bool
		want string
		ok   bool
	}
	for _, tc := range []struct {
		name    string
		words   []string
		reply   string
		presses []press
	}{
		{"NoMatch", []string{"abc"}, "x", []press{{tab, "x", false}}},
		{"OnlyMatch", []string{"abc", "xyz"}, "a", []press{{tab, "abc", true}}},
		{"AlreadyComplete", []string{"abc"}, "abc", []press{{tab, "abc", false}}},
		{"AsFarAsTheyAgreeThenEach", []string{"header", "help"}, "h",
			[]press{{tab, "he", false}, {tab, "header", true}, {tab, "help", true}, {tab, "header", true}}},
		{"BackTabStartsWithTheLast", []string{"a1", "a2", "a3"}, "a",
			[]press{{backTab, "a3", true}, {backTab, "a2", true}, {tab, "a3", true}, {tab, "a1", true}}},
		{"SkipsAMatchAlreadyTyped", []string{"he", "help"}, "he",
			[]press{{tab, "help", true}, {tab, "he", true}}},
		{"AgreesByWholeCharacters", []string{"é1", "è2"}, "",
			[]press{{tab, "é1", true}}},
		{"LeavesOutWhatCannotBeTyped", []string{"a\n", "a\xff", "a\u200b", "a-name-that-is-too-long", "ab"}, "a",
			[]press{{tab, "ab", true}}},
		{"TakesSpacesOfAnyKind", []string{"a\u00a0b\u3000c"}, "a",
			[]press{{tab, "a\u00a0b\u3000c", true}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := completion{complete: amongWords(tc.words...), maxLen: 10}
			reply := tc.reply
			for i, p := range tc.presses {
				var ok bool
				reply, ok = c.press(reply, p.back)
				assert.Equal(t, p.want, reply, "press %d", i+1)
				assert.Equal(t, p.ok, ok, "press %d", i+1)
			}
		})
	}
}

func TestTabAtAPrompt(t *testing.T) {
	const shiftTab = "\x1b[Z"
	for _, tc := range []struct {
		name, keys, want string
	}{
		{"Tab", "x\t\r", "xyz"},
		{"BackTab", "a" + shiftTab + "\r", "a3"},
		{"TypingEndsGoingThroughMatches", "a\t\x7f\t\t\r", "a2"},
		{"TypingAfterAMatch", "x\t!\r", "xyz!"},
		{"RuboutAfterAMatch", "x\t\x7f\r", "xy"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term, mock := mockTcell(t, 30, 2)
			old := Use(term)
			t.Cleanup(func() { Use(old) })
			mock.SendRaw([]byte(tc.keys))

			reply, n := GetHelpedInput("? ", 20, ReplyHelp{Complete: amongWords("a1", "a2", "a3", "xyz")})

			require.False(t, Interrupted())
			assert.Equal(t, tc.want, reply.Slice(1, n))
		})
	}
}

func TestRecallPress(t *testing.T) {
	r := recall{replies: []string{"old", "new"}, at: 2}
	for i, step := range []struct {
		back bool
		want string
		ok   bool
	}{
		{false, "typed", false},
		{true, "new", true},
		{true, "old", true},
		{true, "old", false},
		{false, "new", true},
		{false, "typed", true},
	} {
		reply := "typed"
		if i > 1 {
			reply = "old"
		}

		got, ok := r.press(reply, step.back)

		assert.Equal(t, step.want, got, "press %d", i+1)
		assert.Equal(t, step.ok, ok, "press %d", i+1)
	}
}
