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
`data`, trimmed to what Ludwig reads and gzipped, to be embedded. Two are
Ludwig's own: `basic` and `simple`, written in the terminal's palette
colours, for terminals with fewer than 256 colours, after the micro text
editor's colour schemes of those names. `themes.go` keeps the names of
micro's schemes that a theme replaced, such as `solarized-tc`, as aliases.
