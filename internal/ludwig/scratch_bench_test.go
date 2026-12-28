package ludwig

import (
	"strings"
	"testing"

	"ludwig-go/internal/pattern"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// BenchmarkShortText runs commands that work on a few characters, whose cost
// should not depend on how long a line can be.
func BenchmarkShortText(b *testing.B) {
	frame, ed, ft := commandFrame(b, "some words")
	line := frame.FirstLine()
	source := newTextLine(strings.Repeat("G/some/ ", 100))
	text.LinesInject([]*text.Line{source}, ed.cmdFrame().LastLine())
	start := text.MarkCreate(source, 1, nil)
	end := text.MarkCreate(source, source.Used+1, nil)
	span := &Span{Name: "BENCH", MarkOne: start, MarkTwo: end}

	b.Run("CompileParameters", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, ok := codeCompile(frame, ed.codeStore(), span, true); !ok {
				b.Fatal("the commands did not compile")
			}
		}
	})
	b.Run("Pattern", func(b *testing.B) {
		b.ReportAllocs()
		tpar := text.TPar{Dlm: text.TpdSmart, Len: 7, Str: text.NewStrFrom("'a'|'b'")}
		for b.Loop() {
			if _, err := compilePattern(patternDeref(frame), tpar, (*pattern.Table)(nil), terminal.Interrupted); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("MoveWithinALine", func(b *testing.B) {
		b.ReportAllocs()
		one, two := text.MarkCreate(line, 1, nil), text.MarkCreate(line, 3, nil)
		dst := text.MarkCreate(line, 8, nil)
		var from, to *text.Mark
		for b.Loop() {
			var err error
			if from, to, err = text.Move(false, 1, one, two, dst, from, to); err != nil {
				b.Fatal(err)
			}
			one.Col, two.Col, dst.Col = 1, 3, 8
		}
	})
	b.Run("Prompt", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ft.Type('a', 'b', 13)
			terminal.GetInput("? ", text.MaxStrLen)
		}
	})
	b.Run("TypeAKey", func(b *testing.B) {
		b.ReportAllocs()
		editMode = modeOvertype
		for b.Loop() {
			frame.Dot.Col = 1
			terminal.MoveCurs(1, 1)
			ft.Type('a')
			if n, ok := typeTextEchoed(frame, 1); n != 1 || !ok {
				b.Fatal("the key was not typed")
			}
		}
	})
}
