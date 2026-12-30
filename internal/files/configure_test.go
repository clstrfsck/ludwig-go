package files

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"ludwig-go/internal/editorconfig"
	"ludwig-go/internal/text"
)

func TestSettingsFromProperties(t *testing.T) {
	origins := func(settings ...Setting) (origins [settingCount]Origin) {
		for _, setting := range settings {
			origins[setting] = OriginEditorConfig
		}
		return origins
	}
	for _, tt := range []struct {
		properties editorconfig.Properties
		want       Settings
	}{
		{nil, Settings{}},
		{editorconfig.Properties{"end_of_line": "crlf"}, Settings{WriteBreak: text.BreakCRLF, Origins: origins(SettingBreak)}},
		{editorconfig.Properties{"trim_trailing_whitespace": "true"}, Settings{Trim: true, Origins: origins(SettingTrim)}},
		{editorconfig.Properties{"trim_trailing_whitespace": "false"}, Settings{Origins: origins(SettingTrim)}},
		{editorconfig.Properties{"insert_final_newline": "true"}, Settings{FinalBreak: FinalAlways, Origins: origins(SettingFinalBreak)}},
		{editorconfig.Properties{"insert_final_newline": "false"}, Settings{FinalBreak: FinalNever, Origins: origins(SettingFinalBreak)}},
		{editorconfig.Properties{"charset": "utf-8"}, Settings{WriteEncoding: EncodingUTF8, Origins: origins(SettingEncoding)}},
		{editorconfig.Properties{"charset": "latin1"}, Settings{WriteEncoding: EncodingLatin1, Origins: origins(SettingEncoding)}},
		{editorconfig.Properties{
			"end_of_line": "unset", "trim_trailing_whitespace": "unset", "insert_final_newline": "yes", "charset": "utf-16le",
		}, Settings{}},
	} {
		assert.Equal(t, tt.want, configuredSettings(tt.properties), "%v", tt.properties)
	}
}
