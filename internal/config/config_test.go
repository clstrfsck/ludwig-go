package config

import (
	"os"
	"testing"
)

func TestDir(t *testing.T) {
	for _, c := range []struct {
		name      string
		xdg, home *string
		want      string
		ok        bool
	}{
		{"XDG_CONFIG_HOME absolute", new("/xdg"), new("/home/u"), "/xdg/ludwig", true},
		{"XDG_CONFIG_HOME unset", nil, new("/home/u"), "/home/u/.config/ludwig", true},
		{"XDG_CONFIG_HOME empty", new(""), new("/home/u"), "/home/u/.config/ludwig", true},
		{"XDG_CONFIG_HOME relative", new("xdg"), new("/home/u"), "/home/u/.config/ludwig", true},
		{"HOME unset", nil, nil, "", false},
		{"HOME empty", new(""), new(""), "", false},
		{"HOME relative", new("xdg"), new("home"), "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			setenv(t, "XDG_CONFIG_HOME", c.xdg)
			setenv(t, "HOME", c.home)
			got, ok := Dir()
			if got != c.want || ok != c.ok {
				t.Errorf("Dir() = %q, %v; want %q, %v", got, ok, c.want, c.ok)
			}
		})
	}
}

func setenv(t *testing.T, name string, value *string) {
	t.Setenv(name, "")
	if value == nil {
		os.Unsetenv(name)
	} else {
		os.Setenv(name, *value)
	}
}
