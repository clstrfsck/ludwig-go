# tmgospike

Checks [textmate-go](https://github.com/eugenioenko/textmate-go), a pure-Go
port of vscode-textmate, against VS Code's own tokenizer, times it against
the editor's current highlighter, and converts the editor's micro syntax
files into TextMate grammars.

## Against VS Code

Set up the reference tokenizer once, outside the repository:

    mkdir ref && cd ref && npm init -y
    npm install --ignore-scripts vscode-textmate vscode-oniguruma tm-grammars
    cp ../cmd/tmgospike/ref.js .

Then, with `G=ref/node_modules/tm-grammars/grammars`:

- Compare the tokens of a file, character by character:

      node ref/ref.js $G source.go file.go > ref.jsonl
      go run ./cmd/tmgospike tokenize $G source.go file.go > got.jsonl
      python3 cmd/tmgospike/compare.py ref.jsonl got.jsonl file.go

  Patterns textmate-go cannot compile exactly are reported on stderr.

- Time a file: `go run ./cmd/tmgospike time $G source.go file.go`, or
  `node ref/ref.js $G source.go file.go time` for VS Code.

- Time the editor's current highlighter, with an embedded syntax file:
  `go run ./cmd/tmgospike micro go file.go`.

## Converted micro syntax files

- Convert every embedded syntax file, and check that each pattern compiles:
  `go run ./cmd/tmgospike convert-all [out-dir]`. The grammars are written
  to `out-dir`, if given, with micro's group names as scopes.

- Compare micro's highlighting of a file with the converted grammar's,
  character by character, and time both:
  `go run ./cmd/tmgospike compare-micro sh file.sh`. It shows the commonest
  differences and the first lines with one; set `TMGO_ONLY` to a regular
  expression to see only lines where `"micro group|converted group"`
  matches it.
