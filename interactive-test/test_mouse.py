"""The mouse: a click moves Dot and the wheel scrolls.

Mouse reporting is on by default in screen mode, asking for button events
only, so that a drag with the terminal's modifier key still selects text.
-P, or EP P=OFF, turns it off. The tests send the SGR mouse reports a
terminal sends: ESC [ < button ; x ; y, then M for a press and m for a
release, with 1-based cells.
"""

MOUSE_ON = b"\x1b[?1000h"
MOUSE_OFF = b"\x1b[?1000l"


def _click(ed, x, y):
    ed.child.send(f"\x1b[<0;{x};{y}M\x1b[<0;{x};{y}m")
    ed.settle(0.5)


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
