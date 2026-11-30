package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// spanListOf builds a list holding spans with the given names, in the order
// given, which callers keep sorted.
func spanListOf(names ...string) (*SpanList, []*Span) {
	var l SpanList
	spans := make([]*Span, len(names))
	for i, name := range names {
		spans[i] = &Span{Name: name}
		_, oldp, _ := l.Locate(name)
		var ptr *Span
		if oldp != nil {
			ptr = oldp.FLink
		} else {
			ptr = l.first
		}
		l.Insert(spans[i], oldp, ptr)
	}
	return &l, spans
}

func names(l *SpanList) []string {
	var out []string
	for s := range l.All() {
		out = append(out, s.Name)
	}
	return out
}

func TestSpanListInsertKeepsOrder(t *testing.T) {
	var l SpanList
	for _, name := range []string{"m", "a", "z", "f"} {
		ptr, oldp, found := l.Locate(name)
		require.False(t, found)
		l.Insert(&Span{Name: name}, oldp, ptr)
	}

	assert.Equal(t, []string{"a", "f", "m", "z"}, names(&l))
}

func TestSpanListLocate(t *testing.T) {
	l, spans := spanListOf("a", "c", "e")

	t.Run("Found", func(t *testing.T) {
		ptr, oldp, found := l.Locate("c")
		require.True(t, found)
		assert.Same(t, spans[1], ptr)
		assert.Same(t, spans[0], oldp)
	})

	t.Run("NotFoundInMiddle", func(t *testing.T) {
		ptr, oldp, found := l.Locate("d")
		assert.False(t, found)
		assert.Same(t, spans[2], ptr, "ptr is the span that would follow")
		assert.Same(t, spans[1], oldp, "oldp is the span that would precede")
	})

	t.Run("NotFoundAtStart", func(t *testing.T) {
		ptr, oldp, found := l.Locate("0")
		assert.False(t, found)
		assert.Same(t, spans[0], ptr)
		assert.Nil(t, oldp)
	})

	t.Run("NotFoundAtEnd", func(t *testing.T) {
		ptr, oldp, found := l.Locate("z")
		assert.False(t, found)
		assert.Nil(t, ptr)
		assert.Same(t, spans[2], oldp)
	})
}

func TestSpanListRemove(t *testing.T) {
	cases := []struct {
		name   string
		remove int
		want   []string
	}{
		{"First", 0, []string{"b", "c"}},
		{"Middle", 1, []string{"a", "c"}},
		{"Last", 2, []string{"a", "b"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l, spans := spanListOf("a", "b", "c")

			l.Remove(spans[c.remove])

			assert.Equal(t, c.want, names(l))
			for s := l.First(); s != nil; s = s.FLink {
				if s.FLink != nil {
					assert.Same(t, s, s.FLink.BLink, "back links should stay consistent")
				}
			}
		})
	}
}

func TestSpanListAllAllowsUnlinkingCurrent(t *testing.T) {
	// FrameKill destroys spans while walking the list, so All must read the
	// next span before the body runs, even if the body clears the links of
	// the span it is given.
	l, _ := spanListOf("a", "b", "c")

	var visited []string
	for s := range l.All() {
		visited = append(visited, s.Name)
		l.Remove(s)
		s.FLink, s.BLink = nil, nil
	}

	assert.Equal(t, []string{"a", "b", "c"}, visited, "every span should still be visited")
	assert.Nil(t, l.First(), "the list should be empty")
}

func TestSpanListAllAllowsRemovingCurrent(t *testing.T) {
	l, _ := spanListOf("a", "b", "c", "d")

	var visited []string
	for s := range l.All() {
		visited = append(visited, s.Name)
		if s.Name == "b" || s.Name == "c" {
			l.Remove(s)
		}
	}

	assert.Equal(t, []string{"a", "b", "c", "d"}, visited, "every span should still be visited")
	assert.Equal(t, []string{"a", "d"}, names(l))
}

func TestSpanListFrames(t *testing.T) {
	l, spans := spanListOf("a", "b", "c")
	spans[1].Frame = ownFrame(&Frame{
		Frame: &text.Frame{},
	})

	var got []string
	for s := range l.Frames() {
		got = append(got, s.Name)
	}

	assert.Equal(t, []string{"b"}, got, "only spans that are frames should be returned")
}

func TestSpanListEarlyExit(t *testing.T) {
	l, _ := spanListOf("a", "b", "c")

	var got []string
	for s := range l.All() {
		got = append(got, s.Name)
		if s.Name == "b" {
			break
		}
	}

	assert.Equal(t, []string{"a", "b"}, got)
}
