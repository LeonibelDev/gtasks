#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

BIN_DIR="$HOME/.local/bin"
APP_DIR="$HOME/.local/share/applications"
ICON_DIR="$HOME/.local/share/icons/hicolor/scalable/apps"
AUTOSTART_DIR="$HOME/.config/autostart"

mkdir -p "$BIN_DIR" "$APP_DIR" "$ICON_DIR" "$AUTOSTART_DIR"

go build -trimpath -ldflags="-s -w" -o "$BIN_DIR/gtasks" .
install -m 644 icon.svg "$ICON_DIR/gtasks.svg"

cat > "$APP_DIR/gtasks.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=Tasks
Comment=Simple task manager with encrypted SQLite
Exec=$BIN_DIR/gtasks --open
Icon=gtasks
Terminal=false
Categories=Utility;
StartupNotify=true
StartupWMClass=gtasks
EOF

if [[ "${1:-}" == "--autostart" || "${GTASKS_AUTOSTART:-0}" == "1" ]]; then
  cat > "$AUTOSTART_DIR/gtasks.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=Tasks
Exec=$BIN_DIR/gtasks --open=false
Icon=gtasks
Terminal=false
X-GNOME-Autostart-enabled=true
EOF
  echo "Autostart enabled: $AUTOSTART_DIR/gtasks.desktop"
fi

update-desktop-database "$APP_DIR" >/dev/null 2>&1 || true
gtk-update-icon-cache -f -t "$HOME/.local/share/icons/hicolor" >/dev/null 2>&1 || true

echo "Installed:"
echo "  binary: $BIN_DIR/gtasks"
echo "  launcher: $APP_DIR/gtasks.desktop"
echo "  icon: $ICON_DIR/gtasks.svg"
echo "  data: ${XDG_DATA_HOME:-$HOME/.local/share}/gtasks/tasks.db (encrypted)"
