package ludwig

import (
	"fmt"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
	"math/rand/v2"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// choices makes the choices of a random test from bytes, so that the fuzzer
// can shorten a sequence that fails. Once they run out every choice is 0.
type choices struct{ data []byte }

func (c *choices) below(n int) int {
	if len(c.data) == 0 {
		return 0
	}
	b := int(c.data[0])
	c.data = c.data[1:]
	return b % n
}

func (c *choices) of(from ...string) string { return from[c.below(len(from))] }

func (c *choices) several(most int, from ...string) string {
	var b strings.Builder
	for range c.below(most + 1) {
		b.WriteString(c.of(from...))
	}
	return b.String()
}

func (c *choices) text() string {
	return c.several(6, "a", "Word", "two words", " ", "    ", "\t", ".", "é", "漢", "e\u0301", "a rather longer piece of text ", "\n")
}

func (c *choices) lead() string {
	return c.of("", "", "", "+", "-", "2", "3", "7", "40", "-2", "-5", ">", "<", "=", "@1", "@2")
}

// command returns a command that touches nothing but the frames, their spans
// and the screen. It may be one that is refused.
func (c *choices) command() string {
	lead := c.lead()
	switch c.below(8) {
	case 0:
		return lead + c.of("I", "O") + "'" + c.text() + "'"
	case 1:
		return lead + c.of("A", "J", "UM'+1,+2'", "UM'-2,5'", "UM'3,1'", "N'a'", "N'a..z'", "BR' '", "YA", "ZU", "ZD", "ZL", "ZR", "ZT", "ZB", "M", "G'o'", "G/ /", "G`+A`")
	case 2:
		return lead + c.of("D", "K", "L", "C", "?", "SL", "SW", "ZC", "ZZ", "YD", "\"", "'", "*U", "*L", "*E")
	case 3:
		return lead + c.of("YF", "YJ", "YS", "YC", "YL", "YR", "UB", "UI", "{", "}")
	case 4:
		return lead + c.of("R/o/00/", "R/ /'"+"\n'", "R/a//", "R`+A`x`", "R/Word/漢/")
	case 5:
		return lead + c.of("SD's'", "ST's'", "SC's'", "SJ's'", "SA's'"+c.text()+"'", "ED'other'", "ER")
	case 6:
		return lead + c.of("WF", "WB", "WL", "WR", "WS", "WT", "WE", "WM", "WN", "WH")
	default:
		return c.of("EP'M=(5,30)'", "EP'M=(1,12)'", "EP'H=6'", "EP'W=20'", "EP'V=(2,2)'", "EP'T=W4'", "EP'T=S'", "EP'I=T'", "EP'I=S'", "EP'O=(W,I)'", "EP'O=N'", "EP'O=V'", "EP'O=A'", "FF'-w 4'")
	}
}

func (c *choices) commandLine() string {
	commands := []string{c.command()}
	for c.below(3) == 1 {
		commands = append(commands, c.command())
	}
	line := strings.Join(commands, " ")
	if c.below(6) == 1 {
		return fmt.Sprintf("%d(%s)", 2+c.below(3), line)
	}
	return line
}

// undoable is a step in a frame's history: the frame before it and after it.
// Only undoing a step that began in the frame is sure to put Dot back.
type undoable struct {
	before, after frameView
	beganHere     bool
}

// randomEdits is a run of random edits, and what undoing and redoing them should
// give in each frame.
type randomEdits struct {
	t      *testing.T
	ed     *Editor
	ft     *fakeTerminal
	frame  *Frame
	done   map[*Frame][]undoable
	undone map[*Frame][]undoable
	log    string
}

func fullView(frame *Frame) frameView {
	view := viewOf(frame)
	for i, line := 0, frame.FirstLine(); line.Next() != nil; i, line = i+1, line.Next() {
		view.lines[i] = tabbedText(line)
	}
	return view
}

func (e *randomEdits) views() map[*Frame]frameView {
	views := map[*Frame]frameView{}
	for span := range spans.frames() {
		if span.Frame.History != nil {
			views[span.Frame] = fullView(span.Frame)
		}
	}
	return views
}

func (e *randomEdits) run(commands string) {
	e.log += fmt.Sprintf("\n%q", commands)
	started := e.frame
	before := e.views()
	text.BeginStep(started.Frame)
	e.frame, _ = runCommands(e.t, started, e.ed, strings.Split(commands, "\n")...)
	text.EndStep()
	terminal.ClearInterrupt()
	for frame, after := range e.views() {
		was, existed := before[frame]
		if !existed {
			was = frameView{line: 1, col: 1}
		}
		if frame.History.Steps() == len(e.done[frame]) {
			require.Equal(e.t, was.lines, after.lines, "changed %s but recorded nothing: %s", frame.Span.Name, e.log)
			continue
		}
		require.Equal(e.t, len(e.done[frame])+1, frame.History.Steps(), e.log)
		e.done[frame] = append(e.done[frame], undoable{was, after, frame == started})
		e.undone[frame] = nil
	}
	e.requireSound()
}

func (e *randomEdits) undo() {
	steps := e.done[e.frame]
	last := len(steps) - 1
	e.log += "\nundo"
	require.Equal(e.t, last >= 0, e.frame.Undo(), e.log)
	if last < 0 {
		return
	}
	want := steps[last].before
	if !steps[last].beganHere {
		want.line, want.col = e.frame.Dot.Line.Number(), e.frame.Dot.Col
	}
	require.Equal(e.t, want, fullView(e.frame), e.log)
	e.done[e.frame] = steps[:last]
	e.undone[e.frame] = append(e.undone[e.frame], steps[last])
	e.requireSound()
}

func (e *randomEdits) redo() {
	steps := e.undone[e.frame]
	last := len(steps) - 1
	e.log += "\nredo"
	require.Equal(e.t, last >= 0, e.frame.Redo(), e.log)
	if last < 0 {
		return
	}
	require.Equal(e.t, steps[last].after, fullView(e.frame), e.log)
	e.undone[e.frame] = steps[:last]
	e.done[e.frame] = append(e.done[e.frame], steps[last])
	e.requireSound()
}

// requireSound checks that the frames are consistent, and that the screen shows
// what drawing it again would.
func (e *randomEdits) requireSound() {
	require.NoError(e.t, validateCommand(e.frame, e.ed), e.log)
	Screen.ClearMsgs(false)
	Screen.Fixup(e.frame)
	require.NoError(e.t, validateCommand(e.frame, e.ed), e.log)
	shown := e.ft.Rows()
	Screen.redraw()
	Screen.expand(true, true)
	require.Equal(e.t, e.ft.Rows(), shown, e.log)
}

// forgetSlack moves Dot off the lines that have slack, as a list of all the
// frames with any would otherwise grow with every sequence of edits.
func forgetSlack() {
	for span := range spans.frames() {
		span.Frame.Dot = text.MarkCreate(span.Frame.LastLine(), 1, span.Frame.Dot)
	}
	text.EndStep()
}

// FuzzEdits runs random commands on random text. Whatever they do, the frames
// must stay consistent, the screen right, and every step must undo and redo.
func FuzzEdits(f *testing.F) {
	for seed := range uint64(300) {
		r := rand.New(rand.NewPCG(seed, 17))
		data := make([]byte, 40+r.IntN(160))
		for i := range data {
			data[i] = byte(r.Uint32())
		}
		f.Add(data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		c := &choices{data}
		var content []string
		for range 1 + c.below(30) {
			content = append(content, strings.ReplaceAll(c.text(), "\n", ""))
		}
		frame, ed, ft := commandFrame(t, content...)
		t.Cleanup(forgetSlack)
		e := &randomEdits{t, ed, ft, frame, map[*Frame][]undoable{}, map[*Frame][]undoable{}, fmt.Sprintf("%q", content)}
		defer func() {
			if p := recover(); p != nil {
				t.Fatalf("panic: %v\n%s\nMessages: %s", p, debug.Stack(), e.log)
			}
		}()
		for steps := 0; len(c.data) > 0 && steps < 60; steps++ {
			switch c.below(6) {
			case 1:
				e.undo()
			case 2:
				e.redo()
			default:
				e.run(c.commandLine())
			}
		}
		for len(e.done[e.frame]) > 0 {
			e.undo()
		}
		for len(e.undone[e.frame]) > 0 {
			e.redo()
		}
	})
}
