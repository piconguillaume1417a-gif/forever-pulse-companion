# Linux build

The Linux version, written by [SleepingCrows](https://github.com/sleepingcrows) (thank you!),
adds a native Linux window to Forever Pulse Companion. The layout
engine (`internal/vue`) is unchanged; `internal/webui` renders its drawing
operations and hit zones in a WebKitGTK window with an HTML canvas.

## Install the release archive

The release asset `ForeverPulseCompanion-linux-amd64.tar.gz` holds the binary
and this file; `ForeverPulseCompanion-linux-amd64.tar.gz.sha256` is its checksum.
It needs x86-64, glibc 2.35 or newer, GTK 3 and WebKitGTK 4.1 (runtime
packages `libgtk-3-0` and `libwebkit2gtk-4.1-0` on Debian/Ubuntu,
`gtk3` and `webkit2gtk4.1` on Fedora).

```sh
sha256sum -c ForeverPulseCompanion-linux-amd64.tar.gz.sha256
mkdir -p ~/.local/bin
tar -xzf ForeverPulseCompanion-linux-amd64.tar.gz
install -m 0755 forever-pulse-companion/forever-pulse-companion ~/.local/bin/
~/.local/bin/forever-pulse-companion
```

Keep the program in a folder of your own (such as `~/.local/bin`) before you
tick "Start at login": see Security below.

## Dependencies

- Go 1.24 or newer
- a C compiler and `pkg-config`
- GTK 3 and WebKitGTK 4.1 development headers
- `secret-tool` from libsecret for token storage (optional; a `0600` file is
  used when it is absent)

Debian/Ubuntu:

```sh
sudo apt install gcc pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev libsecret-tools
```

Fedora:

```sh
sudo dnf install gcc pkgconf-pkg-config gtk3-devel webkit2gtk4.1-devel libsecret
```

## Build and run

```sh
make build
./dist/forever-pulse-companion
```

Or directly:

```sh
go build -trimpath -buildvcs=false -ldflags "-s -w" \
  -o dist/forever-pulse-companion ./cmd/forever-pulse-companion
```

Without cgo (`CGO_ENABLED=0`) the old headless foreground loop is built instead.
It has no window and no GUI actions.

## What works

- The full companion window, including hover, tooltips, keyboard focus
  (`Tab`, arrows, `Enter`, `Space`), language switching and dialogs.
- A StatusNotifierItem tray icon with the same menu as the Windows build.
  Closing the window keeps the companion running; the icon reopens it.
- Native GTK folder chooser for the World of Warcraft directory.
- WoW discovery under Wine, Steam/Proton and `~/Games`.
- Single instance. Launching the program again raises the hidden window.
- `--quit` closes the running instance; `--menu` raises it.
- Start at login through `~/.config/autostart/forever-pulse-companion.desktop`.
  It is **off by default on Linux** (on by default on Windows). The switch state
  is saved in `config.toml`, not just in the desktop file.
- Token storage in the Secret Service via libsecret's `secret-tool` (GNOME
  Keyring, KWallet). If `secret-tool` is absent, a `0600` fallback file under
  `$XDG_CONFIG_HOME/ForeverPulse/Companion/cles/` is used (see Security). The
  token is never written to `config.toml`. `WOWSYNC_TOKEN` still overrides both.
- Dark theme follows `GTK_THEME` / the GNOME `color-scheme` setting.
- Configuration persists in `config.toml`; the upload token persists in the
  system keyring and survives restarts.
- Desktop notifications with `notify-send`.

## What is not implemented

- **Tray host.** The icon needs a StatusNotifier host: KDE, XFCE, Cinnamon,
  Quickshell or Waybar show it directly; GNOME Shell needs an AppIndicator
  extension. Without a host the companion still runs, but closing the window
  quits it. On bars that hide new icons in a drawer, pin the Companion in the
  bar settings once.
- **Automatic updates.** Windows only in this version. The Linux window does
  not start the update loop, and `auto_update` defaults to `false` in its
  `config.toml`. The explicit `--update-check` diagnostic still reads the
  manifest but never installs anything. AppImage or another channel can come
  later.
- **Installer.** Build from source or package the binary with your distribution
  or an AppImage.

## Security

- **Start at login.** Before it writes the autostart entry, the companion
  resolves its own path and refuses it when the program or any parent folder
  is in `/tmp`, `/var/tmp`, `/dev/shm` or `$TMPDIR`, is owned by another
  account, or can be written by other accounts (group-writable is accepted only
  for the user's own primary group). Otherwise another local account could
  replace the program and run code as you at your next login. The `Exec` value
  is quoted as the Desktop Entry specification requires, and the file is
  written `0600` by rename.
- **Token.** `secret-tool` receives the token on standard input, never on the
  command line, and is stopped after 30 s. When the keyring stores it, the
  fallback file is deleted. The fallback file is read only if it is a regular
  file (not a symlink), owned by you and not readable by others; it is written
  to a temporary file and renamed. Without a known configuration folder there is
  no fallback (never `/tmp`). Removing the token reports a keyring failure.
- **Data folder.** The data folder (token fallback, database, log,
  single-instance socket) must belong to you; it is set to `0700` at start.
- **Window.** The WebKit view only shows the embedded page: once it is loaded,
  every navigation (link, dropped URL, form) and every new window is refused,
  drops are disabled and there is no context menu, so no remote page can reach
  the `fpc` bridge. The bridge only accepts typed messages with numeric IDs or
  a language code from the fixed list.
- **Notifications.** Server messages can appear in notifications: `&`, `<` and
  `>` are escaped in the body, and `--` ends the `notify-send` options.
- **Same-account access.** The single-instance socket (`0600`) and the D-Bus
  tray menu accept calls from your own account only, like any desktop program;
  they can open or quit the window, never read the token.

## Shared changes with Windows

- `internal/config` keeps the Windows defaults in `platform_windows.go` and the
  Linux defaults (game folder, autostart comment, no auto-update) in
  `platform_other.go`. The Windows binary keeps its previous defaults.
- `watch.Racine` now strips trailing `/` and `\` before `filepath.Clean` and
  reapplies the separator when the path is a bare volume such as `C:`. This
  accepts a folder pasted with a trailing backslash on Linux without changing
  the root detection on Windows.
- `cmd/forever-pulse-companion/main.go` passes the data directory to
  `quitRunning` and `menuRunning`. The Windows implementations ignore the new
  argument; Linux uses it to find the single-instance socket.

## Tests

```sh
go test ./...
```

## CI job

The `linux` job of `.github/workflows/build.yml` installs GTK 3 and WebKitGTK 4.1
on `ubuntu-22.04` (glibc 2.35, so the binary also runs on older distributions
than the newest runner), runs `go vet` and `go test`, builds the companion with
cgo, checks `--version`, the WebKitGTK link and the highest glibc symbol, and
uploads `ForeverPulseCompanion-linux-amd64.tar.gz` (the binary and this file)
with its `.sha256`. The name has no version so that the site can link to
`releases/latest/download/ForeverPulseCompanion-linux-amd64.tar.gz`, as it does
for Windows. The Windows job is unchanged and still builds with `CGO_ENABLED=0`.
