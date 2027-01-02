package ludwig

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

const (
	tabKey = '\t'
	delKey = terminal.DEL
	retKey = '\r'
)

// seen is what the prompt showed when it next waited for a key.
type seen struct {
	rows []string
	// at is the line and column of the match that stands out, or zero.
	at     [2]int
	marked int
}

// findTyping runs G on frame with option F, count as its leading parameter,
// typing keys one at a time as each is waited for. It returns what was on the
// screen after each, starting with the empty prompt, and whether G succeeded.
// G is interrupted if the keys run out.
func findTyping(t *testing.T, frame *Frame, ed *Editor, ft *fakeTerminal, count int, keys ...any) ([]seen, bool) {
	t.Helper()
	var codes []int
	for _, key := range keys {
		switch key := key.(type) {
		case string:
			for _, r := range key {
				codes = append(codes, int(r))
			}
		case rune:
			codes = append(codes, int(key))
		case int:
			codes = append(codes, key)
		}
	}
	var screens []seen
	ft.idle = func() {
		now := seen{rows: ft.Rows(), marked: len(ft.marked)}
		if current := Screen.searchCurrent; current.line != nil {
			require.NotZero(t, current.line.ScrRowNr(), "the match is on the screen")
			require.Less(t, current.line.ScrRowNr(), ft.height, "the prompt does not cover the match")
			now.at = [2]int{current.line.Number(), current.start}
		}
		screens = append(screens, now)
		if len(codes) > 0 {
			ft.Type(codes[0])
			codes = codes[1:]
		}
	}
	defer func() { ft.idle = nil }()
	rept := LeadParamPInt
	if count < 0 {
		rept = LeadParamNInt
	}
	_, ok := Execute(frame, ed, CmdGet, rept, count, promptTpar(), false)
	return screens, ok
}

// findAtPrompt runs G on frame, prompting for its target.
func findAtPrompt(frame *Frame, ed *Editor) (*Frame, bool) {
	return Execute(frame, ed, CmdGet, LeadParamNone, 1, promptTpar(), false)
}

// bindKey makes key run command until the test ends.
func bindKey(t *testing.T, key int, command Commands) {
	t.Helper()
	binding := CmdTable.binding(key)
	old := *binding
	t.Cleanup(func() { *binding = old })
	binding.Command = command
}

// findFrame shows lines on a screen of ten rows, with option F on.
func findFrame(t *testing.T, lines ...string) (*Frame, *Editor, *fakeTerminal) {
	t.Helper()
	withoutTheme(t)
	frame, ed, ft := commandFrame(t, lines...)
	CmdTable.Prompts[GetPrompt] = "Get    :"
	frame.Options.Set(text.OptFindAsTyped)
	Screen.Fixup(frame)
	return frame, ed, ft
}

func places(screens []seen) [][2]int {
	at := make([][2]int, len(screens))
	for i, s := range screens {
		at[i] = s.at
	}
	return at
}

func dotAndEquals(frame *Frame) [4]int {
	equals := frame.Marks[text.MarkEquals]
	return [4]int{frame.Dot.Line.Number(), frame.Dot.Col, equals.Line.Number(), equals.Col}
}

func moveDot(frame *Frame, line, col int) {
	frame.Dot = text.MarkCreate(frame.LineFromNumber(line), col, frame.Dot)
	Screen.Fixup(frame)
}

func TestFindingAsTyped(t *testing.T) {
	lines := []string{"axe", "ab abc", "abc abd", "xabd"}
	none := [2]int{}
	for _, tc := range []struct {
		name      string
		count     int
		line, col int
		keys      []any
		want      [][2]int
		found     bool
		dotEquals [4]int
	}{
		{"EachCharacterNarrowsTheSearch", 1, 1, 1, []any{"abd", retKey},
			[][2]int{none, {1, 1}, {2, 1}, {3, 5}}, true, [4]int{3, 8, 3, 5}},
		{"BackspaceGoesBack", 1, 1, 1, []any{"abd", delKey, delKey, retKey},
			[][2]int{none, {1, 1}, {2, 1}, {3, 5}, {2, 1}, {1, 1}}, true, [4]int{1, 2, 1, 1}},
		{"TabGoesToTheNext", 1, 1, 1, []any{"ab", tabKey, tabKey, retKey},
			[][2]int{none, {1, 1}, {2, 1}, {2, 4}, {3, 1}}, true, [4]int{3, 3, 3, 1}},
		{"BackTabGoesToThePrevious", 1, 1, 1, []any{"ab", tabKey, tabKey, terminal.BackTabKey, retKey},
			[][2]int{none, {1, 1}, {2, 1}, {2, 4}, {3, 1}, {2, 4}}, true, [4]int{2, 6, 2, 4}},
		{"BackTabGoesPastWhereDotWas", 1, 3, 1, []any{"ab", terminal.BackTabKey, retKey},
			[][2]int{none, {3, 1}, {3, 1}, {2, 4}}, true, [4]int{2, 6, 2, 4}},
		{"TypingAfterTabKeepsTheMatch", 1, 1, 1, []any{"ab", tabKey, "c", retKey},
			[][2]int{none, {1, 1}, {2, 1}, {2, 4}, {2, 4}}, true, [4]int{2, 7, 2, 4}},
		{"TypingAfterTabGoesOnFromTheMatch", 1, 1, 1, []any{"ab", tabKey, tabKey, "d", retKey},
			[][2]int{none, {1, 1}, {2, 1}, {2, 4}, {3, 1}, {3, 5}}, true, [4]int{3, 8, 3, 5}},
		{"BackspaceTakesBackTab", 1, 1, 1, []any{"ab", tabKey, "c", delKey, delKey, retKey},
			[][2]int{none, {1, 1}, {2, 1}, {2, 4}, {2, 4}, {2, 4}, {2, 1}}, true, [4]int{2, 3, 2, 1}},
		{"Backwards", -1, 4, 5, []any{"ab", tabKey, terminal.BackTabKey, tabKey, tabKey, retKey},
			[][2]int{none, {4, 2}, {4, 2}, {3, 5}, {4, 2}, {3, 5}, {3, 1}}, true, [4]int{3, 1, 3, 3}},
		{"BackwardsTypingAfterTab", -1, 4, 5, []any{"ab", tabKey, "d", retKey},
			[][2]int{none, {4, 2}, {4, 2}, {3, 5}, {3, 5}}, true, [4]int{3, 5, 3, 8}},
		{"ACountIsForTheFirst", 2, 1, 1, []any{"ab", tabKey, retKey},
			[][2]int{none, {2, 1}, {2, 4}, {3, 1}}, true, [4]int{3, 3, 3, 1}},
		{"APatternOnceItIsClosed", 1, 1, 1, []any{"`'bd'`", tabKey, retKey},
			[][2]int{none, none, none, none, none, none, {3, 6}, {4, 3}}, true, [4]int{4, 5, 4, 3}},
		{"BackwardsTypingPastTheMatch", -1, 4, 5, []any{"ab", tabKey, "c", retKey},
			[][2]int{none, {4, 2}, {4, 2}, {3, 5}, {3, 1}}, true, [4]int{3, 1, 3, 4}},
		{"TabGoesThroughEmptyMatches", 1, 1, 1, []any{"`>`", tabKey, tabKey, terminal.BackTabKey, retKey},
			[][2]int{none, none, none, {1, 4}, {2, 7}, {3, 8}, {2, 7}}, true, [4]int{2, 7, 2, 7}},
		{"BackwardsThroughEmptyMatches", -1, 4, 5, []any{"`<`", tabKey, tabKey, terminal.BackTabKey, retKey},
			[][2]int{none, none, none, {4, 1}, {3, 1}, {2, 1}, {3, 1}}, true, [4]int{3, 1, 3, 1}},
		{"Quoted", 1, 1, 1, []any{"'ab'", retKey},
			[][2]int{none, none, none, none, {2, 1}}, true, [4]int{2, 3, 2, 1}},
		{"QuotedButNotClosedYet", 1, 1, 1, []any{`"xe`, `"`, retKey},
			[][2]int{none, none, none, none, {1, 2}}, true, [4]int{1, 4, 1, 2}},
		{"NothingInTheQuotes", 1, 1, 1, []any{`""`, delKey, delKey, "x", retKey},
			[][2]int{none, none, none, none, none, {1, 2}}, true, [4]int{1, 3, 1, 2}},
		{"TypingInTheMiddle", 1, 1, 1, []any{"ad", leftKey, "b", retKey},
			[][2]int{none, {1, 1}, none, none, {3, 5}}, true, [4]int{3, 8, 3, 5}},
		{"BackspaceInTheMiddleDeletesBefore", 1, 1, 1, []any{"axb", leftKey, delKey, retKey},
			[][2]int{none, {1, 1}, {1, 1}, none, none, {2, 1}}, true, [4]int{2, 3, 2, 1}},
		{"BackspaceBeforeTheEndLeavesTab", 1, 1, 1, []any{"ab", tabKey, leftKey, delKey, retKey},
			[][2]int{none, {1, 1}, {2, 1}, {2, 4}, {2, 4}, {2, 2}}, true, [4]int{2, 3, 2, 2}},
		{"BackspaceBackAtTheEnd", 1, 1, 1, []any{"ad", leftKey, "b", endKey, delKey, retKey},
			[][2]int{none, {1, 1}, none, none, {3, 5}, {3, 5}, {2, 1}}, true, [4]int{2, 3, 2, 1}},
		{"TabInTheMiddleGoesToTheEnd", 1, 1, 1, []any{"ab", leftKey, tabKey, delKey, retKey},
			[][2]int{none, {1, 1}, {2, 1}, {2, 1}, {2, 4}, {2, 1}}, true, [4]int{2, 3, 2, 1}},
		{"AnEditAfterTabKeepsIt", 1, 1, 1, []any{"ab", tabKey, "d", leftKey, charKey, retKey},
			[][2]int{none, {1, 1}, {2, 1}, {2, 4}, {3, 5}, {3, 5}, {2, 4}}, true, [4]int{2, 6, 2, 4}},
		{"AnEditBeforeTabTakesItBack", 1, 1, 1, []any{"ab", tabKey, leftKey, "x", delKey, retKey},
			[][2]int{none, {1, 1}, {2, 1}, {2, 4}, {2, 4}, none, {2, 1}}, true, [4]int{2, 3, 2, 1}},
		{"InsideTheQuotes", 1, 1, 1, []any{"'ad'", leftKey, leftKey, "b", retKey},
			[][2]int{none, none, none, none, none, none, none, {3, 5}}, true, [4]int{3, 8, 3, 5}},
		{"ExactCase", 1, 1, 1, []any{`"AB`, `"`, retKey},
			[][2]int{none, none, none, none, none}, false, [4]int{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := findFrame(t, lines...)
			moveDot(frame, tc.line, tc.col)

			screens, ok := findTyping(t, frame, ed, ft, tc.count, tc.keys...)

			assert.Equal(t, tc.found, ok)
			assert.Equal(t, tc.want, places(screens))
			assert.Zero(t, ft.beeps)
			if ok {
				assert.Equal(t, tc.dotEquals, dotAndEquals(frame))
			}
			assert.Nil(t, Screen.searchFrame, "nothing stays marked without option G")
		})
	}
}

func TestTabAtTheLastMatchBeeps(t *testing.T) {
	frame, ed, ft := findFrame(t, "x", "ab")

	screens, ok := findTyping(t, frame, ed, ft, 1, "ab", tabKey, retKey)

	assert.True(t, ok)
	assert.Equal(t, [][2]int{{}, {2, 1}, {2, 1}, {2, 1}}, places(screens))
	assert.Equal(t, 1, ft.beeps)
}

func longFrame(t *testing.T) (*Frame, *Editor, *fakeTerminal) {
	t.Helper()
	lines := make([]string, 100)
	for i := range lines {
		lines[i] = fmt.Sprintf("line %d.", i+1)
	}
	return findFrame(t, lines...)
}

func TestTheWindowMovesUnderThePrompt(t *testing.T) {
	frame, ed, ft := longFrame(t)
	for _, start := range []int{1, 50, 100} {
		for _, target := range []string{"line 1.", "line 13.", "line 52.", "line 100."} {
			for _, count := range []int{1, -1} {
				moveDot(frame, start, 1)
				before := ft.Rows()

				screens, ok := findTyping(t, frame, ed, ft, count, target, retKey)

				for i, s := range screens {
					prompt := strings.TrimSuffix(s.rows[ft.height-1], "  [No match]")
					assert.Equal(t, strings.TrimRight("Get    :"+target[:i], " "), strings.TrimRight(prompt, " "))
					for row, shown := range s.rows[:ft.height-1] {
						if line := lineOnRow(row + 1); i == len(screens)-1 && line != nil && line.Next() != nil {
							assert.Equal(t, line.Str.Slice(1, line.Used), shown, "row %d", row+1)
						}
					}
				}
				if !ok {
					assert.Equal(t, before, ft.Rows(), "from %d, count %d, %s: the window goes back", start, count, target)
					continue
				}
				Screen.Fixup(frame)
				rows := ft.Rows()
				Screen.redraw()
				assert.Equal(t, ft.Rows(), rows, "from %d, count %d, %s: nothing is left behind", start, count, target)
			}
		}
	}
}

func lineOnRow(row int) *text.Line {
	for line := range text.LinesBetween(Screen.TopLine, Screen.BotLine) {
		if line.ScrRowNr() == row {
			return line
		}
	}
	return nil
}

func TestNoMatchGoesBackAndSaysSo(t *testing.T) {
	frame, ed, ft := longFrame(t)
	moveDot(frame, 50, 3)
	before := ft.Rows()

	screens, ok := findTyping(t, frame, ed, ft, 1, "line 9x", retKey)

	assert.False(t, ok)
	require.Len(t, screens, 8)
	assert.Equal(t, before[:ft.height-1], screens[7].rows[:ft.height-1])
	assert.Equal(t, "Get    :line 9x  [No match]", screens[7].rows[ft.height-1])
	assert.NotContains(t, screens[6].rows[ft.height-1], "No match")
	assert.Equal(t, before, ft.Rows())
	assert.Equal(t, 50, frame.Dot.Line.Number())
	assert.Equal(t, 3, frame.Dot.Col)
	assert.Equal(t, "line 9x", targetReply(frame.GetTpar), "as with a G that fails")
}

func TestAnInterruptPutsEverythingBack(t *testing.T) {
	frame, ed, ft := longFrame(t)
	moveDot(frame, 50, 3)
	frame.Marks[text.MarkEquals] = text.MarkCreate(frame.LineFromNumber(2), 2, frame.Marks[text.MarkEquals])
	frame.GetTpar = text.TPar{Str: text.NewStrFrom("old"), Len: 3}
	margin, before := frame.MarginBottom, ft.Rows()

	screens, ok := findTyping(t, frame, ed, ft, 1, "line 9", tabKey)

	require.True(t, terminal.Interrupted())
	assert.False(t, ok)
	assert.NotEqual(t, before[0], screens[len(screens)-1].rows[0], "the window had moved")
	assert.Equal(t, before, ft.Rows())
	assert.Equal(t, [4]int{50, 3, 2, 2}, dotAndEquals(frame))
	assert.Equal(t, "old", targetReply(frame.GetTpar))
	assert.Equal(t, margin, frame.MarginBottom)
	assert.Nil(t, Screen.searchFrame)
}

func TestTabWithNoReplyBringsBackTheLastTarget(t *testing.T) {
	frame, ed, ft := findFrame(t, "Ab", "ab", "ab")
	_, ok := findTyping(t, frame, ed, ft, 1, "Ab", retKey)
	require.True(t, ok)

	screens, ok := findTyping(t, frame, ed, ft, 1, tabKey, tabKey, delKey, delKey, tabKey, retKey)

	require.True(t, ok)
	assert.Equal(t, [][2]int{{}, {2, 1}, {3, 1}, {2, 1}, {}, {2, 1}}, places(screens))
	assert.Equal(t, "Get    :Ab", screens[1].rows[ft.height-1], "as it was typed")
	assert.Equal(t, "Get    :", screens[4].rows[ft.height-1])
}

func TestTabWithNoReplyAndNoLastTargetBeeps(t *testing.T) {
	frame, ed, ft := findFrame(t, "ab")

	_, _ = findTyping(t, frame, ed, ft, 1, tabKey)

	assert.Equal(t, 1, ft.beeps)
}

func TestTheLastTargetKeepsItsQuotes(t *testing.T) {
	frame, ed, ft := findFrame(t, "x", "AB", "ab", "ab")
	_, ok := findTyping(t, frame, ed, ft, 1, `"ab"`, retKey)
	require.True(t, ok)

	screens, _ := findTyping(t, frame, ed, ft, 1, tabKey, retKey)

	assert.Equal(t, `Get    :"ab"`, screens[1].rows[ft.height-1])
	assert.Equal(t, [2]int{4, 1}, screens[1].at)
}

func TestARecalledReplyIsLookedForFromTheStart(t *testing.T) {
	frame, ed, ft := findFrame(t, "abc", "abc", "abc")
	_, ok := findTyping(t, frame, ed, ft, 1, "abc", retKey)
	require.True(t, ok)
	moveDot(frame, 1, 1)

	screens, _ := findTyping(t, frame, ed, ft, 1, "ab", tabKey, tabKey, terminal.UpKey, delKey, retKey)

	assert.Equal(t, [][2]int{{}, {1, 1}, {1, 1}, {2, 1}, {3, 1}, {1, 1}, {1, 1}}, places(screens))
	assert.Equal(t, "Get    :ab", screens[6].rows[ft.height-1])
}

func TestAKeyBoundToGGoesToTheNext(t *testing.T) {
	frame, ed, ft := findFrame(t, "ab", "ab")
	const boundKey = 1
	bindKey(t, boundKey, CmdGet)

	screens, _ := findTyping(t, frame, ed, ft, 1, "ab", boundKey, retKey)

	assert.Equal(t, [][2]int{{}, {1, 1}, {1, 1}, {2, 1}}, places(screens))
}

func TestKeysTypedAheadFindTheSame(t *testing.T) {
	frame, ed, ft := findFrame(t, "ab", "ab x", "ab")
	ft.TypeString("ab\t")
	ft.Type(tabKey, delKey, retKey)

	_, ok := findAtPrompt(frame, ed)

	require.True(t, ok)
	assert.Empty(t, ft.keys, "RETURN ends it, and nothing is asked")
	assert.Equal(t, [4]int{2, 3, 2, 1}, dotAndEquals(frame))
}

func TestTheOtherMatchesAreMarkedAsTyped(t *testing.T) {
	frame, ed, ft := findFrame(t, "ab ab", "ab")

	screens, _ := findTyping(t, frame, ed, ft, 1, "ab", retKey)
	assert.Greater(t, screens[2].marked, screens[0].marked)
	assert.Empty(t, markedText(ft, frame))

	frame.Options.Set(text.OptSearchMatches)
	moveDot(frame, 1, 1)
	_, _ = findTyping(t, frame, ed, ft, 1, "ab", retKey)
	assert.Len(t, markedText(ft, frame), 6, "option G keeps them")
}

func TestAReplyThatIsNoTargetYetIsLeftToG(t *testing.T) {
	frame, ed, ft := findFrame(t, "x", "ab", "ab")
	frame.GetTpar = text.TPar{Str: text.NewStrFrom("ab"), Len: 2}

	screens, ok := findTyping(t, frame, ed, ft, 1, retKey, "NY")

	require.True(t, ok)
	assert.True(t, slices.ContainsFunc(screens, func(s seen) bool { return s.rows[ft.height-1] == thisOne }))
	assert.Equal(t, 3, frame.Dot.Line.Number(), "N went on to the next")
}

func TestASearchGivesWayToAKey(t *testing.T) {
	frame, _, _ := longFrame(t)
	f := &finder{ss: &Screen, frame: frame, count: 1, origin: *frame.Dot, places: []findPlace{{state: findNothing}}}
	place := f.follow("line 90")
	lines := 0

	f.look(place, func() bool { lines++; return lines > 10 })
	assert.Equal(t, findPending, place.state)

	f.look(place, func() bool { return false })
	assert.Equal(t, findHit, place.state)
	assert.Equal(t, 90, place.hit.line.Number())
}

func TestWithoutTheOptionGPromptsAsBefore(t *testing.T) {
	frame, ed, ft := findFrame(t, "ab", "ab")
	frame.Options.Clear(text.OptFindAsTyped)

	screens, ok := findTyping(t, frame, ed, ft, 1, "ab", retKey, "Y")

	require.True(t, ok)
	assert.Equal(t, thisOne, screens[3].rows[ft.height-1])
	assert.Equal(t, [2]int{}, screens[2].at)
}

func TestAPatternWithASpanIsLeftToG(t *testing.T) {
	frame, ed, ft := findFrame(t, "x", "ab", "'ab'")
	pattern := frame.LineFromNumber(3)
	require.NoError(t, spans.create(ed.compiler, "LETTERS",
		text.MarkCreate(pattern, 1, nil), text.MarkCreate(pattern, 5, nil)))

	screens, ok := findTyping(t, frame, ed, ft, 1, "`$letters$`", retKey, "Y")

	require.True(t, ok)
	assert.Equal(t, thisOne, screens[len(screens)-1].rows[ft.height-1])
	assert.Equal(t, 2, frame.Dot.Line.Number())
}

func TestResizingTheScreenWhileFinding(t *testing.T) {
	for _, tc := range []struct {
		name  string
		found bool
		dot   int
	}{{"Found", true, 50}, {"Interrupted", false, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := longFrame(t)
			waits := 0
			ft.idle = func() {
				waits++
				switch {
				case waits == 1:
					ft.TypeString("line 5")
				case waits == 2:
					ft.resize(ft.width, ft.height-3)
					ft.Type('0')
				case waits == 3 && tc.found:
					ft.Type(retKey)
				}
			}

			_, ok := findAtPrompt(frame, ed)
			Screen.Fixup(frame)

			assert.Equal(t, tc.found, ok)
			assert.Equal(t, tc.dot, frame.Dot.Line.Number())
			assert.NotZero(t, frame.Dot.Line.ScrRowNr(), "Dot is on the screen")
			rows := ft.Rows()
			Screen.redraw()
			assert.Equal(t, ft.Rows(), rows, "nothing is left behind")
		})
	}
}

func TestWhenGFindsAsTyped(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(s *execState)
		want   bool
	}{
		{"AtAPrompt", func(*execState) {}, true},
		{"InBatchMode", func(*execState) { terminal.LudwigMode = terminal.LudwigBatch }, false},
		{"WithoutTheOption", func(s *execState) { s.currentFrame.Options.Clear(text.OptFindAsTyped) }, false},
		{"InTheSmallestWindow", func(s *execState) { s.currentFrame.ScrHeight = 3 }, true},
		{"InAWindowTooSmall", func(s *execState) { s.currentFrame.ScrHeight = 2 }, false},
		{"FromASpan", func(s *execState) { s.fromSpan = true }, false},
		{"NoTimes", func(s *execState) { s.count = 0 }, false},
		{"Backwards", func(s *execState) { s.count = -1 }, true},
		{"WithNoParameter", func(s *execState) { s.tparam = nil }, false},
		{"WithATarget", func(s *execState) { s.tparam = literalTpar("ab") }, false},
		{"WithLinesInTheParameter", func(s *execState) {
			s.tparam.Con = literalTpar("ab")
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, _ := findFrame(t, "ab")
			s := &execState{ed: ed, currentFrame: frame, count: 1, tparam: promptTpar()}
			tc.change(s)
			assert.Equal(t, tc.want, findsAsTyped(s))
		})
	}
}

// TestTabWithNoReply starts from the third of five lines, with Dot at its end.
func TestTabWithNoReply(t *testing.T) {
	last := func(delimiter rune, target string) text.TPar {
		tpar := *literalTpar(target)
		tpar.Dlm = delimiter
		return tpar
	}
	for _, tc := range []struct {
		name   string
		last   text.TPar
		count  int
		keys   []any
		want   [][2]int
		prompt string
		beeps  int
	}{
		{"UsesTheCount", last(0, "ab"), 2, []any{tabKey, retKey}, [][2]int{{}, {5, 1}}, "ab", 0},
		{"UsesTheCountBackwards", last(0, "ab"), -2, []any{tabKey, retKey}, [][2]int{{}, {2, 1}}, "ab", 0},
		{"BackTabGoesTheOtherWayOnce", last(0, "ab"), 2, []any{terminal.BackTabKey, retKey}, [][2]int{{}, {3, 1}}, "ab", 0},
		{"BackTabGoesTheOtherWayFromBackwards", last(0, "ab"), -2, []any{terminal.BackTabKey, retKey}, [][2]int{{}, {4, 1}}, "ab", 0},
		{"TypingGoesOnFromTheMatch", last(0, "ab"), 1, []any{tabKey, "5", retKey}, [][2]int{{}, {4, 1}, {5, 1}}, "ab5", 0},
		{"NoMatch", last(0, "zz"), 1, []any{tabKey, retKey}, [][2]int{{}, {}}, "zz  [No match]", 0},
		{"TypingAfterNoMatch", last(0, "a"), 9, []any{tabKey, "b", retKey}, [][2]int{{}, {}, {}}, "ab  [No match]", 0},
		{"ATargetThatIsNotLookedFor", last('$', "ab"), 1, []any{tabKey, retKey, "N"}, [][2]int{{}, {}}, "", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := findFrame(t, "ab1", "ab2", "ab3", "ab4", "ab5")
			moveDot(frame, 3, 4)
			frame.GetTpar = tc.last

			screens, _ := findTyping(t, frame, ed, ft, tc.count, tc.keys...)

			shown := screens[:len(tc.want)]
			assert.Equal(t, tc.want, places(shown))
			assert.Equal(t, "Get    :"+tc.prompt, shown[len(shown)-1].rows[ft.height-1])
			assert.Equal(t, tc.beeps, ft.beeps)
		})
	}
}

func TestStepsFromARecalledReplyAreKept(t *testing.T) {
	frame, ed, ft := findFrame(t, "abc", "abd", "abc", "abd")
	_, ok := findTyping(t, frame, ed, ft, 1, "ab", retKey)
	require.True(t, ok)
	moveDot(frame, 1, 1)

	screens, _ := findTyping(t, frame, ed, ft, 1, terminal.UpKey, tabKey, tabKey, "d", retKey)

	assert.Equal(t, [][2]int{{}, {1, 1}, {2, 1}, {3, 1}, {4, 1}}, places(screens))
}

func TestStepsAreKeptWhenThereIsNoReplyToRecall(t *testing.T) {
	frame, ed, ft := findFrame(t, "abc", "abd", "abc")

	screens, _ := findTyping(t, frame, ed, ft, 1, "ab", tabKey, terminal.UpKey, "c", retKey)

	assert.Equal(t, [][2]int{{}, {1, 1}, {1, 1}, {2, 1}, {2, 1}, {3, 1}}, places(screens))
}

func TestAKeyBoundToGThatPrintsIsTyped(t *testing.T) {
	frame, ed, ft := findFrame(t, "ab", "ab")
	bindKey(t, 'b', CmdGet)

	screens, _ := findTyping(t, frame, ed, ft, 1, "ab", retKey)

	assert.Equal(t, "Get    :ab", screens[2].rows[ft.height-1])
}

func TestFindingAPatternKeepsItForG(t *testing.T) {
	frame, ed, ft := findFrame(t, "ab", "cd")
	_, ok := findTyping(t, frame, ed, ft, 1, "`'cd'`", retKey)
	require.True(t, ok)
	table := frame.GetPatternPtr
	require.NotNil(t, table)

	_, ok = findTyping(t, frame, ed, ft, -1, "ab", retKey)
	require.True(t, ok)
	assert.Same(t, table, frame.GetPatternPtr, "a plain target leaves it")
}

func TestFindingStartsWithTheWindowRight(t *testing.T) {
	frame, ed, ft := longFrame(t)
	frame.Options.Set(text.OptSearchMatches)
	_, ok := findTyping(t, frame, ed, ft, 1, "line", retKey)
	require.True(t, ok)
	Screen.Fixup(frame)
	require.NotEmpty(t, ft.marked)
	frame.Dot = text.MarkCreate(frame.LineFromNumber(50), 1, frame.Dot)

	screens, _ := findTyping(t, frame, ed, ft, 1, retKey)

	assert.Contains(t, screens[0].rows, "line 50.")
	assert.Equal(t, len("Get    :"), screens[0].marked, "the prompt is marked, and not the last matches")
}

// TestKeysTypedAheadOfAMatchThatWasShown ends the reply before what it finds
// is shown, so the window is still at the last match.
func TestKeysTypedAheadOfAMatchThatWasShown(t *testing.T) {
	for _, tc := range []struct {
		name  string
		ahead []int
	}{
		{"NoMatch", []int{'x', retKey}},
		{"NoReply", []int{delKey, delKey, delKey, delKey, delKey, delKey, delKey, retKey}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := longFrame(t)
			before := ft.Rows()
			waits := 0
			ft.idle = func() {
				waits++
				if waits == 1 {
					ft.TypeString("line 90")
				} else if waits == 2 {
					require.Contains(t, ft.Rows(), "line 90.")
					ft.Type(tc.ahead...)
				}
			}

			_, ok := findAtPrompt(frame, ed)

			assert.False(t, ok)
			assert.Equal(t, 1, frame.Dot.Line.Number())
			assert.Equal(t, before[:ft.height-1], ft.Rows()[:ft.height-1])
		})
	}
}

func TestTheWindowGoesBackAcrossToo(t *testing.T) {
	frame, ed, ft := findFrame(t, "start", strings.Repeat("-", 300)+"far")
	before := ft.Rows()

	screens, ok := findTyping(t, frame, ed, ft, 1, "far", "x", retKey)

	assert.False(t, ok)
	assert.NotEqual(t, before[0], screens[3].rows[0], "the window had moved")
	assert.Equal(t, before[:ft.height-1], screens[4].rows[:ft.height-1])
	assert.Equal(t, before, ft.Rows())
}

func TestLookingAsksForKeysOnlyNowAndThen(t *testing.T) {
	const lines = 1000
	for _, typed := range []bool{false, true} {
		t.Run(fmt.Sprintf("Typed=%t", typed), func(t *testing.T) {
			texts := make([]string, lines)
			texts[lines-1] = "abc"
			frame, ed, ft := findFrame(t, texts...)
			polls, waits := 0, 0
			ft.idle = func() {
				waits++
				switch {
				case waits == 1:
					ft.Type('a')
					ft.polled = func() {
						polls++
						if typed && polls == 4 {
							ft.TypeString("bc\r")
						}
					}
				case !typed && waits == 2:
					assert.Equal(t, lines, Screen.searchCurrent.line.Number())
					ft.Type(retKey)
				}
			}

			_, ok := findAtPrompt(frame, ed)

			assert.True(t, ok)
			assert.Equal(t, lines, frame.Dot.Line.Number())
			if typed {
				assert.Equal(t, 1, waits, "the key stops the search, and nothing is waited for")
				assert.Less(t, polls, 10)
			} else {
				assert.Greater(t, polls, 5)
				assert.Less(t, polls, 50)
			}
		})
	}
}
