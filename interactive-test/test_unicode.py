"""Text beyond ASCII.

A terminal using UTF-8 sends such a character as several bytes. The editor
has to show each character in one column, and has to turn the bytes the user
types back into one character, not one character per byte.
"""

import re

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


# How the editor beeps: it rings the terminal's bell.
BELL = b"\x07"
# An operating system command, such as setting the cursor colour, which BEL
# can also end.
OSC = re.compile(rb"\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)")


def _bells(output):
    return OSC.sub(b"", output).count(BELL)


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
    assert _bells(ed.output[before:]) == 1, (
        "€ arrives as three bytes; refusing it should beep once, not run the "
        "other two as commands that beep again")
    assert _saved(ed) == "12345abc\n"


def test_latin1_file_is_written_back_as_latin1(editor):
    ed = editor(content=b"caf\xe9 \xa35\nnext\n", env=UTF8)
    assert ed.row(0) == "café £5", "Latin-1 bytes should be read as their characters"
    ed.send("x")
    ed.key("right")
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_bytes() == b"xcaf\xe9 \xa35\nnext\n"


def test_latin1_file_gaining_a_wider_character_becomes_utf8(editor):
    ed = editor(content=b"caf\xe9\nnext\n", env=UTF8)
    ed.send("€")
    ed.key("right")
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_text(encoding="utf-8") == "€café\nnext\n"



def test_closing_the_output_shows_the_switch_to_utf8(editor):
    ed = editor(content=b"caf\xe9\nnext\n", env=UTF8)
    ed.send("€")
    ed.key("right")
    # -FO runs as soon as it is typed; a RETURN after it would be a key of
    # its own, and would clear the messages.
    ed.send("\\-FO")
    ed.settle(1.0)
    # The report wraps, and the screen trims the spaces at the ends of rows.
    shown = "".join(ed.rows()).replace(" ", "")
    assert "asUTF-8:Latin-1cannothold€(U+20AC)" in shown, "closing should not clear the report"
    assert (ed.workdir / "f.txt").read_text(encoding="utf-8") == "€café\nnext\n"
    assert ed.quits_cleanly()

def test_utf8_option_converts_a_latin1_file(editor):
    ed = editor(content=b"caf\xe9\n", args=["-M", "-U", "-I", "f.txt"], env=UTF8)
    ed.send("€")
    ed.key("right")
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_bytes() == "€café\n".encode()


def test_control_characters_are_shown_and_kept(editor):
    ed = editor(content=b"a\x01b\xe2\x80\x8bc\n", env=UTF8)
    assert ed.row(0) == "a\u2401b\ufffdc", "each should show as one stand-in column"
    assert ed.screen.buffer[0][1].reverse, "a stand-in should be drawn in reverse video"
    assert not ed.screen.buffer[0][2].reverse
    ed.send("x")
    ed.key("right")
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_bytes() == b"xa\x01b\xe2\x80\x8bc\n"


def test_characters_where_function_key_codes_were_are_text(editor):
    # Special keys are numbered after the curses key codes, from 257, so
    # before they moved above U+10FFFF a character such as ł (U+0142) shared
    # a code with one. 𝔸 is four bytes of UTF-8 but one column wide.
    ed = editor(content="abc\n", env=UTF8)
    ed.send("łŁ𝔸")
    ed.key("left-arrow")
    ed.send("x")
    ed.key("right")
    assert ed.row(0) == "łŁx𝔸abc"
    assert _saved(ed) == "łŁx𝔸abc\n"


def test_character_beyond_latin1_is_not_a_command(editor):
    ed = editor(content="abc\n", env=UTF8)
    ed.send("\\ł")
    ed.settle(0.5)
    assert ed.child.isalive()
    assert ed.row(0) == "abc", "the text should be unchanged"
    assert ed.rows()[-1] != "", "the editor should say the command is not valid"
    assert ed.quits_cleanly()


def test_wide_characters_take_two_cells(editor):
    ed = editor(content="a字b🙂c\nnext\n", env=UTF8)
    assert ed.row(0) == "a字b🙂c"
    for _ in range(4):
        ed.key("right")
    assert ed.screen.cursor.x == 6, "after a, 字, b and 🙂 the cursor is six cells in"
    ed.send("x")
    ed.key("right")
    assert ed.row(0) == "a字b🙂xc"
    assert _saved(ed) == "a字b🙂xc\nnext\n"


def test_typing_wide_characters(editor):
    ed = editor(content="abc\n", env=UTF8)
    ed.send("🙂字")
    ed.key("left-arrow")
    ed.send("x")
    ed.key("right")
    assert ed.row(0) == "🙂x字abc", "the text after a wide character should not be drawn out of place"
    assert _saved(ed) == "🙂x字abc\n"


def test_long_line_of_wide_characters_scrolls_sideways(editor):
    ed = editor(content="字" * 60 + "\n", env=UTF8)
    for _ in range(45):
        ed.key("right")
    assert ed.screen.cursor.x < 79, "Dot should be scrolled into view"
    ed.send("x")
    ed.key("right")
    assert _saved(ed) == "字" * 45 + "x" + "字" * 15 + "\n"
