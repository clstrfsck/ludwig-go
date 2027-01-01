// Tests of UL, which records what is typed into a frame.

package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

const (
	startFix = `\ulfix` + enter
	stopFix  = `\ul`
)

func spanFrame(name string) *Frame {
	span, found := spans.find(name)
	if !found {
		return nil
	}
	return span.Frame
}

// textOf returns the lines of the frame called name, or nil if there is none.
func textOf(name string) []string {
	frame := spanFrame(name)
	if frame == nil {
		return nil
	}
	return frameText(frame)
}

func TestLearn(t *testing.T) {
	bindUL := func(procedure string) frameSetUp {
		return func(t *testing.T, frame *Frame, ed *Editor, _ *fakeTerminal) {
			bindProcedure(t, frame, ed, boundKey, procedure)
		}
	}
	for _, tc := range []struct {
		name      string
		setUp     frameSetUp
		keys      []any
		fix       []string
		shown     []string
		recording bool // whether it still is afterwards
	}{
		{name: "Writes", keys: []any{startFix, "ab", ctrlA, `\a`, stopFix},
			fix: []string{"I/ab/", "A"}, shown: []string{"Recording into FIX.", "2 commands written into FIX."}},
		{name: "WritesOne", keys: []any{startFix, `\a`, stopFix},
			fix: []string{"A"}, shown: []string{"Recording into FIX.", "1 command written into FIX."}},
		{name: "CountsACommandOfSeveralLinesOnce", setUp: func(_ *testing.T, _ *Frame, _ *Editor, ft *fakeTerminal) {
			ft.pastes = []terminal.Paste{{Text: "one\ntwo"}}
		}, keys: []any{startFix, terminal.PasteKey, stopFix},
			fix: []string{"I/one", "two/"}, shown: []string{"Recording into FIX.", "Pasted 2 lines (6 characters).", "1 command written into FIX."}},
		{name: "DoesNotCountComments", keys: []any{"a", startFix, ctrlUnderscore, `\a`, stopFix},
			fix: []string{"! undid a change from before the recording", "A"}, shown: []string{"Recording into FIX.", "1 command written into FIX."}},
		{name: "NothingDone", keys: []any{startFix, stopFix},
			fix: nil, shown: []string{"Recording into FIX.", "No commands to write into FIX."}},
		{name: "OnlyComments", keys: []any{"a", startFix, ctrlUnderscore, stopFix},
			fix: nil, shown: []string{"Recording into FIX.", "No commands to write into FIX."}},
		{name: "ByAKeyThatStartsAndStops", setUp: bindUL("UL&&"), keys: []any{boundKey, "fix", enter, "a", boundKey},
			fix: []string{"I/a/"}, shown: []string{"Recording into FIX.", "1 command written into FIX."}},
		{name: "ByAKeyWithAPromptOfItsOwn", setUp: bindUL("UL&Where? &"), keys: []any{boundKey, "fix", enter, "a", boundKey},
			fix: []string{"I/a/"}, shown: []string{"Recording into FIX.", "1 command written into FIX."}},
		{name: "ByAKeyWithNoName", setUp: bindUL("UL//"), keys: []any{startFix, "a", boundKey},
			fix: []string{"I/a/"}, shown: []string{"Recording into FIX.", "1 command written into FIX."}},
		{name: "InTheNewCommandSet", setUp: func(*testing.T, *Frame, *Editor, *fakeTerminal) { loadCommands(false) },
			keys: []any{startFix, "a", `\al`, stopFix},
			fix:  []string{"TI/a/", "AL"}, shown: []string{"Recording into FIX.", "2 commands written into FIX."}},

		{name: "StoppedWhenNotRecording", keys: []any{`\ul`, enter},
			shown: []string{string(MsgNotRecording)}},
		{name: "StartedWhileRecording", setUp: bindUL("UL/other/"), keys: []any{startFix, "a", boundKey, `\a`},
			fix: []string{}, shown: []string{"Recording into FIX.", "Already recording into FIX."}, recording: true},
		{name: "StartedTwiceIsNotInTheScript", setUp: bindUL("UL/other/"), keys: []any{startFix, "a", boundKey, stopFix},
			fix: []string{"I/a/"}, shown: []string{"Recording into FIX.", "Already recording into FIX.", "1 command written into FIX."}},
		{name: "IntoAnExistingFrame", setUp: bindUL("UL/ludwig/"), keys: []any{boundKey},
			shown: []string{string(MsgFrameOfThatNameExists)}},
		{name: "IntoAnExistingSpan", setUp: bindUL("UL/fix/"), keys: []any{`\m`, `\a`, `\sdfix`, enter, boundKey},
			shown: []string{string(MsgSpanOfThatNameExists)}},
		{name: "GivenUpAtThePrompt", keys: []any{`\ulfix`, ctrlC}},

		{name: "InAKeysProcedure", setUp: bindUL("(UL/fix/)"), keys: []any{boundKey},
			shown: []string{string(MsgNotInAProcedure)}},
		{name: "StoppedInAKeysProcedure", setUp: bindUL("A UL&&"), keys: []any{startFix, boundKey, stopFix},
			fix: []string{"(A UL&&)[]"}, shown: []string{"Recording into FIX.", string(MsgNotInAProcedure), "1 command written into FIX."}},
		{name: "InAnExecutedString", keys: []any{`\^ul/fix/`, enter},
			shown: []string{string(MsgNotInAProcedure), "Stopped at line 1 of COMMAND: ul/fix/"}},
		{name: "InBrackets", keys: []any{`\(a ul`},
			shown: []string{string(MsgNotInAProcedure)}},

		{name: "GoesOnAfterAnInterrupt", keys: []any{startFix, "a", ctrlA, "b", ctrlC, `\g`, ctrlC, `\a`, stopFix},
			fix: []string{"I/a/", "A"}, shown: []string{"Recording into FIX.", "2 commands written into FIX."}},
		{name: "FrameCannotBeKilled", setUp: bindUL("EK/fix/"), keys: []any{startFix, "a", boundKey, stopFix},
			fix: []string{"I/a/"}, shown: []string{"Recording into FIX.", string(MsgFrameBeingRecorded), "1 command written into FIX."}},
		{name: "FrameCanBeKilledAfterwards", setUp: bindUL("EK/fix/"), keys: []any{startFix, "a", stopFix, boundKey},
			shown: []string{"Recording into FIX.", "1 command written into FIX."}},
		{name: "FrameHasTextMeanwhile", keys: []any{startFix, `\edfix`, enter, "! mine", ctrlA, `\er`, stopFix},
			fix: []string{"! mine", "ED/fix/", "I/! mine/", "ER"}, shown: []string{"Recording into FIX.", "3 commands written into FIX."}},

		{name: "Abandoned", keys: []any{startFix, "a", `\-ul`},
			shown: []string{"Recording into FIX.", "Recording into FIX abandoned."}},
		{name: "AbandonedAndStartedAgain", keys: []any{startFix, "a", `\-ul`, startFix, `\a`, stopFix},
			fix: []string{"A"}, shown: []string{"Recording into FIX.", "Recording into FIX abandoned.", "Recording into FIX.", "1 command written into FIX."}},
		{name: "AbandonedWithTextInTheFrame", keys: []any{startFix, `\edfix`, enter, "! mine", ctrlA, `\er`, `\-ul`},
			fix: []string{"! mine"}, shown: []string{"Recording into FIX.", "Recording into FIX abandoned."}},
		{name: "AbandonedInTheFrame", keys: []any{startFix, `\edfix`, enter, `\-ul`, `\er`},
			shown: []string{"Recording into FIX.", "Recording into FIX abandoned."}},
		{name: "AbandonedWhenNotRecording", keys: []any{`\-ul`},
			shown: []string{string(MsgNotRecording)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := recordedFrame(t, recordedText, recordable{setUp: tc.setUp})
			shown := shownMessages(t)

			typeKeys(t, frame, ed, ft, append(tc.keys, ctrlA)...)

			if tc.fix == nil {
				assert.Empty(t, textOf("FIX"))
			} else {
				assert.Equal(t, strings.Join(tc.fix, "\n"), strings.Join(textOf("FIX"), "\n"))
			}
			assert.Equal(t, tc.shown, *shown)
			assert.Equal(t, tc.recording, recorder != nil)
		})
	}
}

func TestLearnMakesTheFrameAtTheStart(t *testing.T) {
	frame, ed, ft := recordedFrame(t, recordedText, recordable{})

	typeKeys(t, frame, ed, ft, startFix, func() { assert.NotNil(t, spanFrame("FIX")); ft.Type(1) })
}

func TestLearnAbandonedRemovesItsFrame(t *testing.T) {
	frame, ed, ft := recordedFrame(t, recordedText, recordable{})

	typeKeys(t, frame, ed, ft, startFix, "a", `\-ul`, ctrlA)

	assert.Nil(t, spanFrame("FIX"))
	assert.Nil(t, recorder)
}

func TestLearnInBatchMode(t *testing.T) {
	frame, ed, _ := recordedFrame(t, recordedText, recordable{})
	terminal.LudwigMode = terminal.LudwigBatch
	shown := shownMessages(t)

	_, ok := ed.Execute(frame, CmdUserLearn, LeadParamNone, 1, literalTpar("fix"), false)

	assert.False(t, ok)
	assert.Equal(t, []string{string(MsgScreenModeOnly)}, *shown)
	assert.Nil(t, spanFrame("FIX"))
}

func TestLearnedProcedureRuns(t *testing.T) {
	frame, ed, ft := recordedFrame(t, recordedText, recordable{})

	typeKeys(t, frame, ed, ft, startFix, `\gfoo`, enter, "y", `\-3d`, "bar", stopFix, `\exfix`, enter)

	assert.Equal(t, "a bar b|bar foo c|third line|last foo", resultOf(frame).text)
}

func TestWritingAProcedureCanBeUndone(t *testing.T) {
	frame, ed, ft := recordedFrame(t, recordedText, recordable{})

	typeKeys(t, frame, ed, ft, startFix, `\a`, `\a`, `\d`, stopFix, `\edfix`, enter, func() {
		fix := spanFrame("FIX")
		assert.Equal(t, markPlace{1, 1}, placeOf(fix.Dot))
		assert.True(t, fix.TextModified)
		ft.TypeString(ctrlUnderscore)
	}, ctrlA)

	assert.Empty(t, textOf("FIX"))
}

func TestLearnStoppedInTheFrameItWrites(t *testing.T) {
	frame, ed, ft := recordedFrame(t, recordedText, recordable{})

	typeKeys(t, frame, ed, ft, startFix, `\edfix`, enter, stopFix, `\er`, "x", ctrlA)

	assert.Equal(t, []string{"ED/fix/"}, textOf("FIX"))
	assert.Equal(t, "xa foo b|foo foo c|third line|last foo", resultOf(frame).text)
}

func TestStatusSaysThatItIsRecording(t *testing.T) {
	frame, ed, ft := recordedFrame(t, recordedText, recordable{})
	shown := shownMessages(t)

	typeKeys(t, frame, ed, ft, startFix, `\es`, stopFix, `\es`)

	const status = "Frame LUDWIG, no file: line 1, column 1, unmodified, insert"
	assert.Contains(t, *shown, status+", recording")
	assert.Contains(t, *shown, status)
	assert.Equal(t, []string{"ES"}, textOf("FIX"))
}

func TestHelpWithANameForARecording(t *testing.T) {
	commandFrame(t)
	help := helpFor(frameToMake)

	assert.Equal(t, "That name is in use", help.Check("ludwig"))
	assert.Empty(t, help.Check("fix"))
	assert.Equal(t, "New frame", help.matches("fix", "fix").effect)
	assert.Empty(t, help.matches("l", "l").names)
}

func TestRecordingKeysInBracketsThatAreNotCharacters(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "ReturnInAParameter", keys: []any{"\\(i/a\rb/)"},
			want: []string{"(i/a\rb/)"},
			text: "a\rba foo b|foo foo c|third line|last foo"},
		{name: "ReturnAsACommand", keys: []any{"\\(a\rd)"},
			want: []string{"(aZCd)"},
			text: "a foo b|foo foo c|hird line|last foo"},
		{name: "LineFeedAndTabInAParameter", keys: []any{"\\(i/a\nb\tc/)"},
			want: []string{"(i/a b c/)"},
			text: "a b ca foo b|foo foo c|third line|last foo"},
	})
}

func TestReturnInBracketsStaysOnOneLineOfTheFrame(t *testing.T) {
	frame, ed, ft := recordedFrame(t, recordedText, recordable{})

	typeKeys(t, frame, ed, ft, startFix, "\\(i/a\rb/)", stopFix)

	assert.Equal(t, []string{"(i/a\rb/)"}, textOf("FIX"))
}

func TestLinesOfAScriptFitInAFrame(t *testing.T) {
	commandFrame(t)
	full := strings.Repeat("x", text.MaxStrLen)
	insert := func(kind actionKind, text string) action {
		return action{kind: kind, command: CmdInsertText, text: text}
	}
	half := full[:text.MaxStrLen/2]
	for _, tc := range []struct {
		name string
		do   action
		want script
	}{
		{"AsLongAsFits", insert(typing, full[3:]), script{"I/" + full[3:] + "/"}},
		{"TypedText", insert(typing, full), script{"I/" + half + "/", "I/" + half + "/"}},
		{"ALongFirstLineOfAPaste", insert(pasting, full+"\ny"), script{"I/" + half + "x/", "I/" + half[1:] + "\ny/"}},
		{"AKeysProcedure", procedureAction("(" + full + ")"), script{"(\n" + full + "\n)"}},
		{"AProcedureThatFailed", action{kind: procedure, count: 1, text: "(" + full[2:] + ")", failed: true},
			script{"(\n" + full[2:] + "\n)[]"}},
		{"AParameter", action{command: CmdGet, rept: LeadParamNone, count: 1, params: newParams(full)},
			script{("! too long to write: G/" + full)[:text.MaxStrLen]}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.do.written()
			assert.True(t, tc.want.String() == got.String(), "the text differs")
			assert.Equal(t, tc.want.commandCount(), got.commandCount())
			for _, line := range got.lines() {
				assert.LessOrEqual(t, textLen(line), text.MaxStrLen)
			}
		})
	}
}

func TestALongCommandLineIsSplitBetweenCommands(t *testing.T) {
	frame, ed, ft := recordedFrame(t, recordedText, recordable{})
	insert := "i/" + strings.Repeat("y", 12000) + "/ "

	typeKeys(t, frame, ed, ft, startFix, `\(`+insert+insert+"a "+insert+"d)", stopFix)

	got := textOf("FIX")
	require.Len(t, got, 2)
	assert.True(t, got[0] == "("+insert+insert+"a ", "the first line differs")
	assert.True(t, got[1] == insert+"d)", "the second line differs")
}
