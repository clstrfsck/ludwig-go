# TextMate themes for colour schemes

This plan replaces micro's colour schemes with TextMate themes in the JSON
form VS Code uses. A theme colours the scopes Ludwig's grammars produce
directly, by scope selectors, so the table that maps scopes onto micro's
groups goes. Nothing is done yet. "Why" and "How colours work now" record the
starting point; "Design" describes what is to be built, and "Steps" the order
to build it in.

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
  which become the default style and paint the screen.
- `tokenColors`: a list of rules, each with a `scope`, a selector string or
  a list of them, and `settings` with any of `foreground`, `background` and
  `fontStyle`. A selector string may hold several selectors separated by
  commas.
- `name` and `type` (`dark` or `light`) are informational.
- `semanticTokenColors` and the other `colors` are ignored. Ludwig has no
  semantic tokens.

Colours are `#RGB`, `#RGBA`, `#RRGGBB` or `#RRGGBBAA`. VS Code blends a
colour with alpha into the background; Ludwig blends it into the theme's
background, as the terminal cannot. The exception is the convention bat's
terminal themes use:

- alpha `00` means the red byte is a terminal palette index, so
  `#02000000` is the terminal's green;
- alpha `01` means the terminal's default colour.

A truly transparent colour is no use in a token rule, so the convention
costs nothing.

`fontStyle` is a space-separated list of `bold`, `italic`, `underline` and
`strikethrough`, or empty to clear what an outer rule set. ncurses has no
strikethrough, so it is dropped.

Shiki's themes are self-contained. A user theme from VS Code may name a base
theme by `include`, or keep `tokenColors` in a separate `.tmTheme` file. The
first is cheap to support for files in the same directory. The second needs
a plist reader, and is left out; see "Later".

### Resolving a token's style

This is the part to get right, and it follows vscode-textmate's `theme.ts`
rather than re-deriving its rules:

- A selector is a space-separated list of scope prefixes. Its last element
  must match the scope being styled, and the others its ancestors, in order.
  A prefix matches by whole dot-separated segments: `string` matches
  `string.quoted.double.go`, but `str` does not.
- A token's scopes are resolved from the outermost to the innermost. At
  each, the rules that match override the style so far, field by field. A
  rule's empty `fontStyle` clears it; a missing field leaves it as it was.
- Among the rules that match one scope, the more specific wins: the longer
  scope prefix, then the more specific parent scopes, then the later rule.

`internal/highlight` gains a `Theme` that compiles the rules into a trie by
scope segment, as vscode-textmate does, and resolves a scope given the style
of its parent. The engine replaces `scopeStyle`'s cache, which is keyed by
one scope, with one keyed by the parent's style and the scope. Both are
small integers and a string, so a lookup costs about what it does now.

The resolver is checked against vscode-textmate itself. The
`textmate-go-spike` branch already runs VS Code's tokenizer as a reference;
given a theme, `tokenizeLine2` returns each token's foreground and font
style. Golden files of those results, for a few themes over the grammar
samples, are what the resolver's tests compare with.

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
`darcula`, the three `duke` schemes, `geany`, `gotham`, `greenscreen`,
`railscast`, `sunny-day`, `twilight` and `zenburn`, besides `basic` and
`simple`, which are rewritten. A name with no theme gets the message an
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
name without `.json`. A user theme with the name of a shipped one replaces
it, and `-C list` lists both. A theme that does not parse is reported at
start-up, as an unknown scheme is, and the default used. A missing
directory is not an error.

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

3. **Converted grammars emit TextMate scopes.** Add the group table to the
   converter, decide `special` and the colour groups per language, and map
   the golden files through the table. With the switch off, the scope table
   maps the new scopes back onto groups, so converted languages may change
   colour slightly under micro's schemes; the interactive tests record any
   change.
   *Done when* the builder's checks and the golden comparison pass, and
   each converted sample looks right in a dark and a light theme.

4. **Low-colour themes and names.** Write `basic` and `simple` in palette
   colours, add the aliases, and make the defaults themes.
   *Done when* `-C basic` on an 8-colour terminal draws the colours it does
   now, as an interactive test checks, and every alias loads.

5. **Make it the only format, and document it.** Remove the switch, micro's
   schemes, `ParseScheme`, the scope table, the bracket words and
   `TestEveryDrawnGroupHasAStyle`. Update the spec, the man page (`-C`), the
   README, `internal/highlight/README.md` and `THIRD_PARTY_NOTICES.md`.
   Rewrite `interactive-test/test_colors.py` for themes.
   *Done when* all tests pass and `-C list` lists the themes.

6. **User themes.** Add a function that finds the configuration directory,
   for user grammars to share, and read user themes from it. Document the
   directory in the spec, the man page and the README.
   *Done when* a user theme can be chosen with `-C`, can replace a shipped
   one, and is listed by `-C list`; and a broken one is reported.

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
  extended colour pairs, so that themes are drawn exactly.
- **`.tmTheme` files**, the plist form, for themes from Sublime Text and
  bat, and `tokenColors` that VS Code themes keep in a separate file.
- **UI colours** from the theme's `colors`, such as the status line, if
  Ludwig starts colouring anything other than text.
