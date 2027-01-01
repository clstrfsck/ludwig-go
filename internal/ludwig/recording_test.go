// Tests that what is typed is recorded as commands that do the same.

package ludwig

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

const (
	ctrlD    = "\x04"
	ctrlG    = "\x07"
	ctrlK    = "\x0b"
	ctrlP    = "\x10"
	ctrlY    = "\x19"
	downKey  = "\n"
	upKey    = "\x15"
	rightKey = "\x12"
	rubKey   = "\x7f"
	tab      = "\t"
	enter    = "\r"
	boundKey = 0x18   // does nothing until a test binds it
	leftKey  = "\x17" // bound by recordedFrame, as no character is by default
)

type frameSetUp func(*testing.T, *Frame, *Editor, *fakeTerminal)

// recordable is a sequence of keys to record, and the script that it should give.
type recordable struct {
	name  string
	setUp frameSetUp
	at    markPlace
	keys  []any
	want  []string
	text  string // with | between lines
}

// recordedFrame returns the frame that sequences are typed in, and scripts run in.
func recordedFrame(t *testing.T, before string, tc recordable) (*Frame, *Editor, *fakeTerminal) {
	t.Helper()
	frame, ed, ft := commandFrame(t, strings.Split(before, "|")...)
	old := recorder
	t.Cleanup(func() { recorder = old })
	recorder = nil
	previousMode = modeInsert
	UserKeyInitialize()
	frame.MarginLeft, frame.MarginRight = 1, 40
	Defaults.SetRegularTabStops(text.DefaultTabWidth)
	frame.TabStops = Defaults.TabStops
	bindProcedure(t, frame, ed, int(leftKey[0]), "ZL")
	if tc.setUp != nil {
		tc.setUp(t, frame, ed, ft)
	}
	frame.ClearHistory()
	at := tc.at
	if at == (markPlace{}) {
		at = markPlace{1, 1}
	}
	putDot(frame, at)
	return frame, ed, ft
}

type recordedResult struct {
	text string
	dot  markPlace
}

func resultOf(frame *Frame) recordedResult {
	return recordedResult{strings.Join(frameText(frame), "|"), placeOf(frame.Dot)}
}

// useOtherMode changes the keyboard mode, and the one that leaving command mode goes back
// to, for a script to do the same in either.
func useOtherMode() {
	if previousMode == modeInsert {
		previousMode = modeOvertype
	} else {
		previousMode = modeInsert
	}
	if editMode == modeInsert {
		editMode = modeOvertype
	} else {
		editMode = modeInsert
	}
}

// checkRecordings types each sequence in a frame that holds before, checks the
// script, and that running it on the same text in another keyboard mode does the same.
func checkRecordings(t *testing.T, before string, tests []recordable) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var typed recordedResult
			var recorded string
			ok := t.Run("Typed", func(t *testing.T) {
				frame, ed, ft := recordedFrame(t, before, tc)
				recorder = &recording{}
				typeKeys(t, frame, ed, ft, append(tc.keys, ctrlA)...)
				typed, recorded = resultOf(frame), recorder.script().String()
				assert.Equal(t, tc.text, typed.text)
				assert.Equal(t, strings.Join(tc.want, "\n"), recorded)
			})
			if !ok || strings.Trim(recorded, "\n") == "" {
				return
			}
			t.Run("Run", func(t *testing.T) {
				frame, ed, ft := recordedFrame(t, before, tc)
				useOtherMode()
				Screen.Fixup(frame)
				text.BeginStep(frame.Frame)
				ran, ok := runCommands(t, frame, ed, append(strings.Split(recorded, "\n"), "")...)
				text.EndStep()
				require.True(t, ok || onlyComments(recorded), "message: %s", ft.Shown())
				assert.Same(t, frame, ran)
				assert.Equal(t, typed, resultOf(frame))
			})
		})
	}
}

func onlyComments(script string) bool {
	for line := range strings.Lines(script) {
		if !strings.HasPrefix(line, "!") {
			return false
		}
	}
	return true
}

func withOption(opt text.FrameOptionsElts) frameSetUp {
	return func(_ *testing.T, frame *Frame, _ *Editor, _ *fakeTerminal) { frame.Options.Set(opt) }
}

func both(setUps ...frameSetUp) frameSetUp {
	return func(t *testing.T, frame *Frame, ed *Editor, ft *fakeTerminal) {
		for _, setUp := range setUps {
			setUp(t, frame, ed, ft)
		}
	}
}

func wrapAt(margin int) frameSetUp {
	return func(_ *testing.T, frame *Frame, _ *Editor, _ *fakeTerminal) {
		frame.MarginRight = margin
		frame.Options.Set(text.OptAutoWrap)
	}
}

func withMode(mode keyboardMode) frameSetUp {
	return func(*testing.T, *Frame, *Editor, *fakeTerminal) { editMode, previousMode = mode, modeInsert }
}

func withProcedure(procedure ...string) frameSetUp { return withProcedureOn('~', procedure...) }

func withProcedureOn(key int, procedure ...string) frameSetUp {
	return func(t *testing.T, frame *Frame, ed *Editor, _ *fakeTerminal) {
		bindProcedure(t, frame, ed, key, procedure...)
	}
}

const recordedText = "a foo b|foo foo c|third line|last foo"

// TestTheTrialSequences has the ten sequences that the design was tried with.
func TestTheTrialSequences(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "TheExampleWithMoreTyping", keys: []any{`\gfoo`, enter, "y", `\3d`, "bar", enter, downKey, downKey, upKey, "more"},
			want: []string{"G/foo/", "3D", "I/bar/", "ZC", "2ZD", "ZU", "I/more/"},
			text: "a foobar|foo foo c|morethird line|last foo"},
		{name: "AMatchPassedOver", keys: []any{`\gfoo`, enter, "ny", "x"},
			want: []string{"2G/foo/", "I/x/"},
			text: "a foo b|foox foo c|third line|last foo"},
		{name: "ASearchGivenUp", keys: []any{`\gfoo`, enter, "nq", "x"},
			want: []string{"I/x/"},
			text: "xa foo b|foo foo c|third line|last foo"},
		{name: "AMistakeRubbedOut", keys: []any{"helo", rubKey, "lo"},
			want: []string{"I/hello/"},
			text: "helloa foo b|foo foo c|third line|last foo"},
		{name: "CountsOnCommandLines", keys: []any{`\2a`, `\3j`, `\2d`, `\-d`},
			want: []string{"2A", "3J", "2D", "-D"},
			text: "a foo b|foo foo c|th line|last foo"},
		{name: "Words", keys: []any{`\ya`, `\ya`, `\yd`, `\2ya`, "x"},
			want: []string{"2YA", "YD", "2YA", "I/x/"},
			text: "a foo |foo foo xc|third line|last foo"},
		{name: "AReplace", keys: []any{`\2rfoo`, enter, "bar", enter, "yy"},
			want: []string{"2R/foo/bar/"},
			text: "a bar b|bar foo c|third line|last foo"},
		{name: "ACursorKeyStuckAtTheTop", keys: []any{upKey, "x", upKey, downKey, upKey, upKey, "y"},
			want: []string{"I/x/", "ZD", "ZU", "I/y/"},
			text: "xya foo b|foo foo c|third line|last foo"},
		{name: "ACursorKeyStuckAtTheLeft", keys: []any{"x", leftKey, leftKey, leftKey, "y"},
			want: []string{"I/x/", "ZL", "I/y/"},
			text: "yxa foo b|foo foo c|third line|last foo"},
		{name: "TypingThatWraps", setUp: withOption(text.OptAutoWrap), at: markPlace{1, 8}, keys: []any{" some words that go past the margin and on to the lines after it, twice"},
			want: []string{"I/ some words that go past the/", "SL", "I/margin and on to the lines after it,/", "SL", "I/twice/"},
			text: "a foo b some words that go past the|margin and on to the lines after it,|twice|foo foo c|third line|last foo"},
	})
}

func TestRecordingTyping(t *testing.T) {
	overtype := withMode(modeOvertype)
	wrap, newLine, tabInserts := withOption(text.OptAutoWrap), withOption(text.OptNewLine), withOption(text.OptTabKeyInserts)
	checkRecordings(t, recordedText, []recordable{
		{name: "InTwoRuns", keys: []any{"ab", ctrlA, "cd"},
			want: []string{"I/abcd/"},
			text: "abcda foo b|foo foo c|third line|last foo"},
		{name: "Live", setUp: withOption(text.OptBracketMatch), keys: []any{"a(b)"},
			want: []string{"I/a(b)/"},
			text: "a(b)a foo b|foo foo c|third line|last foo"},
		{name: "OnTheNullLine", at: markPlace{5, 1}, keys: []any{"ab"},
			want: []string{"I/ab/"},
			text: "a foo b|foo foo c|third line|last foo|ab"},
		{name: "PastTheEndOfALine", at: markPlace{1, 12}, keys: []any{"ab"},
			want: []string{"I/ab/"},
			text: "a foo b    ab|foo foo c|third line|last foo"},
		{name: "WithTheUsualDelimiter", keys: []any{"a/b|c"},
			want: []string{"I~a/b|c~"},
			text: "a/b|ca foo b|foo foo c|third line|last foo"},
		{name: "WithEveryDelimiter", keys: []any{"/|~#^_:;=+%*,.-", "\\\\", "[](){}<>@! and more"},
			want: []string{"I§/|~#^_:;=+%*,.-\\[](){}<>@! and more§"},
			text: "/|~#^_:;=+%*,.-\\[](){}<>@! and morea foo b|foo foo c|third line|last foo"},
		{name: "InQuotes", keys: []any{`"ab"`},
			want: []string{"I/'\"ab\"'/"},
			text: "\"ab\"a foo b|foo foo c|third line|last foo"},
		{name: "LikeASpan", keys: []any{`$x$`},
			want: []string{"I/'$x$'/"},
			text: "$x$a foo b|foo foo c|third line|last foo"},
		{name: "LikeAPrompt", keys: []any{`&x/&`},
			want: []string{"I|'&x/&'|"},
			text: "&x/&a foo b|foo foo c|third line|last foo"},
		{name: "TheIntroducer", keys: []any{"a", `\\`, "b"},
			want: []string{"I/a\\b/"},
			text: "a\\ba foo b|foo foo c|third line|last foo"},
		{name: "TheIntroducerByAKey", keys: []any{"a", ctrlP, "b"},
			want: []string{"I/a\\b/"},
			text: "a\\ba foo b|foo foo c|third line|last foo"},
		{name: "Interrupted", keys: []any{"ab", ctrlA, "cd", ctrlC, "e"},
			want: []string{"I/abe/"},
			text: "abea foo b|foo foo c|third line|last foo"},
		{name: "RubbedOutAltogether", keys: []any{"ab", rubKey, rubKey},
			text: "a foo b|foo foo c|third line|last foo"},
		{name: "RubbedOutTooFar", at: markPlace{1, 5}, keys: []any{"ab", rubKey, rubKey, rubKey, "c"},
			want: []string{"-D", "I/c/"},
			text: "a fco b|foo foo c|third line|last foo"},
		{name: "RubbedOutPastTheEnd", at: markPlace{5, 5}, keys: []any{"y", rubKey, rubKey},
			want: []string{"I/y/", "-2D"},
			text: "a foo b|foo foo c|third line|last foo|   "},
		{name: "RubbedOutByAKeyThatFails", keys: []any{"a", rubKey, rubKey, "b"},
			want: []string{"I/b/"},
			text: "ba foo b|foo foo c|third line|last foo"},
		{name: "RubbedOutAcrossRuns", keys: []any{"ab", ctrlA, "cd", rubKey, rubKey, rubKey, "x"},
			want: []string{"I/ax/"},
			text: "axa foo b|foo foo c|third line|last foo"},
		{name: "ThenDeletedBeforeEquals", at: markPlace{1, 3}, keys: []any{"abc", ctrlA, "de", `\=d`, "x"},
			want: []string{"I/abc/", "I/de/", "=D", "I/x/"},
			text: "a abcxfoo b|foo foo c|third line|last foo"},
		{name: "UpToTheMargin", at: markPlace{1, 38}, keys: []any{"abcdef", ctrlA, "g", leftKey, "h"},
			want: []string{"I/abc/", "2ZL", "I/h/"},
			text: "a foo b                              ahbc|foo foo c|third line|last foo"},

		{name: "Overtyped", setUp: overtype, keys: []any{"xyz"},
			want: []string{"O/xyz/"},
			text: "xyzoo b|foo foo c|third line|last foo"},
		{name: "OvertypedAMistake", setUp: overtype, keys: []any{"xyz", rubKey, rubKey, "abc"},
			want: []string{"O/xabc/"},
			text: "xabco b|foo foo c|third line|last foo"},
		{name: "OvertypedAMistakeInPart", setUp: overtype, keys: []any{"xyz", rubKey, rubKey, "a"},
			want: []string{"EP/K=O/", "O/xyz/", "2ZZ", "O/a/"},
			text: "xa oo b|foo foo c|third line|last foo"},
		{name: "OvertypedPastTheEnd", setUp: overtype, at: markPlace{1, 7}, keys: []any{"xyz", rubKey, "a"},
			want: []string{"O/xya/"},
			text: "a foo xya|foo foo c|third line|last foo"},
		{name: "OvertypedRubbedOutTooFar", setUp: overtype, at: markPlace{1, 3}, keys: []any{"x", rubKey, rubKey, rubKey, rubKey, "a"},
			want: []string{"EP/K=O/", "O/x/", "3ZZ", "O/a/"},
			text: "a  oo b|foo foo c|third line|last foo"},
		{name: "OvertypedWraps", setUp: both(overtype, wrap), at: markPlace{1, 30}, keys: []any{"some long words"},
			want: []string{"O/some long w/", "-J", "-D", "SL", "J", "O/ords/"},
			text: "a foo b                      some long|words|foo foo c|third line|last foo"},

		{name: "WrapsAtASpace", setUp: wrap, at: markPlace{1, 35}, keys: []any{"abcdef", " ", "x"},
			want: []string{"I/abcdef/", "SL", "I/x/"},
			text: "a foo b                           abcdef|x|foo foo c|third line|last foo"},
		{name: "WrapsAfterASpace", setUp: wrap, at: markPlace{1, 35}, keys: []any{"abcde ", "x"},
			want: []string{"I/abcde/", "SL", "I/x/"},
			text: "a foo b                           abcde|x|foo foo c|third line|last foo"},
		{name: "WrapsAWordBegunBefore", setUp: wrapAt(12), at: markPlace{4, 9}, keys: []any{"d and more"},
			want: []string{"I/d/", "SL", "I/and more/"},
			text: "a foo b|foo foo c|third line|last food|and more"},
		{name: "WrapsAWordWithTextAfterIt", setUp: wrapAt(8), at: markPlace{2, 5}, keys: []any{"abcdef"},
			want: []string{"I/abcd/", "-4J", "-D", "SL", "4J", "I/ef/"},
			text: "a foo b|foo|abcdeffoo c|third line|last foo"},
		{name: "WrapsAWordAsLongAsTheLine", setUp: wrapAt(6), at: markPlace{5, 1}, keys: []any{"abcdefghijklmno"},
			want: []string{"I/abcdef/", "SL", "I/ghijkl/", "SL", "I/mno/"},
			text: "a foo b|foo foo c|third line|last foo|abcdef|ghijkl|mno"},

		{name: "ReturnMoves", keys: []any{"ab", enter, enter, "c"},
			want: []string{"I/ab/", "2ZC", "I/c/"},
			text: "aba foo b|foo foo c|cthird line|last foo"},
		{name: "ReturnPastTheEnd", at: markPlace{4, 1}, keys: []any{enter, enter, "c", enter, "d"},
			want: []string{"2ZC", "I/c/", "ZC", "I/d/"},
			text: "a foo b|foo foo c|third line|last foo||c|d"},
		{name: "ReturnSplits", setUp: newLine, at: markPlace{1, 3}, keys: []any{"ab", enter, enter, "c"},
			want: []string{"I/ab/", "SL", "SL", "I/c/"},
			text: "a ab||cfoo b|foo foo c|third line|last foo"},
		{name: "ReturnSplitsAtTheEnd", setUp: newLine, at: markPlace{4, 9}, keys: []any{enter, "c", enter, enter, "d", downKey, enter, "e", enter, "f"},
			want: []string{"SL", "I/c/", "SL", "SL", "I/d/", "UM/+1,+0/", "ZC", "I/e/", "SL", "I/f/"},
			text: "a foo b|foo foo c|third line|last foo|c||d||e|f"},
		{name: "RuboutJoinsLines", setUp: newLine, at: markPlace{2, 2}, keys: []any{rubKey, rubKey, "x", rubKey},
			want: []string{"-D", "9M", "-A", ">J", "@9D", "-9M"},
			text: "a foo boo foo c|third line|last foo"},
		{name: "ReturnIndents", setUp: both(newLine, withOption(text.OptAutoIndent)), at: markPlace{1, 1}, keys: []any{"   ab", enter, "c"},
			want: []string{"I/   ab/", "SL", "I/c/"},
			text: "   ab|   ca foo b|foo foo c|third line|last foo"},

		{name: "TabMoves", keys: []any{tab, tab, "x"},
			want: []string{"2ZT", "I/x/"},
			text: "a foo b         x|foo foo c|third line|last foo"},
		{name: "TabInserts", setUp: tabInserts, at: markPlace{1, 3}, keys: []any{"x", tab, "y"},
			want: []string{"I/x     y/"},
			text: "a x     yfoo b|foo foo c|third line|last foo"},
		{name: "TabInsertsPastTheEnd", setUp: tabInserts, at: markPlace{1, 12}, keys: []any{tab, "y"},
			want: []string{"I/     y/"},
			text: "a foo b         y|foo foo c|third line|last foo"},
		{name: "TabInsertsTabs", setUp: both(tabInserts, withTabs), keys: []any{tab, tab, "x"},
			want: []string{"2UI", "I/x/"},
			text: "                xa foo b|foo foo c|third line|last foo"},
	})
}

func withTabs(_ *testing.T, frame *Frame, _ *Editor, _ *fakeTerminal) { frame.Indent = text.IndentTabs }

func TestRecordingKeysAndCommandLines(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "KeysAndCommandLinesTogether", keys: []any{ctrlD, `\d`, `\+2d`, `\0d`},
			want: []string{"4D"},
			text: "o b|foo foo c|third line|last foo"},
		{name: "OppositeWaysApart", at: markPlace{1, 4}, keys: []any{`\-d`, `\d`, `\>d`},
			want: []string{"-D", "D", ">D"},
			text: "a |foo foo c|third line|last foo"},
		{name: "WordDeletesApart", at: markPlace{1, 8}, keys: []any{`\yd`, `\yd`, "x"},
			want: []string{"YD", "YD", "I/x/"},
			text: "a foo |xfoo c|third line|last foo"},
		{name: "OtherCommandsBetween", keys: []any{ctrlK, `\a`, ctrlK, `\l`, `\l`},
			want: []string{"K", "A", "K", "2L"},
			text: "foo foo c|||last foo"},
		{name: "OntoTheNullLine", keys: []any{downKey, downKey, downKey, downKey, downKey, "end"},
			want: []string{"3ZD", "UM/+1,+0/", "I/end/"},
			text: "a foo b|foo foo c|third line|last foo|end"},
		{name: "FurtherThanTheEnd", keys: []any{`\9zd`, `\9zu`, "x"},
			want: []string{"I/x/"},
			text: "xa foo b|foo foo c|third line|last foo"},
		{name: "EqualsAfterRepeats", keys: []any{downKey, downKey, `\=d`},
			want: []string{"ZD", "ZD", "=D"},
			text: "a foo b|third line|last foo"},
		{name: "ACommandThatFails", keys: []any{`\9a`, `\a`, "x"},
			want: []string{"A", "I/x/"},
			text: "a foo b|xfoo foo c|third line|last foo"},
		{name: "ACommandThatDoesNotCompile", keys: []any{`\$`, "x"},
			want: []string{"I/x/"},
			text: "xa foo b|foo foo c|third line|last foo"},
		{name: "CaseChangedByKeysAfter", keys: []any{`\*u`, "uul", `\2*l`},
			want: []string{"3*U", "3*L"},
			text: "A Foo b|foo foo c|third line|last foo"},
		{name: "CaseChangedBackwards", at: markPlace{1, 7}, keys: []any{`\-2*u`, "ue"},
			want: []string{"-3*U", "-*E"},
			text: "a FOO b|foo foo c|third line|last foo"},
		{name: "Ditto", at: markPlace{2, 1}, keys: []any{`\"`, `""'`},
			want: []string{"EP/K=I/", "3\"", "'"},
			text: "a foo b|a frfoo foo c|third line|last foo"},
		{name: "InsertedSpaces", at: markPlace{1, 3}, keys: []any{`\2c`, `\-c`, "x"},
			want: []string{"2C", "-C", "I/x/"},
			text: "a  x  foo b|foo foo c|third line|last foo"},
		{name: "Marks", keys: []any{`\m`, `\2a`, `\@1d`},
			want: []string{"M", "2A", "@1D"},
			text: "third line|last foo"},
		{name: "ASpan", keys: []any{`\m`, `\2a`, `\sdab`, enter, `\scab`, enter},
			want: []string{"M", "2A", "SD/ab/", "SC/ab/"},
			text: "a foo b|foo foo c|a foo b|foo foo c|third line|last foo"},
		{name: "SwappedLines", keys: []any{`\sw`, `\sw`},
			want: []string{"2SW"},
			text: "foo foo c|third line|a foo b|last foo"},
		{name: "SeveralCommands", keys: []any{`\2(a d)`, `\(i/x y/)`, `\(i/x y/)`},
			want: []string{"2(a d)", "2(i/x y/)"},
			text: "a foo b|oo foo c|x yx yhird line|last foo"},
		{name: "SeveralCommandsWithAKey", keys: []any{`\(`, downKey, "3", ctrlD, ")"},
			want: []string{"(ZD3D)"},
			text: "a foo b| foo c|third line|last foo"},
		{name: "UntilTheyFail", keys: []any{`\>(g/foo/ -d)`, "x"},
			want: []string{">(g/foo/ -d)[]", "I/x/"},
			text: "a fo b|fo fo c|third line|last fox"},
		{name: "ProcedureThatFailsPartWay", keys: []any{`\(2a 9a d)`, "x"},
			want: []string{"(2a 9a d)[]", "I/x/"},
			text: "a foo b|foo foo c|xthird line|last foo"},
		{name: "AComandLineProcedure", keys: []any{`\^a d`, enter, "x"},
			want: []string{"^/a d/", "I/x/"},
			text: "a foo b|xoo foo c|third line|last foo"},
		{name: "TheLastCommandAgain", keys: []any{`\^a d`, enter, ctrlG, "x"},
			want: []string{"^/a d/", "EX/COMMAND/", "I/x/"},
			text: "a foo b|oo foo c|xhird line|last foo"},
		{name: "FourParameters", keys: []any{`\um+1,3`, enter, `\nr`, enter, `\eqsird`, enter},
			want: []string{"UM/+1,3/", "N/r/"},
			text: "a foo b|foo foo c|third line|last foo"},
		{name: "AReplyLikeAParameter", keys: []any{`\g"foo"`, enter, "y", "x"},
			want: []string{"G/\"foo\"/", "I/x/"},
			text: "a foox b|foo foo c|third line|last foo"},
		{name: "AReplyWithTheUsualDelimiter", keys: []any{`\(i-x/y-)`, `\gx/y`, enter, `n`, `\-gx/y`, enter, "y"},
			want: []string{"(i-x/y-)", "I/n/", "-G|x/y|"},
			text: "x/yna foo b|foo foo c|third line|last foo"},
		{name: "TheLastTargetAgain", keys: []any{`\gfoo`, enter, "y", `\g`, enter, "y", "x"},
			want: []string{"G/foo/", "G/foo/", "I/x/"},
			text: "a foo b|foox foo c|third line|last foo"},
		{name: "BackwardsPastAMatch", at: markPlace{4, 9}, keys: []any{`\-gfoo`, enter, "nny", "x"},
			want: []string{"-3G/foo/", "I/x/"},
			text: "a foo b|xfoo foo c|third line|last foo"},
		{name: "NoFurtherMatch", keys: []any{`\glast`, enter, "n", "x"},
			want: []string{"I/x/"},
			text: "xa foo b|foo foo c|third line|last foo"},
		{name: "ReplacePassingSomeOver", keys: []any{`\>rfoo`, enter, "bar", enter, "nyna", "x"},
			want: []string{"G/foo/", "R/foo/bar/", "G/foo/", ">R/foo/bar/", "I/x/"},
			text: "a foo b|bar foo c|third line|last barx"},
		{name: "ReplaceGivenUp", keys: []any{`\>rfoo`, enter, "bar", enter, "yq", "x"},
			want: []string{"R/foo/bar/", "I/x/"},
			text: "a barx b|foo foo c|third line|last foo"},
		{name: "ReplaceInterrupted", keys: []any{`\>rfoo`, enter, "bar", enter, "y", ctrlC, "x"},
			want: []string{"R/foo/bar/", "I/x/"},
			text: "a barx b|foo foo c|third line|last foo"},
		{name: "ReplaceMoreThanThereAre", keys: []any{`\9rfoo`, enter, "bar", enter, "ya", "x"},
			want: []string{"R/foo/bar/", "8R/foo/bar/[]", "I/x/"},
			text: "a bar b|bar bar c|third line|last barx"},
		{name: "ReplaceBackwards", at: markPlace{4, 9}, keys: []any{`\-2rfoo`, enter, "ba", enter, "yny", "x"},
			want: []string{"-R/foo/ba/", "-G/foo/", "-R/foo/ba/", "I/x/"},
			text: "a foo b|xba foo c|third line|last ba"},
		{name: "Paged", keys: []any{"\x06", "\x06", "\x02", "x"},
			want: []string{"2WF", "WB", "I/x/"},
			text: "xa foo b|foo foo c|third line|last foo"},
		{name: "Options", keys: []any{`\ep`, enter, "o=w", enter, "m=zip", enter, strings.Repeat(rubKey, 5), "m=(1,9)", enter, enter, "x"},
			want: []string{"EP/o=w/", "EP/m=(1,9)/", "I/x/"},
			text: "xa foo b|foo foo c|third line|last foo"},
		{name: "Interrupted", keys: []any{downKey, ctrlC, `\a`, `\g`, ctrlC, "x"},
			want: []string{"A", "I/x/"},
			text: "a foo b|xfoo foo c|third line|last foo"},
		{name: "HelpAndExits", keys: []any{`\xs`, "x"},
			want: []string{"I/x/"},
			text: "xa foo b|foo foo c|third line|last foo"},
		{name: "InsertMode", keys: []any{`\o`, "x", `\i`, "y"},
			want: []string{"EP/K=O/", "O/x/", "EP/K=I/", "I/y/"},
			text: "xy foo b|foo foo c|third line|last foo"},
		{name: "RuboutInAModeSetOnTheWay", at: markPlace{1, 5}, keys: []any{`\o`, rubKey, rubKey, `\i`, enter, "y"},
			want: []string{"EP/K=O/", "2ZZ", "EP/K=I/", "ZC", "I/y/"},
			text: "a   o b|yfoo foo c|third line|last foo"},
		{name: "CommandMode", keys: []any{`\-\`, "a3d", ctrlD, `\`, "x"},
			want: []string{"-\\", "A", "4D", "\\", "I/x/"},
			text: "a foo b|xfoo c|third line|last foo"},
	})
}

// TestRecordingWhatDependsOnTheKeyboardMode checks that a script sets the mode only if it has to.
func TestRecordingWhatDependsOnTheKeyboardMode(t *testing.T) {
	overtype, command, newLine := withMode(modeOvertype), withMode(modeCommand), withOption(text.OptNewLine)
	checkRecordings(t, recordedText, []recordable{
		{name: "RuboutInAProcedure", setUp: withProcedure("2A 3J ZZ"), keys: []any{`\~`, "x"},
			want: []string{"EP/K=I/", "(2A 3J ZZ)", "I/x/"},
			text: "a foo b|foo foo c|thxrd line|last foo"},
		{name: "RuboutInACommandLine", at: markPlace{1, 5}, setUp: overtype, keys: []any{`\(zz a)`},
			want: []string{"EP/K=O/", "(zz a)"},
			text: "a f o b|foo foo c|third line|last foo"},
		{name: "RuboutInAnExecutedString", at: markPlace{1, 5}, setUp: overtype, keys: []any{`\^zz a`, enter},
			want: []string{"EP/K=O/", "^/zz a/"},
			text: "a f o b|foo foo c|third line|last foo"},
		{name: "RuboutThatWasTypedOver", setUp: overtype, keys: []any{"xy", rubKey, "z"},
			want: []string{"O/xz/"},
			text: "xzfoo b|foo foo c|third line|last foo"},
		{name: "RuboutThatWasUndone", at: markPlace{1, 5}, setUp: overtype, keys: []any{rubKey, ctrlUnderscore, "z"},
			want: []string{"O/z/"},
			text: "a foz b|foo foo c|third line|last foo"},
		{name: "ReturnWithoutNewLines", setUp: overtype, keys: []any{enter, "z"},
			want: []string{"ZC", "O/z/"},
			text: "a foo b|zoo foo c|third line|last foo"},
		{name: "ReturnWithNewLines", setUp: both(overtype, newLine), at: markPlace{1, 3}, keys: []any{enter, "z"},
			want: []string{"EP/K=O/", "ZC", "O/z/"},
			text: "a foo b|zoo foo c|third line|last foo"},
		{name: "ReturnAfterAnotherCursorKey", setUp: both(overtype, newLine), keys: []any{rightKey, enter, "z"},
			want: []string{"EP/K=O/", "ZR", "ZC", "O/z/"},
			text: "a foo b|zoo foo c|third line|last foo"},
		{name: "ReturnInAProcedure", setUp: both(newLine, withProcedure("A ZC")), keys: []any{`\~`, "z"},
			want: []string{"EP/K=I/", "(A ZC)", "I/z/"},
			text: "a foo b||zfoo foo c|third line|last foo"},
		{name: "AfterTheModeIsSet", at: markPlace{1, 5}, keys: []any{`\o`, `\i`, `\o`, rubKey},
			want: []string{"EP/K=O/", "EP/K=I/", "EP/K=O/", "ZZ"},
			text: "a f o b|foo foo c|third line|last foo"},
		{name: "BeforeTheModeIsSet", at: markPlace{2, 1}, keys: []any{`\"`, `\o`, "z"},
			want: []string{"EP/K=I/", "\"", "EP/K=O/", "O/z/"},
			text: "a foo b|azoo foo c|third line|last foo"},
		{name: "SetByAProcedureThatWasUndone", setUp: withProcedure("EP/K=O/ D"), at: markPlace{1, 5}, keys: []any{"y", `\~`, ctrlUnderscore, rubKey},
			want: []string{"I/y/", "EP/K=O/", "ZZ"},
			text: "a fo o b|foo foo c|third line|last foo"},
		{name: "SetBetweenUndoingAndRedoing", at: markPlace{2, 1}, keys: []any{`\"`, ctrlUnderscore, `\o`, ctrlY},
			want: []string{"EP/K=I/", "\"", "EP/K=O/"},
			text: "a foo b|afoo foo c|third line|last foo"},
		{name: "SetToWhatItWasAndRedoneLater", setUp: both(overtype, withProcedure("EP/K=O/ D")), at: markPlace{1, 5}, keys: []any{`\~`, ctrlUnderscore, `\i`, ctrlY, `\(uc)`},
			want: []string{"(EP/K=O/ D)", "EP/K=I/", "(uc)"},
			text: "a fo\\ b|foo foo c|third line|last foo"},
		{name: "ACommandModeSetInAProcedure", setUp: both(overtype, withProcedure(`-\ D`)), keys: []any{`\~`, `\`, `\(uc)`},
			want: []string{`(-\ D)`, `\`, "EP/K=O/", "(uc)"},
			text: "\\foo b|foo foo c|third line|last foo"},
		{name: "ACommandModeSetBeforeItIsUsed", setUp: overtype, keys: []any{`\(-\ uc)`},
			want: []string{"EP/K=O/", `(-\ uc)`},
			text: "\\ foo b|foo foo c|third line|last foo"},
		{name: "IntroducerInAProcedure", setUp: both(overtype, withProcedure("UC A")), keys: []any{`\~`},
			want: []string{"EP/K=O/", "(UC A)"},
			text: "\\ foo b|foo foo c|third line|last foo"},
		{name: "IntroducerByItself", setUp: overtype, keys: []any{`\uc`, ctrlP, `\\`},
			want: []string{`O/\\\/`},
			text: `\\\oo b|foo foo c|third line|last foo`},
		{name: "StartedInCommandMode", setUp: command, keys: []any{"d", `\`, "x"},
			want: []string{"EP/K=I/", "-\\", "D", "\\", "I/x/"},
			text: "x foo b|foo foo c|third line|last foo"},
		{name: "SetByEPBeforeReturn", setUp: both(overtype, newLine), keys: []any{`\-\`, `\`, `\j`, `\ep`, "k=c", enter, `\`, enter, "y"},
			want: []string{"-\\", "\\", "J", "EP/k=c/", "\\", "EP/K=O/", "ZC", "O/y/"},
			text: "a foo b|yoo foo c|third line|last foo"},
		{name: "SetByEPBeforeRubout", setUp: overtype, at: markPlace{1, 3}, keys: []any{`\-\`, `\`, `\ep`, "k=c", enter, "j", `\`, rubKey, "y"},
			want: []string{"-\\", "\\", "EP/k=c/", "J", "\\", "EP/K=O/", "ZZ", "O/y/"},
			text: "a yoo b|foo foo c|third line|last foo"},
		{name: "SetByEPAfterAnotherMode", at: markPlace{1, 3}, keys: []any{`\o`, `\ep`, "k=c", enter, `\`, `\(zz a)`},
			want: []string{"EP/K=O/", "EP/k=c/", "\\", "EP/K=I/", "(zz a)"},
			text: "afoo b|foo foo c|third line|last foo"},
		{name: "StartedInCommandModeAndStayed", setUp: command, keys: []any{"d", "a"},
			want: []string{"D", "A"},
			text: " foo b|foo foo c|third line|last foo"},
	})
}

func TestRecordingAKeysProcedure(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "TypedTwice", setUp: withProcedure("A 3D"), keys: []any{`\~`, `\~`, "x"},
			want: []string{"2(A 3D)", "I/x/"},
			text: "a foo b| foo c|xrd line|last foo"},
		{name: "ByALowerCaseLetter", setUp: withProcedureOn('Z', "A 3D"), keys: []any{`\z`, "x"},
			want: []string{"(A 3D)", "I/x/"},
			text: "a foo b|x foo c|third line|last foo"},
		{name: "WithACount", setUp: withProcedure("A 3D"), keys: []any{`\2~`},
			want: []string{"2(A 3D)"},
			text: "a foo b| foo c|rd line|last foo"},
		{name: "WithAComment", setUp: withProcedure("A 3D ! next"), keys: []any{`\~`, `\~`},
			want: []string{"2(A 3D ! next", ")"},
			text: "a foo b| foo c|rd line|last foo"},
		{name: "ThatFailsPartWay", setUp: withProcedure("A 3D G/zip/ D"), keys: []any{`\~`, "x"},
			want: []string{"(A 3D G/zip/ D)[]", "I/x/"},
			text: "a foo b|x foo c|third line|last foo"},
		{name: "ThatFailsAtOnce", setUp: withProcedure("M G/zip/ D"), keys: []any{`\~`, "x"},
			want: []string{"(M G/zip/ D)[]", "I/x/"},
			text: "xa foo b|foo foo c|third line|last foo"},
		{name: "ThatFailsAndSucceeds", setUp: withProcedure("G/third/ -5D"), keys: []any{`\~`, `\~`, "x"},
			want: []string{"(G/third/ -5D)", "(G/third/ -5D)[]", "I/x/"},
			text: "a foo b|foo foo c|x line|last foo"},
		{name: "PressedAndFails", setUp: func(t *testing.T, frame *Frame, ed *Editor, _ *fakeTerminal) {
			bindProcedure(t, frame, ed, boundKey, "A 3D G/zip/")
		}, keys: []any{boundKey, "x"},
			want: []string{"(A 3D G/zip/)[]", "I/x/"},
			text: "a foo b|x foo c|third line|last foo"},
		{name: "FromAKeyInACommandLine", setUp: func(t *testing.T, frame *Frame, ed *Editor, _ *fakeTerminal) {
			bindProcedure(t, frame, ed, boundKey, "A 3D")
		}, keys: []any{`\(2`, boundKey, "d)"},
			want: []string{"(2(A 3D)[]d)"},
			text: "a foo b| foo c|d line|last foo"},
		{name: "FromAKeyInACommandLineWithAHandler", setUp: withProcedureOn(boundKey, "A 3D"),
			keys: []any{`\(`, boundKey, "[A])", "x"},
			want: []string{"(((A 3D)[])[A])", "I/x/"},
			text: "a foo b| foo c|xthird line|last foo"},
		{name: "FromAKeyThatFailsInACommandLineWithAHandler", setUp: withProcedureOn(boundKey, "A G/zip/"),
			keys: []any{`\(d 2`, boundKey, " [a:d] d)", "x"},
			want: []string{"(d (2(A G/zip/)[]) [a:d] d)", "I/x/"},
			text: " foo b|foo foo c|xhird line|last foo"},
		{name: "OneCommandWithItsParameter", setUp: withProcedure("G|o/o|"), keys: []any{`\(i'o/o')`, `\-~`, "y", "x"},
			want: []string{"(i'o/o')", "-G|o/o|", "I/x/"},
			text: "xo/oa foo b|foo foo c|third line|last foo"},
		{name: "OneCommandThatPrompts", setUp: withProcedure("G&Which? &"), keys: []any{`\~foo`, enter, "y", "x"},
			want: []string{"G/foo/", "I/x/"},
			text: "a foox b|foo foo c|third line|last foo"},
	})
}

// TestRecordingAKeyBoundWhileRecording checks that a command line does not use a key that
// has no meaning until the script that it is in has run.
func TestRecordingAKeyBoundWhileRecording(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "ToAProcedure", keys: []any{"y", `\uk#`, enter, "a i/r/", enter, `\(#)`},
			want: []string{"I/y/", "UK|#|a i/r/|", "((a i/r/)[])"},
			text: "ya foo b|rfoo foo c|third line|last foo"},
		{name: "WithACountAndAHandler", keys: []any{`\uk#`, enter, "a d", enter, `\(2# [a] d)`},
			want: []string{"UK/#/a d/", "((2(a d)[]) [a] d)"},
			text: "a foo b|oo foo c|hird line|ast foo"},
		{name: "ToOneCommand", keys: []any{`\uk#`, enter, "g/foo/", enter, `\(# d)`},
			want: []string{"UK|#|g/foo/|", "(G/foo/ d)"},
			text: "a foob|foo foo c|third line|last foo"},
		{name: "ThatNamedACommand", keys: []any{`\ukk`, enter, "a d", enter, `\(k d)`},
			want: []string{"UK/k/a d/", "((a d)[] d)"},
			text: "a foo b|o foo c|third line|last foo"},
		{name: "ByItself", keys: []any{`\uk#`, enter, "a d", enter, `\#`},
			want: []string{"UK/#/a d/", "(a d)"},
			text: "a foo b|oo foo c|third line|last foo"},
	})
}

func TestRecordingInTheNewCommandSet(t *testing.T) {
	newSet := func(*testing.T, *Frame, *Editor, *fakeTerminal) { loadCommands(false) }
	checkRecordings(t, recordedText, []recordable{
		{name: "KeysAndText", setUp: newSet, keys: []any{"ab", enter, downKey, ctrlD, "\b", rubKey, "x", rubKey, rubKey},
			want: []string{"TI/ab/", "KC", "KD", "DC"},
			text: "aba foo b|foo foo c|hird line|last foo"},
		{name: "CommandLines", setUp: newSet, keys: []any{`\gfoo`, enter, "y", `\ati`, enter, `\tcu`, `\-al`, `\tix"`, enter, `\dl`},
			want: []string{"G/foo/", "AT/i/", "TCU", "-AL", "TI/x\"/", "DL"},
			text: "a foo b|thIrd line|last foo"},
		{name: "Modes", setUp: newSet, at: markPlace{1, 4}, keys: []any{`\ko`, "xy", rubKey, `\ki`, "z"},
			want: []string{"KO", "TO/xy/", "KX", "KI", "TI/z/"},
			text: "a fxz  b|foo foo c|third line|last foo"},
		{name: "LooksUpTheMode", setUp: newSet, keys: []any{`\ti?ludwig-insert_mode?`, enter},
			want: []string{"EP/K=I/", "TI/?ludwig-insert_mode?/"},
			text: "Ya foo b|foo foo c|third line|last foo"},
		{name: "LooksUpTheModeInAProcedure", setUp: both(newSet, withMode(modeOvertype)), keys: []any{`\(dc ti?ludwig-overtype_mode?)`},
			want: []string{"EP/K=O/", "(dc ti?ludwig-overtype_mode?)"},
			text: "Y foo b|foo foo c|third line|last foo"},
		{name: "LooksUpSomethingElse", setUp: newSet, keys: []any{`\ti?frame-name?`, enter},
			want: []string{"TI/?frame-name?/"},
			text: "LUDWIGa foo b|foo foo c|third line|last foo"},
		{name: "Joining", setUp: func(t *testing.T, frame *Frame, ed *Editor, ft *fakeTerminal) {
			newSet(t, frame, ed, ft)
			frame.Options.Set(text.OptNewLine)
		}, at: markPlace{2, 1}, keys: []any{rubKey, enter},
			want: []string{"9M", "-AL", ">AC", "@9DC", "-9M", "TB"},
			text: "a foo b|foo foo c|third line|last foo"},
	})
}

func TestRecordingPastes(t *testing.T) {
	paste := func(pasted string) frameSetUp {
		return func(_ *testing.T, _ *Frame, _ *Editor, ft *fakeTerminal) { ft.QueuePaste(terminal.Paste{Text: pasted}) }
	}
	checkRecordings(t, recordedText, []recordable{
		{name: "OneLine", setUp: paste("a/b"), at: markPlace{1, 3}, keys: []any{"x"},
			want: []string{"I|a/b|", "I/x/"},
			text: "a a/bxfoo b|foo foo c|third line|last foo"},
		{name: "SeveralLines", setUp: paste("one\n\n  three "), at: markPlace{1, 3}, keys: []any{"x"},
			want: []string{"I/one", "", "  three /", "I/x/"},
			text: "a one||  three xfoo b|foo foo c|third line|last foo"},
		{name: "ALineBreakAtTheEnd", setUp: paste("one\n"), keys: []any{rubKey, "x"},
			want: []string{"I/one", "/", "I/x/"},
			text: "one|xa foo b|foo foo c|third line|last foo"},
		{name: "InQuotes", setUp: paste("'one\ntwo'"), keys: []any{"x"},
			want: []string{"I/''one", "two''/", "I/x/"},
			text: "'one|two'xa foo b|foo foo c|third line|last foo"},
		{name: "ThenRubbedOut", setUp: paste("one"), keys: []any{rubKey, "x"},
			want: []string{"I/one/", "-D", "I/x/"},
			text: "onxa foo b|foo foo c|third line|last foo"},
		{name: "WithATab", setUp: paste("a\tb"), keys: []any{"x"},
			want: []string{"I/a       b/", "I/x/"},
			text: "a       bxa foo b|foo foo c|third line|last foo"},
		{name: "OfNothing", setUp: paste(""), keys: []any{"x"},
			want: []string{"I/x/"},
			text: "xa foo b|foo foo c|third line|last foo"},
	})
}

func TestRecordingATargetFoundAsItIsTyped(t *testing.T) {
	asTyped := withOption(text.OptFindAsTyped)
	checkRecordings(t, recordedText, []recordable{
		{name: "Found", setUp: asTyped, keys: []any{`\gfoo`, enter, "x"},
			want: []string{"G/foo/", "I/x/"},
			text: "a foox b|foo foo c|third line|last foo"},
		{name: "SteppedPast", setUp: asTyped, keys: []any{`\gfo`, tab, tab, "o", enter, "x"},
			want: []string{"3G/foo/", "I/x/"},
			text: "a foo b|foo foox c|third line|last foo"},
		{name: "SteppedBehind", setUp: asTyped, at: markPlace{3, 1}, keys: []any{`\gfoo`, terminal.BackTabKey, terminal.BackTabKey, enter, "x"},
			want: []string{"-2G/foo/", "G/foo/", "I/x/"},
			text: "a foo b|foox foo c|third line|last foo"},
		{name: "BackwardsSteppedBehind", setUp: asTyped, at: markPlace{2, 1}, keys: []any{`\-gfoo`, terminal.BackTabKey, terminal.BackTabKey, enter, "x"},
			want: []string{"2G/foo/", "-G/foo/", "I/x/"},
			text: "a foo b|foo xfoo c|third line|last foo"},
		{name: "SteppedBackToTheOneAroundDot", setUp: asTyped, at: markPlace{2, 3}, keys: []any{`\gfoo`, terminal.BackTabKey, enter, "x"},
			want: []string{"0G/foo/", "UM/+0,4/ ! the match", "I/x/"},
			text: "a foo b|foox foo c|third line|last foo"},
		{name: "SteppedBackToTheOneAroundDotBeforeEquals", setUp: asTyped, at: markPlace{2, 3}, keys: []any{`\gfoo`, terminal.BackTabKey, enter, `\=d`, `\(g// d)`},
			want: []string{"0G/foo/", "UM/+0,1/", "UM/+0,4/ ! the match", "=D", "(g// d)"},
			text: "a foo b| fooc|third line|last foo"},
		{name: "BackwardsSteppedBackToTheOneAroundDot", setUp: asTyped, at: markPlace{2, 6}, keys: []any{`\-gfoo`, terminal.BackTabKey, enter, "x"},
			want: []string{"0G/foo/", "UM/+0,5/ ! the match", "I/x/"},
			text: "a foo b|foo xfoo c|third line|last foo"},
		{name: "NotFound", setUp: asTyped, keys: []any{`\gzip`, enter, "x"},
			want: []string{"I/x/"},
			text: "xa foo b|foo foo c|third line|last foo"},
		{name: "GivenUp", setUp: asTyped, keys: []any{`\gfoo`, ctrlC, "x"},
			want: []string{"I/x/"},
			text: "xa foo b|foo foo c|third line|last foo"},
		{name: "TheLastTargetAgain", setUp: asTyped, keys: []any{`\gfoo`, enter, `\g`, tab, enter, "x"},
			want: []string{"G/foo/", "G/foo/", "I/x/"},
			text: "a foo b|foox foo c|third line|last foo"},
	})
}

func TestRecordingATargetWhoseMatchesOverlap(t *testing.T) {
	asTyped := withOption(text.OptFindAsTyped)
	checkRecordings(t, "xaaaaay|end", []recordable{
		{name: "FromInsideAnEarlierOne", setUp: asTyped, at: markPlace{1, 4}, keys: []any{`\gaa`, terminal.BackTabKey, enter, "z"},
			want: []string{"-G/aa/", "G/aa/", "I/z/"},
			text: "xaazaaay|end"},
		{name: "FromInsideTheNextOne", setUp: asTyped, at: markPlace{1, 5}, keys: []any{`\gaa`, terminal.BackTabKey, enter, "z"},
			want: []string{"0G/aa/", "UM/+0,4/ ! the match", "I/z/"},
			text: "xaazaaay|end"},
	})
}

func TestRecordingUndoAndRedo(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "UndoesTyping", keys: []any{"abc", ctrlUnderscore, rightKey, "z"},
			want: []string{"ZR", "I/z/"},
			text: "az foo b|foo foo c|third line|last foo"},
		{name: "UndoesOneOfSeveral", keys: []any{"abc", ctrlD, `\k`, ctrlUnderscore, "z"},
			want: []string{"I/abc/", "D", "I/z/"},
			text: "abcz foo b|foo foo c|third line|last foo"},
		{name: "UndoesAsManyAsAsked", keys: []any{"abc", ctrlD, `\k`, `\2uu`, "z"},
			want: []string{"I/abcz/"},
			text: "abcza foo b|foo foo c|third line|last foo"},
		{name: "UndoesTheMovesAfter", keys: []any{"abc", downKey, rightKey, ctrlUnderscore, "z"},
			want: []string{"I/z/"},
			text: "za foo b|foo foo c|third line|last foo"},
		{name: "UndoesARunThatWrapped", setUp: withOption(text.OptAutoWrap), at: markPlace{1, 30}, keys: []any{"some long words", ctrlUnderscore, "z"},
			want: []string{"I/z/"},
			text: "a foo b                      z|foo foo c|third line|last foo"},
		{name: "KeepsTheMovesBefore", keys: []any{downKey, "abc", ctrlUnderscore, "z"},
			want: []string{"ZD", "I/z/"},
			text: "a foo b|zfoo foo c|third line|last foo"},
		{name: "KeepsWhatDoesNotMove", keys: []any{"abc", `\ep`, enter, "o=n", enter, enter, ctrlUnderscore, "z", enter, "y"},
			want: []string{"EP/o=n/", "I/z/", "SL", "I/y/"},
			text: "z|ya foo b|foo foo c|third line|last foo"},
		{name: "KeepsAMarkSetInBrackets", keys: []any{"abc", ctrlA, `\3zl`, `\(5m)`, ctrlUnderscore, `\2a`, `\@5d`},
			want: []string{"5M", "2A", "@5D"},
			text: "third line|last foo"},
		{name: "KeepsAMarkSetAfterMovingInBrackets", keys: []any{"abc", ctrlA, `\(a 5m)`, ctrlUnderscore, "z", `\@5d`},
			want: []string{"UM/+1,1/ ! to set it again", "5M", "UM/-1,1/ ! put back", "I/z/", "@5D"},
			text: "zfoo foo c|third line|last foo"},
		{name: "KeepsAMarkSetAfterMovingWhenMoreIsUndone", keys: []any{"abc", ctrlA, `\a`, `\k`, `\(a 5m)`, ctrlUnderscore, ctrlUnderscore, rightKey, "z"},
			want: []string{"UM/+3,1/ ! to set it again", "5M", "UM/-3,1/ ! put back", "ZR", "I/z/"},
			text: "az foo b|foo foo c|third line|last foo"},
		{name: "KeepsAMarkSetByAnExecutedString", keys: []any{"abc", ctrlA, `\^a 5m`, enter, ctrlUnderscore, "z", `\@5d`},
			want: []string{"UM/+1,1/ ! to set it again", "5M", "UM/-1,1/ ! put back", "I/z/", "@5D"},
			text: "zfoo foo c|third line|last foo"},
		{name: "KeepsAMarkSetBetweenUndoingAndRedoing", keys: []any{"abc", ctrlUnderscore, `\(a 5m)`, ctrlY, "z", `\@5d`},
			want: []string{"I/abc/", "UM/+1,1/ ! to set it again", "5M", "UM/-1,4/ ! put back", "I/z/", "@5D"},
			text: "abczfoo foo c|third line|last foo"},
		{name: "DropsBracketsThatOnlyMove", keys: []any{"abc", ctrlA, `\(2a 3j)`, ctrlUnderscore, "z"},
			want: []string{"I/z/"},
			text: "za foo b|foo foo c|third line|last foo"},
		{name: "KeepsKillingAFrame", keys: []any{`\edb`, enter, `\edludwig`, enter, "abc", ctrlA, `\ekb`, enter, ctrlUnderscore, "z"},
			want: []string{"ED/b/", "ED/ludwig/", "EK/b/", "I/z/"},
			text: "za foo b|foo foo c|third line|last foo"},
		{name: "UndoesOnlyThePartInTheFrame", keys: []any{`\(d ed/other/ i/x/ ed/ludwig/)`, ctrlUnderscore, "z"},
			want: []string{"! undone only in LUDWIG: (d ed/other/ i/x/ ed/ludwig/)", "ED/OTHER/", "UM/+0,2/[] ! put back", "ED/LUDWIG/", "I/z/"},
			text: "za foo b|foo foo c|third line|last foo"},
		{name: "RedoesThePartInTheFrame", keys: []any{`\(d ed/other/ i/x/ ed/ludwig/)`, ctrlUnderscore, ctrlY, "z"},
			want: []string{"(d ed/other/ i/x/ ed/ludwig/)", "I/z/"},
			text: "z foo b|foo foo c|third line|last foo"},
		{name: "UndoesThePartsInBothFrames", keys: []any{`\(d ed/other/ i/x/ ed/ludwig/)`, ctrlUnderscore, `\edother`, enter, ctrlUnderscore, `\edludwig`, enter, "z"},
			want: []string{"ED/OTHER/", "ED/LUDWIG/", "ED/other/", "ED/ludwig/", "I/z/"},
			text: "za foo b|foo foo c|third line|last foo"},
		{name: "UndoesInTheFrameThatItWentTo", keys: []any{`\(ed/other/ i/x/)`, ctrlUnderscore, "y", ctrlA, `\edludwig`, enter, "z"},
			want: []string{"ED/OTHER/", "I/y/", "ED/ludwig/", "I/z/"},
			text: "za foo b|foo foo c|third line|last foo"},
		{name: "Redoes", keys: []any{"abc", downKey, `\k`, ctrlUnderscore, ctrlUnderscore, ctrlY, ctrlY, "z"},
			want: []string{"I/abc/", "ZD", "K", "I/z/"},
			text: "abca foo b|thizrd line|last foo"},
		{name: "RedoesAfterAMove", keys: []any{"abc", downKey, `\k`, ctrlUnderscore, downKey, ctrlUnderscore, upKey, downKey, `\-2uu`, "z"},
			want: []string{"I/abc/", "ZD", "K", "I/z/"},
			text: "abca foo b|thizrd line|last foo"},
		{name: "RedoesOnlyInPart", keys: []any{"abc", downKey, `\k`, `\2uu`, ctrlY, downKey, "z"},
			want: []string{"I/abc/", "ZD", "I/z/"},
			text: "abca foo b|fooz foo c|third line|last foo"},
		{name: "UndoesADeleteThatDidNotMove", at: markPlace{4, 5}, keys: []any{enter, `\<d`, ctrlUnderscore, "z"},
			want: []string{"ZC", "<D", "I/z/"},
			text: "a foo b|foo foo c|third line|last foo|z"},
		{name: "NothingToUndo", keys: []any{ctrlUnderscore, "z"},
			want: []string{"I/z/"},
			text: "za foo b|foo foo c|third line|last foo"},
		{name: "NothingToRedo", keys: []any{"a", ctrlUnderscore, "z", ctrlY, "y"},
			want: []string{"I/zy/"},
			text: "zya foo b|foo foo c|third line|last foo"},
		{name: "InAnotherFrame", keys: []any{"abc", ctrlA, `\edother`, enter, "o", ctrlA, `\edludwig`, enter, ctrlUnderscore, "z"},
			want: []string{"ED/other/", "I/o/", "ED/ludwig/", "I/z/"},
			text: "za foo b|foo foo c|third line|last foo"},
	})
}

// recordedScript returns the script of keys typed in a frame that holds recordedText.
func recordedScript(t *testing.T, setUp frameSetUp, keys ...any) []string {
	t.Helper()
	frame, ed, ft := recordedFrame(t, recordedText, recordable{setUp: setUp})
	recorder = &recording{}
	typeKeys(t, frame, ed, ft, append(keys, ctrlA)...)
	return recorder.script().lines()
}

func TestRecordingWhatAScriptCannotDo(t *testing.T) {
	start := func() { recorder = &recording{} }
	const undid, redid = "! undid a change from before the recording", "! redid a change from before the recording"
	for _, tc := range []struct {
		name  string
		setUp frameSetUp
		keys  []any
		want  []string
	}{
		{"UndoPastTheStart", nil, []any{"a", ctrlD, start, "b", ctrlUnderscore, ctrlUnderscore, ctrlUnderscore, "c"},
			[]string{undid, undid, "I/c/"}},
		{"RedoOfThat", nil, []any{"a", ctrlD, start, "b", ctrlUnderscore, `\2uu`, downKey, ctrlY, ctrlY, ctrlY, "c"},
			[]string{"I/bc/"}},
		{"RedoOfSomeOfThat", nil, []any{"a", ctrlD, start, `\2uu`, ctrlY, "c"},
			[]string{undid, "I/c/"}},
		{"RedoOfAChangeUndoneBefore", nil, []any{"a", ctrlUnderscore, start, ctrlY, "c"},
			[]string{redid, "I/c/"}},
		{"UndoOfThatRedo", nil, []any{"a", ctrlUnderscore, start, ctrlY, ctrlUnderscore, "c"},
			[]string{"I/c/"}},
		{"UndoOnlyInTheFrameThatItWentTo", nil, []any{`\(d ed/other/ i/x/)`, ctrlUnderscore, "y"},
			[]string{"! undone only in OTHER: (d ed/other/ i/x/)", "ED/OTHER/", "I/y/"}},
		{"InterruptedPartWay", nil, []any{`\(2a v&Sure? &)`, ctrlC},
			[]string{"! interrupted: (2a v&Sure? &)", "UM/+2,1/ ! interrupted"}},
		{"InterruptedAtOnce", nil, []any{`\(v&Sure? &)`, ctrlC},
			[]string{""}},
		{"InterruptedOnSeveralLines", withProcedure("2A ! down", "V&Sure? &"), []any{`\~`, ctrlC},
			[]string{"! interrupted: (2A ! down", "! V&Sure? &)", "UM/+2,1/ ! interrupted"}},
		{"ReplacingTheRestInterrupted", nil, []any{`\>rfoo`, enter, "bar", enter, "n", ctrlC},
			[]string{""}},
		{"AProcedureThatDoesNotCompileInAnother", nil, []any{`\(a ^/$/)`, enter, `\er`, "x"},
			[]string{"! did not compile: (a ^/$/)", "UM/+1,1/ ! did not compile", "ED/COMMAND/", "ER", "I/x/"}},
		{"AProcedureThatPrompts", nil, []any{`\edpr`, enter, "g&Which? &", ctrlA, `\er`, `\ex`, "pr", enter, "foo", enter},
			[]string{"ED/pr/", "I/g&Which? &/", "ER", "EX/pr/"}},
		{"ASettingThatCannotBeMadeAgain", nil, []any{`\(2a d ep/t=t/ 2m)`, ctrlUnderscore, "x"},
			[]string{"! undone only in part: (2a d ep/t=t/ 2m)", "UM/+2,1/ ! to set it again", "2M", "UM/-2,1/ ! put back", "I/x/"}},
		{"TabStopsFromALineThatIsGone", nil, []any{`\(2a d ep/t = t/ 2m)`, ctrlUnderscore, "x"},
			[]string{"! undone only in part: (2a d ep/t = t/ 2m)", "UM/+2,1/ ! to set it again", "2M", "UM/-2,1/ ! put back", "I/x/"}},
		{"ParametersFromASpan", withSpan("sp", "o=w"), []any{`\(d ep$sp$)`, ctrlUnderscore, "x"},
			[]string{"! undone only in part: (d ep$sp$)", "I/x/"}},
		{"AnEditElsewhereOfWhatCannotBeRunAgain", nil, []any{"ab", click(20, 1), `\(d ed/other/ i/x/ ed/ludwig/)`, ctrlUnderscore, "y"},
			[]string{"! came after what was undone: (d ed/other/ i/x/ ed/ludwig/)", "ED/OTHER/", "UM/+0,2/[] ! put back", "ED/LUDWIG/", "I/y/"}},
		{"AQuitDeclinedOnALineThatIsNotMade", withInputFile, []any{`\(>a sl sl i/x/ q)`, "n", "y"},
			[]string{"! did not quit: (>a sl sl i/x/ q)", "UM/+6,2/[] ! did not quit", "I/y/"}},
		{"AVerifyByItself", nil, []any{`\v`, "y"}, []string{"V&&"}},
		{"TextTypedInSecret", nil, []any{`\2?`, "ab"}, []string{"2?"}},
		{"NoNameForTheCommand", func(t *testing.T, frame *Frame, ed *Editor, _ *fakeTerminal) {
			bindProcedure(t, frame, ed, 'K', "A")
		}, []any{ctrlK}, []string{"! no way to write DeleteLine"}},
		{"ACommandUnderAnotherName", func(t *testing.T, frame *Frame, ed *Editor, _ *fakeTerminal) {
			bindProcedure(t, frame, ed, '#', "K")
			bindProcedure(t, frame, ed, 'K', "A")
		}, []any{`\#`, `\k`}, []string{"#", "A"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, recordedScript(t, tc.setUp, tc.keys...))
		})
	}
}

func TestARecordingMayStartDuringACommand(t *testing.T) {
	assert.Equal(t, []string{"I/x/"}, recordedScript(t, nil,
		"ab", `\g`, func() { recorder = &recording{} }, "foo", enter, "y", "x"))
}

// withInputFile makes the frame one that quitting asks about once it is changed.
func withInputFile(_ *testing.T, frame *Frame, _ *Editor, _ *fakeTerminal) { frame.InputFile = 1 }

func TestRecordingAQuitThatIsDeclined(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "AfterMoving", setUp: withInputFile, keys: []any{`\a`, "x", ctrlA, `\2a`, `\q`, "n", "z"},
			want: []string{"A", "I/x/", "2A", "UM/-2,2/ ! did not quit", "I/z/"},
			text: "a foo b|xzfoo foo c|third line|last foo"},
		{name: "WithoutMoving", setUp: withInputFile, keys: []any{"x", ctrlA, `\q`, "n", "z"},
			want: []string{"I/xz/"},
			text: "xza foo b|foo foo c|third line|last foo"},
		{name: "FromAnotherFrame", setUp: withInputFile, keys: []any{"x", ctrlA, `\a`, `\edother`, enter, `\q`, "n", "z"},
			want: []string{"I/x/", "A", "ED/other/", "ER", "UM/-1,2/ ! did not quit", "I/z/"},
			text: "xza foo b|foo foo c|third line|last foo"},
		{name: "ThenDeletedBeforeEquals", setUp: withInputFile, keys: []any{"xy", ctrlA, `\a`, `\a`, `\q`, "n", `\=d`},
			want: []string{"I/xy/", "2A", "UM/-1,1/", "UM/-1,3/ ! did not quit", "=D"},
			text: "xyfoo foo c|third line|last foo"},
	})
}

func TestRecordingAQuitThatIsDeclinedInAProcedure(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "InBrackets", setUp: withInputFile, keys: []any{"x", `\(q)`, "n", "z"},
			want: []string{"I/x/", "! did not quit: (q)", "I/z/"},
			text: "xza foo b|foo foo c|third line|last foo"},
		{name: "ByAnExecutedString", setUp: withInputFile, keys: []any{"x", `\^q`, enter, "n", "z"},
			want: []string{"I/x/", "! did not quit: ^/q/", "I/z/"},
			text: "xza foo b|foo foo c|third line|last foo"},
		{name: "ByAKeysProcedure", setUp: both(withInputFile, withProcedure("Q A")), keys: []any{"x", `\~`, "n", "z"},
			want: []string{"I/x/", "! did not quit: (Q A)", "I/z/"},
			text: "xza foo b|foo foo c|third line|last foo"},
		{name: "AfterMoving", setUp: withInputFile, keys: []any{`\a`, "x", ctrlA, `\a`, `\(a q)`, "n", "z"},
			want: []string{"A", "I/x/", "A", "! did not quit: (a q)", "UM/-1,2/ ! did not quit", "I/z/"},
			text: "a foo b|xzfoo foo c|third line|last foo"},
		{name: "FromAnotherFrame", setUp: withInputFile, keys: []any{"x", ctrlA, `\a`, `\edother`, enter, `\(q)`, "n", "z"},
			want: []string{"I/x/", "A", "ED/other/", "! did not quit: (q)", "ER", "UM/-1,2/ ! did not quit", "I/z/"},
			text: "xza foo b|foo foo c|third line|last foo"},
		{name: "AfterMovingInTheFrameItWentTo", setUp: withInputFile, keys: []any{"x", ctrlA, `\edother`, enter, `\(ed/ludwig/ 2a q)`, "n", "z"},
			want: []string{"I/x/", "ED/other/", "! did not quit: (ed/ludwig/ 2a q)", "ED/LUDWIG/", "I/z/"},
			text: "xza foo b|foo foo c|third line|last foo"},
		{name: "Interrupted", setUp: withInputFile, keys: []any{"x", ctrlA, `\a`, `\edother`, enter, `\(q)`, ctrlC, "z"},
			want: []string{"I/x/", "A", "ED/other/", "! did not quit: (q)", "ER", "UM/-1,2/ ! did not quit", "I/z/"},
			text: "xza foo b|foo foo c|third line|last foo"},
	})
}

func TestRecordingWhatIsRefusedInFrameCommand(t *testing.T) {
	inCommand := func(keys ...any) []any {
		return append(append([]any{`\edcommand`, enter, "d", ctrlA}, keys...), `\edludwig`, enter, "z")
	}
	checkRecordings(t, recordedText, []recordable{
		{name: "TheLastCommandAgain", keys: inCommand(ctrlG),
			want: []string{"ED/command/", "I/d/", "ED/ludwig/", "I/z/"},
			text: "za foo b|foo foo c|third line|last foo"},
		{name: "AFileOfCommands", keys: inCommand(`\fx`),
			want: []string{"ED/command/", "I/d/", "ED/ludwig/", "I/z/"},
			text: "za foo b|foo foo c|third line|last foo"},
		{name: "AnExecutedString", keys: inCommand(`\^`),
			want: []string{"ED/command/", "I/d/", "ED/ludwig/", "I/z/"},
			text: "za foo b|foo foo c|third line|last foo"},
	})
	checkUndoRecordings(t, []undoRecordable{
		{name: "FirstInBrackets", keys: inCommand(`\(^/x/[] ed/ludwig/ i/abc/)`)},
		{name: "FirstInAKeysProcedure", setUp: withProcedure("^/x/[] ED/ludwig/ I/abc/"), keys: inCommand(`\~`)},
	})
}

func TestRecordingACloseThatIsCancelled(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "InTheSameFrame", setUp: withInputFile, keys: []any{"x", terminal.CloseKey, "c", "z"},
			want: []string{"I/xz/"},
			text: "xza foo b|foo foo c|third line|last foo"},
		{name: "FromAnotherFrame", setUp: withInputFile, keys: []any{"x", ctrlA, `\edother`, enter, terminal.CloseKey, "c", "z"},
			want: []string{"I/x/", "ED/other/", "ER", "I/z/"},
			text: "xza foo b|foo foo c|third line|last foo"},
	})
}

// TestRecordingWhatGoesToAFrameEnteredBeforehand checks that the script goes to the same frame
// wherever the one that it starts in was entered from.
func TestRecordingWhatGoesToAFrameEnteredBeforehand(t *testing.T) {
	for _, tc := range []struct {
		name string
		keys []any
	}{
		{"AQuitDeclined", []any{`\q`, "n", "z"}},
		{"AQuitDeclinedInAProcedure", []any{`\(a q)`, "n", "z"}},
		{"ACloseCancelled", []any{terminal.CloseKey, "c", "z"}},
		{"AQuitDeclinedAfterGoingOn", []any{`\edother`, enter, `\q`, "n", "z"}},
	} {
		for _, from := range []string{"LUDWIG", "BAR"} {
			t.Run(tc.name+"/RunFrom"+from, func(t *testing.T) {
				start := func(from string) (*Frame, *Frame, *Editor, *fakeTerminal) {
					first, ed, ft := recordedFrame(t, recordedText, recordable{setUp: both(withInputFile, withFrameFoo)})
					_, ok := runCommands(t, first, ed, "I/x/ ED/bar/ ED/ludwig/")
					require.True(t, ok)
					_, ok = runCommands(t, first, ed, "ED/"+from+"/ ED/foo/")
					require.True(t, ok)
					foo, _ := spans.find("FOO")
					foo.Frame.TextModified = false
					return first, foo.Frame, ed, ft
				}
				first, foo, ed, ft := start("LUDWIG")
				recorder = &recording{}
				typeKeys(t, foo, ed, ft, append(tc.keys, ctrlA)...)
				typed, lines := resultOf(first), recorder.script().lines()
				require.Contains(t, typed.text, "z")

				first, foo, ed, ft = start(from)
				ran, ok := runCommands(t, foo, ed, append(lines, "")...)

				assert.True(t, ok, "message: %s", ft.Shown())
				assert.Same(t, first, ran)
				assert.Equal(t, typed, resultOf(first), "script: %q", lines)
			})
		}
	}
}

// TestRecordingAProcedureWhereERGoesNowhere checks that a procedure stops at ER in the script
// too, though going to the frame for a quit has made ER lead back.
func TestRecordingAProcedureWhereERGoesNowhere(t *testing.T) {
	for _, tc := range []struct {
		name string
		keys []any
	}{
		{"AtOnce", []any{`\q`, "n", `\(er d)`, "z"}},
		{"Twice", []any{`\q`, "n", `\(er d)`, `\(er d)`, "z"}},
		{"FromAnotherFrame", []any{`\q`, "n", `\edbar`, enter, `\(i/w/ er a er d)`, "z"}},
		{"ThenUndoing", []any{`\q`, "n", "ab", ctrlA, `\(d er d)`, ctrlUnderscore, ctrlUnderscore, "z"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start := func() (*Frame, *Editor, *fakeTerminal) {
				first, ed, ft := recordedFrame(t, recordedText, recordable{setUp: both(withInputFile, withFrameFoo)})
				foo, ok := runCommands(t, first, ed, "ED/foo/")
				require.True(t, ok)
				foo.TextModified = false
				first.ModifiedAtDot()
				return foo, ed, ft
			}
			foo, ed, ft := start()
			recorder = &recording{}
			typeKeys(t, foo, ed, ft, append(tc.keys, ctrlA)...)
			typed, lines := withoutReturns(sessionNow()), recorder.script().lines()
			recorder = nil

			foo, ed, ft = start()
			_, ok := runCommands(t, foo, ed, append(lines, "")...)

			assert.True(t, ok, "message: %s", ft.Shown())
			assert.Equal(t, typed, withoutReturns(sessionNow()), "script: %q", lines)
			_, found := spans.find("NOWHERE")
			assert.False(t, found)
		})
	}
}

func TestRecordingPromptsInParameters(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "ForTheSecondParameter", setUp: withProcedureOn(boundKey, "R/foo/&With? &/"), keys: []any{boundKey, "bar", enter, "y", "x"},
			want: []string{"R/foo/bar/", "I/x/"},
			text: "a barx b|foo foo c|third line|last foo"},
		{name: "InAReply", keys: []any{`\g`, "&Sure? &", enter, "foo", enter, "y", "x"},
			want: []string{"G/foo/", "I/x/"},
			text: "a foox b|foo foo c|third line|last foo"},
		{name: "ForTheNameOfASpan", setUp: withProcedureOn(boundKey, "G$&Which? &$"), at: markPlace{1, 3},
			keys: []any{`\m`, `\3j`, `\sdn`, enter, boundKey, "n", enter, "y", "x"},
			want: []string{"M", "3J", "SD/n/", "G/$n$/", "I/x/"},
			text: "a foo b|foox foo c|third line|last foo"},
	})
}

func TestAnsweredParameters(t *testing.T) {
	for _, tc := range []struct {
		name    string
		delim   rune
		text    string
		replies []string
		want    string
	}{
		{"Plain", '/', "foo", nil, "foo"},
		{"Prompt", '&', "", []string{"foo"}, "foo"},
		{"PromptNeverShown", '&', "", nil, ""},
		{"PromptInside", '/', "&With? &", []string{"foo"}, "foo"},
		{"PromptForAPrompt", '&', "&What? &", []string{"Sure? ", "foo"}, "foo"},
		{"ReplyInQuotes", '/', "&With? &", []string{`"foo"`}, `"foo"`},
		{"ReplyThatNamesASpan", '&', "", []string{"$n$"}, "$n$"},
		{"ReplyThatPromptsForASpan", '&', "", []string{"$&Which? &$", "n"}, "$n$"},
		{"PromptInQuotes", '/', "'&With? &'", nil, "'&With? &'"},
		{"PromptInTheTextOfASpan", '$', "n", []string{"foo"}, "foo"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, answeredParam(tc.delim, tc.text, &tc.replies))
			assert.Empty(t, tc.replies)
		})
	}
}

func TestRecordingAProcedureThatDoesNotCompile(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "ExecutedString", keys: []any{`\^$`, enter, enter, `\er`, `\a`, "x"},
			want: []string{"! did not compile: ^/$/", "ED/COMMAND/", "ER", "A", "I/x/"},
			text: "a foo b|xfoo foo c|third line|last foo"},
		{name: "ASpan", keys: []any{`\edqq`, enter, "$", ctrlA, `\er`, `\exqq`, enter, enter, `\er`, `\a`, "x"},
			want: []string{"ED/qq/", "I/$/", "ER", "! did not compile: EX/qq/", "ED/QQ/", "ER", "A", "I/x/"},
			text: "a foo b|xfoo foo c|third line|last foo"},
		{name: "AKeyBinding", keys: []any{`\uk~`, enter, "$", enter, enter, `\er`, `\a`, "x"},
			want: []string{"! did not compile: UK/~/$/", "ED/HEAP/", "ER", "A", "I/x/"},
			text: "a foo b|xfoo foo c|third line|last foo"},
	})
}

func TestRecordingWhatAnInterruptLeaves(t *testing.T) {
	newLine, atTheEnd := withOption(text.OptNewLine), markPlace{5, 1}
	checkRecordings(t, recordedText, []recordable{
		{name: "OptionsSet", keys: []any{`\ep`, enter, "m=(3,9)", enter, "o=w", enter, ctrlC, "z"},
			want: []string{"EP/m=(3,9)/", "EP/o=w/", "I/z/"},
			text: "za foo b|foo foo c|third line|last foo"},
		{name: "LinesAdded", setUp: both(newLine, withMode(modeOvertype)), at: atTheEnd, keys: []any{enter, enter, ctrlC, "z"},
			want: []string{"EP/K=O/", "2ZC", "O/z/"},
			text: "a foo b|foo foo c|third line|last foo|||z"},
		{name: "LinesAddedInInsertMode", setUp: newLine, at: atTheEnd, keys: []any{enter, ctrlC, "z"},
			want: []string{"ZC", "UM/-1,1/ ! interrupted", "I/z/"},
			text: "a foo b|foo foo c|third line|last foo|z"},
		{name: "NothingOfAMove", keys: []any{downKey, rightKey, ctrlC, "z"},
			want: []string{"I/z/"},
			text: "za foo b|foo foo c|third line|last foo"},
		{name: "NothingOfADelete", keys: []any{ctrlD, ctrlD, ctrlC, "z"},
			want: []string{"I/z/"},
			text: "za foo b|foo foo c|third line|last foo"},
		{name: "NothingOfARubout", setUp: withMode(modeOvertype), at: markPlace{1, 5}, keys: []any{rubKey, rubKey, ctrlC, "z"},
			want: []string{"O/z/"},
			text: "a foz b|foo foo c|third line|last foo"},
		{name: "NothingOfADitto", at: markPlace{2, 1}, keys: []any{`\"`, `"`, ctrlC, "z"},
			want: []string{"I/z/"},
			text: "a foo b|zfoo foo c|third line|last foo"},
		{name: "NothingOfInsertedSpaces", keys: []any{`\c`, ctrlC, "z"},
			want: []string{"I/z/"},
			text: "za foo b|foo foo c|third line|last foo"},
		{name: "WhereAProcedureWent", keys: []any{`\(2a v&Sure? &)`, ctrlC, "z"},
			want: []string{"! interrupted: (2a v&Sure? &)", "UM/+2,1/ ! interrupted", "I/z/"},
			text: "a foo b|foo foo c|zthird line|last foo"},
		{name: "TheFrameThatAProcedureWentTo", keys: []any{`\(ed/other/ v&Sure? &)`, ctrlC, "z", ctrlA, `\edludwig`, enter, "y"},
			want: []string{"! interrupted: (ed/other/ v&Sure? &)", "ED/OTHER/", "I/z/", "ED/ludwig/", "I/y/"},
			text: "ya foo b|foo foo c|third line|last foo"},
		{name: "WhereAQuitWent", setUp: withInputFile, keys: []any{"x", ctrlA, `\a`, `\q`, ctrlC, "z"},
			want: []string{"I/x/", "A", "UM/-1,2/ ! did not quit", "I/z/"},
			text: "xza foo b|foo foo c|third line|last foo"},
	})
}

func TestRecordingACommandThatKillsItsFrame(t *testing.T) {
	for _, tc := range []struct {
		name string
		keys []any
		want []string
	}{
		{"AfterShowingAFile", []any{`\eda`, enter, `\(ed/b/ ft ek/a/)`, enter, "x"},
			[]string{"ED/a/", "(ed/b/ ft ek/a/)", "I/x/"}},
		{"AfterSettingOptions", []any{`\eda`, enter, `\(ed/b/ ep/o=s/ ek/a/)`, enter, "x"},
			[]string{"ED/a/", "(ed/b/ ep/o=s/ ek/a/)", "I/x/"}},
		{"AfterAQuestion", []any{`\(ed/other/ v&Sure? & ek/ludwig/)`, "y", "x"},
			[]string{"(ed/other/ v&Sure? & ek/ludwig/)", "I/x/"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, recordedScript(t, nil, tc.keys...))
		})
	}
}

func TestRecordingInAListOfFiles(t *testing.T) {
	frame, ed, dir, ft := directoryTest(t)
	old := recorder
	t.Cleanup(func() { recorder = old })
	recorder = &recording{}

	typeKeys(t, frame, ed, ft, `\fd`, dir, enter, "g", downKey, ".", ctrlA)

	assert.Equal(t, []string{"FD|" + dir + "|", "! pressed g in a list of files", "ZD", "! pressed . in a list of files"},
		recorder.script().lines())
}

// TestRecordingAFileOpenedWithoutACommand checks that the script opens the file too, in the
// same session, where a frame has it already, and in one where none has.
func TestRecordingAFileOpenedWithoutACommand(t *testing.T) {
	const fromOutside, interrupted = "! opened files from outside the editor", "! interrupted: opened files from outside the editor"
	for _, tc := range []struct {
		name   string
		opens  []string
		keys   func(dir string) []any
		want   func(dir string) []string
		in     string
		typed  []string
		atDisk []string // as at typed, when the new file has been saved since
	}{
		{
			name: "FromAListOfFiles",
			keys: func(dir string) []any { return []any{"y", `\fd`, dir, enter, downKey, enter, "z"} },
			want: func(dir string) []string {
				return []string{"I/y/", "FD|" + dir + "|", "ZD", "! pressed RETURN in a list of files",
					"ED/A.TXT/", "FE|" + dir + "/a.txt|", "I/z/"}
			},
			in: "A.TXT", typed: []string{"zx"},
		},
		{
			name: "ADirectoryInAList",
			keys: func(dir string) []any { return []any{"y", `\fd`, dir, enter, enter, enter, "z"} },
			want: func(dir string) []string {
				return []string{"I/y/", "FD|" + dir + "|", "! pressed RETURN in a list of files", "FD|" + dir + "/sub|",
					"! pressed RETURN in a list of files", "ED/C.TXT/", "FE|" + dir + "/sub/c.txt|", "I/z/"}
			},
			in: "C.TXT", typed: []string{"zx"},
		},
		{
			name: "ANewFile",
			keys: func(dir string) []any { return []any{"y", `\fd`, dir, enter, "n", "new.txt", enter, "z"} },
			want: func(dir string) []string {
				return []string{"I/y/", "FD|" + dir + "|", "! pressed n in a list of files",
					"ED/NEW.TXT/", "FE|" + dir + "/new.txt|[:FO|" + dir + "/new.txt|]", "I/z/"}
			},
			in: "NEW.TXT", typed: []string{"z"}, atDisk: []string{"zx"},
		},
		{
			name: "FromOutsideTheEditor", opens: []string{"a.txt"},
			keys: func(string) []any { return []any{"y", terminal.OpenKey, "z"} },
			want: func(dir string) []string {
				return []string{"I/y/", fromOutside, "ED/A.TXT/", "FE|" + dir + "/a.txt|", "I/z/"}
			},
			in: "A.TXT", typed: []string{"zx"},
		},
		{
			name: "InAnEmptyFrame", opens: []string{"a.txt"},
			keys: func(string) []any { return []any{terminal.OpenKey, "z"} },
			want: func(dir string) []string { return []string{fromOutside, "FE|" + dir + "/a.txt|", "I/z/"} },
			in:   DefaultFrameName, typed: []string{"zx"},
		},
		{
			name: "SeveralAtOnce", opens: []string{"a.txt", "b.txt"},
			keys: func(string) []any { return []any{terminal.OpenKey, "z"} },
			want: func(dir string) []string {
				return []string{fromOutside, "FE|" + dir + "/a.txt|", "ED/B.TXT/", "FE|" + dir + "/b.txt|", "I/z/"}
			},
			in: "B.TXT", typed: []string{"zx"},
		},
		{
			name: "OneThatIsOpenAlready", opens: []string{"a.txt", "b.txt", "a.txt"},
			keys: func(string) []any { return []any{"y", terminal.OpenKey, "z"} },
			want: func(dir string) []string {
				return []string{"I/y/", fromOutside, "ED/A.TXT/", "FE|" + dir + "/a.txt|",
					"ED/B.TXT/", "FE|" + dir + "/b.txt|", "ED/A.TXT/", "FE|" + dir + "/a.txt|", "I/z/"}
			},
			in: "A.TXT", typed: []string{"zx"},
		},
		{
			name: "OneOfThemMissing", opens: []string{"a.txt", "missing"},
			keys: func(string) []any { return []any{terminal.OpenKey, enter, "z"} },
			want: func(dir string) []string { return []string{fromOutside, "FE|" + dir + "/a.txt|", "I/z/"} },
			in:   DefaultFrameName, typed: []string{"zx"},
		},
		{
			name: "InterruptedAtTheMessage", opens: []string{"a.txt", "missing"},
			keys: func(string) []any { return []any{"y", terminal.OpenKey, ctrlC, "z"} },
			want: func(dir string) []string {
				return []string{"I/y/", interrupted, "ED/A.TXT/", "FE|" + dir + "/a.txt|", "I/z/"}
			},
			in: "A.TXT", typed: []string{"zx"},
		},
		{
			name: "InterruptedInAnEmptyFrame", opens: []string{"a.txt", "missing"},
			keys: func(string) []any { return []any{terminal.OpenKey, ctrlC, "z"} },
			want: func(dir string) []string { return []string{interrupted, "FE|" + dir + "/a.txt|", "I/z/"} },
			in:   DefaultFrameName, typed: []string{"zx"},
		},
		{
			name: "ADirectoryFromOutside", opens: []string{"sub"},
			keys: func(string) []any { return []any{"y", terminal.OpenKey, enter, "z"} },
			want: func(dir string) []string {
				return []string{"I/y/", fromOutside, "FD|" + dir + "/sub|", "! pressed RETURN in a list of files",
					"ED/C.TXT/", "FE|" + dir + "/sub/c.txt|", "I/z/"}
			},
			in: "C.TXT", typed: []string{"zx"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, dir, ft := directoryTest(t)
			UserKeyInitialize()
			old := recorder
			t.Cleanup(func() { recorder = old })
			recorder = &recording{}
			for _, name := range tc.opens {
				ft.filesToOpen = append(ft.filesToOpen, filepath.Join(dir, name))
			}
			typeKeys(t, frame, ed, ft, append(tc.keys(dir), ctrlA)...)
			recorded := recorder.script().lines()
			recorder = nil
			assert.Equal(t, tc.want(dir), recorded)
			check := func(want []string) {
				t.Helper()
				opened, found := spans.find(tc.in)
				require.True(t, found)
				assert.Equal(t, want, frameText(opened.Frame))
			}
			check(tc.typed)

			_, ok := runCommands(t, frame, ed, append(recorded, "")...)
			assert.True(t, ok, "message: %s", ft.Shown())
			check(append([]string{"z" + tc.typed[0]}, tc.typed[1:]...))

			frame, ed, elsewhere, _ := directoryTest(t)
			writeFile(t, filepath.Join(elsewhere, "other.txt"), "theirs\n")
			if tc.in != DefaultFrameName {
				frame, _ = FrameEdit(frame, tc.in)
			}
			_, ok = runCommands(t, frame, ed, "FE|"+filepath.Join(elsewhere, "other.txt")+"|")
			require.True(t, ok)
			if tc.in != DefaultFrameName {
				frame, _ = FrameEdit(frame, DefaultFrameName)
			}
			_, ok = runCommands(t, frame, ed, append(recorded, "")...)
			assert.False(t, ok, "it should stop where the frame has another file")
			check([]string{"theirs"})

			anew := func(want []string) {
				t.Helper()
				frame, ed, _, ft := directoryTest(t)
				ran, ok := runCommands(t, frame, ed, append(recorded, "")...)
				require.True(t, ok, "message: %s", ft.Shown())
				assert.Equal(t, tc.in, ran.Span.Name)
				assert.NotZero(t, ran.OutputFile)
				check(want)
			}
			anew(tc.typed)
			if tc.atDisk != nil {
				writeFile(t, filepath.Join(dir, "new.txt"), "x\n")
				anew(tc.atDisk)
			}
		})
	}
}

func TestInsertedTextWithEveryDelimiterIsSplit(t *testing.T) {
	commandFrame(t)
	assert.Equal(t, script{"I/|~#^_:;=+%*,.-\\[]()/", "I|{}<>@!§¶«»¡¿·×÷±¬¦/|"}, insertion(CmdInsertText, delimiters[1:]+"/"))
}

// TestEveryCommandHasAName checks the name of each command that can be typed.
func TestEveryCommandHasAName(t *testing.T) {
	for name, old := range map[string]bool{"Old": true, "New": false} {
		t.Run(name, func(t *testing.T) {
			commandFrame(t)
			loadCommands(old)
			for _, expansion := range CmdTable.Expansions {
				if expansion.Command == CmdNoop || expansion.Command.isPrefix() || expansion.Command == CmdNoSuch {
					continue
				}
				_, ok := commandName(expansion.Command)
				assert.True(t, ok, "%s", expansion.Command)
			}
			for key, want := range map[Commands]string{
				CmdDeleteChar: map[bool]string{true: "D", false: "DC"}[old],
				CmdEqualEol:   "EOL",
				CmdFileRead:   "FGR",
				CmdCaseUp:     map[bool]string{true: "*U", false: "TCU"}[old],
				CmdDittoUp:    `"`,
				CmdCommand:    `\`,
			} {
				got, ok := commandName(key)
				assert.True(t, ok)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestRecordingAFileOpenedThatAFrameOnlyReads(t *testing.T) {
	for _, tc := range []struct{ name, has string }{
		{"OnlyRead", "FI|DIR/a.txt|"},
		{"WrittenToAnother", "FI|DIR/a.txt| FO|DIR/new.txt|"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, dir, ft := directoryTest(t)
			old := recorder
			t.Cleanup(func() { recorder = old })
			recorder = nil
			_, ok := runCommands(t, frame, ed, "ED/q1/ "+strings.ReplaceAll(tc.has, "DIR", dir)+" ED/ludwig/")
			require.True(t, ok, "message: %s", ft.Shown())
			recorder = &recording{}
			ft.filesToOpen = []string{filepath.Join(dir, "a.txt")}

			typeKeys(t, frame, ed, ft, "y", terminal.OpenKey, "z", ctrlA)
			recorded := recorder.script().lines()
			recorder = nil

			assert.Equal(t, []string{"I/y/", "! opened files from outside the editor", "ED/Q1/", "I/z/"}, recorded)
			ran, ok := runCommands(t, frame, ed, append(recorded, "")...)
			assert.True(t, ok, "message: %s", ft.Shown())
			assert.Equal(t, "Q1", ran.Span.Name)
			assert.Equal(t, []string{"zzx"}, frameText(ran))
		})
	}
}
