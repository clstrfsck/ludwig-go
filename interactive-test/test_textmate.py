"""Highlighting Go with a TextMate grammar, which LUD_TEXTMATE turns on.

A TextMate grammar names its tokens with scopes, which the editor maps onto
the groups the colour schemes style. Comments and strings fall in the same
groups as with micro's highlighter, so they keep their colours; function
names are coloured only by the grammar.
"""

SRC = (
    "package main\n"
    "\n"
    "// note\n"
    "func main() {\n"
    '\tfmt.Println("hi")\n'
    "}\n"
)

COMMENT = (2, 0)
PLAIN = (4, 8)
FUNCTION = (4, 12)
STRING = (4, 20)


def _editor(editor, env):
    ed = editor(content=SRC, filename="m.go", args=["-M", "-I", "m.go"],
                env={"TERM": "xterm-256color", **env})
    ed.settle(1.0)
    return ed


def _fg(ed, at):
    y, x = at
    return ed.screen.buffer[y][x].fg


def test_textmate_colours_go_with_the_schemes_groups(editor):
    micro = _editor(editor, {})
    textmate = _editor(editor, {"LUD_TEXTMATE": "1"})
    assert textmate.row(4) == "        fmt.Println(\"hi\")"

    for at in (COMMENT, PLAIN, STRING):
        assert _fg(textmate, at) == _fg(micro, at), f"the cell at {at} keeps its colour"
    assert _fg(textmate, FUNCTION) != _fg(textmate, PLAIN), "the grammar colours function names"
    assert _fg(micro, FUNCTION) == _fg(micro, PLAIN), "micro's Go syntax does not"
    assert textmate.quits_cleanly()
