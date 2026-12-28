package text

import (
	"runtime"
	"strings"
	"testing"
)

// benchLines is about the number of lines in a 100 MB file.
const benchLines = 2_500_000

func benchFrame(b *testing.B) *Frame {
	b.Helper()
	frame := newTestFrame(nil)
	LinesInject(LinesCreate(benchLines), frame.LastLine())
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
		line := NewLine()
		LinesInject([]*Line{line}, before)
		LinesExtract(line, line)
	}
}

// BenchmarkInjectAFile puts benchLines lines into an empty frame, as reading
// in a file does. It also reports the memory the frame keeps for each line
// beyond the line itself.
func BenchmarkInjectAFile(b *testing.B) {
	for b.Loop() {
		b.StopTimer()
		frame := newTestFrame(nil)
		lines := LinesCreate(benchLines)
		b.StartTimer()
		LinesInject(lines, frame.LastLine())
	}

	frame := newTestFrame(nil)
	lines := LinesCreate(benchLines)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	LinesInject(lines, frame.LastLine())
	runtime.GC()
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(frame)
	// The slice that held the lines must not be freed while measuring, or
	// it would offset what the index keeps.
	runtime.KeepAlive(lines)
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

// BenchmarkGrowLongLine inserts into a line of 20,000 characters until it is
// 30,000 long, reporting the time and memory for the whole run.
func BenchmarkGrowLongLine(b *testing.B) {
	const from, to = 20_000, 30_000
	run := func(b *testing.B, col, size int) {
		b.ReportAllocs()
		start := strings.Repeat("x", from)
		piece := NewStrFrom(strings.Repeat("y", size))
		for b.Loop() {
			line := NewLine()
			line.LoadText(NewStrFrom(start), from, &Blocks{})
			newTestFrame([]*Line{line})
			dot := MarkCreate(line, col, nil)
			for line.Used < to {
				if !Insert(false, 1, piece, size, dot) {
					b.Fatal("no room")
				}
			}
		}
	}
	b.Run("TypingAtEnd", func(b *testing.B) { run(b, from+1, 1) })
	b.Run("TenAtATimeAtEnd", func(b *testing.B) { run(b, from+1, 10) })
	b.Run("TenAtATimeInMiddle", func(b *testing.B) { run(b, from/2, 10) })
}

// BenchmarkShrinkLongLine removes ten characters at a time from the middle of
// a line of 30,000 until it is 20,000 long, reporting the time for the whole
// run.
func BenchmarkShrinkLongLine(b *testing.B) {
	const from, to = 30_000, 20_000
	start := strings.Repeat("x", from)
	for b.Loop() {
		line := NewLine()
		line.LoadText(NewStrFrom(start), from, &Blocks{})
		newTestFrame([]*Line{line})
		one, two := MarkCreate(line, to/2, nil), MarkCreate(line, to/2+10, nil)
		for line.Used > to {
			Remove(one, two)
			two.Col = one.Col + 10
		}
	}
}

// BenchmarkUndoRecording times edits that are recorded for undo, on a line of
// 20,000 characters. Its B/op is mostly what the history saves.
func BenchmarkUndoRecording(b *testing.B) {
	const length = 20_000
	start := NewStrFrom(strings.Repeat("x", length))
	piece := NewStrFrom("y")
	run := func(b *testing.B, step func(line *Line)) {
		b.ReportAllocs()
		line := NewLine()
		line.LoadText(start, length, &Blocks{})
		frame := newTestFrame([]*Line{line})
		frame.Dot = MarkCreate(line, 1, nil)
		b.Cleanup(EndStep)
		for b.Loop() {
			frame.History = NewHistory()
			BeginStep(frame)
			step(line)
			EndStep()
		}
	}
	overtype := func(line *Line, col int) {
		Overtype(false, 1, piece, 1, &Mark{Line: line, Col: col})
	}
	b.Run("OneCharacter", func(b *testing.B) {
		run(b, func(line *Line) { overtype(line, length/2) })
	})
	b.Run("TypingARun", func(b *testing.B) {
		run(b, func(line *Line) {
			for i := range 100 {
				overtype(line, length/2+i)
			}
		})
	})
	b.Run("ManyMatches", func(b *testing.B) {
		run(b, func(line *Line) {
			for col := 1; col <= length; col += 20 {
				overtype(line, col)
			}
		})
	})
}
