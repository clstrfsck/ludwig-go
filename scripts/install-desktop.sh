#!/bin/sh
# Installs bin/ludwig-gui for the current user on Linux, with the icon and the
# desktop entry that put it in the applications menu.
set -eu

cd "$(dirname "$0")/.."

bin=$HOME/.local/bin
share=${XDG_DATA_HOME:-$HOME/.local/share}

install -D -m 755 bin/ludwig-gui "$bin/ludwig-gui"
install -D -m 644 packaging/icon.svg "$share/icons/hicolor/scalable/apps/ludwig-gui.svg"
install -D -m 644 packaging/ludwig-gui.desktop "$share/applications/ludwig-gui.desktop"
# The desktop may not have ~/.local/bin on its PATH.
sed -i "s|^Exec=ludwig-gui|Exec=\"$bin/ludwig-gui\"|" "$share/applications/ludwig-gui.desktop"

if command -v update-desktop-database >/dev/null; then
  update-desktop-database "$share/applications"
fi
echo "Installed $bin/ludwig-gui"
