package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"ludwig-go/internal/terminal"
)

func TestDiscardTypedChar(t *testing.T) {
	const ctrlR = 18
	tests := []struct {
		name     string
		keys     []int
		rejected bool
		leftover []int
	}{
		{"ASCII", []int{'a', 'x'}, true, []int{'x'}},
		{"LatinOne", []int{'é', 'x'}, true, []int{'x'}},
		{"BeyondLatinOne", []int{'€', 'x'}, true, []int{'x'}},
		{"SpecialKeyIsKept", []int{terminal.SpecialKeyBase + 3, 'x'}, false, []int{terminal.SpecialKeyBase + 3, 'x'}},
		{"ControlKeyIsKept", []int{ctrlR, 'x'}, false, []int{ctrlR, 'x'}},
		{"CommandIntroducerIsKept", []int{CommandIntroducer}, false, []int{CommandIntroducer}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ft := useFakeTerminal(t, 20, 5)
			ft.Type(tt.keys...)

			assert.Equal(t, tt.rejected, discardTypedChar(&Frame{}))
			assert.Equal(t, tt.leftover, ft.keys, "only a dropped character should be read")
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
		{"BeyondASCII", []int{'é', '€', 13}, "é€"},
		{"LimitCountsCharacters", []int{'a', 'é', 'ж', 'b', 'c'}, "aéжb"},
		{"RuboutRemovesACharacter", []int{'ж', del, 'x', 13}, "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ft := useFakeTerminal(t, 40, 5)
			ft.Type(tt.keys...)

			reply, _ := screenHelpPrompt("Topic : ", "", "")
			assert.Equal(t, tt.reply, reply)
		})
	}
}
