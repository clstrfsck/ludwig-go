package ludwig

import (
	"strings"
	"testing"

	"ludwig-go/internal/text"
)

// BenchmarkReplaceOnALongLine replaces every match on one line of 30,000
// characters, 1,000 of them, as a command line does.
func BenchmarkReplaceOnALongLine(b *testing.B) {
	const matches = 1000
	row := strings.Repeat("abcd"+strings.Repeat("-", 26), matches)
	for _, bc := range []struct{ name, with string }{
		{"Shorter", "xy"},
		{"SameLength", "wxyz"},
		{"Longer", "vwxyz"},
	} {
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			target := text.TPar{Dlm: '/', Len: 4, Str: text.NewStrFrom("abcd")}
			with := text.TPar{Dlm: '/', Len: len(bc.with), Str: text.NewStrFrom(bc.with)}
			frame, _, _ := editorStructure(b)
			b.Cleanup(text.EndStep)
			for b.Loop() {
				b.StopTimer()
				frame.removeLines()
				line := newTextLine(row)
				text.LinesInject([]*text.Line{line}, frame.LastLine())
				frame.Dot = text.MarkCreate(line, 1, frame.Dot)
				frame.History = text.NewHistory()
				text.BeginStep(frame.Frame)
				b.StartTimer()
				if !eqsGetRepRep(frame, LeadParamPIndef, 0, target, with, true) {
					b.Fatal("the replace failed")
				}
				text.EndStep()
			}
		})
	}
}
