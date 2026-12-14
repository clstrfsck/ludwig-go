# tmspike

Checks `internal/textmate` against vscode-textmate, VS Code's own tokenizer.

Set up the reference tokenizer and the grammars, from shiki's collection:

    mkdir ref && cd ref && npm init -y
    npm install --ignore-scripts vscode-textmate vscode-oniguruma tm-grammars
    cp path/to/cmd/tmspike/ref.js .

With `G=ref/node_modules/tm-grammars/grammars`:

- Translate and compile every pattern of some grammars:
  `go run ./cmd/tmspike census $G go c cpp markdown`
- Compare the tokens of a file, character by character:

      node ref/ref.js $G source.go file.go > ref.jsonl
      go run ./cmd/tmspike tokenize $G source.go file.go > got.jsonl
      python3 cmd/tmspike/compare.py ref.jsonl got.jsonl file.go

- Time a file: `go run ./cmd/tmspike time $G source.go file.go`, or
  `node ref/ref.js $G source.go file.go time`.
