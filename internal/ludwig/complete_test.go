package ludwig

import (
	"os"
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
		{"PromptForAPrompt", CmdSpanCopy, prompt("&&Ask: &&"), "he\t\rx\r", "X"},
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
