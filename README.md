# Tasks

A small Scrum-style task board for the Linux desktop, written in Go. Drag cards between columns and keep everything in an encrypted SQLite database (SQLCipher).

![Made with Go](https://img.shields.io/badge/Go-1.22%2B-blue) ![Encrypted with SQLCipher](https://img.shields.io/badge/SQLite-SQLCipher-green)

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

- Go 1.22+ and a C compiler (for the SQLCipher cgo driver).
- Google Chrome or Chromium for the app window (falls back to `xdg-open`).
- On GNOME, the [AppIndicator and KStatusNotifierItem Support](https://extensions.gnome.org/extension/615/appindicator-support/) extension for the tray icon (log out and back in after enabling).

## Build & install

```bash
cd ~/Desktop/gtasks
./install.sh              # build + install binary, launcher and icon
./install.sh --autostart  # also start in the tray at login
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

## Files installed

| Path | Purpose |
| --- | --- |
| `~/.local/bin/gtasks` | Compiled binary |
| `~/.local/share/applications/gtasks.desktop` | Desktop launcher |
| `~/.local/share/icons/hicolor/scalable/apps/gtasks.svg` | App icon |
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
install.sh    build and install script
icon.svg      app icon
```

## Repository

https://github.com/LeonibelDev/gtasks
