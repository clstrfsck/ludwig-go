//go:build !darwin

package window

import system "github.com/atotto/clipboard"

// systemClipboard needs xclip, xsel or wl-clipboard to be installed on Linux,
// and fails without one.
func systemClipboard() clipboard {
	return clipboard{read: system.ReadAll, write: system.WriteAll}
}
