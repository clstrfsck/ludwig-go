"""The mouse: a click moves Dot, a drag selects text and the wheel scrolls.

Mouse reporting is on by default in screen mode, asking for button events and
for motion while a button is down, but not for other motion.
-P, or EP P=OFF, turns it off. The tests send the SGR mouse reports a
terminal sends: ESC [ < button ; x ; y, then M for a press and m for a
release, with 1-based cells. Motion adds 32 to the button.
"""

import pytest

MOUSE_ON = b"\x1b[?1000h"
MOUSE_OFF = b"\x1b[?1000l"
DRAGS_ON = b"\x1b[?1002h"
ALL_MOTION_ON = b"\x1b[?1003h"


def _click(ed, x, y):
    ed.child.send(f"\x1b[<0;{x};{y}M\x1b[<0;{x};{y}m")
    ed.settle(0.5)


def _drag(ed, start, *cells):
    x, y = start
    ed.child.send(f"\x1b[<0;{x};{y}M")
    for x, y in cells:
        ed.child.send(f"\x1b[<32;{x};{y}M")
    ed.child.send(f"\x1b[<0;{x};{y}m")
    ed.settle(0.5)


def _right_click(ed, x, y):
    ed.child.send(f"\x1b[<2;{x};{y}M\x1b[<2;{x};{y}m")
    ed.settle(0.5)


def _marked(ed):
    """The 1-based cells drawn in reverse video, as (column, row)."""
    return {
        (x + 1, y + 1)
        for y, row in ed.screen.buffer.items()
        for x, cell in row.items()
        if cell.reverse
    }


def _wheel(ed, button):
    ed.child.send(f"\x1b[<{button};1;1M")
    ed.settle(0.5)


def _wheel_down(ed):
    _wheel(ed, 65)


def _wheel_up(ed):
    _wheel(ed, 64)


def test_mouse_reporting_is_on_by_default(editor):
    ed = editor(args=["-M", "-I", "-H", "f.txt"])
    assert MOUSE_ON in ed.output
    assert DRAGS_ON in ed.output
    assert ALL_MOTION_ON not in ed.output
    assert ed.quits_cleanly()


def test_minus_capital_p_leaves_the_mouse_off(editor):
    ed = editor(args=["-M", "-I", "-H", "-P", "f.txt"])
    assert MOUSE_ON not in ed.output
    assert ed.quits_cleanly()


def test_ep_p_off_turns_it_off(editor):
    ed = editor(args=["-M", "-I", "-H", "f.txt"])
    ed.output = b""
    ed.command("EP'P=OFF'")
    assert MOUSE_OFF in ed.output
    assert ed.quits_cleanly()


def test_a_click_moves_dot(editor):
    ed = editor(content="alpha\nbeta\ngamma\n", args=["-M", "-I", "-H", "f.txt"])
    _click(ed, 3, 3)
    assert (ed.screen.cursor.x, ed.screen.cursor.y) == (2, 2)
    ed.send("X")
    assert ed.row(2) == "gaXmma", "typing goes in where the click put Dot"
    assert ed.quits_cleanly()


def test_a_click_moves_dot_in_command_mode(editor):
    ed = editor(content="alpha\nbeta\n", args=["-M", "-I", "-H", "f.txt"])
    ed.command("EP'K=C'")
    _click(ed, 3, 2)
    assert (ed.screen.cursor.x, ed.screen.cursor.y) == (2, 1)


def test_a_click_while_typing_ends_the_typing_first(editor):
    ed = editor(content="alpha\nbeta\n", args=["-M", "-I", "-H", "f.txt"])
    ed.send("12")
    _click(ed, 2, 2)
    ed.send("Y")
    assert ed.rows()[:2] == ["12alpha", "bYeta"]
    assert ed.quits_cleanly()


def test_the_wheel_scrolls(editor):
    content = "".join(f"line {n}\n" for n in range(1, 101))
    ed = editor(content=content, args=["-M", "-I", "-H", "f.txt"])
    assert ed.row(0) == "line 1"
    _wheel_down(ed)
    assert ed.row(0) == "line 2"
    _wheel_down(ed)
    _wheel_up(ed)
    assert ed.row(0) == "line 2", "and back up"
    assert ed.quits_cleanly()


def test_a_drag_selects_text_that_equals_d_deletes(editor):
    ed = editor(content="alpha\nbeta\ngamma\n", args=["-M", "-I", "-H", "f.txt"])
    _drag(ed, (4, 1), (5, 1), (3, 2))
    assert _marked(ed) == {(4, 1), (5, 1), (6, 1), (1, 2), (2, 2)}
    ed.command("=D")
    assert ed.rows()[:2] == ["alpta", "gamma"]
    assert _marked(ed) == set()
    assert ed.quits_cleanly()


def test_a_drag_back_to_the_left_selects_too(editor):
    ed = editor(content="alpha\n", args=["-M", "-I", "-H", "f.txt"])
    _drag(ed, (5, 1), (4, 1), (2, 1))
    assert _marked(ed) == {(2, 1), (3, 1), (4, 1)}
    ed.command("=D")
    assert ed.row(0) == "aa"
    assert ed.quits_cleanly()


def test_typing_hides_the_selection_and_keeps_its_text(editor):
    ed = editor(content="alpha\nbeta\n", args=["-M", "-I", "-H", "f.txt"])
    _drag(ed, (2, 1), (4, 1))
    assert _marked(ed)
    ed.send("X")
    assert ed.row(0) == "alpXha"
    assert _marked(ed) == set()
    assert ed.quits_cleanly()


def test_a_paste_replaces_the_selection_in_one_step(editor):
    ed = editor(content="alpha\nbeta\n", args=["-M", "-I", "-H", "f.txt"])
    _drag(ed, (2, 1), (4, 1))
    ed.child.send("\x1b[200~123\x1b[201~")
    ed.settle()
    assert ed.row(0) == "a123ha"
    assert not any(y == 1 for _, y in _marked(ed))
    ed.command("UU")
    assert ed.row(0) == "alpha", "the deletion and the paste are undone together"


@pytest.mark.parametrize("key", ["\x7f", "\x1b[3~"], ids=["backspace", "delete"])
@pytest.mark.parametrize("mode", ["I", "O", "C"])
def test_the_delete_keys_delete_the_selection(editor, key, mode):
    ed = editor(content="alpha\nbeta\n", args=["-M", "-I", "-H", "f.txt"])
    ed.command(f"EP'K={mode}'")
    _drag(ed, (2, 1), (4, 1))
    ed.child.send(key)
    ed.settle()
    assert ed.row(0) == "aha"
    assert _marked(ed) == set()
    ed.child.send(key)
    ed.settle()
    assert ed.row(0) != "aha", "and then a character, as usual"


def _first_line_shown(ed):
    return int(ed.row(0).split()[1])


def test_a_drag_held_at_the_bottom_scrolls_until_let_go(editor):
    content = "".join(f"line {n}\n" for n in range(1, 101))
    ed = editor(content=content, args=["-M", "-I", "-H", "f.txt"])
    ed.child.send("\x1b[<0;1;2M\x1b[<32;1;24M")
    ed.settle(0.15)
    assert ed.row(0) == "line 1", "reaching the last row does not scroll"
    assert ed.settle_until(lambda: _first_line_shown(ed) >= 5)
    ed.child.send("\x1b[<0;1;24m")
    ed.settle()
    stopped = ed.row(0)
    ed.settle(0.6, quiet=0.6)
    assert ed.row(0) == stopped
    ed.command("=D")
    first = int(stopped.split()[1]) + 23
    ed.command("ZH")
    assert ed.rows()[:2] == ["line 1", f"line {first}"]


def test_a_key_stops_a_drag_scrolling(editor):
    content = "".join(f"line {n}\n" for n in range(1, 101))
    ed = editor(content=content, args=["-M", "-I", "-H", "f.txt"])
    ed.child.send("\x1b[<0;1;2M\x1b[<32;1;24M")
    assert ed.settle_until(lambda: _first_line_shown(ed) >= 3)
    ed.send("X")
    stopped = ed.row(0)
    ed.settle(0.6, quiet=0.6)
    assert ed.row(0) == stopped


@pytest.mark.parametrize("mode", ["I", "O", "C"])
def test_the_mouse_alone_copies_and_pastes(editor, mode):
    ed = editor(content="alpha\nbeta\n", args=["-M", "-I", "-H", "f.txt"])
    ed.command(f"EP'K={mode}'")
    _drag(ed, (2, 1), (4, 1))
    ed.output = b""
    _right_click(ed, 1, 1)
    assert b"\x1b]52;c;bHA=" in ed.output, "lp in base 64"
    assert _marked(ed) == set()
    _right_click(ed, 3, 2)
    assert ed.rows()[:2] == ["alpha", "belpta"]
    _right_click(ed, 1, 9)
    assert ed.rows()[:3] == ["alpha", "belpta", "lp"]
    ed.command("UU")
    assert ed.rows()[:2] == ["alpha", "belpta"], "each paste is undone by itself"
    assert ed.row(2) != "lp"


def test_a_right_click_with_nothing_copied_says_so(editor):
    ed = editor(content="alpha\n", args=["-M", "-I", "-H", "f.txt"])
    _right_click(ed, 2, 1)
    assert any("Nothing to paste." in row for row in ed.rows())
    assert ed.row(0) == "alpha"
