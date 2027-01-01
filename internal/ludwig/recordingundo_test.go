// Tests that what is kept of a step that is undone, or came after one, does as it did when typed.

package ludwig

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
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

// withTarget gives a search with no target of its own one to look for.
func withTarget(t *testing.T, frame *Frame, ed *Editor, _ *fakeTerminal) {
	t.Helper()
	_, ok := runCommands(t, frame, ed, "0G/last/")
	assert.True(t, ok)
}

// undoRecordable is a sequence whose script must do the same, however that is written.
type undoRecordable struct {
	name  string
	setUp frameSetUp
	at    markPlace
	keys  []any
	// undoMoves is set if undoing or redoing leaves marks or spans elsewhere than the script
	// does, as it does not put them back. They are then not compared.
	undoMoves bool
}

// frameNow is what a script has to leave in a frame as typing did.
type frameNow struct {
	recordedResult
	marks       map[int]markPlace
	returnsTo   string
	left, right int
	tabs        string
	options     text.FrameOptions
}

// sessionNow describes every frame but the editor's own, and every span. It leaves out the
// Equals mark, which a script leaves elsewhere if nothing uses it.
func sessionNow() map[string]any {
	found := map[string]any{}
	for span := range spans.frames() {
		switch span.Name {
		case CommandFrameName, "HEAP", "OOPS":
			continue
		}
		f := span.Frame
		now := frameNow{recordedResult: resultOf(f), marks: map[int]markPlace{}, left: f.MarginLeft, right: f.MarginRight,
			tabs: fmt.Sprint(f.TabStops), options: f.Options}
		for nr := 1; nr <= text.MaxUserMarkNumber; nr++ {
			if f.Marks[nr] != nil {
				now.marks[nr] = placeOf(f.Marks[nr])
			}
		}
		if f.ReturnFrame != nil {
			now.returnsTo = f.ReturnFrame.Span.Name
		}
		found["frame "+span.Name] = now
	}
	for key := ' '; key <= '~'; key++ {
		if b := CmdTable.binding(int(key)); b.Command == CmdExtended {
			found["key "+string(key)] = b.Procedure
		} else {
			found["key "+string(key)] = fmt.Sprint(b.Command, b.Rep, b.count())
		}
	}
	for span := range spans.all() {
		if span.Frame == nil {
			in := frameOf(span.MarkOne.Line.Frame()).Span.Name
			if in == "HEAP" {
				found["span "+span.Name] = in
			} else {
				found["span "+span.Name] = []any{in, placeOf(span.MarkOne), placeOf(span.MarkTwo)}
			}
		}
	}
	return found
}

func withoutMarks(session map[string]any) map[string]any {
	without := map[string]any{}
	for name, now := range session {
		if frame, ok := now.(frameNow); ok {
			frame.marks = nil
			now = frame
		} else if strings.HasPrefix(name, "span ") {
			now = nil
		}
		without[name] = now
	}
	return without
}

// checkUndoRecordings checks that running the script leaves every frame and span as typing did.
func checkUndoRecordings(t *testing.T, tests []undoRecordable) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := recordable{setUp: tc.setUp, at: tc.at}
			var typed map[string]any
			var lines []string
			t.Run("Typed", func(t *testing.T) {
				frame, ed, ft := recordedFrame(t, recordedText, rec)
				recorder = &recording{}
				typeKeys(t, frame, ed, ft, append(tc.keys, ctrlA)...)
				typed, lines = sessionNow(), recorder.script().lines()
			})
			t.Run("Run", func(t *testing.T) {
				frame, ed, ft := recordedFrame(t, recordedText, rec)
				Screen.Fixup(frame)
				text.BeginStep(frame.Frame)
				terminal.ClearInterrupt()
				_, ok := runCommands(t, frame, ed, append(lines, "")...)
				text.EndStep()
				assert.True(t, ok || onlyComments(strings.Join(lines, "\n")), "message: %s", ft.Shown())
				ran := sessionNow()
				if tc.undoMoves {
					typed, ran = withoutMarks(typed), withoutMarks(ran)
				}
				assert.Equal(t, typed, ran)
				if t.Failed() {
					t.Logf("script: %q", lines)
				}
			})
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
		{name: "EqualsUsedBetweenUndoingAndRedoing", undoMoves: true, keys: []any{"abc", ctrlUnderscore, `\=sdsp`, enter, ctrlY, `\scsp`, enter, "z"}},
		{name: "AMarginAtDot", keys: []any{`\(2a 3j d {)`, ctrlUnderscore, enter, "z"}},
		{name: "AMarginByEP", keys: []any{`\(2a 3j d ep/m=(.,30)/)`, ctrlUnderscore, `\sl`, "z"}},
		{name: "AKey", keys: []any{`\(d uk/#/a i'x'/)`, ctrlUnderscore, `\#`}},
		{name: "ASpanInTheHeap", keys: []any{`\(d sa/n/foo/)`, ctrlUnderscore, `\scn`, enter}},
		{name: "ASpanThatIsAssigned", undoMoves: true, keys: []any{`\m`, `\2j`, `\sdn`, enter, `\san`, enter, "foo", enter, ctrlUnderscore, `\>a`}},
		{name: "AFrameKilled", setUp: withFrameFoo, keys: []any{`\(d ek/foo/)`, ctrlUnderscore, `\edfoo`, enter, "z"}},
		{name: "AFrameMadeAndKilled", keys: []any{`\(d ed/b/ ed/ludwig/ ek/b/)`, ctrlUnderscore, "z"}},
		{name: "ASettingThatFailed", keys: []any{`\(d [ep/o=9/ [] ] 2m)`, ctrlUnderscore, `\@2d`, "z"}},
		{name: "AnEditElsewhereThatStartedLowerDown", setUp: withFrameFoo, keys: []any{"abc", click(1, 3), `\(ed/foo/ 2a d ed/ludwig/ a)`, ctrlUnderscore, "z"}},
		{name: "AnEditElsewhereFromALineThatIsGone", setUp: both(newLine, withFrameFoo), at: markPlace{4, 1}, keys: []any{enter, downKey, `\(ed/foo/ 2a d er)`, ctrlUnderscore, "z"}},
		{name: "AnEditElsewhereRedone", setUp: withFrameFoo, keys: []any{`\(d ed/foo/ d er)`, `\(ed/foo/ a d er)`, ctrlUnderscore, ctrlY, "z"}},
		{name: "ASpanAssignedAtItsPrompts", keys: []any{"abc", `\sa`, "n", enter, "foo", enter, ctrlUnderscore, `\scn`, enter}},
		{name: "ASpanDeletedAtItsPrompt", setUp: withSpan("sp", "S"), keys: []any{"abc", `\-sd`, "sp", enter, ctrlUnderscore}},
		{name: "ASpanDeletedInAProcedure", setUp: withSpan("sp", "S"), keys: []any{"abc", `\(d -sd/sp/)`, ctrlUnderscore}},
		{name: "ASpanMadeAndDeleted", keys: []any{"abc", `\(m a =sd/q/ -sd/q/)`, ctrlUnderscore}},
		{name: "AMarkSetBetweenRedoing", keys: []any{`\sl`, `\2j`, "def", ctrlUnderscore, ctrlUnderscore, ctrlY, `\5m`, ctrlY}},
		{name: "AMarginByEPWithSpaces", keys: []any{`\(2a 3j d ep/m = (.,30)/)`, ctrlUnderscore, `\sl`, "z"}},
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

// withLongFrameFoo makes frame FOO, with ten lines, Dot on the first and span SP on the last.
func withLongFrameFoo(t *testing.T, frame *Frame, ed *Editor, _ *fakeTerminal) {
	t.Helper()
	_, ok := runCommands(t, frame, ed, "ED/foo/ 9(I/line/ SL) I/last/ <J M >J @1SD/sp/ <A ER")
	assert.True(t, ok)
}

// withOtherToReturnTo makes ER go from the frame to OTHER.
func withOtherToReturnTo(t *testing.T, frame *Frame, ed *Editor, _ *fakeTerminal) {
	t.Helper()
	_, ok := runCommands(t, frame, ed, "ED/other/ ED/ludwig/")
	assert.True(t, ok)
}

func TestRecordingWhatUndoKeepsInSeveralFrames(t *testing.T) {
	fromOther := both(withFrameFoo, withOtherToReturnTo)
	checkUndoRecordings(t, []undoRecordable{
		{name: "WhereERGoes", setUp: fromOther, keys: []any{"abc", `\(ed/foo/ 2m er)`, ctrlUnderscore, `\er`, "x"}},
		{name: "WhereERGoesAfterED", setUp: fromOther, keys: []any{"abc", `\(ed/foo/ 2m ed/ludwig/)`, ctrlUnderscore, `\er`, "x"}},
		{name: "WhereERGoesAfterAnEditElsewhere", setUp: fromOther,
			keys: []any{`\edfoo`, enter, "abc", ctrlA, `\er`, `\(2a d ed/foo/ a er)`, `\edfoo`, enter, ctrlUnderscore, `\er`, `\er`, "x"}},
		{name: "WhereERGoesAfterAnInterrupt", setUp: fromOther, keys: []any{`\(ed/foo/ 2a er v&Sure? &)`, ctrlC, `\er`, "x"}},
		{name: "WhereERGoesAfterAQuit", setUp: both(withInputFile, withFrameFoo),
			keys: []any{`\edfoo`, enter, `\edludwig`, enter, "x", `\edother`, enter, `\q`, "n", `\er`, "x"}},
		{name: "WhereERGoesAfterAQuitInAProcedure", setUp: both(withInputFile, withFrameFoo),
			keys: []any{`\edfoo`, enter, `\edludwig`, enter, "x", `\edother`, enter, `\(ed/foo/ 2a q)`, "n", `\er`, "x"}},
		{name: "AMarkAfterSJ", setUp: withLongFrameFoo, keys: []any{"abc", `\(sj/sp/ 2m er)`, ctrlUnderscore}},
		{name: "AfterEndingWithSJ", setUp: withLongFrameFoo, keys: []any{"abc", `\(2m sj/sp/)`, `\er`, ctrlUnderscore}},
		{name: "AfterAnInterruptedSJ", setUp: withLongFrameFoo, keys: []any{`\(sj/sp/ v&Sure? &)`, ctrlC}},
		{name: "AfterAQuitAfterSJ", setUp: both(withInputFile, withLongFrameFoo), keys: []any{"x", `\(sj/sp/ q)`, "n", "z"}},
		{name: "AKeyBoundInBoth", setUp: withFrameFoo, keys: []any{"abc", `\(ed/foo/ uk/#/a/ ed/ludwig/ uk/#/d/)`, ctrlUnderscore}},
		{name: "ASpanSetInBoth", setUp: withFrameFoo, keys: []any{"abc", `\(m a =sd/q/ ed/foo/ m a =sd/q/ er)`, ctrlUnderscore}},
		{name: "ARoundTripRepeated", setUp: withFrameFoo, keys: []any{"abc", `\3(ed/foo/ uk/#/a/ a ed/ludwig/ uk/#/d/ 2m)`, ctrlUnderscore}},
	})
}

func TestRecordingARoundTripRepeatedIsWrittenOnce(t *testing.T) {
	assert.Equal(t, []string{"ED/FOO/", "2M", "ER"},
		recordedScript(t, withFrameFoo, "abc", `\100(ed/foo/ 2m er)`, ctrlUnderscore))
}

func TestRecordingWhatMovedInAFrameBeforeUndoingThere(t *testing.T) {
	inFoo := []any{`\edfoo`, enter, "abc", ctrlA, `\a`, `\edludwig`, enter}
	checkUndoRecordings(t, []undoRecordable{
		{name: "ASpanJumpedTo", setUp: withLongFrameFoo, keys: append(slices.Clone(inFoo), `\sjsp`, enter, ctrlUnderscore, "x")},
		{name: "ASpanJumpedToThenRedoing", setUp: withLongFrameFoo,
			keys: append(slices.Clone(inFoo), `\sjsp`, enter, ctrlUnderscore, ctrlY, "x")},
		{name: "AQuitDeclined", setUp: both(withLongFrameFoo, withFooToAskAbout),
			keys: append(slices.Clone(inFoo), `\q`, "n", ctrlUnderscore, "x")},
		{name: "AQuitDeclinedWhereDotWas", setUp: both(withLongFrameFoo, withFooToAskAbout),
			keys: []any{`\edfoo`, enter, `\2a`, `\(d 2a)`, "abc", ctrlA, `\edludwig`, enter, `\q`, "n", `\2uu`, "x"}},
		{name: "AQuitDeclinedInTheSameFrame", setUp: withInputFile, keys: []any{`\2a`, `\(d 2j)`, `\(a q)`, "n", ctrlUnderscore, "x"}},
		{name: "ACloseCancelled", setUp: withInputFile,
			keys: []any{`\2a`, "abc", ctrlA, `\a`, `\edother`, enter, terminal.CloseKey, "c", ctrlUnderscore, "x"}},
		{name: "AFrameEdited", setUp: withLongFrameFoo, keys: append(slices.Clone(inFoo), `\edfoo`, enter, ctrlUnderscore, "x")},
	})
}

// TestRecordingTypingRedoneAfterReadingAFile checks that typing that made a line of its own
// still does in the script, though that has a file to go in front of.
func TestRecordingTypingRedoneAfterReadingAFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "a.txt")
	writeFile(t, file, "x\n")
	inEmpty := func(keys ...any) []any { return append([]any{`\edq1`, enter}, keys...) }
	for _, tc := range []struct {
		name string
		keys []any
	}{
		{"Input", inEmpty("x", ctrlA, ctrlUnderscore, `\fi`, file, enter, ctrlY, "y")},
		{"Edit", inEmpty("x", ctrlA, ctrlUnderscore, `\fe`, file, enter, ctrlY, "y")},
		{"Paste", inEmpty(terminal.Paste{Text: "p\nq"}, ctrlUnderscore, `\fi`, file, enter, ctrlY, "y")},
		{"RedoneTwice", inEmpty("x", ctrlA, ctrlUnderscore, `\fi`, file, enter, ctrlY, ctrlUnderscore, ctrlY, "y")},
		{"SeveralLines", inEmpty("abc", ctrlA, enter, "de", ctrlA, ctrlUnderscore, ctrlUnderscore, ctrlUnderscore, `\fi`, file, enter, ctrlY, ctrlY, ctrlY, "y")},
		{"AfterOtherText", []any{"q", ctrlA, `\>a`, "x", ctrlA, `\2uu`, `\fi`, file, enter, `\-2uu`, "y"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := recordedFrame(t, recordedText, recordable{})
			closeFilesAfter(t, ed.Files())
			recorder = &recording{}
			typeKeys(t, frame, ed, ft, append(tc.keys, ctrlA)...)
			typed, lines := sessionNow(), recorder.script().lines()

			frame, ed, ft = recordedFrame(t, recordedText, recordable{})
			closeFilesAfter(t, ed.Files())
			_, ok := runCommands(t, frame, ed, append(lines, "")...)

			assert.True(t, ok, "message: %s", ft.Shown())
			assert.Equal(t, typed, sessionNow(), "script: %q", lines)
		})
	}
}

// TestRecordingWhereERGoesAfterGoingUpAnOldLink checks that going to a frame for a question
// leaves ER leading where it did from each frame, though that was set before the recording.
func TestRecordingWhereERGoesAfterGoingUpAnOldLink(t *testing.T) {
	commands := func(line string) frameSetUp {
		return func(t *testing.T, frame *Frame, ed *Editor, _ *fakeTerminal) {
			_, ok := runCommands(t, frame, ed, line)
			require.True(t, ok)
		}
	}
	unsaved := func(name string) []any {
		return []any{func() {
			for span := range spans.frames() {
				span.Frame.TextModified = false
			}
			span, _ := spans.find(name)
			span.Frame.InputFile = 1
			span.Frame.ModifiedAtDot()
		}}
	}
	inARing := both(withFrameFoo, commands("ED/bar/ I/bar/ ED/foo/ ED/ludwig/"))
	outsideARing := both(withFrameFoo, commands("ED/bar/ I/bar/ ED/foo/ ED/bar/"))
	checkUndoRecordings(t, []undoRecordable{
		{name: "AQuitDeclined", setUp: inARing, keys: append(unsaved("FOO"), `\q`, "n", `\er`, "z")},
		{name: "ACloseCancelled", setUp: inARing, keys: append(unsaved("FOO"), terminal.CloseKey, "c", `\er`, "z")},
		{name: "ThenAProcedure", setUp: inARing, keys: append(unsaved("FOO"), `\q`, "n", `\(er d er a)`, "z")},
		{name: "IntoARing", setUp: outsideARing, keys: append(unsaved("FOO"), `\q`, "n", `\2er`, "z")},
	})
}

func frameNamed(t *testing.T, name string) *Frame {
	t.Helper()
	span, found := spans.find(name)
	require.True(t, found)
	return span.Frame
}

// TestRecordingAProcedureThatHadNoEqualsMarkInAReadOnlyFrame checks that the script says that it
// cannot take the mark away, and goes on in the same frame with nothing of its own left over.
func TestRecordingAProcedureThatHadNoEqualsMarkInAReadOnlyFrame(t *testing.T) {
	readOnlyFoo := both(withLongFrameFoo, func(t *testing.T, _ *Frame, _ *Editor, _ *fakeTerminal) {
		frameNamed(t, "FOO").Options.Set(text.OptReadOnly)
	})
	readOnlyLudwig := both(withInputFile, withOption(text.OptReadOnly))
	unsaved := func() {
		frame := frameNamed(t, DefaultFrameName)
		frame.ModifiedAt(frame.FirstLine(), 2)
	}
	sKeyRebound := func(t *testing.T, frame *Frame, ed *Editor, _ *fakeTerminal) {
		_, ok := runCommands(t, frame, ed, "UK/s/A/")
		require.True(t, ok)
	}
	for _, tc := range []undoRecordable{
		{name: "AfterAnInterrupt", setUp: readOnlyFoo, keys: []any{`\(sj/sp/ v&Sure? &)`, ctrlC, `\(=j a)`, `\2m`}},
		{name: "AfterAQuit", setUp: readOnlyLudwig, at: markPlace{3, 2}, keys: []any{unsaved, `\(q)`, "n", `\(=j a)`, `\2m`}},
		{name: "AfterAQuitWithSRebound", setUp: both(readOnlyLudwig, sKeyRebound), at: markPlace{3, 2},
			keys: []any{unsaved, `\(q)`, "n", `\(=j a)`, `\2m`}},
		{name: "WhereERLedNowhereUntilAfterAnUndo", setUp: both(withFrameFoo, withOption(text.OptReadOnly)), at: markPlace{3, 2},
			keys: []any{`\(ed/foo/ d)`, ctrlUnderscore, `\edludwig`, enter, `\(=j a)`, `\2m`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := recordable{setUp: tc.setUp, at: tc.at}
			frame, ed, ft := recordedFrame(t, recordedText, rec)
			recorder = &recording{}
			typeKeys(t, frame, ed, ft, append(tc.keys, ctrlA)...)
			ended := Screen.Frame.Span.Name
			typed, lines := sessionNow(), recorder.script().lines()
			assert.Contains(t, lines, "! no way to take the Equals mark away in a read-only frame")

			terminal.ClearInterrupt()
			frame, ed, ft = recordedFrame(t, recordedText, rec)
			ran, ok := runCommands(t, frame, ed, append(lines, "")...)

			assert.True(t, ok, "message: %s", ft.Shown())
			assert.Equal(t, ended, ran.Span.Name)
			assert.ElementsMatch(t, slices.Collect(maps.Keys(typed)), slices.Collect(maps.Keys(sessionNow())), "script: %q", lines)
		})
	}
}

// TestRecordingLeavesAFrameNamedNowhereAlone checks that a script that makes ER lead nowhere
// does not do that with a frame of the user's, which may not have been there when it was recorded.
func TestRecordingLeavesAFrameNamedNowhereAlone(t *testing.T) {
	rec := recordable{setUp: both(withInputFile, withFrameFoo)}
	inFoo := func(before string) (*Frame, *Editor, *fakeTerminal) {
		frame, ed, ft := recordedFrame(t, recordedText, rec)
		frame.ModifiedAtDot()
		foo, ok := runCommands(t, frame, ed, before+"ED/foo/")
		require.True(t, ok)
		return foo, ed, ft
	}
	frame, ed, ft := inFoo("")
	recorder = &recording{}
	typeKeys(t, frame, ed, ft, `\q`, "n", `\(er d)`, ctrlA)
	lines := recorder.script().lines()
	require.Contains(t, strings.Join(lines, "\n"), "EK/", "nothing was killed")

	frame, ed, ft = inFoo("ED/nowhere/ I/mine/ ED/ludwig/ ")
	_, ok := runCommands(t, frame, ed, append(lines, "")...)

	assert.True(t, ok, "message: %s", ft.Shown())
	assert.Equal(t, []string{"mine"}, frameText(frameNamed(t, "NOWHERE")), "script: %q", lines)
}

func TestRecordingWhatJoiningLinesLeaves(t *testing.T) {
	newLine := withOption(text.OptNewLine)
	checkUndoRecordings(t, []undoRecordable{
		{name: "NoMark", setUp: newLine, at: markPlace{2, 1}, keys: []any{rubKey, "x"}},
		{name: "AMarkThatIsInUse", setUp: newLine, at: markPlace{1, 2}, keys: []any{`\9m`, click(1, 2), rubKey, "x"}},
	})
}

func TestRecordingTypingInterruptedOnTheNullLine(t *testing.T) {
	checkUndoRecordings(t, []undoRecordable{
		{name: "ThenTyping", at: markPlace{5, 3}, keys: []any{"w", ctrlC, "x"}},
		{name: "ThenGoingToTheEnd", at: markPlace{5, 3}, keys: []any{"w", ctrlC, `\>a`, "x"}},
		{name: "ThenDeletingTheLine", at: markPlace{5, 1}, keys: []any{"w", ctrlC, ctrlK, "x"}},
	})
}

// withFooToAskAbout makes frame FOO one that quitting asks about.
func withFooToAskAbout(t *testing.T, _ *Frame, _ *Editor, _ *fakeTerminal) {
	t.Helper()
	foo, found := spans.find("FOO")
	require.True(t, found)
	foo.Frame.InputFile = 1
}

func TestRecordingAProcedureThatHadNoEqualsMark(t *testing.T) {
	checkUndoRecordings(t, []undoRecordable{
		{name: "AfterATab", setUp: withOption(text.OptTabKeyInserts), at: markPlace{4, 3}, keys: []any{tab, `\(=d 2m)`, "x"}},
		{name: "AfterJoiningLines", setUp: withOption(text.OptNewLine), at: markPlace{4, 1}, keys: []any{rubKey, `\(=d 2m)`, "x"}},
		{name: "AfterAClickAndJoiningLines", setUp: withOption(text.OptNewLine), at: markPlace{3, 3}, keys: []any{click(1, 3), rubKey, `\(=d 2m)`, "x"}},
		{name: "AfterAnUndo", keys: []any{click(3, 2), `\(d {)`, ctrlUnderscore, `\(=d 2m)`, "x"}},
		{name: "AfterAnUndoInAnotherFrame", setUp: withFrameFoo, keys: []any{`\(ed/foo/ 2a d)`, ctrlUnderscore, `\(=d 2m)`, "x"}},
		{name: "AfterAnInterruptedSJ", setUp: withLongFrameFoo, keys: []any{`\(sj/sp/ v&Sure? &)`, ctrlC, `\(=d 2m)`, "x"}},
		{name: "AfterAnUndoneSJ", setUp: withLongFrameFoo, keys: []any{`\(d sj/sp/)`, `\edludwig`, enter, ctrlUnderscore, `\edfoo`, enter, `\(=d 2m)`, "x"}},
		{name: "AfterAQuitDeclinedAfterSJ", setUp: both(withLongFrameFoo, withFooToAskAbout),
			keys: []any{`\(sj/sp/ q)`, "n", `\(=d 2m)`, "x"}},
	})
}

func TestRecordingTheTargetOfAnEarlierSearch(t *testing.T) {
	const again = `\(g// 2d)`
	checkUndoRecordings(t, []undoRecordable{
		{name: "ThatWasGivenUp", keys: []any{`\gfoo`, enter, "nq", again}},
		{name: "ThatFoundNothing", keys: []any{`\gfoo`, enter, "y", `\gnone`, enter, `\(g//[:d])`}},
		{name: "ThatWasUndone", keys: []any{`\(g/oo/ d)`, ctrlUnderscore, again}},
		{name: "ThatWasRedone", keys: []any{`\(g/oo/ d)`, ctrlUnderscore, ctrlY, again}},
		{name: "ThatReplacePassedOver", setUp: withTarget, keys: []any{`\2rfoo`, enter, "ba", enter, "nyq", again}},
		{name: "ThatReplaceGaveUp", keys: []any{`\rfoo`, enter, "ba", enter, "q", `\(r//x/)`, "x"}},
		{name: "ThatCameBetweenUndos", setUp: withTarget,
			keys: []any{"abc", ctrlA, `\a`, "def", ctrlUnderscore, `\gfoo`, enter, "y", ctrlUnderscore, again}},
	})
}

func TestRecordingWhatRedoingComesBefore(t *testing.T) {
	checkUndoRecordings(t, []undoRecordable{
		{name: "AKeyBoundSince", keys: []any{`\(d uk/~/i'u'/)`, ctrlUnderscore, `\uk~`, enter, "2a", enter, ctrlY, `\~`}},
		{name: "AFrameLeftSince", setUp: withFrameFoo, at: markPlace{2, 3},
			keys: []any{`\(a 2d [3a] )`, `\edfoo`, enter, `\(er d)`, `\>uu`, `\-2uu`, "x"}},
		{name: "AMarkSetInAnotherFrameSince", setUp: withFrameFoo, undoMoves: true,
			keys: []any{`\(d ed/foo/ d er)`, `\(ed/foo/ 2a d ed/ludwig/ 3a)`, `\(er 2m)`, ctrlUnderscore, ctrlUnderscore, `\-2uu`, "x"}},
		{name: "TypingInAFrameThatAProcedureWentTo", setUp: withFrameFoo,
			keys: []any{`\(ed/foo/ d 2a)`, "ab", ctrlA, `\2uu`, `\-2uu`, "x"}},
	})
}

func TestRecordingWhatUndoingLeftNoPlaceFor(t *testing.T) {
	atTheEnd := markPlace{5, 1}
	checkUndoRecordings(t, []undoRecordable{
		{name: "AMarkTakenAway", at: atTheEnd, keys: []any{`\epo=f`, enter, enter, `\2m`, `\-2m`, ctrlUnderscore, "x"}},
		{name: "ALineThatWasAdded", at: atTheEnd,
			keys: []any{`\epk=i`, enter, enter, `\i`, `\(d uk/~/i'u'/)`, `\>uu`, `\(2a d ep/t = t/)`, "x"}},
		{name: "ADragUndoneAndRedone", at: atTheEnd, keys: []any{dragFrom(2, 1), dragTo(5, 1), terminal.Paste{Text: "P"}, rubKey,
			dragFrom(2, 1), dragTo(4, 1), `\>uu`, `\-2uu`, `\yd`, "x"}},
		{name: "AProcedureThatStoppedThen", setUp: withFrameFoo, at: markPlace{1, 4},
			keys: []any{ctrlK, `\(ed/foo/ 2a d ed/ludwig/ 3a)`, ctrlUnderscore, "x"}},
		{name: "AProcedureThatStoppedThenAfterAMark", setUp: withFrameFoo,
			keys: []any{ctrlK, `\(ed/foo/ uk/#/a/ ed/ludwig/ m)`, `\(ed/foo/ 2a d ed/ludwig/ 3a)`, ctrlUnderscore, "x"}},
		{name: "AnEditElsewhereUndoneToo", setUp: withOption(text.OptNewLine), at: markPlace{1, 2},
			keys: []any{enter, `\(ed/b/ i/w/ ed/ludwig/)`, ctrlUnderscore, `\er`, ctrlUnderscore, "x"}},
	})
}
