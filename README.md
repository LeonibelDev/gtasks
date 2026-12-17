# Tasks

A small Scrum-style task board for the Linux desktop, written in Go. Drag cards between columns and keep everything in an encrypted SQLite database (SQLCipher).

![Made with Go](https://img.shields.io/badge/Go-1.26%2B-blue) ![Encrypted with SQLCipher](https://img.shields.io/badge/SQLite-SQLCipher-green) ![License: MIT](https://img.shields.io/badge/License-MIT-yellow)

![Tasks Kanban board in light mode](screenshots/board-light.png)

## Install

One command (downloads the latest release, installs the binary, launcher and icons):

```bash
curl -fsSL https://raw.githubusercontent.com/LeonibelDev/gtasks/main/install.sh | bash
```

Start automatically in the tray at login, or uninstall:

```bash
curl -fsSL https://raw.githubusercontent.com/LeonibelDev/gtasks/main/install.sh | bash -s -- --autostart
curl -fsSL https://raw.githubusercontent.com/LeonibelDev/gtasks/main/install.sh | bash -s -- --uninstall
```

The installer falls back to building from source when no release is available (requires Go and a C compiler). Your encrypted data is kept on uninstall.

### AppImage

Every release also ships a portable `Tasks-<version>-x86_64.AppImage`:

```bash
chmod +x Tasks-*.AppImage
./Tasks-*.AppImage --open
```

## Features

- Add tasks with a single input (press `Enter`); the due date defaults to **today** and can be changed or cleared.
- Scrum-style board with three columns: **Pending**, **In progress**, **Done**.
- Drag and drop cards between columns to change state, or above/below each other to reorder within a column.
- Due dates on cards with overdue (red), due today (blue) and due tomorrow (orange) highlights.
- Filter cards by **All**, **Overdue**, **Today** or **Upcoming** (purely by due date, so Done tasks stay visible in their date filter); sort by due date or manually.
- Edit a title and due date (pencil button or double-click) and delete tasks.
- Creation and last-update timestamps are stored for every task, plus a persistent board position and due date.
- System tray icon (StatusNotifierItem over D-Bus) with *Open tasks* / *Quit*.
- Apple-style **Light** and **Dark** themes plus **System** mode, switchable from **Preferences** (gear icon) and remembered per profile.
- Font: system UI (Apple/Google-inspired clean layout).

## Screenshots

The UI is a compact app window (`940×720`) rendered in Chrome's `--app` mode. Light and Dark use Apple-style palettes; the active theme is chosen in Preferences (System / Light / Dark).

## Data & security

- **Encrypted SQLite**: [SQLCipher](https://www.zetetic.net/sqlcipher/) via `github.com/mutecomm/go-sqlcipher/v4` (AES-256).
- **Database**: `~/.local/share/gtasks/tasks.db`
- **Key file**: `~/.local/share/gtasks/key` (permissions `0600`, 32 random bytes, hex-encoded)
- **Override passphrase**: `GTASKS_KEY=your-passphrase`
- **Override data directory**: `GTASKS_DATA_DIR=/some/path`
- The app binds only to `127.0.0.1` and makes no outbound network requests.

## Architecture

- **Go HTTP server** on `127.0.0.1:9090` (configurable with `--addr`).
- **Storage**: SQLCipher through `database/sql`.
- **UI**: embedded HTML/CSS/JS served by the Go server and displayed in a Chrome app window.
- **Tray**: pure-Go StatusNotifierItem + dbusmenu implementation over D-Bus (`github.com/godbus/dbus/v5`).
- **Desktop integration**: `.desktop` launcher, SVG icon and optional autostart.

## Requirements

- Go 1.26+ and a C compiler (for the SQLCipher cgo driver), only needed to build from source.
- Google Chrome or Chromium for the app window (falls back to `xdg-open`).
- On GNOME, the [AppIndicator and KStatusNotifierItem Support](https://extensions.gnome.org/extension/615/appindicator-support/) extension for the tray icon (log out and back in after enabling).

## Build & install

From a source checkout (builds the local code and installs it):

```bash
./install.sh              # build + install binary, launcher and icons
./install.sh --autostart  # also start in the tray at login
./install.sh --uninstall  # remove binary, launcher, icons and autostart entry
```

Or build manually:

```bash
go build -o gtasks .
./gtasks --open           # start server + tray and open the window
./gtasks                  # same as --open
./gtasks --open=false     # tray/server only
./gtasks --tray=false     # no tray icon
./gtasks --addr 127.0.0.1:9091
```

### Release assets

```bash
packaging/build-release.sh 1.0.0
```

Produces `dist/gtasks-linux-amd64.tar.gz` and `dist/Tasks-1.0.0-x86_64.AppImage`. The portable binary is built inside Ubuntu 22.04 (glibc 2.34) with `packaging/build-portable-binary.sh`, so it runs on any current Linux distribution.

## Files installed

| Path | Purpose |
| --- | --- |
| `~/.local/bin/gtasks` | Compiled binary |
| `~/.local/share/applications/gtasks.desktop` | Desktop launcher |
| `~/.local/share/icons/hicolor/scalable/apps/gtasks.svg` | App icon (vector) |
| `~/.local/share/icons/hicolor/<size>/apps/gtasks.png` | App icon (16–512 px) |
| `~/.config/autostart/gtasks.desktop` | Autostart entry (with `--autostart`) |
| `~/.local/share/gtasks/tasks.db` | Encrypted database |
| `~/.local/share/gtasks/key` | Encryption key (`0600`) |
| `~/.local/share/gtasks/chrome-profile/` | Chrome app-mode profile |

## HTTP API

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/api/tasks` | List all tasks |
| `POST` | `/api/tasks` | Create a task: `{"title": "...", "dueDate": "YYYY-MM-DD"}` (`dueDate` defaults to today; `""` for no date) |
| `PUT` | `/api/tasks/{id}` | Update `title`, `state`, `position` and/or `dueDate` (`""` clears the date) |
| `DELETE` | `/api/tasks/{id}` | Delete a task |
| `GET` | `/about` | In-app info page |
| `POST` | `/api/quit` | Quit the application |

States used by the API: `pendiente` (Pending), `en_progreso` (In progress), `completada` (Done). `position` is a float used to order cards inside a column. `dueDate` is a `YYYY-MM-DD` date or `""` when unset.

## Source layout

```text
main.go       flags, wiring, single-instance handling, signals
store.go      SQLCipher database and task CRUD
server.go     HTTP API and embedded pages
tray.go       StatusNotifierItem + dbusmenu over D-Bus
window.go     Chrome app window launcher
ui/           index.html, about.html (embedded)
icons/        hicolor PNG icons (16–512 px)
packaging/    desktop file, AppRun, AppStream metadata, build scripts
screenshots/  light and dark board screenshots
install.sh    one-command installer
icon.svg      app icon
```

## License

MIT — see [LICENSE](LICENSE).

## Repository

https://github.com/LeonibelDev/gtasks
