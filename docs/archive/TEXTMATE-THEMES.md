# TextMate themes for colour schemes

This plan replaces micro's colour schemes with TextMate themes in the JSON
form VS Code uses. A theme colours the scopes Ludwig's grammars produce
directly, by scope selectors, so the table that maps scopes onto micro's
groups goes. All six steps are done. "Why" and "How colours work now" record the
starting point; "Design" describes what is to be built, and "Steps" the order
to build it in, and what each finished step found.

- **Themes ship with Ludwig**, vendored from Shiki's `tm-themes` collection,
  as the grammars were vendored from `tm-grammars`.
- **Converted grammars emit TextMate scopes**, not micro's group names, so
  that themes colour them as they colour real grammars.
- **Terminals with 8 or 16 colours** get themes written with bat's
  convention for terminal palette colours.
- **User themes** are read from Ludwig's configuration directory,
  `$XDG_CONFIG_HOME/ludwig` or else `~/.config/ludwig`, which user grammars
  will share.

## Why

Since the TextMate migration (`docs/archive/TEXTMATE.md`), every language is
highlighted by a TextMate grammar, but colours still come from micro's 30
schemes, which style micro's groups. The engine maps each scope onto one of
about 20 groups by a table of prefixes, and that loses what the grammar
told apart: a function call looks like a definition, and parameters,
properties and variables are all plain.

TextMate themes are the format made for these scopes, and the most widely
used:

- every VS Code theme is one, and the older `.tmTheme` plist form, which
  Sublime Text, bat, delta and syntect read, has the same rules;
- Shiki's `tm-themes` collects about 65 popular themes with their sources
  and licences, as `tm-grammars` does for grammars;
- a theme looks in Ludwig as it does in VS Code, apart from what the
  terminal cannot show.

The alternatives fit worse. A Base16 scheme is a palette of 16 colours, and
each application decides which syntax gets which, so Ludwig would still keep
a table of its own. Helix and Neovim themes are written for tree-sitter's
capture names, not TextMate scopes, and Neovim's are Lua code.

The change also removes code tuned by hand: the scope table, the bracket
words, and the check that every scheme styles every group drawn.

## How colours work now

- `internal/highlight` holds micro's 30 schemes, embedded from
  `colorschemes/*.micro`. `ParseScheme` reads their `color-link` lines, and
  `Scheme.Styles` resolves each group's style against the `default` group.
- `ColorInit` loads the scheme `-C` or `LUD_COLORSCHEME` names, or the
  default: `catppuccin-mocha` on a terminal with 256 colours or more, and
  `basic` otherwise. `allocateStyles` makes an ncurses colour pair for each
  pair of colours used, and returns each group's attribute value. The
  `default` group's background paints the screen.
- `TerminalColor` maps an RGB colour onto the 256-colour cube and grey ramp,
  or onto the first 8 or 16 colours. Ludwig has no 24-bit colour.
- In `internal/ludwig/syntax_textmate.go`, `scopeGroup` maps a real
  grammar's scope onto a group by `textMateGroups`, and `scopeStyle` caches
  each scope's style. `tokenStyle` takes the innermost scope of a token
  that has a style. A converted grammar's scopes are micro's groups already.
- A scheme gives only syntax styles and the default background; nothing
  else Ludwig draws is coloured.
- 21 of the schemes give colours in hex. Nine give terminal palette colours,
  by name or index: `basic`, `bubblegum`, `cmc-16`, `geany`, `gruvbox`,
  `simple`, `solarized`, `sunny-day` and `zenburn`.

## Design

### Theme files

A theme is VS Code's JSON:

- `colors`: Ludwig reads only `editor.foreground` and `editor.background`,
  which become the default style and paint the screen. A theme without them
  gets VS Code's defaults for its type.
- `tokenColors`: a list of rules, each with a `scope`, a selector string or
  a list of them, and `settings` with any of `foreground`, `background` and
  `fontStyle`. A selector string may hold several selectors separated by
  commas; the items of a list are not split. A rule without a scope is
  ignored, as VS Code ignores it.
- `name` and `type` (`dark` or `light`) are informational.
- `semanticTokenColors` and the other `colors` are ignored. Ludwig has no
  semantic tokens.

Colours are `#RGB`, `#RGBA`, `#RRGGBB` or `#RRGGBBAA`; anything else is
ignored, as if the field were missing. VS Code blends a
colour with alpha into the background; Ludwig blends it into the theme's
background, as the terminal cannot. The exception is the convention bat's
terminal themes use:

- alpha `00` means the red byte is a terminal palette index, so
  `#02000000` is the terminal's green;
- alpha `01` means the terminal's default colour.

A truly transparent colour is no use in a token rule, so the convention
costs nothing. No theme in `tm-themes` uses alpha `00` or `01` in a token
rule or the editor's colours.

`fontStyle` is a space-separated list of `bold`, `italic`, `underline` and
`strikethrough`. Any string sets the style, so an empty one, or one with no
word among these, such as `normal`, clears what an outer scope set. ncurses
has no strikethrough, so it is dropped.

Shiki's themes are self-contained. A user theme from VS Code may name a base
theme by `include`, or keep `tokenColors` in a separate `.tmTheme` file. The
first is supported for files in the same directory and shipped themes; see
"User themes". The second needs a plist reader, and is left out; see
"Later".

### Resolving a token's style

This is the part to get right, and it follows vscode-textmate's `theme.ts`
rather than re-deriving its rules:

- A selector is a space-separated list of scope prefixes. Its last element
  must match the scope being styled, and the others its ancestors, in order
  outwards; one after `>` must match the scope just outside the one before.
  A prefix matches by whole dot-separated segments: `string` matches
  `string.quoted.double.go`, but `str` does not. There are no exclusions: a
  selector such as `source -comment` matches nothing.
- The rules are compiled into a trie by scope segment. A node starts with
  copies of its parent's rules, so a rule inherits each field it leaves
  unset from the less specific rules for its scope's prefixes, and a rule
  with parent scopes from the rule for its scope alone.
- For each scope, one rule wins: the most specific of those whose parent
  scopes match. That is the one with the longer scope prefix, then the
  longer innermost parent scope, and so outwards, then the one with more
  parent scopes.
- A token's scopes are resolved from the outermost to the innermost,
  starting from the default style. At each, the winning rule's fields
  override the style so far; a field it leaves unset keeps its value.

So rules `string` red, `string.quoted` italic and `meta.x string` blue make
`meta.x string.quoted` red and italic: `string.quoted` is the deeper scope,
and has inherited red from `string`.

`internal/highlight` has a `Theme`, in `theme.go`, which never changes once
parsed. `Theme.Push(parent, scope)` returns a `ScopePath`, the scope nested
in the parent path, with its style. A rule's parent scopes depend on the
whole path, not on the parent's style, so the engine replaces
`scopeStyle`'s cache, which is keyed by one scope, with one keyed by the
parent `ScopePath` and the scope, and pushes each of a token's scopes in
turn. Paths are few, as a grammar nests scopes in few ways, and a lookup is
a pointer and a string, so it costs about what it does now.

The resolver is checked against vscode-textmate itself.
`tools/theme_golden.js` runs vscode-textmate with a theme converted as VS
Code converts it, and pairs `tokenizeLine`'s scopes with the foreground,
background and font style `tokenizeLine2` gives each token. A style
depends only on the scope path, so each golden file in
`internal/highlight/testdata/golden` has a line for each scope path, not
each token. The test pushes each path and compares, without tokenizing, so
differences between textmate-go and vscode-textmate cannot affect it.

### Ludwig's own rule

One rule is added before every theme's own, so that a theme's rule for the
same selector wins over it: `comment.todo` takes `bold`. Few themes style
TODO, and without it the TODO injection would draw nothing a reader could
see. As the rule sets no colour, TODO keeps the colour the theme gives
`comment`.

This is the only place Ludwig's taste enters, and it replaces the scope
table.

### Converted grammars emit TextMate scopes

The converter in `cmd/ludwiggrambld/convert.go` names each token by micro's
group, such as `constant.string`. It is given a table from group to scope,
and emits the scope with the file type appended, as real grammars do:
`string.quoted.crontab`. A starting point, from the groups the syntax files
use most:

| micro group | TextMate scope |
|---|---|
| `comment`, `comment.line`, `comment.block` | `comment`, `comment.line`, `comment.block` |
| `todo` | `comment.todo` |
| `constant.string` | `string.quoted` |
| `constant.string.url` | `markup.underline.link` |
| `constant.specialChar`, `constant.unicode` | `constant.character.escape` |
| `constant.number` | `constant.numeric` |
| `constant.bool`, `.true`, `.false` | `constant.language` |
| `constant`, `constant.macro` | `constant.other` |
| `statement`, `statement.reserved` | `keyword.control` |
| `preproc`, `include` | `keyword.control.directive` |
| `type`, `type.storage` | `storage.type` |
| `type.keyword` | `storage.modifier` |
| `identifier` | `entity.name.function` |
| `identifier.class` | `entity.name.type` |
| `identifier.var` | `variable.other` |
| `identifier.macro` | `entity.name.function.preprocessor` |
| `symbol.operator` | `keyword.operator` |
| `symbol.brackets` | `punctuation.bracket` |
| `symbol` | `punctuation` |
| `symbol.tag` | `entity.name.tag` |
| `underlined` | `markup.underline` |
| `error` | `invalid.illegal` |
| `default` | none |

Two groups need a decision per language rather than a table entry:

- `special` means something different in each syntax file: headings in
  one, regex delimiters in another. Each converted language that uses it is
  looked at, and given the scope its sample suggests.
- A handful of syntax files name colours, such as `brightgreen` or `red`,
  as micro's patch file does. Where they mark inserted and deleted lines
  they become `markup.inserted` and `markup.deleted`; elsewhere they are
  looked at one by one.

The golden files in `syntax/testdata` record micro's groups, and stay as
they are. The comparison in `internal/grammar` maps each golden group
through the same table and compares scopes. The table need not be
one-to-one for that.

### Low-colour terminals

On a terminal with 256 colours, an RGB theme is mapped onto the colour cube
by `TerminalColor`, as the `-tc` schemes are now. On 8 or 16 colours,
nearest-colour matching of a theme tuned for 24 bits gives poor results.

So Ludwig ships a few themes written in terminal palette colours with bat's
convention: at least `basic`, which stays the default for fewer than 256
colours, and `simple`. The other seven palette schemes are ported only if
someone asks; see "Names".

### Shipped themes and names

`tools/vendor_themes.py` fetches themes from `tm-themes` at a pinned commit,
as `tools/vendor_grammars.py` does for grammars, and writes each theme's
source, licence and licence text into an `information_for_contributors`
field, which VS Code ignores. They are kept in `themes/` at the top of the
repository and embedded.

The collection's README gives each theme's licence. All are MIT, apart
from the five Material themes, which are Apache-2.0, and Aurora X, which is
GPL-3.0 and is left out. Each licence is checked at its source at the
pinned commit, as the grammars' were. `THIRD_PARTY_NOTICES.md` gains an
entry for the themes, and the Material themes' NOTICE, if they have one.

A theme's `-C` name is its Shiki ID, such as `catppuccin-mocha`, `dracula`
or `solarized-dark`. Old names that have an equivalent are kept as aliases,
not listed by `-C list`:

| micro scheme | theme |
|---|---|
| `catppuccin-frappe`, `-latte`, `-macchiato`, `-mocha` | the same names |
| `dracula-tc` | `dracula` |
| `gruvbox`, `gruvbox-tc` | `gruvbox-dark-medium` |
| `solarized`, `solarized-tc` | `solarized-dark` |
| `monokai`, `monokai-dark` | `monokai` |
| `one-dark` | `one-dark-pro` |
| `material-tc` | `material-theme` |

The rest have no equivalent: `atom-dark`, `bubblegum`, `cmc-16`, `cmc-tc`,
`darcula`, the three `duke` schemes, `geany`, `gotham`, `railscast`,
`sunny-day`, `twilight` and `zenburn`, besides `basic`, `simple` and
`greenscreen`, which are rewritten. `greenscreen`, Ludwig's own, was
rewritten last, in the xterm palette's greens, using bold, italic and
underline to tell them apart, and drawing errors black on bright green in
place of its reverse video. A name with no theme gets the message an
unknown scheme gets now, and the default theme.

`catppuccin-mocha` stays the default on 256 colours, and `basic` on fewer.

### User themes

Ludwig's configuration directory is `$XDG_CONFIG_HOME/ludwig`, or
`~/.config/ludwig` if `XDG_CONFIG_HOME` is unset, empty or not an absolute
path, as the XDG Base Directory specification asks. This holds on every
platform, macOS included: Go's `os.UserConfigDir` would give
`~/Library/Application Support` there, which users of a terminal editor do
not expect. User grammars will use the same directory, in `grammars/`.
`~/.ludwigrc` stays where it is.

Ludwig reads `themes/*.json` from the directory. A theme's name is its file
name without `.json`; `list.json` and `.json` are ignored, as `-C` cannot
name them, and so is anything that is not a file, such as a directory. A user theme with the name of a shipped one replaces it, even
where an alias reaches it, and `-C list` lists the name once. A user theme
is read only when it is chosen. One that does not parse, has no
`tokenColors`, or has an include that is missing or loops, is reported at
start-up, as an unknown theme is. The shipped theme the name chooses is
used instead, or where there is none, the shipped default. A missing
directory is not an error.

A user theme's `include` names a theme file without a directory, which is
looked up among the user's themes and then the shipped ones, so a user
theme can build on a shipped one. A user theme already being read is
skipped, so that one that includes its own name builds on the shipped
theme it replaces. As in VS Code, the included theme's rules come first,
and the including theme's colours override its.

Tests point `XDG_CONFIG_HOME` at a temporary directory.

## Steps

The steps are committed one by one on a single branch, and the editor works
after each one. micro's schemes stay behind a switch until the last step.

1. **Theme resolver.** Add `Theme` to `internal/highlight`: parsing, the
   selector trie, resolution, colour blending and bat's convention. Add
   golden files from vscode-textmate for three or four themes over a
   sample of the grammar samples.
   *Done when* the resolver gives the same foreground and font style as
   vscode-textmate for every token of the golden files.

   *Done.* The golden files cover four themes from `tm-themes`, at the
   grammars' commit, over twelve grammar samples: 704 scope paths each.
   `internal/highlight/testdata/README.md` says why each theme was chosen.
   The resolver matched vscode-textmate's background too. Two rules the
   golden files do not decide, how rules with parent scopes are ranked and
   what such a rule inherits, have unit tests of their own, as does each
   colour form. Reading `theme.ts` corrected this plan: one rule wins at
   each scope, rather than every matching rule applying in turn; `>` is
   supported and `-` is not; and the engine's cache must be keyed by the
   parent path, not the parent's style.

2. **Vendored themes, behind a switch.** Add `tools/vendor_themes.py` and
   `themes/`. With `LUD_THEMES` set, `-C` names a theme, and the engine
   styles real grammars' tokens by it, with Ludwig's own rule. Converted
   grammars still use the scope table, through micro's groups. Measure what
   the themes add to the binary, and gzip them as the grammars are if it is
   more than about 0.5 MB.
   *Done when* each grammar sample looks right in a dark and a light theme,
   checked by eye with `tools/shots.py --samples`, which is extended to draw
   a theme and the micro scheme it replaces side by side, as it drew both
   engines during the TextMate migration.

   *Done.* All 64 themes but Aurora X are vendored: 59 MIT and the five
   Material themes Apache-2.0, whose repository has no NOTICE. The
   README's licence links point at each repository's default branch, so
   `tools/vendor_themes.py` fetches the licence at the source's commit
   instead, and checks it is the licence named. Two needed care: Vitesse's
   licence file had another name at that commit, and Poimandres had none,
   only `"license": "MIT"` in its `package.json`, so its file says so and
   reproduces the MIT licence file added later. The themes come to 1.8 MB
   as fetched, mostly UI `colors` Ludwig ignores, so `ludwiggrambld
   -themes` trims each to what Ludwig reads and gzips it: 191 KB, which
   adds 180 KB to the release binary. `Colors.Attr` makes a colour pair
   when a style first needs one, as a theme's styles are known only as
   paths are pushed. The engine's cache is keyed by the parent path's
   pointer and the scope, and holds one entry for each path. Under the
   switch, converted grammars are drawn plain until step 3, and a terminal
   with fewer than 256 colours gets `catppuccin-mocha` mapped onto them
   until step 4. Every sample was checked in `catppuccin-mocha` and
   `catppuccin-latte` beside micro's schemes of the same names; the themes
   match how VS Code draws them, such as Catppuccin's dim punctuation and
   blue diff headers, and differ from micro's schemes where the scope
   table had merged what the grammar told apart.

3. **Converted grammars emit TextMate scopes.** Add the group table to the
   converter, decide `special` and the colour groups per language, and map
   the golden files through the table. With the switch off, the scope table
   maps the new scopes back onto groups, so converted languages may change
   colour slightly under micro's schemes; the interactive tests record any
   change.
   *Done when* the builder's checks and the golden comparison pass, and
   each converted sample looks right in a dark and a light theme.

   *Done.* The table is in `internal/grammar/microgroups`, which the
   builder and the golden comparison share; `internal/grammar` itself
   embeds what the builder writes, so the builder cannot import it. It
   covers the 38 groups the converted files use, apart from `special` and
   the colour names, and the builder refuses a group it does not cover. It
   differs from the starting point above: `symbol` is `keyword.operator`,
   as the syntax files use it mostly for operators; `indent-char` has no
   scope, like `default`; and groups the starting point lacked were added,
   such as `statement.built_in` and `constant.builtin`. Each of the 26
   languages that use `special` has its own scope for it, as do the colour
   names in kickstart and man. colortest's colour names have none, as a
   theme cannot name colours. Gemini's headings and preformatted text are
   both `special`, and both became `markup.heading`, as micro drew them
   alike. golo, git-config, cython and the default file type got scopes of
   their own where micro's group did not describe the text, such as golo's
   built-in functions, which were `identifier.class`. One line of the salt
   sample is a new known difference: a `default` pattern within an earlier
   match cannot take its text out of the match's scope, as scopes nest.
   With the switch off, converted scopes go through the scope table, which
   was not extended, as an entry would recolour real grammars too. So
   `identifier.var` is drawn plain under micro's schemes, and a few groups
   take a neighbour's colour, such as `identifier.class` taking `type`'s;
   no interactive test draws a converted language. Every converted sample
   was checked in `catppuccin-mocha` and `catppuccin-latte`. Catppuccin
   styles headings, sections and deleted lines only for particular
   languages, so gemini's headings, the sections of kickstart, ledger, mpd
   and rpmspec, and kickstart's removed packages are plain in it, though
   most themes colour `markup.heading` and `entity.name.section`.

4. **Low-colour themes and names.** Write `basic` and `simple` in palette
   colours, add the aliases, and make the defaults themes.
   *Done when* `-C basic` on an 8-colour terminal draws the colours it does
   now, as an interactive test checks, and every alias loads.

   *Done.* `themes/basic.json` and `themes/simple.json` draw what the scope
   table and micro's schemes draw. Each prefix in the table has a rule with
   its group's colour, or the terminal's default colour where the scheme
   gives the group none, so the innermost scope the table knows decides
   the colour, as it did. The table finds brackets by a word in any
   segment, which a selector cannot, so 25 prefixes that name brackets
   stand in for it. Of the 23,409 tokens in all the grammar samples, each
   theme gives the scheme's colours to all but four: the brackets of
   `\calc{max(…)}` in TeX maths, which the grammar scopes
   `punctuation.math.begin.bracket`, and which take the colour of the
   command they are in. TODO
   is bold, by Ludwig's own rule, where the schemes drew it in colour
   alone. Converted grammars are drawn as the scope table draws them now,
   not as micro drew them before step 3, as a rule for `variable.other` to
   draw `simple`'s variables cyan would recolour every real grammar's too.
   The aliases are in `internal/highlight/themes.go`, and a theme of the
   same name comes before an alias. Under the switch, `basic` is the
   default on fewer than 256 colours. An interactive test draws Go,
   Markdown, a diff and Ada in `basic` and `simple` on 8 colours, both as
   the scheme and as the theme, and finds every cell the same colour.
   `tools/shots.py --term xterm` draws an 8-colour terminal; its default
   is 256 colours.

5. **Make it the only format, and document it.** Remove the switch, micro's
   schemes, `ParseScheme`, the scope table, the bracket words and
   `TestEveryDrawnGroupHasAStyle`. Update the spec, the man page (`-C`), the
   README, `internal/highlight/README.md` and `THIRD_PARTY_NOTICES.md`.
   Rewrite `interactive-test/test_colors.py` for themes.
   *Done when* all tests pass and `-C list` lists the themes.

   *Done.* `-C list` lists the 66 themes, and no alias. Besides what the
   step names, the group styles `SyntaxInit` took, `GroupStyle` and micro's
   colour and style parsers went; `SyntaxInit` now takes a theme.
   `Style.Reverse` went too, as a theme's `fontStyle` has no reverse, and
   with it the interactive test of greenscreen's reverse error style;
   underline and italic are tested with `dracula`. `LUD_COLORSCHEME` keeps
   its name, so that users' settings keep working, but user-facing text
   says "theme", and an unknown name is reported as "Unknown theme". The
   engine's tests style tokens by a small test theme in place of the scope
   table's groups, which shows what the grammars tell apart, such as Go's
   `0x` prefix, which the grammar scopes as a unit and themes draw as a
   keyword. The interactive test that drew `basic` and `simple` both as
   scheme and as theme went, with nothing left to compare with, as did
   `tools/shots.py --beside`. `THIRD_PARTY_NOTICES.md` keeps micro's
   licences, for the syntax files and for `simple`, which is written after
   micro's scheme, and drops Catppuccin for micro's, as the Catppuccin
   themes come from `catppuccin/vscode`.

6. **User themes.** Add a function that finds the configuration directory,
   for user grammars to share, and read user themes from it. Document the
   directory in the spec, the man page and the README.
   *Done when* a user theme can be chosen with `-C`, can replace a shipped
   one, and is listed by `-C list`; and a broken one is reported.

   *Done.* `config.Dir` in `internal/config` finds the directory, a package
   of its own so that user grammars need not import `internal/highlight`.
   It reports no directory when the home directory is unknown or relative,
   rather than falling back to the working directory as `~/.ludwigrc`
   does. `LoadTheme` reads user themes as it reads shipped ones, so they
   get Ludwig's own rule. Includes go further than the design began with:
   they reach shipped themes, as building on one is the likeliest reason
   to write a theme. A theme with no `tokenColors` key at all is refused,
   as it is most likely the wrong file and would draw everything plain; an
   empty list is accepted. A broken theme is reported as `Cannot read theme
   (name): reason; using the shipped one.`, with the line of a JSON error,
   where the name chooses a shipped theme, directly or by an alias, and
   that theme is used. Otherwise the message ends `using the default.`, and
   the fallback is the shipped default, so that a broken user theme of the
   default's name cannot break it. The Go tests of `highlight` and
   `ludwig` read an empty configuration directory, so that the user's own
   themes cannot change them, as does the interactive test of `-C list`,
   which ran with the user's environment.

## Risks

- **Every user's colours change**, and some scheme names go. The aliases
  cover the popular ones. The release notes should say so.
- **Themes are tuned for 24-bit colour.** On the 256-colour cube, close
  colours can merge, which matters most for low-contrast themes such as
  the GitHub ones. micro's `-tc` schemes have the same problem now.
- **Themes assume semantic highlighting.** Many themes colour variables,
  parameters and properties through `semanticTokenColors`, which only a
  language server provides. Ludwig matches VS Code with semantic
  highlighting turned off, which looks plainer for some languages, such as
  TypeScript.
- **Converted grammars' scopes are Ludwig's choice.** Themes are written
  for real grammars, and a converted language may look plainer or odder
  than a language with a real grammar. The table, and the `special`
  decisions, decide how much.
- **The resolver is new code with subtle rules.** The golden files from
  vscode-textmate are the guard. textmate-go may gain a theme API later; the
  resolver stays in one file so it can be swapped for that.
- **Colour pairs.** A theme with many foreground and background
  combinations needs more ncurses colour pairs than a micro scheme.
  `allocateStyles` already falls back to pair 0 when they run out, and
  terminals with 256 colours offer at least 256 pairs.

## Later

- **24-bit colour**, through ncurses direct-colour terminfo entries and
  extended colour pairs, so that themes are drawn exactly. Done since with
  tcell, which replaced ncurses; see `NO-CGO.md`.
- **`.tmTheme` files**, the plist form, for themes from Sublime Text and
  bat, and `tokenColors` that VS Code themes keep in a separate file.
- **UI colours** from the theme's `colors`, such as the status line, if
  Ludwig starts colouring anything other than text.
