#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VERSION="${1:-1.0.0}"
APP_NAME="Tasks"
APP_ID="io.github.leonibeldev.gtasks"
DIST="$ROOT/dist"
STAGE="$DIST/gtasks-linux-amd64"
APPDIR="$DIST/${APP_NAME}.AppDir"

rm -rf "$STAGE" "$APPDIR"
mkdir -p "$STAGE"

echo "==> Portable binary"
if [[ "${SKIP_BUILD:-0}" == "1" && -x "$DIST/linux-amd64/gtasks" ]]; then
  install -m 755 "$DIST/linux-amd64/gtasks" "$STAGE/gtasks"
else
  "$ROOT/packaging/build-portable-binary.sh" "$STAGE"
fi

echo "==> Tarball"
cp "$ROOT/icon.svg" "$STAGE/icon.svg"
install -d "$STAGE/icons"
cp -r "$ROOT/icons/hicolor" "$STAGE/icons/hicolor"
tar -C "$DIST" -czf "$DIST/gtasks-linux-amd64.tar.gz" gtasks-linux-amd64

echo "==> AppDir"
install -d "$APPDIR/usr/bin" "$APPDIR/usr/share/applications" \
  "$APPDIR/usr/share/metainfo" "$APPDIR/usr/share/icons/hicolor/scalable/apps"
install -m 755 "$STAGE/gtasks" "$APPDIR/usr/bin/gtasks"
install -m 755 "$ROOT/packaging/AppRun" "$APPDIR/AppRun"
install -m 644 "$ROOT/packaging/${APP_ID}.metainfo.xml" "$APPDIR/usr/share/metainfo/"
install -m 644 "$ROOT/icon.svg" "$APPDIR/usr/share/icons/hicolor/scalable/apps/gtasks.svg"
for size in 16 32 48 64 128 256 512; do
  install -d "$APPDIR/usr/share/icons/hicolor/${size}x${size}/apps"
  install -m 644 "$ROOT/icons/hicolor/${size}x${size}/apps/gtasks.png" \
    "$APPDIR/usr/share/icons/hicolor/${size}x${size}/apps/gtasks.png"
done
install -m 644 "$ROOT/packaging/gtasks.desktop" "$APPDIR/${APP_ID}.desktop"
install -m 644 "$ROOT/icons/hicolor/512x512/apps/gtasks.png" "$APPDIR/${APP_ID}.png"
ln -sf "${APP_ID}.png" "$APPDIR/.DirIcon"

echo "==> AppImage"
TOOL="$DIST/appimagetool-x86_64.AppImage"
if [[ ! -x "$TOOL" ]]; then
  curl -fsSL "https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage" -o "$TOOL"
  chmod +x "$TOOL"
fi
ARCH=x86_64 "$TOOL" --appimage-extract-and-run "$APPDIR" "$DIST/${APP_NAME}-${VERSION}-x86_64.AppImage"

echo
echo "Release assets in $DIST:"
ls -lh "$DIST/gtasks-linux-amd64.tar.gz" "$DIST/${APP_NAME}-${VERSION}-x86_64.AppImage"
