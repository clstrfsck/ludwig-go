# Colour schemes

This package reads the colour schemes that syntax highlighting draws with,
and sets up the terminal's colours for them. Its Go code is Ludwig's own,
except that `theme.go` resolves a TextMate theme's styles as
[vscode-textmate](https://github.com/microsoft/vscode-textmate)'s `theme.ts`
does; its licence is in `THIRD_PARTY_NOTICES.md` at the top of the
repository. The themes in `testdata/themes` are described in
`testdata/README.md`.

The TextMate themes Ludwig ships are in `themes/` at the top of the
repository, as `tools/vendor_themes.py` fetches them, with their sources and
licences; `THIRD_PARTY_NOTICES.md` lists them. `task build-themes` writes
them to `data`, trimmed to what Ludwig reads and gzipped, to be embedded.
They are used in place of the schemes when the environment variable
`LUD_THEMES` is set. Two are Ludwig's own: `basic` and `simple`, written
in the terminal's palette colours after the schemes of those names, for
terminals with fewer than 256 colours. `themes.go` keeps the old names of
schemes that a theme replaced, such as `solarized-tc`, as aliases.

The schemes in `colorschemes` are those of the
[micro text editor](https://micro-editor.github.io/), as it was on its
development branch on 8 December 2026, after release v2.0.15, less
`default.micro`, which only includes `monokai.micro`. They style micro's
highlight groups, such as `constant.string`, which the TextMate grammars'
scopes are mapped onto; see `internal/ludwig/syntax_textmate.go`.
`basic.micro` and `greenscreen.micro` are Ludwig's own.

The `colorschemes/catppuccin-*.micro` files are the non-transparent themes from
[Catppuccin for micro](https://github.com/catppuccin/micro), published under the
license that follows micro's below.

micro is published under the following license:

```text
Copyright (c) 2016-2020: Zachary Yedidia, et al.

Permission is hereby granted, free of charge, to any person obtaining
a copy of this software and associated documentation files (the
"Software"), to deal in the Software without restriction, including
without limitation the rights to use, copy, modify, merge, publish,
distribute, sublicense, and/or sell copies of the Software, and to
permit persons to whom the Software is furnished to do so, subject to
the following conditions:

The above copyright notice and this permission notice shall be
included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.
IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY
CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT,
TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE
SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```

Catppuccin for micro is published under the following license:

```text
MIT License

Copyright (c) 2021 Catppuccin

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
