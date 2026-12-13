package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"ludwig-go/internal/terminal"
)

func TestReadChar(t *testing.T) {
	tests := []struct {
		name     string
		keys     []int
		want     rune
		leftover []int
	}{
		{"ASCII", []int{'a'}, 'a', nil},
		{"TwoByteUTF8", []int{0xC3, 0xA9}, 'é', nil},
		{"ThreeByteUTF8", []int{0xE2, 0x82, 0xAC, 'x'}, '€', []int{'x'}},
		{"FourByteUTF8", []int{0xF0, 0x9F, 0x99, 0x82}, '🙂', nil},
		{"LoneLatinOneByte", []int{0xE9}, 'é', nil},
		{"LatinOneByteThenASCII", []int{0xE9, 'x'}, 'é', []int{'x'}},
		{"TruncatedSequence", []int{0xE2, 0x82}, 'â', []int{0x82}},
		{"InvalidContinuation", []int{0xC3, 'x'}, 'Ã', []int{'x'}},
		// C0 and C1 can only start overlong forms, so they are never
		// treated as the start of a sequence.
		{"OverlongTwoByte", []int{0xC0, 0x80, 'x'}, 'À', []int{0x80, 'x'}},
		{"OverlongThreeByte", []int{0xE0, 0x80, 0xAF, 'x'}, 'à', []int{0x80, 0xAF, 'x'}},
		{"OverlongFourByte", []int{0xF0, 0x80, 0x80, 0xAF}, 'ð', []int{0x80, 0x80, 0xAF}},
		{"Surrogate", []int{0xED, 0xA0, 0x80, 'x'}, 'í', []int{0xA0, 0x80, 'x'}},
		{"BeyondMaxRune", []int{0xF4, 0x90, 0x80, 0x80}, 'ô', []int{0x90, 0x80, 0x80}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ft := useFakeTerminal(t, 20, 5)
			ft.Type(tt.keys...)
			first := terminal.GetKey()

			got := terminal.ReadChar(first)

			assert.Equal(t, tt.want, got)
			if tt.leftover == nil {
				tt.leftover = []int{}
			}
			assert.Equal(t, tt.leftover, ft.keys, "keys not part of the character should be left to read")
		})
	}
}

func TestDiscardTypedChar(t *testing.T) {
	const ctrlR = 18
	tests := []struct {
		name     string
		keys     []int
		rejected bool
		leftover []int
	}{
		{"ASCII", []int{'a', 'x'}, true, []int{'x'}},
		{"TwoByteUTF8", []int{0xC3, 0xA9, 'x'}, true, []int{'x'}},
		{"ThreeByteUTF8", []int{0xE2, 0x82, 0xAC, 'x'}, true, []int{'x'}},
		{"ControlKeyIsKept", []int{ctrlR, 'x'}, false, []int{ctrlR, 'x'}},
		{"CommandIntroducerIsKept", []int{CommandIntroducer}, false, []int{CommandIntroducer}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ft := useFakeTerminal(t, 20, 5)
			ft.Type(tt.keys...)

			assert.Equal(t, tt.rejected, discardTypedChar())
			assert.Equal(t, tt.leftover, ft.keys,
				"a dropped character's bytes should all be read, and nothing else")
		})
	}
}

func TestHelpPromptReadsCharacters(t *testing.T) {
	const del = 127
	tests := []struct {
		name  string
		keys  []int
		reply string
	}{
		{"UTF8Reply", []int{0xC3, 0xA9, 0xE2, 0x82, 0xAC, 13}, "é€"},
		{"LimitCountsCharacters", []int{'a', 0xC3, 0xA9, 0xD0, 0xB6, 'b', 'c'}, "aéжb"},
		{"RuboutRemovesACharacter", []int{0xD0, 0xB6, del, 'x', 13}, "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ft := useFakeTerminal(t, 40, 5)
			ft.Type(tt.keys...)

			assert.Equal(t, tt.reply, screenHelpPrompt("Topic : "))
		})
	}
}
