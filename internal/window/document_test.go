package window

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTitle(t *testing.T) {
	for _, tc := range []struct {
		doc  document
		want string
	}{
		{document{}, "Ludwig"},
		{document{edited: true}, "• Ludwig"},
		{document{name: "f.txt"}, "f.txt — Ludwig"},
		{document{name: "f.txt", edited: true}, "• f.txt — Ludwig"},
	} {
		assert.Equal(t, tc.want, tc.doc.title())
	}
}
