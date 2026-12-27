#!/bin/sh
# Makes bin/Ludwig.app, a macOS application, from bin/ludwig-gui.
set -eu

cd "$(dirname "$0")/.."

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

iconset=$work/Ludwig.iconset
mkdir "$iconset"
for size in 16 32 128 256 512; do
  sips -z $size $size internal/window/icon.png --out "$iconset/icon_${size}x${size}.png" >/dev/null
  double=$((size * 2))
  sips -z $double $double internal/window/icon.png --out "$iconset/icon_${size}x${size}@2x.png" >/dev/null
done

app=$work/Ludwig.app
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
cp packaging/Info.plist "$app/Contents/"
cp bin/ludwig-gui "$app/Contents/MacOS/"
cp LICENSE.md THIRD_PARTY_NOTICES.md "$app/Contents/Resources/"
iconutil -c icns "$iconset" -o "$app/Contents/Resources/Ludwig.icns"
codesign --force --sign - "$app"

rm -rf bin/Ludwig.app
mv "$app" bin/
