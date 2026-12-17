# Third-party notices

The Ludwig executable is built with the work of others, listed here with
their licences. Ludwig's own licence is in `LICENSE.md`.

## micro's syntax files and colour schemes

Ludwig detects languages by the rules of the syntax files of the
[micro text editor](https://micro-editor.github.io/), in `syntax/`, and
converts some of them into TextMate grammars when it is built. Most of its
colour schemes, in `internal/highlight/colorschemes/`, are micro's too, and
the theme `themes/simple.json` is written after micro's scheme `simple`.

```text
Micro's syntax files are licensed under the MIT "Expat" License:

Copyright (c) 2020: Zachary Yedidia, et al.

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

micro is published under the following licence:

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

## Catppuccin for micro

The `catppuccin-*` colour schemes are from
[Catppuccin for micro](https://github.com/catppuccin/micro).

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

## textmate-go

Ludwig tokenizes text with
[textmate-go](https://github.com/eugenioenko/textmate-go).

```text
MIT License

Copyright (c) 2026 Eugene Yakhnenko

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

textmate-go is a port of
[vscode-textmate](https://github.com/microsoft/vscode-textmate), and the
way `internal/highlight/theme.go` resolves a theme's styles follows
vscode-textmate's `theme.ts`:

```text
The MIT License (MIT)

Copyright (c) Microsoft Corporation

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

## regexp2

textmate-go matches regular expressions with its author's fork of
[regexp2](https://github.com/dlclark/regexp2), parts of which are ported
from .NET's `System.Text.RegularExpressions` (dotnet/corefx, MIT-licensed).

```text
The MIT License (MIT)

Copyright (c) Doug Clark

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

## TextMate grammars from textmate-go

textmate-go's `grammars` package embeds 126 grammars from Shiki's
[tm-grammars](https://github.com/shikijs/textmate-grammars-themes)
collection. The collection is published under the following licence:

```text
MIT License

Copyright (c) 2021 Pine Wu
Copyright (c) 2023 Anthony Fu <https://github.com/antfu>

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

Each grammar keeps the licence of the project it came from: 108 are MIT,
14 Apache-2.0, one BSD-3-Clause (Haskell), two MPL-2.0 (HCL and Terraform)
and one the TextMate bundle licence (TOML). The package's `MANIFEST.md`
gives each grammar's licence and links to its source, where the MPL-2.0
grammars' source is available. Its `NOTICE` reproduces the licence and
attribution notice of each. Both are in the module
`github.com/eugenioenko/textmate-go`, at the version `go.mod` names.

## Vendored TextMate grammars

The grammars in `grammars/` come from Shiki's collection, VS Code and
vscode-go. Each file's `information_for_contributors` field gives the
grammar's source and licence, and the licence's full text.

| File | Language | Licence |
|---|---|---|
| `apache.json` | Apache configuration | BSD-2-Clause |
| `asciidoc.json` | AsciiDoc | MIT |
| `cpp-macro.json` | C++ macros, which CUDA includes | MIT |
| `cuda-cpp.json` | CUDA | MIT |
| `erb.json` | erb | TextMate bundle licence |
| `fortran-fixed-form.json` | Fortran, fixed form | MIT |
| `fortran-free-form.json` | Fortran, free form | MIT |
| `git-rebase.json` | git rebase lists | MIT |
| `go-mod.json` | `go.mod` | MIT |
| `haml.json` | Haml | MIT |
| `jinja-html.json` | Jinja in HTML | MIT |
| `just.json` | just | MIT |
| `log.json` | log files | MIT |
| `nim.json` | Nim | MIT |
| `po.json` | PO | TextMate bundle licence |
| `raku.json` | Raku | TextMate bundle licence |
| `stata.json` | Stata | MIT |

`cpp-macro.json` comes from better-cpp-syntax, whose licence was GPL-3.0 at
the commit VS Code took it from. Its author has since returned the
repository to MIT, and VS Code distributes the grammar under MIT; its file
gives the details.

## TextMate themes

The themes in `themes/`, apart from `basic.json` and `simple.json`, which
are written for Ludwig, are Shiki's copies, from its
[tm-themes](https://github.com/shikijs/textmate-grammars-themes) collection,
whose licence is given under "TextMate grammars from textmate-go" above.
Each file's `information_for_contributors` field gives the theme's source and
licence, and the licence's full text. Ludwig embeds each theme with only
the fields it reads: its name, type, editor foreground and background, and
token colours, besides that field.

| Project | Themes | Licence |
|---|---|---|
| akamud/vscode-theme-onelight | `one-light` | MIT |
| alexandernanberg/horizon-theme-vscode | `horizon`, `horizon-bright` | MIT |
| antfu/vsc-material-theme | `material-theme`, `material-theme-darker`, `material-theme-lighter`, `material-theme-ocean`, `material-theme-palenight` | Apache-2.0 |
| antfu/vscode-theme-vitesse | `vitesse-black`, `vitesse-dark`, `vitesse-light` | MIT |
| arcticicestudio/nord-visual-studio-code | `nord` | MIT |
| ayu-theme/vscode-ayu | `ayu-dark`, `ayu-light`, `ayu-mirage` | MIT |
| Binaryify/OneDark-Pro | `one-dark-pro` | MIT |
| catppuccin/vscode | `catppuccin-frappe`, `catppuccin-latte`, `catppuccin-macchiato`, `catppuccin-mocha` | MIT |
| dracula/visual-studio-code | `dracula`, `dracula-soft` | MIT |
| drcmda/poimandres-theme | `poimandres` | MIT |
| EliverLara/Andromeda | `andromeeda` | MIT |
| enkia/tokyo-night-vscode-theme | `tokyo-night` | MIT |
| Jaredk3nt/laserwave | `laserwave` | MIT |
| jdinhify/vscode-theme-gruvbox | `gruvbox-dark-hard`, `gruvbox-dark-medium`, `gruvbox-dark-soft`, `gruvbox-light-hard`, `gruvbox-light-medium`, `gruvbox-light-soft` | MIT |
| loilo/vscode-snazzy-light | `snazzy-light` | MIT |
| metapho-re/kanagawa-vscode-theme | `kanagawa-dragon`, `kanagawa-lotus`, `kanagawa-wave` | MIT |
| microsoft/vscode | `dark-plus`, `light-plus`, `monokai`, `red`, `solarized-dark`, `solarized-light` | MIT |
| misolori/min-theme | `min-dark`, `min-light` | MIT |
| primer/github-vscode-theme | `github-dark`, `github-dark-default`, `github-dark-dimmed`, `github-dark-high-contrast`, `github-light`, `github-light-default`, `github-light-high-contrast` | MIT |
| raunofreiberg/vesper | `vesper` | MIT |
| robb0wen/synthwave-vscode | `synthwave-84` | MIT |
| rose-pine/vscode | `rose-pine`, `rose-pine-dawn`, `rose-pine-moon` | MIT |
| sainnhe/everforest-vscode | `everforest-dark`, `everforest-light` | MIT |
| sdras/night-owl-vscode-theme | `night-owl`, `night-owl-light` | MIT |
| slack-theme/visual-studio-code | `slack-dark`, `slack-ochin` | MIT |
| will-stone/plastic | `plastic` | MIT |
| withastro/houston-vscode | `houston` | MIT |

The Material themes' repository has no NOTICE file. Poimandres' repository
had no licence file at the commit the theme was built from, though its
`package.json` gave the licence as MIT; the MIT licence file added later is
the one its file reproduces. Aurora X, the one theme in the collection
under GPL-3.0, is left out.

## Go

The Go runtime and standard library, and the modules `golang.org/x/sys`,
`golang.org/x/term` and `golang.org/x/text`, are published under the
following licence:

```text
Copyright 2009 The Go Authors.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google LLC nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```
