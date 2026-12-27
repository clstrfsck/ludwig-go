package ludwig

import (
	"os"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func TestPromptsCompleteNames(t *testing.T) {
	attributes := CmdTable.Attributes
	t.Cleanup(func() { CmdTable.Attributes = attributes })
	loadCommandSpecs()
	prompt := func(nested string) *text.TPar {
		tpar := literalTpar(nested)
		tpar.Dlm = '/'
		return tpar
	}
	empty := &text.TPar{Dlm: text.TpdPrompt, Str: text.EmptyStr()}

	for _, tc := range []struct {
		name  string
		cmd   Commands
		tpar  *text.TPar
		typed string
		want  string
	}{
		{"Span", CmdSpanCopy, empty, "he\t\r", "HEADER"},
		{"SpanAfterSpaces", CmdSpanCopy, empty, "  he\t\r", "HEADER"},
		{"FrameAsASpan", CmdSpanCopy, empty, "wo\t\r", "WORK"},
		{"FrameOnly", CmdFrameEdit, empty, "\t\r", "WORK"},
		{"File", CmdFileInput, empty, "inp\t\r", "input.txt"},
		{"PromptWithItsOwnText", CmdSpanCopy, prompt("&Which? &"), "he\t\r", "HEADER"},
		{"SpanToTakeTheTextOf", CmdGet, prompt("$&Name: &$"), "he\t\r", "the text"},
		{"PromptForAPrompt", CmdSpanCopy, prompt("&&Ask: &&"), "he\t\rheader\r", "HEADER"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ft := useFakeTerminal(t, 80, 24)
			terminal.LudwigMode = terminal.LudwigScreen
			saveAndClearSpans(t)
			t.Chdir(t.TempDir())
			require.NoError(t, os.WriteFile("input.txt", nil, 0o644))
			frame, line := contentLineInFrame("the text")
			for _, span := range []*Span{
				createTestSpan("HEADER", text.MarkCreate(line, 1, nil), text.MarkCreate(line, 9, nil)),
				{Name: "WORK", Frame: frame},
			} {
				ptr, oldp, _ := spans.locatePosition(span.Name)
				spans.insert(span, oldp, ptr)
			}
			ft.TypeString(tc.typed)

			var got text.TPar
			err := tparGet1(frame, tc.tpar, tc.cmd, &got)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got.Str.Slice(1, got.Len))
		})
	}
}

func TestPromptsQueryNames(t *testing.T) {
	_, _, ft := editorStructure(t)
	terminal.LudwigMode = terminal.LudwigScreen
	oldCmds := FileData.OldCmds
	t.Cleanup(func() { FileData.OldCmds = oldCmds })
	FileData.OldCmds = true
	UserKeyInitialize()
	line := text.LinesCreate(1)[0]
	for _, name := range []string{"HEADER", "FOOTER"} {
		_, oldp, _ := spans.locatePosition(name)
		ptr := spans.first
		if oldp != nil {
			ptr = oldp.FLink
		}
		spans.insert(createTestSpan(name, text.MarkCreate(line, 1, nil), text.MarkCreate(line, 1, nil)), oldp, ptr)
	}
	require.Empty(t, ft.keys)

	for _, tc := range []struct {
		name  string
		kind  nameKind
		reply string
		want  string
	}{
		{"Known", spanToUse, "header", ""},
		{"KnownAfterSpaces", spanToUse, "  header", ""},
		{"NoReply", spanToUse, "", ""},
		{"FrameAsASpan", spanToUse, "oops", ""},
		{"Unknown", spanToUse, "zzz", "No such span"},
		{"UnknownButLikeAnother", spanToUse, "haeder", "No such span (HEADER?)"},
		{"TextOfASpan", spanToUse, "$zzz$", ""},
		{"NotReallyNested", spanToUse, "$zzz", "No such span"},
		{"NewSpanToSet", spanToSet, "zzz", ""},
		{"FrameToSet", spanToSet, "oops", ""},
		{"NewSpanToDefine", spanToDefine, "zzz", ""},
		{"FrameToDefine", spanToDefine, "oops", "That is a frame"},
		{"SpanToDelete", spanToDelete, "header", ""},
		{"UnknownToDelete", spanToDelete, "zzz", "No such span"},
		{"FrameToDelete", spanToDelete, "oops", "That is a frame"},
		{"NewFrame", frameToEdit, "zzz", ""},
		{"SpanToEdit", frameToEdit, "header", "That is a span"},
		{"FrameToKill", frameToKill, DefaultFrameName, ""},
		{"UnknownToKill", frameToKill, "zzz", "No such frame"},
		{"SpecialFrameToKill", frameToKill, "oops", "That cannot be killed"},
		{"Key", keyToBind, "page-down", ""},
		{"Character", keyToBind, "x", ""},
		{"Topic", helpTopic, "sd", ""},
		{"UnknownTopic", helpTopic, "zzzz", "No such topic"},
		{"UnknownKey", keyToBind, "page-dwon", "No such key (PAGE-DOWN?)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, helpFor(tc.kind).Check(tc.reply))
		})
	}

	t.Run("OffersSpansBeforeFrames", func(t *testing.T) {
		assert.Equal(t, []string{"FOOTER", "HEADER", "COMMAND", "HEAP", DefaultFrameName, "OOPS"}, helpFor(spanToUse).Complete(""))
	})

	t.Run("OffersKeysAndTopics", func(t *testing.T) {
		assert.Equal(t, []string{"PAGE-DOWN", "PAGE-UP"}, helpFor(keyToBind).Complete("page"))
		assert.Equal(t, []matchingName{{name: "SD", detail: `"SPAN DEFINE"`}}, helpFor(helpTopic).matches("sd", "sd").names)
		assert.Equal(t, "No match", helpFor(keyToBind).matches("zz", "zz").effect)
		assert.Empty(t, helpFor(keyToBind).matches("~", "~").effect, "a character is a key")
	})

	t.Run("OffersOnlyWhatSuits", func(t *testing.T) {
		assert.Equal(t, []string{"FOOTER", "HEADER"}, helpFor(spanToDefine).Complete(""))
		assert.Equal(t, []string{DefaultFrameName}, helpFor(frameToKill).Complete(""))
	})
}

func TestDeletingASpanAsksForOneThatExists(t *testing.T) {
	frame, ed, ft := editorStructure(t)
	attributes := CmdTable.Attributes
	t.Cleanup(func() { CmdTable.Attributes = attributes })
	loadCommandSpecs()
	terminal.LudwigMode = terminal.LudwigScreen
	require.NoError(t, spans.create(ed.codeStore(), "HEADER", frame.Dot, frame.Dot))
	prompt := &text.TPar{Dlm: text.TpdPrompt, Str: text.EmptyStr()}
	ft.TypeString("haeder\r\x7f\x7f\x7f\x7f\x7f\t\r")

	_, ok := ed.Execute(frame, CmdSpanDefine, LeadParamMinus, -1, prompt, false)

	assert.True(t, ok)
	_, found := spans.find("HEADER")
	assert.False(t, found, "the corrected name should be deleted")
	assert.Equal(t, 1, ft.beeps)
}

func TestRepliesAreRecalled(t *testing.T) {
	frame, ed, ft := promptScreen(t, 3, 1)
	require.NoError(t, spans.create(ed.codeStore(), "FOOTER", frame.Dot, frame.Dot))
	ask := func(cmd Commands, nested string, keys ...int) string {
		t.Helper()
		tpar := &text.TPar{Dlm: text.TpdPrompt, Str: text.EmptyStr()}
		if nested != "" {
			tpar = literalTpar(nested)
			tpar.Dlm = '/'
		}
		ft.Type(keys...)
		ft.Type('\r')
		var got text.TPar
		require.NoError(t, tparGet1(frame, tpar, cmd, &got))
		return got.Str.Slice(1, got.Len)
	}
	typed := func(str string) []int {
		var keys []int
		for _, r := range str {
			keys = append(keys, int(r))
		}
		return keys
	}
	up, down := terminal.UpKey, terminal.DownKey

	ask(CmdSpanCopy, "", typed("header")...)
	ask(CmdSpanJump, "", typed("footer")...)
	ask(CmdGet, "", typed("target")...)

	assert.Equal(t, "FOOTER", ask(CmdSpanCopy, "", up), "span prompts share their replies")
	assert.Equal(t, "HEADER", ask(CmdSpanCopy, "", up, up))
	assert.Equal(t, "HEADER", ask(CmdSpanCopy, "", up), "a reply used again is the latest")
	assert.Equal(t, "target", ask(CmdGet, "", up), "other prompts have their own")
	assert.Equal(t, "x", ask(CmdGet, "", 'x', up, down), "what was typed comes back")
	assert.Equal(t, "row1", ask(CmdGet, "$&Name: &$", up), "a nested prompt is for a span")
	assert.Equal(t, 0, ft.beeps)

	ask(CmdGet, "", up, up, up, up)
	assert.Equal(t, 2, ft.beeps, "there is nothing before the oldest")
}

func TestOnlyTheLatestRepliesAreKept(t *testing.T) {
	var ss ScreenState
	for i := range 150 {
		ss.keepReply(GetPrompt, strconv.Itoa(i))
	}
	ss.keepReply(GetPrompt, "")
	ss.keepReply(NoPrompt, "x")

	assert.Len(t, ss.replies[GetPrompt], 100)
	assert.Equal(t, "149", ss.replies[GetPrompt][99])
	assert.Empty(t, ss.replies[NoPrompt])
}

func TestLanguagesAreOfferedWhereTheyAreTaken(t *testing.T) {
	attributes := CmdTable.Attributes
	t.Cleanup(func() { CmdTable.Attributes = attributes })
	loadCommandSpecs()
	for cmd, takesLanguage := range map[Commands]bool{
		CmdFileInput: true, CmdFileEdit: true,
		CmdFileExecute: false, CmdFileGlobalInput: false, CmdFileOutput: false, CmdFileGlobalOutput: false,
	} {
		offered := helpFor(CmdTable.Attributes[cmd].TparInfo[1].Names).Complete("-L pyth")
		assert.Equal(t, takesLanguage, len(offered) > 0, cmd.String())
	}
}
