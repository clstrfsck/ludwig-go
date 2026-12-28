#!/usr/bin/env bash
# Opens ludwig-gui on a display of its own, and checks that it draws its text
# without being touched, that a drag selects text to cut and paste, that the
# mouse alone copies and pastes, and that closing it saves what was typed when
# told to.
#
# usage: window-test.sh [path to ludwig-gui]
#
# Needs Xvfb, openbox, wmctrl, xdotool, xclip, ImageMagick and OpenGL.

set -euo pipefail

gui=$(realpath "${1:-bin/ludwig-gui}")
for tool in Xvfb openbox wmctrl xdotool xclip import identify; do
  command -v "$tool" >/dev/null || { echo "window-test.sh needs $tool" >&2; exit 2; }
done

dir=$(mktemp -d)
started=()
finish() {
  status=$?
  ((${#started[@]} == 0)) || kill "${started[@]}" 2>/dev/null || true
  if [ "$status" != 0 ] && [ -s "$dir/output" ]; then cat "$dir/output" >&2; fi
  rm -rf "$dir"
}
trap finish EXIT

fail() {
  echo "FAILED: $*" >&2
  exit 1
}

# within SECONDS COMMAND... tries the command until it succeeds.
within() {
  local tries=$(($1 * 10))
  shift
  for ((i = 0; i < tries; i++)); do
    if "$@"; then return 0; fi
    sleep 0.1
  done
  return 1
}

Xvfb -displayfd 3 -screen 0 1000x700x24 3>"$dir/display" 2>/dev/null &
started+=($!)
within 10 test -s "$dir/display" || fail "Xvfb did not start"
DISPLAY=:$(cat "$dir/display")
export DISPLAY
openbox >/dev/null 2>&1 &
started+=($!)
window_manager_runs() { wmctrl -m >/dev/null 2>&1; }
within 10 window_manager_runs || fail "openbox did not start"

export XDG_CONFIG_HOME=$dir/config HOME=$dir
{ printf 'package main\n\nfunc main() {}\n'; seq -f '// %g' 60; } >"$dir/text.go"
"$gui" -M -I "$dir/text.go" >"$dir/output" 2>&1 &
editor=$!
started+=("$editor")

find_window() { window=$(xdotool search --name 'Ludwig$' 2>/dev/null | head -n 1) && [ -n "$window" ]; }
within 15 find_window || fail "no window opened"

# A window with nothing but the cursor on it has two colours.
text_is_drawn() { [ "$(import -window "$window" png:- 2>/dev/null | identify -format '%k' -)" -gt 5 ]; }
within 10 text_is_drawn || fail "the window did not draw its text"

title_is() { [ "$(xdotool getwindowname "$window")" = "$1" ]; }
within 5 title_is 'text.go — Ludwig' || fail "the title does not name the file"

xdotool windowfocus --sync "$window"
xdotool type --delay 50 '// '
within 5 title_is '• text.go — Ludwig' || fail "the title does not show the unsaved edits"

# From the first cell to below the window, and held there until it has scrolled
# to the end, so that all of the text is selected. The window sees only where
# the mouse is once a frame, so each step needs a while.
xdotool mousemove --window "$window" 6 6 sleep 0.2 mousedown 1 sleep 0.2
xdotool mousemove --window "$window" 200 100 sleep 0.2
xdotool mousemove --window "$window" 300 5000 sleep 5 mouseup 1 sleep 0.2
xdotool key ctrl+shift+x
xdotool type --delay 50 '// first'
xdotool key Return
xdotool key ctrl+shift+v
xdotool type --delay 50 ' last'

# With the mouse alone, copy the start of a line and paste it there again.
sleep 1
eval "$(xdotool getwindowgeometry --shell "$window")"
xdotool mousemove --window "$window" 6 $((HEIGHT / 2)) sleep 0.2 mousedown 1 sleep 0.2
xdotool mousemove --window "$window" 60 $((HEIGHT / 2)) sleep 0.2 mouseup 1 sleep 0.2
xdotool mousedown 3 sleep 0.2 mouseup 3 sleep 1
copied=$(xclip -selection clipboard -o)
[[ $copied == "// "* && $copied != *$'\n'* ]] || fail "a right click did not copy the selection, but left: $copied"
xdotool mousemove --window "$window" 6 $((HEIGHT / 2)) sleep 0.2 mousedown 3 sleep 0.2 mouseup 3 sleep 1

wmctrl -c Ludwig
sleep 1
kill -0 "$editor" 2>/dev/null || fail "the window closed without asking about unsaved edits"
xdotool type s
editor_has_gone() { ! kill -0 "$editor" 2>/dev/null; }
within 10 editor_has_gone || fail "the window did not close"
wait "$editor" || fail "ludwig-gui exited with status $?"
{ printf '// first\n// package main\n\nfunc main() {}\n'; seq -f '// %g' 59; echo '// 60 last'; } >"$dir/expected"
copied=$copied awk '
  NR == FNR { line[NR] = $0; next }
  $0 == line[FNR] { next }
  $0 == ENVIRON["copied"] line[FNR] { doubled++; next }
  { exit 1 }
  END { if (doubled != 1 || FNR != length(line)) exit 1 }
' "$dir/expected" "$dir/text.go" || { diff "$dir/expected" "$dir/text.go" >&2; fail "the text was not cut, pasted and saved"; }

echo "The window opened, drew its text, cut, pasted, copied with the mouse, asked, saved and closed."
