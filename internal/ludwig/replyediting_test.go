// Tests for moving the cursor along the reply to a prompt and changing it there.

package ludwig

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

const (
	leftKey  = terminal.LeftKey
	rightKey = terminal.RightKey
	homeKey  = terminal.HomeKey
	endKey   = terminal.EndKey
	charKey  = terminal.DeleteCharKey
)

// typeAll types keys, each of which is a key or a string of them.
func typeAll(ft *fakeTerminal, keys ...any) {
	for _, key := range keys {
		switch key := key.(type) {
		case string:
			for _, r := range key {
				ft.Type(int(r))
			}
		case rune:
			ft.Type(int(key))
		case int:
			ft.Type(key)
		}
	}
}

func TestEditingAReply(t *testing.T) {
	for _, tc := range []struct {
		name  string
		keys  []any
		want  string
		x     int // where the cursor is, from the start of the reply
		beeps int
	}{
		{"InsertsAtTheCursor", []any{"ad", leftKey, "bc"}, "abcd", 3, 0},
		{"RightMovesBack", []any{"abc", leftKey, leftKey, rightKey, "x"}, "abxc", 3, 0},
		{"HomeAndEnd", []any{"bc", homeKey, "a", endKey, "d"}, "abcd", 4, 0},
		{"HomeAndEndWhenThereAlready", []any{endKey, homeKey, "a", endKey, homeKey, homeKey}, "a", 0, 0},
		{"BackspaceDeletesBefore", []any{"abc", leftKey, delKey}, "ac", 1, 0},
		{"ControlHToo", []any{"abc", leftKey, terminal.BS}, "ac", 1, 0},
		{"DeleteCharDeletesAt", []any{"abc", leftKey, leftKey, charKey}, "ac", 1, 0},
		{"BackspaceAtTheStart", []any{"ab", homeKey, delKey}, "ab", 0, 1},
		{"DeleteCharAtTheEnd", []any{"ab", charKey}, "ab", 2, 1},
		{"LeftAtTheStart", []any{"a", leftKey, leftKey}, "a", 0, 1},
		{"RightAtTheEnd", []any{"a", rightKey}, "a", 1, 1},
		{"NothingToDoWithNoReply", []any{leftKey, rightKey, charKey, delKey}, "", 0, 4},
		{"NoRoomInTheMiddle", []any{"abcdefghij", leftKey, "x"}, "abcdefghij", 9, 1},
		{"WideCharacters", []any{"漢字", leftKey, "x"}, "漢x字", 3, 0},
		{"AMarkMovesWithItsCharacter", []any{"ae\u0301b", leftKey, leftKey, "x"}, "axe\u0301b", 2, 0},
		{"RightGoesPastMarks", []any{"e\u0301\u0302b", homeKey, rightKey, "x"}, "e\u0301\u0302xb", 2, 0},
		{"DeleteCharTakesTheMarksToo", []any{"ae\u0301b", homeKey, rightKey, charKey}, "ab", 1, 0},
		{"BackspaceTakesOnlyTheMark", []any{"ae\u0301b", leftKey, delKey}, "aeb", 2, 0},
		{"NoBreakSpace", []any{"ab", leftKey, noBreakSpace}, "a\u00a0b", 2, 0},
		{"WideSpace", []any{"ab", leftKey, ideographicSpace}, "a\u3000b", 3, 0},
		{"ACharacterWithNoGlyph", []any{"ab", "\u200b"}, "ab", 2, 1},
		{"AMarkTypedInTheMiddle", []any{"eb", leftKey, "\u0301"}, "e\u0301b", 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ft := useFakeTerminal(t, 40, 3)
			typeAll(ft, append(tc.keys, retKey)...)

			reply, n := terminal.GetInput("? ", 10)

			require.False(t, terminal.Interrupted())
			assert.Equal(t, tc.want, reply.Slice(1, n), "RETURN takes it all")
			assert.Equal(t, strings.TrimRight("? "+tc.want, " "), strings.TrimRight(ft.Row(1), " "))
			x, _ := ft.CursorPos()
			assert.Equal(t, tc.x, x-3)
			assert.Equal(t, tc.beeps, ft.beeps)
		})
	}
}

func TestTypingBeforeAMarkWithNoCharacter(t *testing.T) {
	ft := useFakeTerminal(t, 40, 3)
	typeAll(ft, "\u0301", homeKey, "e", "x", retKey)

	reply, n := terminal.GetInput("? ", 10)

	assert.Equal(t, "e\u0301x", reply.Slice(1, n), "the mark joins what is typed before it")
}

func TestPastingInTheMiddleOfAReply(t *testing.T) {
	for _, pasted := range []string{"bc", "b\u00a0c", "b\u00adc", "b\u3000c"} {
		t.Run(fmt.Sprintf("%+q", pasted), func(t *testing.T) {
			ft := useFakeTerminal(t, 40, 3)
			typeAll(ft, "ad", leftKey)
			ft.Paste(pasted)
			typeAll(ft, "!", retKey)

			reply, n := terminal.GetInput("? ", 10)

			assert.Equal(t, "a"+pasted+"!d", reply.Slice(1, n))
			assert.Zero(t, ft.beeps)
		})
	}
}

// TestASoftHyphenInAReply is apart from TestEditingAReply because a soft hyphen
// is drawn as a stand-in.
func TestASoftHyphenInAReply(t *testing.T) {
	ft := useFakeTerminal(t, 40, 3)
	typeAll(ft, "ab", leftKey, softHyphen, retKey)

	reply, n := terminal.GetInput("? ", 10)

	assert.Equal(t, "a\u00adb", reply.Slice(1, n))
	assert.Equal(t, "? a\ufffdb", ft.Row(1))
	assert.Zero(t, ft.beeps)
}

func TestCompletionAndRecallTakeTheWholeReply(t *testing.T) {
	help := terminal.ReplyHelp{
		Complete: func(reply string) []string {
			return slices.DeleteFunc([]string{"header", "help"}, func(name string) bool { return !strings.HasPrefix(name, reply) })
		},
		Earlier: []string{"old", "new"},
	}
	up, down := terminal.UpKey, terminal.DownKey
	for _, tc := range []struct {
		name  string
		keys  []any
		want  string
		beeps int
	}{
		{"TabFromTheMiddle", []any{"hea", leftKey, tabKey, "!"}, "header!", 0},
		{"TabAsFarAsTheyAgree", []any{"h", leftKey, tabKey, "!"}, "he!", 1},
		{"TabWithNoMatch", []any{"ab", leftKey, tabKey, "!"}, "ab!", 1},
		{"MovingEndsGoingThroughMatches", []any{"he", tabKey, leftKey, tabKey, "!"}, "header!", 1},
		{"UpFromTheMiddle", []any{"ab", leftKey, up, "!"}, "new!", 0},
		{"DownFromTheMiddle", []any{"ab", up, leftKey, down, "!"}, "ab!", 0},
		{"UpWithNothingEarlierStaysPut", []any{up, up, leftKey, up, "!"}, "ol!d", 1},
		{"ARecalledReplyIsChanged", []any{up, leftKey, charKey, "t"}, "net", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ft := useFakeTerminal(t, 40, 3)
			typeAll(ft, append(tc.keys, retKey)...)

			reply, n := terminal.GetHelpedInput("? ", 20, help)

			assert.Equal(t, tc.want, reply.Slice(1, n))
			assert.Equal(t, tc.beeps, ft.beeps)
		})
	}
}

func TestChangingTheMiddleOfAReplyThatWasQueried(t *testing.T) {
	ft := useFakeTerminal(t, 50, 2)
	typeAll(ft, "haeder", retKey, homeKey, rightKey, charKey, rightKey, "a", retKey)

	reply, n := terminal.GetHelpedInput("? ", 20, terminal.ReplyHelp{Check: func(reply string) string {
		if reply != "header" {
			return "Wrong"
		}
		return ""
	}})

	require.False(t, terminal.Interrupted())
	assert.Equal(t, "header", reply.Slice(1, n))
	assert.Equal(t, "? header", ft.Row(1))
}

func TestALongReplyScrollsWithTheCursor(t *testing.T) {
	for _, tc := range []struct {
		name string
		keys []any
		row  string
		x    int
	}{
		{"AtTheEnd", []any{}, "ijklmnop", 8},
		{"StaysWhileTheCursorIsInView", []any{leftKey, leftKey, leftKey}, "ijklmnop", 5},
		{"Home", []any{homeKey}, "abcdefgh", 0},
		{"RightFromHome", []any{homeKey, rightKey, rightKey}, "abcdefgh", 2},
		{"EndAgain", []any{homeKey, endKey}, "ijklmnop", 8},
		{"KeepsTheCharacterBeforeTheCursor", slices.Repeat([]any{leftKey}, 8), "hijklmno", 1},
		{"KeepsTheCharacterAtTheCursor", append([]any{homeKey}, slices.Repeat([]any{rightKey}, 8)...), "bcdefghi", 7},
		{"TypingPushesTheRestOff", []any{homeKey, "xy"}, "xyabcdef", 2},
		{"DeletingBringsItBack", []any{homeKey, charKey, charKey}, "cdefghij", 0},
		{"DeletingLeavesNoGap", []any{leftKey, charKey}, "hijklmno", 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ft := useFakeTerminal(t, 12, 3)
			typeAll(ft, "abcdefghijklmnop")
			typeAll(ft, append(tc.keys, retKey)...)

			terminal.GetInput("P: ", text.MaxStrLen)

			assert.Equal(t, "P: "+tc.row, ft.Row(1))
			x, _ := ft.CursorPos()
			assert.Equal(t, tc.x, x-4)
			assert.Zero(t, ft.beeps)
		})
	}
}

// editedReply is a simple model of a reply: the characters before and after the
// cursor, each with its marks.
type editedReply struct{ before, after []string }

func (r *editedReply) press(key any) {
	last := len(r.before) - 1
	switch key {
	case leftKey:
		if last >= 0 {
			r.after = append([]string{r.before[last]}, r.after...)
			r.before = r.before[:last]
		}
	case rightKey:
		if len(r.after) > 0 {
			r.before = append(r.before, r.after[0])
			r.after = r.after[1:]
		}
	case homeKey:
		r.before, r.after = nil, append(r.before, r.after...)
	case endKey:
		r.before, r.after = append(r.before, r.after...), nil
	case charKey:
		if len(r.after) > 0 {
			r.after = r.after[1:]
		}
	case delKey:
		if last >= 0 {
			chars := []rune(r.before[last])
			r.before = r.before[:last]
			if len(chars) > 1 {
				r.before = append(r.before, string(chars[:len(chars)-1]))
			}
		}
	default:
		if key == "\u0301" && last >= 0 {
			r.before[last] += "\u0301"
		} else {
			r.before = append(r.before, key.(string))
		}
	}
}

func TestRandomEditsToAReply(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	keys := []any{leftKey, leftKey, leftKey, rightKey, homeKey, endKey, charKey, delKey,
		"a", "b", "c", "d", "漢", "字", "\u0301"}
	for range 300 {
		ft := useFakeTerminal(t, 20, 2)
		model := editedReply{}
		left := 60
		ft.idle = func() {
			before, all := strings.Join(model.before, ""), strings.Join(append(slices.Clone(model.before), model.after...), "")
			shown := strings.TrimPrefix(ft.Row(1)+" ", "? ")
			shown = strings.TrimSuffix(shown, " ")
			require.Contains(t, all, shown)
			x, _ := ft.CursorPos()
			cells := terminal.StringWidth(shown)
			require.LessOrEqual(t, x-3, cells)
			if terminal.StringWidth(all) <= 17 {
				require.Equal(t, all, shown, "a reply that fits is all shown")
				require.Equal(t, terminal.StringWidth(before), x-3)
			} else {
				require.GreaterOrEqual(t, cells, 16, "no more than half a wide character is wasted")
				require.True(t, strings.HasSuffix(before, terminal.FirstCells(shown, x-3)), "%q %q", before, shown)
				require.True(t, len(model.before) == 0 || x > 3, "the character before the cursor is shown")
				require.True(t, len(model.after) == 0 || x-3 < cells, "the one at the cursor is shown")
			}
			if left--; left == 0 {
				typeAll(ft, retKey)
				return
			}
			key := keys[random.IntN(len(keys))]
			if left > 35 {
				key = keys[8+random.IntN(6)]
			}
			if key == "\u0301" && len(model.before) == 0 {
				key = "a"
			}
			model.press(key)
			typeAll(ft, key)
		}

		reply, n := terminal.GetInput("? ", text.MaxStrLen)

		model.press(endKey)
		require.Equal(t, strings.Join(model.before, ""), reply.Slice(1, n))
	}
}
