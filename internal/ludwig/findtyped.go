// Finding G's target as it is typed, with option F.

package ludwig

import (
	"slices"
	"strings"
	"unicode"

	"ludwig-go/internal/pattern"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// findState is what is known of where a target is.
type findState int

const (
	findPending findState = iota // not looked for yet, or not to the end
	findNothing                  // the reply is not a target that can be looked for as it is typed
	findMissing
	findHit
)

// findPlace is the reply after a key, and the match found for it.
type findPlace struct {
	reply string
	// from is the match that the search for reply carries on from: the last
	// one stepped to. If its line is nil, the search starts where Dot was.
	from searchHit
	// stepped is whether the key went to another match rather than changing
	// the reply.
	stepped bool

	state  findState
	target searchTarget
	hit    searchHit
}

// finder finds the target of G as it is typed at its prompt.
type finder struct {
	ss        *ScreenState
	frame     *Frame
	prompt    string
	row       int // where the prompt is
	count     int
	backwards bool

	// Where Dot was, on the screen and in the frame, and what the window
	// showed.
	origin  text.Mark
	dotRow  int
	topLine *text.Line
	offset  int

	// places has a place for each key that BACKSPACE can take back, after
	// the one for no reply.
	places []findPlace
	// recalling is whether the last key may have brought back an earlier
	// reply, which is looked for afresh.
	recalling bool
	// shown is the place on the screen.
	shown findPlace
}

// findsAsTyped reports whether s, a G, finds its target as it is typed:
// option F is on, and the target is to be typed at a prompt in screen mode.
func findsAsTyped(s *execState) bool {
	const minRows = 3
	return terminal.LudwigMode == terminal.LudwigScreen &&
		s.currentFrame.Options.Has(text.OptFindAsTyped) &&
		s.currentFrame.ScrHeight >= minRows &&
		!s.fromSpan && s.count != 0 &&
		s.tparam != nil && s.tparam.Dlm == text.TpdPrompt && s.tparam.Con == nil
}

// findAsTyped prompts for the target of G in frame, showing the match that
// count leads to as the target is typed, and reports whether G has found it.
// The match has been seen, so it is not asked about. If the reply is not a
// target that can be looked for so, it is returned for G to deal with.
func (ss *ScreenState) findAsTyped(frame *Frame, tparam *text.TPar, count int) (found bool, reply *text.TPar) {
	ss.hideSearch()
	ss.Fixup(frame)
	if terminal.Interrupted() {
		return false, nil
	}
	f := newFinder(ss, frame, tparam, count)
	place := f.ask()
	if place == nil {
		f.goBack()
		return false, nil
	}
	ss.keepReply(GetPrompt, place.reply)
	recorder.reply(1, place.reply)
	if place.state == findNothing {
		f.goBack()
		str := text.NewStrFrom(place.reply)
		return false, &text.TPar{Str: str, Len: str.Len()}
	}

	frame.GetTpar = place.target.TPar
	if place.target.table != nil {
		frame.GetPatternPtr = place.target.table
	}
	if place.state == findMissing {
		f.goBack()
		return false, nil
	}
	if recorder != nil {
		recorder.foundAfter(f.countsTo(place))
	}
	f.accept(place)
	return true, nil
}

// countsTo returns the counts of the Gs that, one after the other, lead from where
// Dot was to the match at place, which may be before it. It returns nil if none do, as
// when Dot was inside the match.
func (f *finder) countsTo(place *findPlace) []int {
	direction := 1
	if f.backwards {
		direction = -1
	}
	if count := f.matchesTo(place, f.origin, f.backwards); count > 0 {
		return []int{count * direction}
	}
	// A G the other way leaves Dot at the wrong end of the match.
	wrongEnd := text.Mark{Line: place.hit.line, Col: place.hit.start}
	if f.backwards {
		wrongEnd.Col = place.hit.finish
	}
	count := f.matchesTo(place, f.origin, !f.backwards)
	if count == 0 || f.matchesTo(place, wrongEnd, f.backwards) != 1 {
		return nil
	}
	return []int{-count * direction, direction}
}

func (f *finder) matchesTo(place *findPlace, from text.Mark, backwards bool) int {
	s := newSearch(f.frame, place.target, from, backwards)
	for count := 1; ; count++ {
		switch hit, found := s.next(terminal.Interrupted); {
		case !found:
			return 0
		case hit == place.hit:
			return count
		}
	}
}

func newFinder(ss *ScreenState, frame *Frame, tparam *text.TPar, count int) *finder {
	f := &finder{
		ss:        ss,
		frame:     frame,
		prompt:    CmdTable.Prompts[GetPrompt],
		row:       terminal.TerminalInfo.Height,
		count:     text.Abs(count),
		backwards: count < 0,
		origin:    *frame.Dot,
		dotRow:    frame.Dot.Line.ScrRowNr(),
		topLine:   ss.TopLine,
		offset:    frame.ScrOffset,
		places:    []findPlace{{state: findNothing}},
		shown:     findPlace{state: findNothing},
	}
	if tparam.Len != 0 {
		f.prompt = tparam.Str.Slice(1, tparam.Len)
	}
	return f
}

// ask prompts for the target, and returns the place for the reply once that
// has been looked for, or nil if it is interrupted.
func (f *finder) ask() *findPlace {
	// The prompt covers the bottom row, so keep the matches off it.
	marginBottom := f.frame.MarginBottom
	f.frame.MarginBottom = max(marginBottom, 1)
	defer func() { f.frame.MarginBottom = marginBottom }()
	defer f.ss.restoreRow(f.row)

	terminal.MoveCurs(1, f.row)
	reply, length := terminal.GetHelpedInput(f.prompt, text.MaxStrLen, terminal.ReplyHelp{
		Changed: func(_, reply string) { f.changed(reply) },
		Earlier: f.ss.replies[GetPrompt],
		Key:     f.press,
		Note:    f.note,
	})
	if terminal.Interrupted() {
		return nil
	}
	place := f.follow(reply.Slice(1, length))
	f.look(place, terminal.Interrupted)
	if terminal.Interrupted() {
		return nil
	}
	return place
}

// accept moves Dot and Equals to the match at place, and leaves the matches
// shown if option G is on.
func (f *finder) accept(place *findPlace) {
	place.hit.moveDot(f.frame, f.backwards)
	place.hit.moveEquals(f.frame, f.backwards)
	f.ss.hideSearch()
	f.ss.searchStarting(f.frame, place.target)
}

func (f *finder) last() *findPlace {
	return &f.places[len(f.places)-1]
}

// follow returns the place for reply, once it has made one for each character
// typed since the last.
func (f *finder) follow(reply string) *findPlace {
	last := f.last()
	if reply == last.reply {
		f.recalling = false
		return last
	}
	if f.recalling || !strings.HasPrefix(reply, last.reply) {
		f.places = f.places[:1]
	}
	f.recalling = false
	known := len(f.last().reply)
	for i, r := range reply[known:] {
		last := f.last()
		from := last.from
		if last.stepped {
			from = last.hit
		}
		end := known + i + len(string(r))
		f.places = append(f.places, findPlace{reply: reply[:end], from: from})
	}
	return f.last()
}

// press does what key does at the prompt, if it is one that goes to another
// match or takes back the last key.
func (f *finder) press(key int, reply string) (becomes string, ok, handled bool) {
	place := f.follow(reply)
	switch {
	case key == terminal.UpKey, key == terminal.DownKey:
		f.recalling = true
	case key == terminal.BS, key == terminal.DEL:
		if len(f.places) == 1 {
			return reply, false, true
		}
		f.places = f.places[:len(f.places)-1]
		return f.last().reply, true, true
	case key == '\t', !unicode.IsPrint(rune(key)) && CmdTable.binding(key).Command == CmdGet:
		ok = f.step(place, f.backwards)
		return f.last().reply, ok, true
	case key == terminal.BackTabKey:
		ok = f.step(place, !f.backwards)
		return f.last().reply, ok, true
	}
	return reply, false, false
}

// step goes from place to the match before or after it, or from no reply to
// that of the frame's last target. It reports whether there is one.
func (f *finder) step(place *findPlace, backwards bool) bool {
	next := findPlace{reply: place.reply, stepped: true}
	if place.reply == "" {
		next.reply = targetReply(f.frame.GetTpar)
		if next.reply == "" || !f.readTarget(&next, terminal.Interrupted) {
			return false
		}
		count := 1
		if backwards == f.backwards {
			count = f.count
		}
		next.hit, next.state = find(newSearch(f.frame, next.target, f.origin, backwards), count, terminal.Interrupted)
		next.stepped = next.state == findHit
		f.places = append(f.places, next)
		return true
	}

	f.look(place, terminal.Interrupted)
	if place.state != findHit {
		return false
	}
	next.target = place.target
	if backwards {
		next.hit, next.state = f.before(next.target, place.hit, terminal.Interrupted)
	} else {
		next.hit, next.state = find(searchAfter(f.frame, next.target, place.hit), 1, terminal.Interrupted)
	}
	if next.state != findHit {
		return false
	}
	f.places = append(f.places, next)
	return true
}

// look finds the match for place, if that is not known yet. It leaves it
// unknown if stopped says to give up.
func (f *finder) look(place *findPlace, stopped func() bool) {
	if place.state != findPending || !f.readTarget(place, stopped) {
		return
	}
	switch from := place.from; {
	case from.line == nil:
		place.hit, place.state = find(newSearch(f.frame, place.target, f.origin, f.backwards), f.count, stopped)
	case f.backwards:
		for _, m := range place.target.matchesOn(f.frame, from.line) {
			if m.start == from.start {
				place.hit, place.state = searchHit{from.line, m}, findHit
				return
			}
		}
		place.hit, place.state = f.before(place.target, from, stopped)
	default:
		start := text.Mark{Line: from.line, Col: from.start}
		place.hit, place.state = find(newSearch(f.frame, place.target, start, false), 1, stopped)
	}
}

// find returns the last of count matches of s.
func find(s *search, count int, stopped func() bool) (searchHit, findState) {
	var hit searchHit
	for range count {
		var found bool
		if hit, found = s.next(stopped); !found {
			if s.line != nil {
				return searchHit{}, findPending
			}
			return searchHit{}, findMissing
		}
	}
	return hit, findHit
}

// before finds the last match of target before hit.
func (f *finder) before(target searchTarget, hit searchHit, stopped func() bool) (searchHit, findState) {
	for line := hit.line; line != nil; line = line.Prev() {
		if stopped() {
			return searchHit{}, findPending
		}
		for _, m := range slices.Backward(target.matchesOn(f.frame, line)) {
			if line != hit.line || m.finish <= hit.start && m != hit.searchMatch {
				return searchHit{line, m}, findHit
			}
		}
	}
	return searchHit{}, findMissing
}

// readTarget works out the target that place's reply is, and reports whether
// it can be looked for. One in quotes that are not closed yet cannot, nor can
// one that takes text from a span or another prompt.
func (f *finder) readTarget(place *findPlace, stopped func() bool) bool {
	target := text.TPar{Str: text.NewStrFrom(place.reply)}
	target.Len = target.Str.Len()
	if target.Len == 0 {
		place.state = findNothing
		return false
	}
	if delimiter := target.Str.Get(1); isNestingDelimiter(delimiter) {
		quoted := delimiter == text.TpdSmart || delimiter == text.TpdExact || delimiter == text.TpdLit
		if !quoted || target.Len < 3 || target.Str.Get(target.Len) != delimiter {
			place.state = findNothing
			return false
		}
		target.Dlm = delimiter
		target.Len -= 2
		target.Str = text.NewStrCopy(target.Str, 2, target.Len, target.Len)
	}
	place.target = searchTarget{TPar: target, dotCol: f.origin.Col}
	if target.Dlm != text.TpdSmart {
		return true
	}
	table, err := compilePattern(noDereference, target, nil, stopped)
	if err != nil {
		if !stopped() {
			place.state = findNothing
		}
		return false
	}
	place.target.table = table
	return true
}

func noDereference(*text.TPar, pattern.DerefKind, *text.TPar) error {
	return text.ErrQuiet
}

// targetReply returns the reply to G's prompt that gives target.
func targetReply(target text.TPar) string {
	if target.Len == 0 {
		return ""
	}
	reply := target.Str.Slice(1, target.Len)
	if isNestingDelimiter(target.Dlm) {
		return string(target.Dlm) + reply + string(target.Dlm)
	}
	return reply
}

// changed shows the match for reply, unless a key is typed before it is found.
func (f *finder) changed(reply string) {
	place := f.follow(reply)
	// The prompt cannot move, so a new size of screen waits until it ends.
	if terminal.TtWinChanged {
		return
	}
	calls := 0
	f.look(place, func() bool {
		// Asking about keys costs more than looking through a short line.
		calls++
		return terminal.Interrupted() || calls%64 == 0 && terminal.KeyPending()
	})
	if place.state != findPending {
		f.show(*place)
	}
}

// note returns what the prompt says of the place on the screen.
func (f *finder) note() string {
	if f.shown.state == findMissing {
		return noMatch
	}
	return ""
}

// show moves the window to the match at place, or back to where it was if
// there is none. The rows of the window move with the text on them, so what
// the prompt covers is put back first, and the prompt drawn again after.
func (f *finder) show(place findPlace) {
	old := f.shown
	f.shown = place
	if old.state == place.state && old.hit == place.hit && old.reply == place.reply {
		return
	}
	f.ss.restoreRow(f.row)
	if place.state == findHit {
		place.hit.moveDot(f.frame, f.backwards)
		f.ss.setSearch(f.frame, place.target, place.hit)
		f.ss.Fixup(f.frame)
	} else {
		f.goBack()
	}
	terminal.MoveCurs(1, f.row)
	terminal.ShowPrompt(f.prompt)
}

// goBack puts Dot and the window back where they were.
func (f *finder) goBack() {
	f.ss.hideSearch()
	f.frame.Dot = text.MarkCreate(f.origin.Line, f.origin.Col, f.frame.Dot)
	if f.ss.TopLine == f.topLine && f.frame.ScrOffset == f.offset || terminal.TtWinChanged {
		return
	}
	f.ss.unload()
	f.frame.ScrDotLine = f.dotRow
	f.frame.ScrOffset = f.offset
	f.ss.load(f.origin.Line)
}
