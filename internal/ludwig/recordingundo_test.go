// Tests that what is kept of a step that is undone, or came after one, does as it did when typed.

package ludwig

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// withFrameFoo makes frame FOO, with four lines and Dot on the first.
func withFrameFoo(t *testing.T, frame *Frame, ed *Editor, _ *fakeTerminal) {
	t.Helper()
	_, ok := runCommands(t, frame, ed, "ED/foo/ I/one", "two", "three", "four/ <A ER")
	assert.True(t, ok)
}

// undoRecordable is a sequence whose script must do the same, however that is written.
type undoRecordable struct {
	name  string
	setUp frameSetUp
	at    markPlace
	keys  []any
}

// checkUndoRecordings checks that running the script gives the same text, in every frame,
// and the same Dot as typing did.
func checkUndoRecordings(t *testing.T, tests []undoRecordable) {
	t.Helper()
	all := func() map[string]recordedResult {
		found := map[string]recordedResult{}
		for span := range spans.frames() {
			switch span.Name {
			case CommandFrameName, "HEAP", "OOPS":
			default:
				found[span.Name] = resultOf(span.Frame)
			}
		}
		return found
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := recordable{setUp: tc.setUp, at: tc.at}
			frame, ed, ft := recordedFrame(t, recordedText, rec)
			recorder = &recording{}
			typeKeys(t, frame, ed, ft, append(tc.keys, ctrlA)...)
			typed, lines := all(), recorder.script().lines()

			frame, ed, ft = recordedFrame(t, recordedText, rec)
			Screen.Fixup(frame)
			text.BeginStep(frame.Frame)
			_, ok := runCommands(t, frame, ed, append(lines, "")...)
			text.EndStep()
			assert.True(t, ok, "message: %s", ft.Shown())
			assert.Equal(t, typed, all())
			if t.Failed() {
				t.Logf("script: %q", lines)
			}
		})
	}
}

func TestRecordingWhatUndoKeeps(t *testing.T) {
	newLine := withOption(text.OptNewLine)
	checkUndoRecordings(t, []undoRecordable{
		{name: "AnEditThatDidNothing", keys: []any{`\yf`, click(20, 1), `\(d 2m)`, ctrlUnderscore, "q"}},
		{name: "AnEditThatDidNothingAfterTyping", keys: []any{"abc", click(20, 1), `\(d 2m)`, ctrlUnderscore, "q", `\@2d`}},
		{name: "AMarkSetWithAnEdit", keys: []any{`\(d 2m)`, ctrlUnderscore, `\@2d`}},
		{name: "AMarkSetWithAnEditElsewhere", keys: []any{`\(2a d 2m)`, ctrlUnderscore, `\@2d`}},
		{name: "AFrameMadeWithAnEdit", keys: []any{`\(ed/b/ i/w/ ed/ludwig/)`, `\er`, ctrlUnderscore, "z"}},
		{name: "ASpanFromTypingUndone", setUp: newLine, keys: []any{"abc", enter, `\=sdsp`, enter, ctrlUnderscore, `\scsp`, enter, "q"}},
		{name: "ASpanFromAllTypingUndone", setUp: newLine, keys: []any{"abc", enter, `\=sdsp`, enter, ctrlUnderscore, ctrlUnderscore, "q"}},
		{name: "ASpanFromAllTypingUndoneAndUsed", setUp: newLine, keys: []any{"abc", enter, `\=sdsp`, enter, ctrlUnderscore, ctrlUnderscore, `\scsp`, enter, "q"}},
		{name: "AMarkTypedAfterAMove", keys: []any{"abc", click(3, 3), `\2m`, ctrlUnderscore, `\@2d`}},
		{name: "BackingOffTheNullLine", setUp: newLine, keys: []any{"abc", `\>a`, rubKey, ctrlUnderscore, "z"}},
		{name: "BackingOffTheNullLineLowerDown", setUp: newLine, at: markPlace{3, 1}, keys: []any{"abc", `\>a`, rubKey, ctrlUnderscore, "z"}},
		{name: "InsertMode", setUp: newLine, keys: []any{enter, `\i`, ctrlUnderscore, "q"}},
		{name: "InsertModeLowerDown", setUp: newLine, at: markPlace{3, 1}, keys: []any{enter, `\i`, ctrlUnderscore, "q"}},
		{name: "InsertModeBetweenUndoingAndRedoing", setUp: newLine, keys: []any{"abc", ctrlUnderscore, `\o`, ctrlY, "q"}},
		{name: "AMarkRedoneAfterAnEdit", keys: []any{"abc", ctrlA, `\(d 2m)`, ctrlUnderscore, ctrlUnderscore, ctrlY, ctrlY, `\@2d`, "z"}},
		{name: "EqualsUsedBetweenUndoingAndRedoing", keys: []any{"abc", ctrlUnderscore, `\=sdsp`, enter, ctrlY, `\scsp`, enter, "z"}},
		{name: "AMarginAtDot", keys: []any{`\(2a 3j d {)`, ctrlUnderscore, enter, "z"}},
		{name: "AMarginByEP", keys: []any{`\(2a 3j d ep/m=(.,30)/)`, ctrlUnderscore, `\sl`, "z"}},
		{name: "AKey", keys: []any{`\(d uk/#/a i'x'/)`, ctrlUnderscore, `\#`}},
		{name: "ASpanInTheHeap", keys: []any{`\(d sa/n/foo/)`, ctrlUnderscore, `\scn`, enter}},
		{name: "ASpanThatIsAssigned", keys: []any{`\m`, `\2j`, `\sdn`, enter, `\san`, enter, "foo", enter, ctrlUnderscore, `\>a`}},
		{name: "AFrameKilled", setUp: withFrameFoo, keys: []any{`\(d ek/foo/)`, ctrlUnderscore, `\edfoo`, enter, "z"}},
		{name: "AFrameMadeAndKilled", keys: []any{`\(d ed/b/ ed/ludwig/ ek/b/)`, ctrlUnderscore, "z"}},
		{name: "ASettingThatFailed", keys: []any{`\(d [ep/o=9/ [] ] 2m)`, ctrlUnderscore, `\@2d`, "z"}},
		{name: "AnEditElsewhereThatStartedLowerDown", setUp: withFrameFoo, keys: []any{"abc", click(1, 3), `\(ed/foo/ 2a d ed/ludwig/ a)`, ctrlUnderscore, "z"}},
		{name: "AnEditElsewhereFromALineThatIsGone", setUp: both(newLine, withFrameFoo), at: markPlace{4, 1}, keys: []any{enter, downKey, `\(ed/foo/ 2a d er)`, ctrlUnderscore, "z"}},
		{name: "AnEditElsewhereRedone", setUp: withFrameFoo, keys: []any{`\(d ed/foo/ d er)`, `\(ed/foo/ a d er)`, ctrlUnderscore, ctrlY, "z"}},
		{name: "AnEditInAnotherFrame", setUp: withFrameFoo, keys: []any{`\(ed/foo/ 2a d)`, ctrlUnderscore, "z"}},
		{name: "AnEditInAnotherFrameAndBack", setUp: withFrameFoo, keys: []any{`\(ed/foo/ 2a d er)`, `\edfoo`, enter, ctrlUnderscore, "z"}},
	})
}

// TestRecordingUndoingWhatACloseTrimmed checks a close that trimmed the blanks from one file,
// as it was saved, and then stopped at another in a frame that it had asked about.
func TestRecordingUndoingWhatACloseTrimmed(t *testing.T) {
	setUp := func() (*Frame, *Editor, *fakeTerminal, func()) {
		frame, ed, dir, ft := directoryTest(t)
		old := recorder
		t.Cleanup(func() { recorder = old })
		recorder = nil
		_, ok := runCommands(t, frame, ed, "FE|-z "+filepath.Join(dir, "a.txt")+"|",
			"ED/ZZ/ FE|"+filepath.Join(dir, "b.txt")+"| I/x/ ED/NOFILE/ I/w/ ED/LUDWIG/")
		require.True(t, ok, "message: %s", ft.Shown())
		frame.ClearHistory()
		return frame, ed, ft, func() {
			failing, _ := spans.find("ZZ")
			require.NoError(t, ed.Files().Files[failing.Frame.OutputFile].OsFile.Close())
		}
	}
	frame, ed, ft, failToSave := setUp()
	recorder = &recording{}
	trimmed := func() { assert.Equal(t, []string{"abx"}, frameText(frame)) }

	typeKeys(t, frame, ed, ft, "ab", ctrlA, `\>j`, "  ", ctrlA, failToSave, terminal.CloseKey, "ds", trimmed,
		`\edludwig`, enter, ctrlUnderscore, ctrlUnderscore, "z", ctrlA)
	typed, lines := resultOf(frame), recorder.script().lines()
	recorder = nil

	frame, ed, ft, _ = setUp()
	_, ok := runCommands(t, frame, ed, append(lines, "")...)
	assert.True(t, ok, "message: %s", ft.Shown())
	assert.Equal(t, typed, resultOf(frame))
	assert.Equal(t, "abxz", typed.text)
}
