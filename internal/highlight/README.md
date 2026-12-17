# Colour themes

This package reads the TextMate themes that syntax highlighting draws with,
and sets up the terminal's colours for them. Its Go code is Ludwig's own,
except that `theme.go` resolves a TextMate theme's styles as
[vscode-textmate](https://github.com/microsoft/vscode-textmate)'s `theme.ts`
does; its licence is in `THIRD_PARTY_NOTICES.md` at the top of the
repository. The themes in `testdata/themes` are described in
`testdata/README.md`.

The themes Ludwig ships are in `themes/` at the top of the repository, as
`tools/vendor_themes.py` fetches them, with their sources and licences;
`THIRD_PARTY_NOTICES.md` lists them. `task build-themes` writes them to
`data`, trimmed to what Ludwig reads and gzipped, to be embedded. Four are
Ludwig's own: `basic` and `simple`, written in the terminal's palette
colours, for terminals with fewer than 256 colours, after the micro text
editor's colour schemes of those names; `greenscreen`, written in the
xterm 256-colour palette after the scheme Ludwig had of that name; and
`oblivion`, in the colours of the Oblivion keycap set, which is a full VS
Code theme, though Ludwig reads only its editor colours and token rules.
`themes.go` keeps the names of
micro's schemes that a theme replaced, such as `solarized-tc`, as aliases.

`LoadTheme` reads the user's themes too, from `themes/` in Ludwig's
configuration directory, which `internal/config` finds. A name is looked up
among the user's themes, then the shipped ones, then as an alias, whose
theme is looked up in the same way, so a user theme replaces a shipped one
wherever it is reached. A user theme's `include` names a theme file without
a directory, looked up as a name is but without aliases; a user theme that
is already being read is skipped, so one that includes its own name builds
on the shipped theme. As in VS Code, the included theme's rules come before
the theme's own, and the theme's colours override the included theme's.
The tests read an empty configuration directory, so that the user's own
themes cannot change them.
