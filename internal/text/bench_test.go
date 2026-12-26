package text

import (
	"runtime"
	"testing"
)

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

// BenchmarkInjectAFile puts benchLines lines into an empty frame, as reading
// in a file does. It also reports the memory the frame keeps for each line
// beyond the line itself.
func BenchmarkInjectAFile(b *testing.B) {
	for b.Loop() {
		b.StopTimer()
		frame := newTestFrame(nil)
		first, last := LinesCreate(benchLines)
		b.StartTimer()
		LinesInject(first, last, frame.LastLine())
	}

	frame := newTestFrame(nil)
	first, last := LinesCreate(benchLines)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	LinesInject(first, last, frame.LastLine())
	runtime.GC()
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(frame)
	b.ReportMetric(float64(after.HeapAlloc-before.HeapAlloc)/benchLines, "kept-B/line")
}

// BenchmarkWalkAFrame visits every line of a frame, as search, writing a
// file and highlighting do, and reports the time for each line.
func BenchmarkWalkAFrame(b *testing.B) {
	frame := benchFrame(b)
	perLine := func(b *testing.B, walk func() int) {
		var visited int
		for b.Loop() {
			visited = walk()
		}
		if visited != benchLines+1 {
			b.Fatalf("visited %d lines, want %d", visited, benchLines+1)
		}
		b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(visited), "ns/line")
	}
	b.Run("Next", func(b *testing.B) {
		perLine(b, func() int {
			n := 0
			for line := frame.FirstLine(); line != nil; line = line.Next() {
				n++
			}
			return n
		})
	})
	b.Run("Prev", func(b *testing.B) {
		perLine(b, func() int {
			n := 0
			for line := frame.LastLine(); line != nil; line = line.Prev() {
				n++
			}
			return n
		})
	})
	b.Run("Lines", func(b *testing.B) {
		perLine(b, func() int {
			n := 0
			for range frame.Lines() {
				n++
			}
			return n
		})
	})
}
