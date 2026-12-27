"""Finding the target of G as it is typed, with EP O=F."""

LINES = "".join(f"line {n}.\n" for n in range(1, 101))


def _finding(editor, content=LINES, **kwargs):
    ed = editor(content=content, args=["-M", "-I", "-H", "f.txt"], **kwargs)
    ed.command("EP'O=F'")
    return ed


def _prompt(ed) -> str:
    return ed.screen.display[-1].rstrip()


def _current(ed) -> list[str]:
    """The text that stands out, in bold and reverse video, on each row."""
    found = []
    for row in range(ed.screen.lines - 1):
        cells = ed.screen.buffer[row]
        text = "".join(cells[x].data for x in range(ed.screen.columns)
                       if cells[x].bold and cells[x].reverse)
        if text:
            found.append(text)
    return found


def test_the_window_follows_the_target_and_return_accepts(editor):
    ed = _finding(editor)
    ed.send("\\G")
    assert _prompt(ed) == "Get    :"
    ed.send("line 7")
    assert _current(ed) == ["line 7"]
    ed.send("2")
    assert _current(ed) == ["line 72"]
    assert _prompt(ed) == "Get    :line 72"
    ed.send("\r")
    assert "This one?" not in ed.rows()[-1]
    ed.send("X")
    assert "line 72X." in ed.rows()
    assert _current(ed) == []
    assert ed.quits_cleanly()


def test_tab_and_back_tab_go_through_the_matches(editor):
    ed = _finding(editor, "ab 1\nab 2\nab 3\n")
    ed.send("\\G")
    ed.send("ab\t\t")
    ed.key("back-tab")
    ed.send("\r")
    ed.send("X")
    assert ed.rows()[:3] == ["ab 1", "abX 2", "ab 3"]

    ed.send("\\G")
    ed.send("\t\r")
    ed.send("Y")
    assert ed.rows()[:3] == ["ab 1", "abX 2", "abY 3"], "TAB carries on the last search"
    assert ed.quits_cleanly()


def test_rubout_takes_back_a_tab(editor):
    ed = _finding(editor, "ab 1\nab 2\n")
    ed.send("\\G")
    ed.send("ab\t")
    ed.key("rubout")
    assert _prompt(ed) == "Get    :ab"
    ed.send("\r")
    ed.send("X")
    assert ed.row(0) == "abX 1"
    assert ed.quits_cleanly()


def test_no_match_and_interrupt_go_back(editor):
    ed = _finding(editor)
    before = ed.rows()
    ed.send("\\G")
    ed.send("line 72")
    ed.send("z")
    assert _prompt(ed) == "Get    :line 72z  [No match]"
    assert ed.row(0) == "line 1."
    ed.key("rubout")
    assert _current(ed) == ["line 72"]
    ed.interrupt_key()
    assert ed.waiting_for_key()
    assert ed.rows() == before
    ed.send("X")
    assert ed.row(0) == "Xline 1."
    assert ed.quits_cleanly()
