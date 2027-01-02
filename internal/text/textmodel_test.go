package text

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// place is a position in a modelFrame, from 1 as a Mark's is.
type place struct{ line, col int }

func placeOf(mark *Mark) place { return place{mark.Line.Number(), mark.Col} }

func (p place) before(q place) bool {
	return p.line < q.line || p.line == q.line && p.col < q.col
}

// piece is text that takes up width columns, those after the text being past
// the end of a line. They are blanks only if there is text after them.
type piece struct {
	text  string
	width int
}

func (p piece) then(q piece) piece {
	text := p.text
	if q.text != "" {
		text += strings.Repeat(" ", p.width-len(p.text)) + q.text
	}
	return piece{text, p.width + q.width}
}

// joined puts b after a, where each is pieces with a line break between them.
func joined(a, b []piece) []piece {
	last := len(a) - 1
	return slices.Concat(a[:last], []piece{a[last].then(b[0])}, b[1:])
}

// modelFrame is what a frame should hold: the text of each line, the last being
// the null line, and where its marks are.
type modelFrame struct {
	lines []string
	marks map[string]place
}

func (m *modelFrame) clone() modelFrame {
	return modelFrame{slices.Clone(m.lines), maps.Clone(m.marks)}
}

func (m *modelFrame) isNull(line int) bool { return line == len(m.lines) }

// from is the piece of a line from col on, and upTo the piece before it.
func (m *modelFrame) from(p place) piece {
	line := m.lines[p.line-1]
	text := line[min(p.col-1, len(line)):]
	return piece{text, len(text)}
}

func (m *modelFrame) upTo(p place) piece {
	line := m.lines[p.line-1]
	return piece{line[:min(p.col-1, len(line))], p.col - 1}
}

func (m *modelFrame) between(one, two place) []piece {
	if one.line == two.line {
		text := m.from(one).text
		return []piece{{text[:min(two.col-one.col, len(text))], two.col - one.col}}
	}
	pieces := []piece{m.from(one)}
	for _, line := range m.lines[one.line : two.line-1] {
		pieces = append(pieces, piece{line, len(line)})
	}
	return append(pieces, m.upTo(two))
}

func (m *modelFrame) moveMarks(to func(place) place) {
	for name, p := range m.marks {
		m.marks[name] = to(p)
	}
}

func (m *modelFrame) replace(first, last int, with []piece) {
	var lines []string
	for _, p := range with {
		lines = append(lines, p.text)
	}
	m.lines = slices.Replace(m.lines, first-1, last, lines...)
}

func (m *modelFrame) remove(one, two place) {
	// What is left of a line does not become the null line.
	keepsNull := m.isNull(two.line) && !m.isNull(one.line) && one.col > 1
	m.replace(one.line, two.line, joined([]piece{m.upTo(one)}, []piece{m.from(two)}))
	if keepsNull {
		m.lines = append(m.lines, "")
	}
	m.moveMarks(func(p place) place {
		switch {
		case p.before(one):
			return p
		case p.before(two):
			return one
		case p.line == two.line:
			return place{one.line, min(one.col+p.col-two.col, MaxStrLenP)}
		}
		return place{p.line - (two.line - one.line), p.col}
	})
}

// insert puts text in at dst, and returns the place after it.
func (m *modelFrame) insert(dst place, text []piece) place {
	end := place{dst.line + len(text) - 1, text[len(text)-1].width + 1}
	if len(text) == 1 {
		end.col += dst.col - 1
	}
	if end == dst {
		return end
	}
	becomesReal := m.isNull(dst.line) && (dst.col > 1 || end.col > 1)
	m.replace(dst.line, dst.line, joined(joined([]piece{m.upTo(dst)}, text), []piece{m.from(dst)}))
	if becomesReal {
		m.lines = append(m.lines, "")
	}
	m.moveMarks(func(p place) place {
		switch {
		case p.before(dst):
			return p
		case p.line == dst.line:
			return place{end.line, min(end.col+p.col-dst.col, MaxStrLenP)}
		}
		return place{p.line + end.line - dst.line, p.col}
	})
	return end
}

// move moves or copies text to the mark dst in to, which may be m. It returns
// where the text starts and ends there.
func (m *modelFrame) move(copying bool, count int, one, two place, to *modelFrame) (start, end place) {
	text := m.between(one, two)
	copies := text
	for range count - 1 {
		copies = joined(copies, text)
	}
	if !copying {
		m.remove(one, two)
	}
	start = to.marks["dst"]
	return start, to.insert(start, copies)
}

// mirror is a Display that keeps what the screen would show of each line on
// it, changing only what it is told has changed.
type mirror struct {
	noDisplay
	t     *testing.T
	shown map[*Line]string
}

// newMirror returns a mirror showing no lines, installed until the test ends.
func newMirror(t *testing.T) *mirror {
	d := &mirror{t: t, shown: map[*Line]string{}}
	SetDisplay(d)
	t.Cleanup(func() { SetDisplay(noDisplay{}) })
	return d
}

func (d *mirror) show(line *Line) {
	line.SetScrRowNr(1)
	d.shown[line] = line.text()
}

func (d *mirror) update(line *Line, text string) {
	require.NotZero(d.t, line.ScrRowNr(), "only lines on the screen are drawn")
	d.shown[line] = text
}

func (d *mirror) columns(line *Line, from, to int) string {
	return line.padded(from, to-from+1)
}

func (d *mirror) old(line *Line, from, to int) string {
	if to < from {
		return ""
	}
	text := d.shown[line]
	text += strings.Repeat(" ", max(to-len(text), 0))
	return text[from-1 : to]
}

func (d *mirror) CharsInserted(line *Line, col, count int) {
	d.update(line, d.old(line, 1, col-1)+d.columns(line, col, col+count-1)+d.old(line, col, len(d.shown[line])))
}

func (d *mirror) LineChanged(line *Line, first, last int) {
	d.update(line, d.old(line, 1, first-1)+d.columns(line, first, last)+d.old(line, last+1, len(d.shown[line])))
}

func (d *mirror) CharsDeleted(line *Line, col, count, oldUsed int) {
	require.Equal(d.t, len(d.shown[line]), oldUsed)
	d.update(line, d.old(line, 1, col-1)+d.old(line, col+count, len(d.shown[line])))
}

func (d *mirror) LineTruncated(line *Line) { d.update(line, d.old(line, 1, line.Used)) }

func (d *mirror) LineRedrawn(line *Line) { d.update(line, line.text()) }

func (d *mirror) LinesInserted(first *Line, count int, before *Line) {
	if before.ScrRowNr() == 0 {
		return
	}
	for line := range LinesBetween(first, before.Prev()) {
		d.show(line)
		count--
	}
	require.Zero(d.t, count)
}

func (d *mirror) LinesRemoved(_ *Frame, first, last *Line) {
	for line := range LinesBetween(first, last) {
		line.SetScrRowNr(0)
		delete(d.shown, line)
	}
}

func (d *mirror) requireRight() {
	d.t.Helper()
	for line, shown := range d.shown {
		require.Equal(d.t, strings.TrimRight(line.text(), " "), strings.TrimRight(shown, " "), "what is on the screen")
	}
}

// modelled is a frame along with the model of what it should hold.
type modelled struct {
	*Frame
	marks map[string]*Mark
	model modelFrame
}

func modelledLines(lines []string) *modelled {
	return &modelled{
		Frame: loadedFrame(lines...),
		marks: map[string]*Mark{},
		model: modelFrame{lines: append(lines, ""), marks: map[string]place{}},
	}
}

func newModelled(r *rand.Rand, d *mirror) *modelled {
	lines := make([]string, 1+r.IntN(5))
	for i := range lines {
		lines[i] = []string{"", "a", "bc", "def ", " ghij", "klmnopqrs"}[r.IntN(6)]
	}
	m := modelledLines(lines)
	from := r.IntN(2 * len(lines))
	for line := range m.Lines() {
		if line.Number() > from {
			d.show(line)
		}
	}
	for i := range 8 {
		m.mark(fmt.Sprintf("other%d", i), m.randomPlace(r))
	}
	return m
}

func (m *modelled) randomPlace(r *rand.Rand) place {
	line := 1 + r.IntN(len(m.model.lines))
	return place{line, 1 + r.IntN(len(m.model.lines[line-1])+3)}
}

func (m *modelled) mark(name string, p place) *Mark {
	mark := marksOn(m.Frame)(p.line, p.col)
	m.track(name, mark, p)
	return mark
}

func (m *modelled) track(name string, mark *Mark, p place) {
	m.marks[name] = mark
	m.model.marks[name] = p
}

func (m *modelled) requireRight(t *testing.T) {
	t.Helper()
	require.NoError(t, m.Check())
	require.Equal(t, m.model.lines, lineTexts(m.Frame))
	marks := map[string]place{}
	for name, mark := range m.marks {
		marks[name] = placeOf(mark)
		require.Contains(t, mark.Line.Marks(), mark)
	}
	require.Equal(t, m.model.marks, marks)
	held := 0
	for line := range m.Lines() {
		held += len(line.Marks())
	}
	want := len(m.marks) + 1
	if m.Marks[MarkModified] != nil {
		want++
	}
	require.Equal(t, want, held, "no mark is left behind")
}

// TestEditsAgainstAModel makes random edits, checking the text, every mark and
// what is on the screen against a simple model of each edit.
func TestEditsAgainstAModel(t *testing.T) {
	d := newMirror(t)

	for seed := range uint64(5000) {
		r := rand.New(rand.NewPCG(seed, 5))
		clear(d.shown)
		m := newModelled(r, d)
		dst := m
		if r.IntN(4) == 0 {
			dst = newModelled(r, d)
		}
		one, two := m.randomPlace(r), m.randomPlace(r)
		if two.before(one) {
			one, two = two, one
		}
		at := dst.randomPlace(r)
		count := 1 + r.IntN(3)

		var edit string
		switch r.IntN(6) {
		case 0:
			edit = fmt.Sprintf("remove %v-%v", one, two)
			require.True(t, Remove(m.mark("one", one), m.mark("two", two)))
			m.model.remove(one, two)
		case 1, 2:
			copying := r.IntN(2) == 0
			if !copying {
				count = 1
			}
			edit = fmt.Sprintf("move copying=%t %d of %v-%v to %v", copying, count, one, two, at)
			markOne, markTwo, dstMark := m.mark("one", one), m.mark("two", two), dst.mark("dst", at)
			movesText := one.line != two.line || one.col < two.col && one.col <= len(m.model.lines[one.line-1])
			dstBefore := slices.Clone(dst.model.lines)
			m.TextModified, dst.TextModified = false, false
			start, end, err := Move(copying, count, markOne, markTwo, dstMark, nil, nil)
			require.NoError(t, err)
			startAt, endAt := m.model.move(copying, count, one, two, &dst.model)
			if m != dst {
				require.Equal(t, movesText && !copying, m.TextModified, edit)
				if m.TextModified {
					require.Equal(t, *markTwo, *m.Marks[MarkModified])
				}
			}
			require.Equal(t, movesText || !slices.Equal(dstBefore, dst.model.lines), dst.TextModified, edit)
			if dst.TextModified {
				require.Equal(t, *end, *dst.Marks[MarkModified])
			}
			dst.track("start", start, startAt)
			dst.track("end", end, endAt)
		case 3:
			if m.model.isNull(one.line) {
				continue
			}
			newCol := 1 + r.IntN(6)
			edit = fmt.Sprintf("split %v to %d", one, newCol)
			equals, err := SplitLine(m.mark("one", one), newCol, nil)
			require.NoError(t, err)
			m.model.insert(one, []piece{{}, {"", newCol - 1}})
			m.track("equals", equals, one)
		case 4:
			edit = fmt.Sprintf("insert lines at %v", one)
			lines := []string{"tuv", "", "wx", "yz"}[:1+r.IntN(4)]
			var pieces []piece
			for _, line := range lines {
				pieces = append(pieces, piece{line, len(line)})
			}
			if m.model.isNull(one.line) && len(lines) > 1 {
				// The null line is made real even if the last line is empty.
				m.model.lines = append(m.model.lines, "")
			}
			equals, err := InsertTpar(tparOf(lines...), m.mark("one", one), nil)
			require.NoError(t, err)
			m.model.insert(one, pieces)
			m.track("equals", equals, one)
		case 5:
			edit = fmt.Sprintf("insert %d at %v", count, one)
			require.True(t, Insert(true, count, NewStrFrom("tuv"), 3, m.mark("one", one)))
			text := strings.Repeat("tuv", count)
			m.model.insert(one, []piece{{text, len(text)}})
		}
		ok := t.Run(fmt.Sprintf("seed %d %s", seed, edit), func(t *testing.T) {
			d.t = t
			m.requireRight(t)
			dst.requireRight(t)
			d.requireRight()
		})
		if !ok {
			t.FailNow()
		}
	}
}

// TestMovesAtTheLongestLine makes random moves and copies that leave a line
// about as long as one can be, checking that they are refused, changing
// nothing, only if a line would be too long.
func TestMovesAtTheLongestLine(t *testing.T) {
	filler := strings.Repeat("x", MaxStrLen)
	refused := 0
	for seed := range uint64(1500) {
		r := rand.New(rand.NewPCG(seed, 6))
		lines := make([]string, 2+r.IntN(3))
		for i := range lines {
			if lines[i] = filler[:r.IntN(6)]; r.IntN(2) == 0 {
				lines[i] = filler[:MaxStrLen-r.IntN(6)]
			}
		}
		m := modelledLines(lines)
		to := m
		if r.IntN(4) == 0 {
			to = modelledLines([]string{"x", filler[:MaxStrLen-r.IntN(6)]})
		}
		nearAnEnd := func(m *modelled) place {
			line := 1 + r.IntN(len(m.model.lines))
			if used := len(m.model.lines[line-1]); r.IntN(2) == 0 {
				return place{line, max(min(used-3+r.IntN(6), MaxStrLenP), 1)}
			}
			return place{line, 1 + r.IntN(4)}
		}
		one, two, at := nearAnEnd(m), nearAnEnd(m), nearAnEnd(to)
		if two.before(one) {
			one, two = two, one
		}
		// Move takes the columns between the text and markOne to be text when it
		// works out whether what is left will fit.
		one.col = min(one.col, len(m.model.lines[one.line-1])+1)
		copying := r.IntN(2) == 0
		count := 1
		if copying {
			count += r.IntN(2)
		}

		markOne, markTwo, dst := m.mark("one", one), m.mark("two", two), to.mark("dst", at)
		start, end := to.mark("start", place{1, 1}), to.mark("end", place{1, 1})
		before, toBefore := m.model.clone(), to.model.clone()
		startAt, endAt := m.model.move(copying, count, one, two, &to.model)
		to.model.marks["start"], to.model.marks["end"] = startAt, endAt
		longest := endAt.col - 1
		if !copying {
			// The text is taken out before it is put back, so what is left
			// must fit too.
			left := before.clone()
			left.remove(one, two)
			longest = max(longest, len(left.lines[one.line-1]))
		}
		for _, line := range to.model.lines {
			longest = max(longest, len(line))
		}

		newStart, newEnd, err := Move(copying, count, markOne, markTwo, dst, start, end)
		about := fmt.Sprintf("seed %d: copying=%t %d of %v-%v to %v makes %d", seed, copying, count, one, two, at, longest)
		if longest > MaxStrLen {
			require.ErrorIs(t, err, MsgNoRoomOnLine, about)
			m.model, to.model = before, toBefore
			refused++
		} else {
			require.NoError(t, err, about)
		}
		require.Same(t, start, newStart, about)
		require.Same(t, end, newEnd, about)
		for _, m := range []*modelled{m, to} {
			require.True(t, slices.Equal(m.model.lines, lineTexts(m.Frame)), about)
			for name, mark := range m.marks {
				require.Equal(t, m.model.marks[name], placeOf(mark), about)
			}
		}
	}
	require.NotZero(t, refused)
}
