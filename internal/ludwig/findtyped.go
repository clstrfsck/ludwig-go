// Finding G's target as it is typed, with option F.

package ludwig

import (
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
// count leads to as the target is typed. If the reply is a target that can be
// looked for so, it does what G does with it, except that the match has been
// seen and is not asked about, and returns findHit or findMissing. If not, it
// returns findNothing and the reply, for G to deal with. It returns
// findPending if it is interrupted, with everything put back as it was.
func (ss *ScreenState) findAsTyped(frame *Frame, tparam *text.TPar, count int) (text.TPar, findState) {
	ss.hideSearch()
	ss.Fixup(frame)
	if terminal.Interrupted() {
		return text.TPar{}, findPending
	}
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

	// The prompt covers the bottom row, so keep the matches off it.
	marginBottom := frame.MarginBottom
	frame.MarginBottom = max(marginBottom, 1)
	defer func() { frame.MarginBottom = marginBottom }()

	terminal.MoveCurs(1, f.row)
	reply, length := terminal.GetHelpedInput(f.prompt, text.MaxStrLen, terminal.ReplyHelp{
		Changed: func(_, reply string) { f.changed(reply) },
		Earlier: ss.replies[GetPrompt],
		Key:     f.press,
		Note:    f.note,
	})
	var place *findPlace
	if !terminal.Interrupted() {
		place = f.follow(reply.Slice(1, length))
		f.look(place, terminal.Interrupted)
	}
	ss.restoreRow(f.row)
	if terminal.Interrupted() {
		f.goBack()
		return text.TPar{}, findPending
	}
	ss.keepReply(GetPrompt, place.reply)
	if place.state == findNothing {
		f.goBack()
		return text.TPar{Str: reply, Len: length}, findNothing
	}

	frame.GetTpar = place.target.TPar
	if place.target.table != nil {
		frame.GetPatternPtr = place.target.table
	}
	if place.state == findMissing {
		f.goBack()
		return text.TPar{}, findMissing
	}
	dotCol, equalsCol := place.hit.ends(f.backwards)
	frame.Dot = text.MarkCreate(place.hit.line, dotCol, frame.Dot)
	frame.Marks[text.MarkEquals] = text.MarkCreate(place.hit.line, equalsCol, frame.Marks[text.MarkEquals])
	if frame.Options.Has(text.OptSearchMatches) {
		ss.showSearch(frame, place.target)
	} else {
		ss.hideSearch()
	}
	return text.TPar{}, findHit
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
		next.hit, next.state = f.search(next.target, f.origin, backwards, false, count, terminal.Interrupted)
		next.stepped = next.state == findHit
		f.places = append(f.places, next)
		return true
	}

	f.look(place, terminal.Interrupted)
	if place.state != findHit {
		return false
	}
	next.target = place.target
	hit := place.hit
	if backwards {
		next.hit, next.state = f.before(next.target, hit.line, hit.start, terminal.Interrupted)
	} else {
		dot := text.Mark{Line: hit.line, Col: hit.finish}
		next.hit, next.state = f.search(next.target, dot, false, hit.start == hit.finish, 1, terminal.Interrupted)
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
		place.hit, place.state = f.search(place.target, f.origin, f.backwards, false, f.count, stopped)
	case f.backwards:
		for _, m := range place.target.matchesOn(f.frame, from.line) {
			if m.start == from.start {
				place.hit, place.state = searchHit{from.line, m}, findHit
				return
			}
		}
		place.hit, place.state = f.before(place.target, from.line, from.start, stopped)
	default:
		dot := text.Mark{Line: from.line, Col: from.start}
		place.hit, place.state = f.search(place.target, dot, false, false, 1, stopped)
	}
}

// search finds the last of count matches of target from dot. afterEmpty is
// whether dot is at a match of no text, which is not to be found again.
func (f *finder) search(
	target searchTarget,
	dot text.Mark,
	backwards, afterEmpty bool,
	count int,
	stopped func() bool,
) (searchHit, findState) {
	f.frame.Dot = text.MarkCreate(dot.Line, dot.Col, f.frame.Dot)
	s := newSearch(f.frame, target.TPar, target.table, backwards)
	s.stopped = stopped
	s.markFlag = afterEmpty
	var hit searchHit
	for range count {
		var found bool
		if hit, found = s.next(); !found {
			if s.line != nil {
				return searchHit{}, findPending
			}
			return searchHit{}, findMissing
		}
	}
	return hit, findHit
}

// before finds the last match of target that ends by column col of line.
func (f *finder) before(target searchTarget, line *text.Line, col int, stopped func() bool) (searchHit, findState) {
	for ; line != nil; line = line.Prev() {
		if stopped() {
			return searchHit{}, findPending
		}
		matches := target.matchesOn(f.frame, line)
		for i := len(matches) - 1; i >= 0; i-- {
			if matches[i].finish <= col {
				return searchHit{line, matches[i]}, findHit
			}
		}
		col = text.MaxStrLenP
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
	place.target = searchTarget{TPar: target}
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
		dotCol, _ := place.hit.ends(f.backwards)
		f.frame.Dot = text.MarkCreate(place.hit.line, dotCol, f.frame.Dot)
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
