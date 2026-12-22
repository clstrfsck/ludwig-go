// Writes the golden files internal/highlight's theme tests compare with:
// the style VS Code's own tokenizer, vscode-textmate, gives each scope path
// that a few grammar samples produce, for each theme in
// internal/highlight/testdata/themes.
//
// Set up the reference once, outside the repository, at the versions of
// the pinned Shiki commit the grammars and themes come from:
//
//     mkdir ref && cd ref && npm init -y
//     npm install --ignore-scripts vscode-textmate@9.4.1 vscode-oniguruma@2 tm-grammars@1.32.22
//
// Then, from the repository's root:
//
//     node tools/theme_golden.js path/to/ref
//
// Each golden file has a line for each scope path, sorted: the foreground,
// background and font style, separated by tabs, then the path, its scopes
// separated by spaces. Colours are as VS Code passes them to vscode-textmate:
// "#RRGGBB", or "#RRGGBBAA" with alpha. The font style is "none", or the
// words of vscode-textmate's style separated by commas.
const fs = require('fs');
const path = require('path');

const SAMPLES = [
  'source.c', 'source.css', 'source.diff', 'source.go', 'source.json',
  'source.python', 'source.rust', 'source.shell', 'source.ts', 'source.yaml',
  'text.html.basic', 'text.html.markdown',
];

const root = path.resolve(__dirname, '..');
const ref = path.resolve(process.argv[2] || '');
const vsctm = require(path.join(ref, 'node_modules/vscode-textmate'));
const onig = require(path.join(ref, 'node_modules/vscode-oniguruma'));
const themeDir = path.join(root, 'internal/highlight/testdata/themes');
const goldenDir = path.join(root, 'internal/highlight/testdata/golden');

// Ludwig's vendored grammars replace tm-grammars' grammars of the same scope.
const grammarFiles = {};
for (const dir of [path.join(ref, 'node_modules/tm-grammars/grammars'), path.join(root, 'grammars')]) {
  for (const f of fs.readdirSync(dir)) {
    if (f.endsWith('.json')) {
      grammarFiles[JSON.parse(fs.readFileSync(path.join(dir, f), 'utf8')).scopeName] = path.join(dir, f);
    }
  }
}

// normalizeColor and vsCodeRules follow VS Code's ColorThemeData: the editor's
// colours come first, as the rule with no scope, and the theme's own rules
// with no scope are dropped.
function normalizeColor(color) {
  if (typeof color !== 'string' || !/^#([0-9a-f]{3,4}|[0-9a-f]{6}|[0-9a-f]{8})$/i.test(color)) {
    return undefined;
  }
  let hex = color.slice(1).toUpperCase();
  if (hex.length <= 4) {
    hex = [...hex].map(c => c + c).join('');
  }
  if (hex.length === 8 && hex.endsWith('FF')) {
    hex = hex.slice(0, 6);
  }
  return '#' + hex;
}

function vsCodeRules(theme) {
  const colors = theme.colors || {};
  const light = theme.type === 'light';
  const settings = [{
    settings: {
      foreground: normalizeColor(colors['editor.foreground']) || (light ? '#333333' : '#BBBBBB'),
      background: normalizeColor(colors['editor.background']) || (light ? '#FFFFFF' : '#1E1E1E'),
    },
  }];
  for (const rule of theme.tokenColors || []) {
    if (rule.scope && rule.settings) {
      settings.push({
        scope: rule.scope,
        settings: {
          foreground: normalizeColor(rule.settings.foreground),
          background: normalizeColor(rule.settings.background),
          fontStyle: rule.settings.fontStyle,
        },
      });
    }
  }
  return { settings };
}

function fontStyleName(bits) {
  const words = ['italic', 'bold', 'underline', 'strikethrough'].filter((_, i) => bits & (1 << i));
  return words.length ? words.join(',') : 'none';
}

async function goldenLines(registry, colorMap) {
  const styles = new Map();
  for (const scope of SAMPLES) {
    const grammar = await registry.loadGrammar(scope);
    const text = fs.readFileSync(path.join(root, 'grammars/testdata', scope + '.sample'), 'utf8');
    let scopesState = vsctm.INITIAL;
    let stylesState = vsctm.INITIAL;
    for (const line of text.replace(/\n$/, '').split('\n').map(l => l.replace(/\r$/, ''))) {
      const scoped = grammar.tokenizeLine(line, scopesState, 1e9);
      const styled = grammar.tokenizeLine2(line, stylesState, 1e9);
      scopesState = scoped.ruleStack;
      stylesState = styled.ruleStack;
      // tokenizeLine2 joins neighbouring tokens of the same style, so each of
      // tokenizeLine's tokens lies within one of its tokens.
      const t2 = styled.tokens;
      let j = 0;
      for (const token of scoped.tokens) {
        while (j + 2 < t2.length && t2[j + 2] <= token.startIndex) {
          j += 2;
        }
        const attrs = t2[j + 1];
        const style = [
          colorMap[(attrs >>> 15) & 0x1ff],
          colorMap[(attrs >>> 24) & 0xff],
          fontStyleName((attrs >>> 11) & 0xf),
        ].join('\t');
        const scopes = token.scopes.join(' ');
        const seen = styles.get(scopes);
        if (seen !== undefined && seen !== style) {
          throw new Error(`${scope}: ${scopes} has two styles: ${seen} and ${style}`);
        }
        styles.set(scopes, style);
      }
    }
  }
  return [...styles].sort((a, b) => (a[0] < b[0] ? -1 : 1)).map(([scopes, style]) => `${style}\t${scopes}\n`);
}

async function main() {
  const wasm = fs.readFileSync(path.join(ref, 'node_modules/vscode-oniguruma/release/onig.wasm')).buffer;
  await onig.loadWASM(wasm);
  fs.mkdirSync(goldenDir, { recursive: true });
  for (const file of fs.readdirSync(themeDir).filter(f => f.endsWith('.json')).sort()) {
    const registry = new vsctm.Registry({
      onigLib: Promise.resolve({
        createOnigScanner: (patterns) => new onig.OnigScanner(patterns),
        createOnigString: (s) => new onig.OnigString(s),
      }),
      loadGrammar: async (scope) => grammarFiles[scope]
        ? vsctm.parseRawGrammar(fs.readFileSync(grammarFiles[scope], 'utf8'), grammarFiles[scope])
        : null,
    });
    registry.setTheme(vsCodeRules(JSON.parse(fs.readFileSync(path.join(themeDir, file), 'utf8'))));
    const lines = await goldenLines(registry, registry.getColorMap());
    const name = file.replace(/\.json$/, '');
    fs.writeFileSync(path.join(goldenDir, name + '.golden'), lines.join(''));
    console.log(`${name}: ${lines.length} scope paths`);
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
