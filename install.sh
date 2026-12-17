#!/usr/bin/env bash
set -euo pipefail

REPO="LeonibelDev/gtasks"
RELEASE_URL="https://github.com/$REPO/releases/latest/download/gtasks-linux-amd64.tar.gz"
SOURCE_URL="https://github.com/$REPO/archive/refs/heads/main.tar.gz"

BIN_DIR="${GTASKS_BIN_DIR:-$HOME/.local/bin}"
DATA_HOME="${XDG_DATA_HOME:-$HOME/.local/share}"
CONFIG_HOME="${XDG_CONFIG_HOME:-$HOME/.config}"
APP_DIR="$DATA_HOME/applications"
ICON_BASE="$DATA_HOME/icons/hicolor"
AUTOSTART_DIR="$CONFIG_HOME/autostart"

MODE="install"
AUTOSTART=0
FROM_SOURCE=0

usage() {
  cat <<'EOF'
Install Tasks (gtasks) on Linux.

Usage:
  ./install.sh [--autostart] [--from-source]
  curl -fsSL https://raw.githubusercontent.com/LeonibelDev/gtasks/main/install.sh | bash
  curl -fsSL https://raw.githubusercontent.com/LeonibelDev/gtasks/main/install.sh | bash -s -- --autostart
  curl -fsSL https://raw.githubusercontent.com/LeonibelDev/gtasks/main/install.sh | bash -s -- --uninstall

Options:
  --autostart     start Tasks in the system tray (--open=false) at login
  --from-source   build from source instead of downloading the release binary
  --uninstall     remove the binary, launcher, icons and autostart entry
  -h, --help      show this help
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --autostart) AUTOSTART=1 ;;
    --from-source) FROM_SOURCE=1 ;;
    --uninstall) MODE="uninstall" ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Unknown option: $1" >&2; usage >&2; exit 2 ;;
  esac
  shift
done

refresh_caches() {
  update-desktop-database "$APP_DIR" >/dev/null 2>&1 || true
  gtk-update-icon-cache -f -t "$ICON_BASE" >/dev/null 2>&1 || true
}

if [[ "$MODE" == "uninstall" ]]; then
  rm -f "$BIN_DIR/gtasks" "$APP_DIR/gtasks.desktop" "$AUTOSTART_DIR/gtasks.desktop" \
    "$ICON_BASE/scalable/apps/gtasks.svg"
  for size in 16 32 48 64 128 256 512; do
    rm -f "$ICON_BASE/${size}x${size}/apps/gtasks.png"
  done
  refresh_caches
  echo "Tasks uninstalled. Your encrypted data in $DATA_HOME/gtasks was kept."
  exit 0
fi

download() {
  local url="$1" dest="$2"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$url" -o "$dest"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "$dest" "$url"
  else
    echo "Error: curl or wget is required." >&2
    return 1
  fi
}

install_payload() {
  local src="$1"
  install -d "$BIN_DIR" "$APP_DIR" "$ICON_BASE/scalable/apps" "$AUTOSTART_DIR"
  install -m 755 "$src/gtasks" "$BIN_DIR/gtasks"
  if [[ -f "$src/icon.svg" ]]; then
    install -m 644 "$src/icon.svg" "$ICON_BASE/scalable/apps/gtasks.svg"
  fi
  for size in 16 32 48 64 128 256 512; do
    local png="$src/icons/hicolor/${size}x${size}/apps/gtasks.png"
    if [[ -f "$png" ]]; then
      install -d "$ICON_BASE/${size}x${size}/apps"
      install -m 644 "$png" "$ICON_BASE/${size}x${size}/apps/gtasks.png"
    fi
  done

  cat > "$APP_DIR/gtasks.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=Tasks
Comment=Kanban task board with encrypted local storage
Exec=$BIN_DIR/gtasks --open
Icon=gtasks
Terminal=false
Categories=Utility;
Keywords=task;todo;kanban;scrum;board;project;
StartupNotify=true
StartupWMClass=gtasks
EOF

  if [[ "$AUTOSTART" == "1" || "${GTASKS_AUTOSTART:-0}" == "1" ]]; then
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

  refresh_caches
  echo "Installed Tasks:"
  echo "  binary:   $BIN_DIR/gtasks"
  echo "  launcher: $APP_DIR/gtasks.desktop"
  echo "  icons:    $ICON_BASE"
  echo "  data:     $DATA_HOME/gtasks/tasks.db (encrypted)"
  echo
  echo "Run 'gtasks --open' or open 'Tasks' from your app menu."
}

build_from_source() {
  local src_dir="$1" out_dir="$2"
  if ! command -v go >/dev/null 2>&1; then
    echo "Error: Go is required to build from source. Install Go or use the release installer." >&2
    return 1
  fi
  echo "Building Tasks from source..."
  (cd "$src_dir" && CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o "$out_dir/gtasks" .)
  install -d "$out_dir/icons"
  cp -r "$src_dir/icons/hicolor" "$out_dir/icons/hicolor"
  cp "$src_dir/icon.svg" "$out_dir/icon.svg"
}

SCRIPT_DIR=""
if [[ -n "${BASH_SOURCE[0]:-}" && -f "${BASH_SOURCE[0]}" ]]; then
  SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
fi
HAS_LOCAL_SOURCE=0
if [[ -n "$SCRIPT_DIR" && -f "$SCRIPT_DIR/main.go" && -f "$SCRIPT_DIR/go.mod" ]]; then
  HAS_LOCAL_SOURCE=1
fi

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
PAYLOAD="$TMP/payload"
mkdir -p "$PAYLOAD"

if [[ "$HAS_LOCAL_SOURCE" == "1" ]]; then
  build_from_source "$SCRIPT_DIR" "$PAYLOAD"
elif [[ "$FROM_SOURCE" == "1" ]]; then
  echo "Downloading source..."
  download "$SOURCE_URL" "$TMP/src.tar.gz"
  mkdir -p "$TMP/src"
  tar -xzf "$TMP/src.tar.gz" --strip-components=1 -C "$TMP/src"
  build_from_source "$TMP/src" "$PAYLOAD"
else
  echo "Downloading latest Tasks release..."
  if download "$RELEASE_URL" "$TMP/gtasks-linux-amd64.tar.gz"; then
    tar -xzf "$TMP/gtasks-linux-amd64.tar.gz" --strip-components=1 -C "$PAYLOAD"
  else
    echo "Release download failed; falling back to building from source..."
    download "$SOURCE_URL" "$TMP/src.tar.gz"
    mkdir -p "$TMP/src"
    tar -xzf "$TMP/src.tar.gz" --strip-components=1 -C "$TMP/src"
    build_from_source "$TMP/src" "$PAYLOAD"
  fi
fi

install_payload "$PAYLOAD"
