// Tests that the script of keys typed at random does as they did.

package ludwig

import (
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// openedOutside is a file for a step to open from outside the editor.
type openedOutside string

// randomSteps are what a random session is made of, a group for each thing to cover.
var randomSteps = map[string][][]any{
	"typing": {
		{"ab"}, {"x y"}, {"x", ctrlA}, {"foo"}, {enter}, {tab}, {rubKey}, {"ab", rubKey, rubKey, rubKey}, {downKey}, {upKey}, {rightKey},
		{leftKey}, {ctrlD}, {ctrlK}, {`\>j`}, {`\<a`}, {`\>a`}, {`\2a`}, {`\-3j`}, {`\>d`}, {`\sl`}, {`\*u`, "ll"}, {`\yd`},
		{`\rfoo`, enter, "ba", enter, "y"}, {`\2rfoo`, enter, "ba", enter, "nyq"}, {terminal.Paste{Text: "p\nq"}}, {`\(a 2d [3a] )`},
		{`\(2a d)`}, {`\3(d)`},
	},
	"undo": {
		{ctrlUnderscore}, {ctrlUnderscore}, {ctrlUnderscore}, {ctrlUnderscore}, {ctrlY}, {ctrlY}, {`\2uu`}, {`\-2uu`}, {`\>uu`}, {`\<uu`},
	},
	"marks": {
		{`\m`}, {`\2m`}, {`\-2m`}, {`\@1a`}, {`\@2d`}, {`\=d`}, {`\=sdsp`, enter}, {`\@1sdq`, enter}, {`\-sdsp`, enter}, {`\scsp`, enter},
		{`\sjsp`, enter}, {`\stq`, enter}, {`\sasp`, enter, "new", enter}, {`\san`, enter, "heap", enter}, {`\scn`, enter},
		{`\(a 2m)`}, {`\(d 2m)`}, {`\(2a d m)`}, {`\(3a =sd/q/ d)`}, {`\(d -sd/q/)`}, {`\(d sa/n/x/)`}, {`\(sj/sp/ 2m)`}, {`\(d sj/q/ m)`},
	},
	"frames": {
		{`\edfoo`, enter}, {`\edludwig`, enter}, {`\edb`, enter}, {`\er`}, {`\er`}, {`\2er`}, {`\(ed/foo/ 2a d)`}, {`\(ed/foo/ a d er)`},
		{`\(ed/foo/ a 2m er)`}, {`\(ed/b/ i/w/ ed/ludwig/)`}, {`\(d ed/foo/ d er)`}, {`\(d 2m ed/foo/ d)`}, {`\(ed/foo/ 2a d ed/ludwig/ 3a)`},
		{`\(ed/foo/ sj/sp/ 2m er)`}, {`\(ed/foo/ {)`}, {`\(ed/foo/ uk/#/a/ ed/ludwig/ uk/#/i'k'/ m)`}, {`\(ed/b/ 2m ed/foo/ 2m er er)`},
		{`\(er 2m)`}, {`\2(ed/foo/ a 3m er 2m)`}, {`\(ed/c/ ed/ludwig/ ek/c/)`},
	},
	"settings": {
		{`\{`}, {`\(ep/o=n/ d)`}, {`\(2a d ep/t = t/)`}, {`\(2j ep/m=(.,30)/ d)`}, {`\epo=w`, enter, enter}, {`\(d ep/o=-n/ 2m)`}, {`\(d {)`},
		{`\uk~`, enter, "2a", enter}, {`\~`}, {`\(d uk/~/i'u'/)`},
	},
	"modes": {
		{`\i`}, {`\o`}, {`\(ep/k=o/ d)`}, {`\epk=i`, enter, enter}, {`\(ep/k=o/ i/v/)`}, {"zz"}, {`\(ep/k=i/)`}, {`\"`}, {rubKey, rubKey}, {enter},
	},
	"mouse": {
		{click(3, 2)}, {click(1, 1)}, {click(9, 1)}, {click(2, 4)}, {dragFrom(2, 1), dragTo(4, 1)}, {dragFrom(3, 1), dragTo(2, 2), rubKey},
		{dragFrom(5, 2), dragTo(1, 1), "r"}, {dragFrom(2, 1), dragTo(5, 1), terminal.Paste{Text: "P"}}, {`\=d`}, {`\(=d 2m)`},
	},
	"searches": {
		{`\gfoo`, enter, "y"}, {`\gfoo`, enter, "ny"}, {`\gfoo`, enter, "nq"}, {`\-gfoo`, enter, "y"}, {`\go`, enter, "y"}, {`\(g/foo/ d)`},
		{`\(g// 2d)`}, {`\epo=f`, enter, enter}, {`\gfoo`, tab, enter, "y"}, {`\gfo`, terminal.BackTabKey, enter, "y"}, {`\-go`, tab, enter, "y"},
		{`\go`, terminal.BackTabKey, terminal.BackTabKey, enter, "y"}, {`\(-g/oo/ m)`},
	},
	"files": {
		{openedOutside("a.txt")}, {openedOutside("b.txt")}, {openedOutside("a.txt")}, {`\er`}, {`\edludwig`, enter}, {"z"}, {`\(er d)`},
	},
	"interrupts": {
		{"w", ctrlC}, {downKey, ctrlC}, {`\gfoo`, enter, ctrlC}, {`\(2a d v&Sure? &)`, ctrlC}, {`\(ed/foo/ 2a v&Sure? &)`, ctrlC},
		{`\(ed/foo/ a er v&Sure? &)`, ctrlC}, {`\(2a 2m v&Sure? &)`, ctrlC},
	},
}

// randomSession is what to type, and how the frame that it is typed in starts.
type randomSession struct {
	steps   [][]any
	options []text.FrameOptionsElts
	at      markPlace
}

func newRandomSession(r *rand.Rand, groups []string) randomSession {
	s := randomSession{at: markPlace{1 + r.IntN(5), 1 + r.IntN(4)}}
	for _, option := range []text.FrameOptionsElts{text.OptNewLine, text.OptFindAsTyped, text.OptTabKeyInserts} {
		if r.IntN(3) == 0 {
			s.options = append(s.options, option)
		}
	}
	for range 3 + r.IntN(7) {
		group := randomSteps[groups[r.IntN(len(groups))]]
		s.steps = append(s.steps, group[r.IntN(len(group))])
	}
	return s
}

// recordedFrame is where the session is typed, and its script run.
func (s randomSession) recordedFrame(t *testing.T) (*Frame, *Editor, *fakeTerminal) {
	t.Helper()
	setUps := []frameSetUp{withTarget, withFrameFoo, withSpan("sp", "S"), withSpan("q", "QQ")}
	for _, option := range s.options {
		setUps = append(setUps, withOption(option))
	}
	frame, ed, ft := recordedFrame(t, recordedText, recordable{setUp: both(setUps...), at: s.at})
	closeFilesAfter(t, ed.Files())
	return frame, ed, ft
}

// undoneMarks watches for undoing or redoing that leaves a mark or a span elsewhere than it
// was when the frame was last as it is now, which a script does not do.
type undoneMarks struct {
	at    map[*Frame]map[any]string // by how many steps there are to undo, and by the text
	moved bool
}

func (u *undoneMarks) look() {
	for span := range spans.frames() {
		frame := span.Frame
		if frame.History == nil {
			continue
		}
		var places []string
		for nr := text.MarkEquals; nr <= text.MaxUserMarkNumber; nr++ {
			if mark := frame.Marks[nr]; mark != nil {
				places = append(places, fmt.Sprint(nr, placeOf(mark)))
			}
		}
		for other := range spans.all() {
			if other.Frame == nil && other.MarkOne.Line.Frame() == frame.Frame {
				places = append(places, fmt.Sprint(other.Name, placeOf(other.MarkOne), placeOf(other.MarkTwo)))
			}
		}
		if u.at[frame] == nil {
			u.at[frame] = map[any]string{}
		}
		now := fmt.Sprint(places)
		content := fmt.Sprint(frameText(frame))
		if frame.History.RedoSteps() > 0 {
			was, seen := u.at[frame][content]
			// Typing may have passed through a state that there was no chance to look at.
			u.moved = u.moved || seen && was != now || !seen && len(places) > 0
			was, seen = u.at[frame][frame.History.Steps()]
			u.moved = u.moved || seen && was != now
		}
		u.at[frame][content], u.at[frame][frame.History.Steps()] = now, now
	}
}

// randomOutcome is how the session went when it was typed, and when its script was run.
type randomOutcome struct {
	typed, ran map[string]any
	script     []string
	ok         bool
	finished   bool // rather than left at a prompt
	marksMoved bool // by undoing
}

// isWritten reports whether the script has commands for all that was typed.
func (o randomOutcome) isWritten() bool {
	return !slices.ContainsFunc(o.script, func(line string) bool {
		for _, comment := range []string{"undone only", "came after", "interrupted: (", "did not", "no way"} {
			if strings.HasPrefix(line, commentStart+comment) {
				return true
			}
		}
		return false
	})
}

func (s randomSession) run(t *testing.T) randomOutcome {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"a.txt", "b.txt"} {
		writeFile(t, filepath.Join(dir, name), "foo "+name+"\nsecond\n")
	}
	var o randomOutcome
	t.Run("Typed", func(t *testing.T) {
		frame, ed, ft := s.recordedFrame(t)
		watched := undoneMarks{at: map[*Frame]map[any]string{}}
		var keys []any
		// carryOn ends a message or a question that the step has left.
		carryOn := func() {
			if recorder.open != nil && recorder.open.asked != nil && !recorder.open.asked.noted {
				ft.TypeString(enter)
			}
		}
		for _, step := range s.steps {
			for _, key := range step {
				keys = append(keys, watched.look)
				if name, ok := key.(openedOutside); ok {
					keys = append(keys, func() { ft.filesToOpen = []string{filepath.Join(dir, string(name))} }, terminal.OpenKey)
				} else {
					keys = append(keys, key)
				}
			}
			keys = append(keys, watched.look, carryOn, carryOn, carryOn)
		}
		recorder = &recording{}
		typeKeys(t, frame, ed, ft, append(keys, ctrlA, "Z", ctrlA)...)
		o.finished = recorder.open != nil && recorder.open.asked == nil
		o.typed, o.script, o.marksMoved = sessionNow(), recorder.script().lines(), watched.moved
	})
	t.Run("Run", func(t *testing.T) {
		frame, ed, _ := s.recordedFrame(t)
		Screen.Fixup(frame)
		text.BeginStep(frame.Frame)
		_, o.ok = runCommands(t, frame, ed, append(slices.Clone(o.script), "")...)
		text.EndStep()
		o.ok = o.ok || onlyComments(strings.Join(o.script, "\n"))
		o.ran = sessionNow()
	})
	return o
}

func (s randomSession) String() string {
	return fmt.Sprintf("at %v with options %v: %q", s.at, s.options, s.steps)
}

// TestRecordingRandomKeys types the same random sessions each time. Undoing may leave marks
// and spans elsewhere than the script does, as it does not put them back. They are then not
// compared.
func TestRecordingRandomKeys(t *testing.T) {
	const sessions = 60
	for _, groups := range []string{
		"typing", "typing undo", "typing marks", "typing marks undo", "typing frames undo", "typing settings modes undo",
		"typing mouse undo", "typing searches undo", "typing files frames undo", "typing interrupts undo",
		"typing undo marks frames settings modes mouse searches files interrupts",
	} {
		t.Run(groups, func(t *testing.T) {
			compared := 0
			for seed := range uint64(sessions) {
				s := newRandomSession(rand.New(rand.NewPCG(seed, 1)), strings.Fields(groups))
				o := s.run(t)
				require.True(t, o.finished, "left at a prompt: seed %d, %v", seed, s)
				if !o.isWritten() {
					continue
				}
				compared++
				if o.marksMoved {
					o.typed, o.ran = withoutMarks(o.typed), withoutMarks(o.ran)
				}
				require.True(t, o.ok, "stopped: seed %d, %v\nscript: %q", seed, s, o.script)
				require.Equal(t, o.typed, o.ran, "seed %d, %v\nscript: %q", seed, s, o.script)
			}
			assert.Greater(t, compared, sessions/4)
		})
	}
}
