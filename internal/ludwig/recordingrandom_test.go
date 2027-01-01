// Tests that the script of keys typed at random does as they did.

package ludwig

import (
	"fmt"
	"maps"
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

// namedFile is a file for a step to name, in the directory of the session.
type namedFile string

// ifAsked are keys for a step to type only if quitting and closing would both ask about a
// frame, as they would otherwise end the test.
type ifAsked []any

// randomSteps are what a random session is made of, a group for each thing to cover.
var randomSteps = map[string][][]any{
	"typing": {
		{"ab"}, {"x y"}, {"x", ctrlA}, {"foo"}, {enter}, {tab}, {rubKey}, {"ab", rubKey, rubKey, rubKey}, {downKey}, {upKey}, {rightKey},
		{leftKey}, {ctrlD}, {ctrlK}, {`\>j`}, {`\<a`}, {`\>a`}, {`\2a`}, {`\-3j`}, {`\>d`}, {`\sl`}, {`\*u`, "ll"}, {`\yd`},
		{`\rfoo`, enter, "ba", enter, "y"}, {`\2rfoo`, enter, "ba", enter, "nyq"}, {terminal.Paste{Text: "p\nq"}}, {`\(a 2d [3a] )`},
		{`\(2a d)`}, {`\3(d)`}, {`\(=d 2m)`},
	},
	"undo": {
		{ctrlUnderscore}, {ctrlUnderscore}, {ctrlUnderscore}, {ctrlUnderscore}, {ctrlY}, {ctrlY}, {`\2uu`}, {`\-2uu`}, {`\>uu`}, {`\<uu`}, {`\2uu`, `\-2uu`},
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
		{`\(er 2m)`}, {`\(ed/foo/ d 2a)`}, {`\(ed/foo/ d 2a)`, "ab", ctrlA}, {`\2(ed/foo/ a 3m er 2m)`}, {`\(ed/c/ ed/ludwig/ ek/c/)`},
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
		{dragFrom(5, 2), dragTo(1, 1), "r"}, {dragFrom(2, 1), dragTo(5, 1), terminal.Paste{Text: "P"}}, {`\=d`}, {`\(=d 2m)`}, {click(1, 3), rubKey, `\(=d 2m)`}, {click(1, 2), rubKey},
	},
	"searches": {
		{`\gfoo`, enter, "y"}, {`\gfoo`, enter, "ny"}, {`\gfoo`, enter, "nq"}, {`\-gfoo`, enter, "y"}, {`\go`, enter, "y"}, {`\(g/foo/ d)`},
		{`\(g// 2d)`}, {`\epo=f`, enter, enter}, {`\gfoo`, tab, enter, "y"}, {`\gfo`, terminal.BackTabKey, enter, "y"}, {`\-go`, tab, enter, "y"},
		{`\go`, terminal.BackTabKey, terminal.BackTabKey, enter, "y"}, {`\(-g/oo/ m)`},
		{`\rfoo`, enter, "ba", enter, "q"}, {`\2rfoo`, enter, "ba", enter, "nq"}, {`\rlast`, enter, "l", enter, "n"}, {`\(r//x/)`},
	},
	"files": {
		{openedOutside("a.txt")}, {openedOutside("b.txt")}, {openedOutside("a.txt")}, {`\er`}, {`\edludwig`, enter}, {"z"}, {`\(er d)`},
	},
	// What is read cannot be undone, and a script may not do as typing did that is undone or
	// redone after it, so these are not for sessions that undo.
	"reads": {
		{openedOutside("a.txt")}, {`\edq1`, enter}, {`\edq1`, enter, `\fi`, namedFile("a.txt"), enter, `\edludwig`, enter}, {`\fi`, namedFile("a.txt"), enter}, {`\fi`, namedFile("b.txt"), enter},
	},
	"quits": {
		{ifAsked{`\q`, "n"}}, {ifAsked{`\q`, "n"}}, {ifAsked{`\(a q)`, "n"}}, {ifAsked{`\(sj/sp/ q)`, "n"}}, {ifAsked{`\(ed/b/ q)`, "n"}},
		{ifAsked{`\(ed/foo/ 2a q)`, "n"}}, {ifAsked{`\q`, ctrlC}}, {ifAsked{terminal.CloseKey, "c"}}, {ifAsked{terminal.CloseKey, "c"}},
		{`\edfoo`, enter}, {`\edb`, enter}, {`\edludwig`, enter}, {`\sjsp`, enter}, {`\(d sj/sp/)`}, {`\(ed/foo/ d 2a)`},
		{`\(d ed/foo/ d ed/ludwig/)`}, {`\(sj/sp/ v&Sure? &)`, ctrlC}, {`\er`}, {`\er`}, {`\2er`}, {`\(er d)`}, {`\(er a er 2m)`},
		{ifAsked{`\(ed/foo/ 2a q)`, "n"}, `\(=d 2m)`}, {`\(ed/foo/ 2a v&Sure? &)`, ctrlC, `\(=d 2m)`},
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
	// quits is set if it may quit, and so starts with frames that have something to lose.
	quits bool
	// inFoo is set to type it in FOO, entered from LUDWIG, and run the script there once that is
	// entered from another frame.
	inFoo bool
}

func newRandomSession(r *rand.Rand, groups []string) randomSession {
	s := randomSession{at: markPlace{1 + r.IntN(5), 1 + r.IntN(4)}}
	for _, option := range []text.FrameOptionsElts{text.OptNewLine, text.OptFindAsTyped, text.OptTabKeyInserts} {
		if r.IntN(3) == 0 {
			s.options = append(s.options, option)
		}
	}
	s.quits = slices.Contains(groups, "quits")
	s.inFoo = s.quits && r.IntN(2) == 0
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
	if s.quits {
		setUps = append(setUps, withInputFile, withFooToAskAbout)
	}
	frame, ed, ft := recordedFrame(t, recordedText, recordable{setUp: both(setUps...), at: s.at})
	closeFilesAfter(t, ed.Files())
	if s.quits {
		for span := range spans.frames() {
			span.Frame.TextModified = false
		}
		frame.ModifiedAtDot()
	}
	return frame, ed, ft
}

// startFrom returns the frame to start in, entered from the frame named from if it is FOO.
func (s randomSession) startFrom(t *testing.T, frame *Frame, ed *Editor, from string) *Frame {
	t.Helper()
	if !s.inFoo {
		return frame
	}
	if s.goesUp() {
		// Where that leads is up to where FOO was entered from.
		from = "LUDWIG"
	}
	foo, ok := runCommands(t, frame, ed, "ED/other/ ED/"+from+"/ ED/foo/")
	require.True(t, ok)
	return foo
}

// goesUp reports whether the session has an ER.
func (s randomSession) goesUp() bool {
	return slices.ContainsFunc(s.steps, func(step []any) bool { return strings.Contains(fmt.Sprint(step...), "er") })
}

func quittingAsks() bool {
	for span := range spans.frames() {
		if f := span.Frame; f.TextModified && f.OutputFile == 0 && f.InputFile != 0 {
			return true
		}
	}
	return false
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
		for _, comment := range []string{"undone only", "came after", "did not compile", "no way"} {
			if strings.HasPrefix(line, commentStart+comment) {
				return true
			}
		}
		// Where a procedure went is written, but not what else it did.
		stopped := strings.HasPrefix(line, commentStart+"interrupted: (") || strings.HasPrefix(line, commentStart+"did not quit: (")
		return stopped && (strings.Contains(line, " d ") || strings.Contains(line, " 2m "))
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
		frame = s.startFrom(t, frame, ed, "LUDWIG")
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
				switch key := key.(type) {
				case openedOutside:
					keys = append(keys, func() { ft.filesToOpen = []string{filepath.Join(dir, string(key))} }, terminal.OpenKey)
				case namedFile:
					keys = append(keys, filepath.Join(dir, string(key)))
				case ifAsked:
					asks := false
					keys = append(keys, func() { asks = quittingAsks() })
					for _, asked := range key {
						keys = append(keys, func() {
							switch asked := asked.(type) {
							case string:
								if asks {
									ft.TypeString(asked)
								}
							case int:
								if asks {
									ft.Type(asked)
								}
							}
						})
					}
				default:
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
		frame = s.startFrom(t, frame, ed, "BAR")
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
	return fmt.Sprintf("at %v with options %v, in FOO %v: %q", s.at, s.options, s.inFoo, s.steps)
}

// withoutReturns leaves out where ER leads, and the frames that only it was entered from.
func withoutReturns(session map[string]any) map[string]any {
	without := maps.Clone(session)
	delete(without, "frame BAR")
	for name, now := range without {
		if frame, ok := now.(frameNow); ok {
			frame.returnsTo = ""
			without[name] = frame
		}
	}
	return without
}

// TestRecordingRandomKeys types the same random sessions each time. Undoing may leave marks
// and spans elsewhere than the script does, as it does not put them back. They are then not
// compared.
func TestRecordingRandomKeys(t *testing.T) {
	const sessions = 60
	for _, groups := range []string{
		"typing", "typing undo", "typing marks", "typing marks undo", "typing frames undo", "typing settings modes undo",
		"typing mouse undo", "typing searches undo", "typing files frames undo", "typing reads files frames", "typing interrupts undo",
		"typing quits", "typing quits marks undo",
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
				if s.quits {
					o.typed, o.ran = withoutReturns(o.typed), withoutReturns(o.ran)
				}
				require.True(t, o.ok, "stopped: seed %d, %v\nscript: %q", seed, s, o.script)
				require.Equal(t, o.typed, o.ran, "seed %d, %v\nscript: %q", seed, s, o.script)
			}
			assert.Greater(t, compared, sessions/4)
		})
	}
}
