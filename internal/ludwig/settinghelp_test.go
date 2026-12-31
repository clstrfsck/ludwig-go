package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/files"
	"ludwig-go/internal/text"
)

func TestEPCompletesSettings(t *testing.T) {
	frame, _ := paramTest(t)
	help := frame.helpFor(parametersToSet)
	for _, tt := range []struct{ typed, want string }{
		{"", "K= C= P= S= H= W= O= M= V= I= T= $"},
		{"o", "O="},
		{" o", " O="},
		{"$", "$S= $H= $W= $O= $M= $V= $I= $T="},
		{"$i", "$I="},
		{"q", ""},
		{"o=", "o=A o=B o=F o=G o=H o=I o=L o=N o=T o=V o=W o=- o=( o=S"},
		{"O=t", "O=T"},
		{"O=-", "O=-A O=-B O=-F O=-G O=-H O=-I O=-L O=-N O=-T O=-V O=-W"},
		{"O=(T,-w", "O=(T,-W"},
		{"O=(s", ""},
		{"O=(T, w", "O=(T, W"},
		{"O=(T)", ""},
		{"O=(T,-W),i", "O=(T,-W),I="},
		{"O=T,$i=", "O=T,$i=A O=T,$i=S O=T,$i=T"},
		{"M=(1,80),k=", "M=(1,80),k=I M=(1,80),k=O M=(1,80),k=C"},
		{"C=(,p=o", "C=(,p=ON C=(,p=OFF"},
		{"P=ON", "P=ON"},
		{"T=w", "T=W"},
		{"T=W4", ""},
		{"H=2", ""},
		{"Q=", ""},
	} {
		assert.Equal(t, tt.want, strings.Join(help.Complete(tt.typed), " "), "%q", tt.typed)
	}
}

func TestEPShowsNamesAndValues(t *testing.T) {
	frame, _ := paramTest(t)
	frame.Options, Defaults.Options = 0, 0
	frame.Options.Set(text.OptAutoWrap)
	frame.TabStops = regularTabStops(4)
	Defaults.TabStops = listedTabStops(3)
	help := frame.helpFor(parametersToSet)
	for _, tt := range []struct{ reply, want string }{
		{"o=w", "Wrap at Right Margin: On"},
		{"$o=w", "Wrap at Right Margin: Off"},
		{"o", "Editing options: (W)"},
		{"$o", "Editing options: None"},
		{"t", "Tab settings: Every 4 columns"},
		{"$t", "Tab settings: As in ruler"},
		{"t=w", "Every n columns"},
	} {
		names := help.matches(tt.reply, tt.reply).names
		require.Len(t, names, 1, "%q", tt.reply)
		assert.Equal(t, tt.want, names[0].detail, "%q", tt.reply)
	}
	assert.True(t, help.matches("o=", "o=").detailed)
	assert.False(t, help.matches("o=", "o=B").detailed, "it has been chosen")
	assert.Empty(t, help.matches("$x$", "$x$").names, "it names a span")
}

func TestEveryParameterShownCanBeTyped(t *testing.T) {
	frame, _ := paramTest(t)
	for _, p := range parameters {
		assert.NotErrorIs(t, setParams(frame, string(p.letter)+"=?"), MsgInvalidParameterCode, p.name)
		assert.NotEmpty(t, p.now(frame, false), p.name)
	}
	for _, reply := range []string{"K=", "I="} {
		for _, complete := range frame.helpFor(parametersToSet).Complete(reply) {
			assert.NoError(t, setParams(frame, complete))
		}
	}
}

func TestFFCompletesOptions(t *testing.T) {
	frame, _, _ := editFile(t, "-z", "a\r\n")
	help := frame.helpFor(fileSettingsToMake)
	for _, tt := range []struct{ typed, want string }{
		{"", "-e |-z|-Z|-n|-N|-t|-T|-U"},
		{"-", "-e |-z|-Z|-n|-N|-t|-T|-U"},
		{"-N", "-N"},
		{"-e", "-e "},
		{"-e ", "-e lf|-e crlf|-e cr"},
		{"-n -ze C", "-n -ze crlf|-n -ze cr"},
		{"-z ", "-z -e |-z -z|-z -Z|-z -n|-z -N|-z -t|-z -T|-z -U"},
		{"-e lf -t", "-e lf -t"},
		{"-q", ""},
		{"z", ""},
	} {
		assert.Equal(t, tt.want, strings.Join(help.Complete(tt.typed), "|"), "%q", tt.typed)
	}
	assert.Equal(t, []matchingName{
		{"", "-z", "trim"},
	}, help.matches("-z", "-z").names, "what it means says the rest")
	assert.Equal(t, "Line breaks (CRLF)", help.matches("-", "-").names[0].group)
}

func TestTheRowBelowADisplayKeepsItsMessage(t *testing.T) {
	screens, _, ft := parameterScreens(t, nil, "z=1\r", "\x7f", "\x7f\x7fo=w", "\x7f\x7f\x7f\r")
	require.Len(t, screens, 4)
	below := func(screen string) string {
		_, after, _ := strings.Cut(screen, "New Values:")
		_, after, _ = strings.Cut(after, "\n")
		return after
	}
	assert.Contains(t, below(screens[1]), string(MsgInvalidParameterCode))
	assert.NotContains(t, screens[2], string(MsgInvalidParameterCode), "the reply has changed")
	assert.Contains(t, below(screens[3]), "[Wrap at Right Margin: On, now Off]")
	assert.NotContains(t, strings.Join(ft.Rows(), "\n"), "Wrap at Right Margin")
}

func TestEPSaysWhatAReplyMeans(t *testing.T) {
	frame, _ := paramTest(t)
	frame.Options, Defaults.Options = 0, 0
	Defaults.Options.Set(text.OptTabKeyInserts)
	frame.TabStops = listedTabStops(3)
	Defaults.TabStops = regularTabStops(8)
	Defaults.Indent = text.IndentAuto
	frame.Indent = text.IndentSpaces
	frame.MarginLeft, frame.MarginRight = 1, 80
	editMode, CommandIntroducer = modeInsert, '\\'
	help := frame.helpFor(parametersToSet)
	for _, tt := range []struct{ reply, want string }{
		{"", ""},
		{"o", ""},
		{"q", "No match"},
		{"q=1", "No match"},
		{"o=", "Editing options"},
		{"o=t", "Tab Key Inserts Space: On, now Off"},
		{"O=-T", "Tab Key Inserts Space: Off, now Off"},
		{"O=(W,-t", "Tab Key Inserts Space: Off, now Off"},
		{"O=(W,-t)", "Editing options"},
		{"$o=-t", "Tab Key Inserts Space, new frames too: Off, now On"},
		{"o=q", "No match"},
		{"o=t,", ""},
		{"i=", "Indentation, now Spaces"},
		{"i=t", "Indentation: Tabs, now Spaces"},
		{"$i=t", "Indentation, new frames too: Tabs, now Automatic"},
		{"i=x", "No match"},
		{"k=o", "Keyboard Mode: Overtype, now Insert"},
		{"p=o", "Mouse, now Off"},
		{"p=on", "Mouse: On, now Off"},
		{"h=", "Screen height, now 24"},
		{"h=15", "Screen height: 15, now 24"},
		{"h=99", "Screen height is a number from 1 to 24"},
		{"h=2x", "Screen height is a number from 1 to 24"},
		{"m=(5", "Horizontal margins, now (1,80)"},
		{"m=(5,70)", "Horizontal margins: (5,70), now (1,80)"},
		{"t=", "Tab settings, now As in ruler"},
		{"t=w", "Tab settings, now As in ruler"},
		{"t=w4", "Tab settings: Every 4 columns, now As in ruler"},
		{"t=w1", "W is followed by a number, at least 2"},
		{"t=(3,9)", "Tab settings: (3,9), now As in ruler"},
		{"$t=d", "Tab settings, new frames too: Default, now Every 8 columns"},
		{"c=!", "Command introducer: !, now \\"},
		{"$x$", ""},
	} {
		assert.Equal(t, tt.want, help.matches(tt.reply, tt.reply).effect, "%q", tt.reply)
	}
}

func TestFFSaysWhatAReplyMeans(t *testing.T) {
	frame, _, _ := editFile(t, "-z", "a\r\n")
	before := *frame.outputFileObj()
	help := frame.helpFor(fileSettingsToMake)
	for _, tt := range []struct{ reply, want string }{
		{"", ""},
		{"-", ""},
		{"-q", "No match"},
		{"-qz", "No match"},
		{"-e", "Line breaks, now CRLF"},
		{"-e ", "Line breaks, now CRLF"},
		{"-e c", "Line breaks, now CRLF"},
		{"-e lf", "Line breaks: LF, now CRLF"},
		{"-ze lf", "Line breaks: LF, now CRLF"},
		{"-e dos", "No match"},
		{"-Z", "Blanks at ends of lines: Kept, now Trimmed"},
		{"-Zn", "Line break at the end: Yes, now As in frame"},
		{"-n -T", "Tabs: None, now As in frame"},
		{"-Z ", ""},
		{"-U", "Encoding: UTF-8, now UTF-8"},
	} {
		assert.Equal(t, tt.want, help.matches(tt.reply, tt.reply).effect, "%q", tt.reply)
	}
	assert.Equal(t, before.Settings, frame.outputFileObj().Settings, "nothing is set until RETURN")
}

func TestFFSaysThatALatin1FileBecomesUTF8(t *testing.T) {
	frame, _, _ := editFile(t, "", "caf\xe9\n")
	help := frame.helpFor(fileSettingsToMake)
	assert.Equal(t, "Encoding: UTF-8, now Latin-1", help.matches("-U", "-U").effect)
	assert.Equal(t, files.EncodingLatin1, frame.inputFileObj().Encoding)
	assert.Equal(t, files.EncodingUndecided, frame.outputFileObj().Encoding, "nothing is set until RETURN")
}
