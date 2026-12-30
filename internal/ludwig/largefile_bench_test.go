// Benchmarks of the editor on large files: reading one in, moving through
// it, searching it, editing near its top and highlighting it.

package ludwig

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/text"
)

const largeFileMarker = "ZZLASTLINEMARKER"

var largeFileSizes = []int{1 << 20, 10 << 20, 100 << 20}

type largeFileKind struct {
	name   string
	ext    string
	sample string
}

func largeFileKinds(tb testing.TB) []largeFileKind {
	source, err := os.ReadFile("../text/text.go")
	require.NoError(tb, err)
	prose := strings.Repeat("The quick brown fox jumps over the lazy dog, again and again.\n", 64)
	return []largeFileKind{
		{name: "Plain", ext: ".txt", sample: prose},
		{name: "Go", ext: ".go", sample: string(source)},
	}
}

// writeLargeFile writes a file of about size bytes made of copies of sample,
// ending with a line holding largeFileMarker.
func writeLargeFile(tb testing.TB, dir string, kind largeFileKind, size int) string {
	tb.Helper()
	var sb strings.Builder
	sb.Grow(size + len(kind.sample))
	for sb.Len() < size {
		sb.WriteString(kind.sample)
	}
	sb.WriteString("// " + largeFileMarker + "\n")
	path := filepath.Join(dir, fmt.Sprintf("large-%d%s", size, kind.ext))
	require.NoError(tb, os.WriteFile(path, []byte(sb.String()), 0o644))
	return path
}

// loadLargeFile reads path whole into the default frame of a new editor.
func loadLargeFile(tb testing.TB, path string) (*Frame, *Editor) {
	tb.Helper()
	frame, ed, _ := editorStructure(tb)
	oldSpace := FileData.Space
	tb.Cleanup(func() { FileData.Space = oldSpace })
	FileData.Space = 1 << 40
	frame.SpaceLimit, frame.SpaceLeft = FileData.Space, FileData.Space
	require.True(tb, ed.Files().command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
	require.True(tb, ed.Files().Files[frame.InputFile].EOF, "the whole file should have been read")
	return frame, ed
}

func eachLargeFile(b *testing.B, run func(b *testing.B, path string)) {
	dir := b.TempDir()
	for _, kind := range largeFileKinds(b) {
		for _, size := range largeFileSizes {
			path := writeLargeFile(b, dir, kind, size)
			b.Run(fmt.Sprintf("%s/%dMB", kind.name, size>>20), func(b *testing.B) {
				b.SetBytes(int64(size))
				run(b, path)
			})
		}
	}
}

func BenchmarkLargeFileLoad(b *testing.B) {
	eachLargeFile(b, func(b *testing.B, path string) {
		b.ReportAllocs()
		for b.Loop() {
			loadLargeFile(b, path)
		}
	})
}

func BenchmarkLargeFileEndAndBack(b *testing.B) {
	eachLargeFile(b, func(b *testing.B, path string) {
		frame, ed := loadLargeFile(b, path)
		for b.Loop() {
			_, ok := ed.Execute(frame, CmdAdvance, LeadParamPIndef, 0, nil, false)
			require.True(b, ok)
			_, ok = ed.Execute(frame, CmdAdvance, LeadParamNIndef, 0, nil, false)
			require.True(b, ok)
		}
	})
}

func BenchmarkLargeFileGetLastLine(b *testing.B) {
	eachLargeFile(b, func(b *testing.B, path string) {
		frame, ed := loadLargeFile(b, path)
		tpar := literalTpar(largeFileMarker)
		for b.Loop() {
			_, ok := ed.Execute(frame, CmdGet, LeadParamNone, 1, tpar, true)
			require.True(b, ok)
			_, ok = ed.Execute(frame, CmdAdvance, LeadParamNIndef, 0, nil, false)
			require.True(b, ok)
		}
	})
}

func BenchmarkLargeFileGetLastLineByPattern(b *testing.B) {
	eachLargeFile(b, func(b *testing.B, path string) {
		frame, ed := loadLargeFile(b, path)
		tpar := literalTpar("'" + largeFileMarker + "'")
		tpar.Dlm = text.TpdSmart
		for b.Loop() {
			_, ok := ed.Execute(frame, CmdGet, LeadParamNone, 1, tpar, true)
			require.True(b, ok)
			_, ok = ed.Execute(frame, CmdAdvance, LeadParamNIndef, 0, nil, false)
			require.True(b, ok)
		}
	})
}

func BenchmarkLargeFileEditTop(b *testing.B) {
	eachLargeFile(b, func(b *testing.B, path string) {
		frame, ed := loadLargeFile(b, path)
		for b.Loop() {
			_, ok := ed.Execute(frame, CmdInsertLine, LeadParamNone, 1, nil, false)
			require.True(b, ok)
			_, ok = ed.Execute(frame, CmdDeleteLine, LeadParamNone, 1, nil, false)
			require.True(b, ok)
		}
	})
}

func BenchmarkLargeFileLineFromNumber(b *testing.B) {
	eachLargeFile(b, func(b *testing.B, path string) {
		frame, _ := loadLargeFile(b, path)
		middle := frame.LastLine().Number() / 2
		for b.Loop() {
			require.NotNil(b, frame.LineFromNumber(middle))
		}
	})
}

func BenchmarkLargeFileHighlight(b *testing.B) {
	theme, err := highlight.ChooseTheme(highlight.DefaultTheme(256), 256)
	require.NoError(b, err)
	initSyntax(theme, func(highlight.Style) int { return 0 })
	dir := b.TempDir()
	kind := largeFileKinds(b)[1]
	for _, size := range largeFileSizes {
		path := writeLargeFile(b, dir, kind, size)
		b.Run(fmt.Sprintf("%dMB", size>>20), func(b *testing.B) {
			b.SetBytes(int64(size))
			frame, _ := loadLargeFile(b, path)
			h := syntaxDetectFilename("x.go")
			require.NotNil(b, h)
			for b.Loop() {
				syntaxHighlightFrame(frame, h)
			}
		})
	}
}
