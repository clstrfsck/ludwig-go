package window

import (
	"os"
	"os/exec"
	"strings"
)

func systemClipboard() clipboard {
	return pasteboard("general")
}

// pasteboard returns the pasteboard that pbcopy and pbpaste know by name.
func pasteboard(name string) clipboard {
	command := func(program string) *exec.Cmd {
		cmd := exec.Command(program, "-pboard", name)
		// They use the locale's encoding, and a program started from the
		// Dock has no locale, which loses every character but ASCII.
		cmd.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8")
		return cmd
	}
	return clipboard{
		read: func() (string, error) {
			text, err := command("/usr/bin/pbpaste").Output()
			return string(text), err
		},
		write: func(text string) error {
			cmd := command("/usr/bin/pbcopy")
			cmd.Stdin = strings.NewReader(text)
			return cmd.Run()
		},
	}
}
