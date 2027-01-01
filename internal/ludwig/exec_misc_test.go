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

func TestDumpFailsAsNotImplemented(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one")

	frame, ok := runCommands(t, frame, ed, "~D")

	assert.False(t, ok)
	assert.Equal(t, MsgNotImplemented, ft.Shown())
	assert.Equal(t, []string{"one"}, frameText(frame))
}

func TestCommandModeCommand(t *testing.T) {
	for _, tc := range []struct {
		name, commands   string
		mode, previous   keyboardMode
		ok               bool
		after, remembers keyboardMode
		want             string
	}{
		{"OnFromInsertMode", `-\`, modeInsert, modeOvertype, true, modeCommand, modeInsert, "one"},
		{"OnFromOvertypeMode", `-\`, modeOvertype, modeInsert, true, modeCommand, modeOvertype, "one"},
		{"OnAlready", `-\`, modeCommand, modeOvertype, false, modeCommand, modeOvertype, "one"},
		{"BackToInsertMode", `\`, modeCommand, modeInsert, true, modeInsert, modeInsert, "one"},
		{"BackToOvertypeMode", `\`, modeCommand, modeOvertype, true, modeOvertype, modeOvertype, "one"},
		{"IntroducerInInsertMode", `\`, modeInsert, modeInsert, true, modeInsert, modeInsert, `\one`},
		{"IntroducerInOvertypeMode", `\`, modeOvertype, modeInsert, true, modeOvertype, modeInsert, `\ne`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, "one")
			editMode, previousMode = tc.mode, tc.previous

			_, ok := runCommands(t, frame, ed, tc.commands)

			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.after, editMode)
			assert.Equal(t, tc.remembers, previousMode)
			assert.Equal(t, []string{tc.want}, frameText(frame))
		})
	}
}

func TestTypingTheIntroducer(t *testing.T) {
	const functionKey = terminal.SpecialKeyBase
	for _, tc := range []struct {
		name, commands string
		introducer     int
		ok             bool
		want           string
		message        text.Error
	}{
		{"UC", "UC", '\\', true, `\one`, ""},
		{"UCUnprintable", "UC", functionKey, false, "one", MsgNonprintableIntroducer},
		{"Unprintable", `\`, functionKey, false, "one", MsgNonprintableIntroducer},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, "one")
			CommandIntroducer = tc.introducer

			_, ok := runCommands(t, frame, ed, tc.commands)

			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, []string{tc.want}, frameText(frame))
			assert.Equal(t, tc.message, ft.Shown())
		})
	}
}

func TestCommandsRefusedInBatchMode(t *testing.T) {
	for _, tc := range []struct {
		command string
		want    text.Error
	}{
		{"H'0'", MsgInteractiveModeOnly},
		{"UP", MsgInteractiveModeOnly},
		{"US", MsgInteractiveModeOnly},
		{`\`, MsgScreenModeOnly},
		{"UC", MsgScreenModeOnly},
		{"UK/x/I'y'/", MsgScreenModeOnly},
	} {
		t.Run(tc.command, func(t *testing.T) {
			t.Setenv("SHELL", "/none")
			frame, ed, _ := commandFrame(t, "one")
			terminal.LudwigMode = terminal.LudwigBatch
			shown := shownMessages(t)

			_, ok := runCommands(t, frame, ed, tc.command)

			assert.False(t, ok)
			assert.Equal(t, []string{string(tc.want)}, *shown)
			assert.Equal(t, []string{"one"}, frameText(frame))
		})
	}
}

func TestShellCommands(t *testing.T) {
	const missing = "/none"
	for _, tc := range []struct {
		name, commands, shell string
		ok                    bool
		message               string
	}{
		{"Subprocess", "US", "/usr/bin/true", true, ""},
		{"SubprocessThatCannotRun", "US", missing, false, "Cannot run /none"},
		{"NoParentToGoTo", "UP", missing, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SHELL", tc.shell)
			frame, ed, ft := commandFrame(t, "one")
			Screen.Fixup(frame)
			ft.ClearScreen()

			_, ok := runCommands(t, frame, ed, tc.commands)

			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, "one", ft.Row(1), "the text is drawn again")
			assert.Contains(t, ft.Row(24), tc.message)
			if tc.message == "" {
				assert.Empty(t, ft.Shown())
			}
		})
	}
}

func TestTheOutputOfASystemCommandIsInserted(t *testing.T) {
	const before = "one|two"
	for _, tc := range []struct {
		name, command string
		ok            bool
		want          string
		dot, equals   markPlace
	}{
		{"Lines", `printf 'a\nbc\n'`, true, "one|a|bc|two", markPlace{4, 1}, markPlace{2, 1}},
		{"NoOutput", "true", false, before, markPlace{2, 3}, markPlace{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, "one", "two")
			loadCommands(false)
			putDot(frame, markPlace{2, 3})

			_, ok := runCommands(t, frame, ed, "OX/"+tc.command+"/")

			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.want, strings.Join(frameText(frame), "|"))
			assert.Equal(t, tc.dot, placeOf(frame.Dot))
			assert.Equal(t, tc.equals, placeOf(frame.Marks[text.MarkEquals]))
			assert.Equal(t, tc.ok, frame.TextModified)
			if tc.ok {
				assert.Equal(t, tc.dot, placeOf(frame.Marks[text.MarkModified]))
			}
			require.NoError(t, frame.Check())
		})
	}
}

func TestBindingAKeyWithUK(t *testing.T) {
	const ctrlW = 0x17
	for _, tc := range []struct {
		name, commands string
		ok             bool
		want           string
		message        text.Error
	}{
		{"ToText", "UK/\x17/I'x'/", true, "xone", ""},
		{"NoKey", "UK//I'x'/", false, "", ""},
		{"NoSuchKey", "UK/NO-SUCH-KEY/I'x'/", false, "", MsgUnrecognizedKeyName},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, "one")

			frame, ok := runCommands(t, frame, ed, tc.commands)

			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.message, ft.Shown())
			if tc.ok {
				_, ok = runBinding(frame, ed, CmdTable.binding(ctrlW))
				assert.True(t, ok)
				assert.Equal(t, []string{tc.want}, frameText(frame))
			}
		})
	}
}

func TestExecutingAString(t *testing.T) {
	for _, tc := range []struct {
		name    string
		rept    LeadParam
		count   int
		param   string
		ok      bool
		want    string
		again   string
		message text.Error
	}{
		{"Once", LeadParamNone, 1, "I'x' A", true, "xone|two|three|", "xone|xtwo|three|", ""},
		{"Repeatedly", LeadParamPInt, 2, "I'x' A", true, "xone|xtwo|three|", "xone|xtwo|xthree|", ""},
		{"ThatFails", LeadParamNone, 1, "I'x' 9A", false, "xone|two|three|", "xxone|two|three|", ""},
		{"ThatDoesNotCompile", LeadParamNone, 1, "I'x", false, "one|two|three|", "one|two|three|", MsgSyntaxError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, "one", "two", "three", "")
			_, ok := runCommands(t, ed.cmdFrame(), ed, "I'old'")
			require.True(t, ok)

			_, ok = ed.Execute(frame, CmdExecuteString, tc.rept, tc.count, literalTpar(tc.param), false)

			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.want, strings.Join(frameText(frame), "|"))
			assert.Equal(t, tc.message, ft.Shown())

			_, ok = ed.Execute(frame, CmdDoLastCommand, LeadParamNone, 1, nil, false)

			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.again, strings.Join(frameText(frame), "|"))
		})
	}

	for _, command := range []Commands{CmdExecuteString, CmdDoLastCommand} {
		t.Run(command.String()+"InFrameCommand", func(t *testing.T) {
			_, ed, ft := commandFrame(t)
			cmd := ed.cmdFrame()
			_, ok := runCommands(t, cmd, ed, "0I'x'")
			require.True(t, ok)
			before := frameText(cmd)

			_, ok = ed.Execute(cmd, command, LeadParamNone, 1, literalTpar("I'x'"), false)

			assert.False(t, ok)
			assert.Equal(t, MsgNotWhileEditingCmd, ft.Shown())
			assert.Equal(t, before, frameText(cmd))
		})
	}

	t.Run("AbandonedPrompt", func(t *testing.T) {
		frame, ed, _ := commandFrame(t, "one")
		_, ok := runCommands(t, frame, ed, "I'x'")
		require.True(t, ok)

		_, ok = ed.Execute(frame, CmdExecuteString, LeadParamNone, 1, promptTpar(), false)

		assert.False(t, ok)
		assert.Equal(t, []string{"xone"}, frameText(frame), "the last command is not run again")
		assert.Equal(t, []string{"I'x'"}, frameText(ed.cmdFrame()))
	})
}

func TestQuittingIsDeclined(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one", "two")
	frame.TextModified = false
	path := filepath.Join(t.TempDir(), "in.txt")
	writeFile(t, path, "a\n")
	closeFilesAfter(t, ed.Files())
	unsaved := newNamedFrame(t, "UNSAVED")
	require.True(t, ed.Files().command(unsaved, CmdFileInput, LeadParamNone, 0, nil, literalTpar(path), true))
	insertText(t, unsaved, "x")
	unsaved.ModifiedAtDot()
	ft.TypeString("n")

	shown, ok := runCommands(t, frame, ed, "Q")

	assert.False(t, ok)
	assert.Same(t, unsaved, shown, "the user is left in the frame that is not saved")
	assert.Equal(t, []string{"xa"}, frameText(unsaved))
}

func TestValidateCommandReportsWhatIsWrong(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one")

	_, ok := runCommands(t, frame, ed, "~V")
	assert.True(t, ok)
	assert.Empty(t, ft.Shown())

	frame.MarginLeft, frame.MarginRight = 10, 5
	_, ok = runCommands(t, frame, ed, "~V")
	assert.False(t, ok)
	assert.Equal(t, MsgLeftMarginGeRight, ft.Shown())
}

func TestBlockCommandsAreNotImplemented(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one")

	_, ok := ed.Execute(frame, CmdBlockCopy, LeadParamNone, 1, literalTpar(""), false)

	assert.False(t, ok)
	assert.Equal(t, MsgNotImplemented, ft.Shown())
}

func TestAnInterruptStopsTrimmingBlanks(t *testing.T) {
	frame, _, _ := commandFrame(t, "a ", "b ")
	terminal.Interrupt()
	s := &execState{currentFrame: frame, rept: LeadParamPIndef, count: 1}

	execUserTrimBlanks(s)

	assert.False(t, s.cmdSuccess)
	assert.Equal(t, []string{"a ", "b "}, frameText(frame))
}
