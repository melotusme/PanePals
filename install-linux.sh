#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
base="$HOME/.local/share/panepals"
entry="$HOME/.local/share/applications/io.github.melotusme.PanePals.desktop"
mkdir -p "$base"/{sprout,Packs} "$(dirname "$entry")"
install -m 644 sprout/{pet.json,{0..23}.png} "$base/sprout/"
if [[ $(uname -m) == x86_64 ]]; then
    install -m 755 Stage-linux-x64 "$base/Stage-linux-x64"
fi
install -m 755 panepals.py "$base/panepals.py"
/usr/bin/python3 "$base/panepals.py" --verify
cat > "$entry" <<EOF
[Desktop Entry]
Type=Application
Name=PanePals
Exec=/usr/bin/python3 "$base/panepals.py"
Icon=$base/sprout/0.png
Terminal=false
Categories=Utility;
StartupNotify=false
EOF
