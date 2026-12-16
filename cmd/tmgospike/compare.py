"""Compares two token dumps character by character and reports agreement."""
import json, sys, collections

def expand(row):
    out = {}
    for s, e, scopes in row:
        for i in range(s, e):
            out[i] = scopes
    return out

ref, got, src = sys.argv[1], sys.argv[2], sys.argv[3]
lines = open(src, encoding='utf-8', errors='replace').read().rstrip('\n').split('\n')
total = same = 0
bad_lines = 0
diffs = collections.Counter()
first = []
for n, (a, b) in enumerate(zip(open(ref), open(got))):
    ea, eb = expand(json.loads(a)), expand(json.loads(b))
    line_bad = False
    for i in range(len(lines[n])):
        if lines[n][i] in ' \t':
            continue
        total += 1
        if ea.get(i) == eb.get(i):
            same += 1
        else:
            line_bad = True
            diffs[(ea.get(i, '').split(' ')[-1], eb.get(i, '').split(' ')[-1])] += 1
            if len(first) < 8 and (not first or first[-1][0] != n + 1):
                first.append((n + 1, i, lines[n].strip()[:70], ea.get(i), eb.get(i)))
    bad_lines += line_bad
print(f"{src.split('/')[-1]}: {same}/{total} characters agree ({100*same/max(total,1):.2f}%), {bad_lines}/{len(lines)} lines differ")
for (r, g), c in diffs.most_common(6):
    print(f"   {c:6d}  vscode {r!r}  ours {g!r}")
for f in first[:4]:
    print("   line %d col %d: %s\n     vscode: %s\n     ours:   %s" % f)
