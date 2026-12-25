package text

import "testing"

// benchLines is about the number of lines in a 100 MB file.
const benchLines = 2_500_000

func benchFrame(b *testing.B) *Frame {
	b.Helper()
	frame := newTestFrame(nil)
	first, last := LinesCreate(benchLines)
	LinesInject(first, last, frame.LastLine())
	return frame
}

// spread returns the i'th of a run of line numbers that visits the whole
// frame in no simple order.
func spread(i int) int {
	return 1 + (i*7919)%benchLines
}

func BenchmarkLineFromNumber(b *testing.B) {
	frame := benchFrame(b)
	b.Run("NearTop", func(b *testing.B) {
		for i := 0; b.Loop(); i++ {
			frame.LineFromNumber(1 + i%1000)
		}
	})
	b.Run("Anywhere", func(b *testing.B) {
		for i := 0; b.Loop(); i++ {
			frame.LineFromNumber(spread(i))
		}
	})
}

func BenchmarkLineNumber(b *testing.B) {
	frame := benchFrame(b)
	lines := make([]*Line, 1024)
	for i := range lines {
		lines[i] = frame.LineFromNumber(spread(i))
	}
	for i := 0; b.Loop(); i++ {
		lines[i%len(lines)].Number()
	}
}

func BenchmarkInsertAndRemoveLineNearTop(b *testing.B) {
	frame := benchFrame(b)
	before := frame.LineFromNumber(2)
	for b.Loop() {
		first, last := LinesCreate(1)
		LinesInject(first, last, before)
		LinesExtract(first, last)
	}
}
