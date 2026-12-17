package microgroups

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestScope(t *testing.T) {
	for _, c := range []struct {
		fileType, group, scope string
		ok                     bool
	}{
		{"crontab", "constant.string", "string.quoted.crontab", true},
		{"ATS", "comment.block", "comment.block.ats", true},
		{"ATS", "special", "keyword.other.ats", true},
		{"man", "brightgreen", "keyword.control.directive.man", true},
		{"ATS", "default", "", true},
		{"colortest", "red", "", true},
		{"crontab", "special", "keyword.operator.crontab", true},
		{"tcl", "special", "", false},
		{"crontab", "brightred", "", false},
		{"crontab", "bold default", "", false},
	} {
		scope, ok := Scope(c.fileType, c.group)
		assert.Equal(t, c.scope, scope, "%s in %s", c.group, c.fileType)
		assert.Equal(t, c.ok, ok, "%s in %s", c.group, c.fileType)
	}
}
