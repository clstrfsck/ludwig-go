package ludwig

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"ludwig-go/internal/files"

	"github.com/stretchr/testify/require"
)

// readBenchLines is the number of lines in the file BenchmarkReadAFile reads.
const readBenchLines = 1_000_000

func writeBenchFile(b *testing.B, path string, width int) {
	b.Helper()
	f, err := os.Create(path)
	require.NoError(b, err)
	w := bufio.NewWriter(f)
	line := strings.Repeat("abcdefghij", width/10+1)[:width] + "\n"
	for range readBenchLines {
		_, err = w.WriteString(line)
		require.NoError(b, err)
	}
	require.NoError(b, w.Flush())
	require.NoError(b, f.Close())
}

// BenchmarkReadAFile reads a file of lines of one length into a frame, as
// starting to edit it does, and reports the memory the frame holds for each
// line.
func BenchmarkReadAFile(b *testing.B) {
	syntaxInitPlain()
	for _, width := range []int{10, 40, 80} {
		b.Run(fmt.Sprintf("%dChars", width), func(b *testing.B) {
			path := filepath.Join(b.TempDir(), "lines.txt")
			writeBenchFile(b, path, width)
			var perLine float64
			for b.Loop() {
				b.StopTimer()
				frame, fs, _, _ := fileTest(b)
				var before, after runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&before)
				b.StartTimer()

				in, _, err := FileCreateOpen([]string{"-M", "-I", "-r", path}, files.ParseCommand, nil, nil)
				require.NoError(b, err)
				fs.Files[1] = in
				fs.Attach(1, frame)
				require.True(b, fs.Page(frame))

				b.StopTimer()
				runtime.GC()
				runtime.ReadMemStats(&after)
				require.Equal(b, readBenchLines, frame.LastLine().Number()-1, "the whole file is read")
				perLine = float64(after.HeapAlloc-before.HeapAlloc) / readBenchLines
				runtime.KeepAlive(frame)
				b.StartTimer()
			}
			b.ReportMetric(perLine, "B/line")
		})
	}
}
