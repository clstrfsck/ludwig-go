// Tokenizes a file with vscode-textmate and prints each line's tokens as
// [start, end, "scopes"] with offsets in code points.
const fs = require('fs');
const path = require('path');
const vsctm = require('vscode-textmate');
const oniguruma = require('vscode-oniguruma');

const [dir, scope, file, mode] = process.argv.slice(2);
const files = {};
for (const f of fs.readdirSync(dir)) {
  if (!f.endsWith('.json')) continue;
  try { files[JSON.parse(fs.readFileSync(path.join(dir, f))).scopeName] = path.join(dir, f); } catch {}
}
const wasm = fs.readFileSync(require.resolve('vscode-oniguruma/release/onig.wasm')).buffer;
oniguruma.loadWASM(wasm).then(async () => {
  const registry = new vsctm.Registry({
    onigLib: Promise.resolve({
      createOnigScanner: (p) => new oniguruma.OnigScanner(p),
      createOnigString: (s) => new oniguruma.OnigString(s),
    }),
    loadGrammar: async (s) => files[s] ? vsctm.parseRawGrammar(fs.readFileSync(files[s], 'utf8'), files[s]) : null,
  });
  const grammar = await registry.loadGrammar(scope);
  const lines = fs.readFileSync(file, 'utf8').replace(/\n$/, '').split('\n').map(l => l.replace(/\r$/, ''));
  let state = vsctm.INITIAL;
  const start = Date.now();
  const out = [];
  for (const line of lines) {
    const r = grammar.tokenizeLine(line, state, 1e9);
    state = r.ruleStack;
    if (mode === 'time') continue;
    const cp = (i) => Array.from(line.slice(0, i)).length;
    out.push(JSON.stringify(r.tokens.map(t => [cp(t.startIndex), cp(Math.min(t.endIndex, line.length)), t.scopes.join(' ')]).filter(t => t[1] > t[0])));
  }
  if (mode === 'time') {
    const d = Date.now() - start;
    console.log(`${lines.length} lines in ${d}ms: ${(d * 1000 / lines.length).toFixed(1)} µs/line`);
  } else {
    process.stdout.write(out.join('\n') + '\n');
  }
});
