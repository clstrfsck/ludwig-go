# Samples of the languages real grammars highlight

Each file is a sample of a language that a real TextMate grammar highlights,
named after the grammar's scope, such as `source.go.sample`. The tests in
`internal/ludwig` highlight each one, to check that every grammar loads and
colours its language, and `tools/shots.py` can draw them to check by eye.

Most come from the samples of [Shiki](https://github.com/shikijs/textmate-grammars-themes/tree/8f1828ebccc57930cf0adde9b35ae929584fe191/samples),
at commit `8f1828eb`, under its MIT licence. Some samples there say where
they were taken from. `text.html.php.sample` and `text.html.jinja.sample` are
Shiki's `php` and `jinja` samples.

These were written for Ludwig, as Shiki has no sample of their language:
`go.mod.sample`, `source.cuda-cpp.sample`, `text.git-commit.sample` and
`text.git-rebase.sample`.
