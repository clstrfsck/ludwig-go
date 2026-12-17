package highlight

import (
	"os"
	"testing"
)

// The tests read an empty configuration directory, as themes in the user's
// own would change what they load.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "ludwig-config")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_CONFIG_HOME", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
