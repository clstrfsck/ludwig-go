package text

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSuggestion(t *testing.T) {
	names := []string{"HEADER", "HEAP", "FOOTER", "A1"}
	for _, tc := range []struct {
		name, typed, want string
	}{
		{"Swapped", "HAEDER", " (HEADER?)"},
		{"LeftOut", "HEDER", " (HEADER?)"},
		{"Added", "HEAAP", " (HEAP?)"},
		{"Changed", "FOOTAR", " (FOOTER?)"},
		{"CaseDoesNotCount", "footar", " (FOOTER?)"},
		{"NothingLikeIt", "ZEBRA", ""},
		{"TooShortToSay", "A2", ""},
		{"Empty", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, Suggestion(tc.typed, names))
		})
	}
}
