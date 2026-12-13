"""Text beyond ASCII.

A terminal using UTF-8 sends such a character as several bytes. The editor
has to show each character in one column, and has to turn the bytes the user
types back into one character, not one character per byte.
"""

UTF8 = {"LANG": "en_US.UTF-8", "LC_ALL": "en_US.UTF-8"}


def _saved(ed):
    assert ed.quits_cleanly()
    return (ed.workdir / "f.txt").read_text(encoding="utf-8")


def test_text_is_shown_one_character_per_column(editor):
    ed = editor(content="жук café\nline two\n", env=UTF8)
    assert ed.row(0) == "жук café"
    assert ed.screen.cursor.x == 0


def test_typed_characters_are_stored_whole(editor):
    ed = editor(content="abc\n", env=UTF8)
    ed.send("éж")
    assert ed.row(0) == "éжabc", "each typed character should take one column"
    ed.key("right")
    assert ed.screen.cursor.x == 3, "the cursor should be past two characters and one move"
    assert _saved(ed) == "éжabc\n"


def test_typed_characters_are_stored_whole_with_highlighting(editor):
    ed = editor(content="x := 1\n", filename="m.go",
                args=["-M", "-h", "-I", "m.go"],
                env={**UTF8, "TERM": "xterm-256color"})
    ed.send("ж")
    assert ed.row(0) == "жx := 1"
    ed.key("right")
    assert ed.quits_cleanly()
    assert (ed.workdir / "m.go").read_text(encoding="utf-8") == "жx := 1\n"


def test_interrupt_takes_back_typed_characters(editor):
    ed = editor(content="abc\n", env=UTF8)
    ed.send("жук")
    assert ed.row(0) == "жукabc"
    ed.interrupt_key()
    assert ed.row(0) == "abc"
    assert _saved(ed) == "abc\n"


# How the editor beeps on this terminal: ncurses flashes the screen.
FLASH = b"\x1b[?5h"


def test_character_rejected_at_the_margin_is_dropped_whole(editor):
    ed = editor(content="abc\n", env=UTF8)
    # Typed at the keyboard, EP prompts for its parameter.
    ed.send("\\ep")
    ed.send("m=(1,5)\r")
    ed.send("12345")
    assert ed.row(0) == "12345abc", "typing should stop at the right margin"

    before = len(ed.output)
    ed.send("€")
    assert ed.row(0) == "12345abc", "a character past the margin should be refused"
    assert ed.output[before:].count(FLASH) == 1, (
        "€ arrives as three bytes; refusing it should beep once, not run the "
        "other two as commands that beep again")
    assert _saved(ed) == "12345abc\n"
